package library

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/bytecapsule/emucapsule/internal/metafile"
)

// Options tunes the metafiles provider.
type Options struct {
	VerifyFiles bool // warn about missing files and flag games
	ShowMissing bool // keep missing files in the index instead of skipping
	MaxIssues   int  // per-file issue log cap; 0 means 100
}

// MetafilesProvider reads metadata.pegasus.txt style self-declaration files.
type MetafilesProvider struct {
	Opts Options
}

// Name identifies the provider.
func (p *MetafilesProvider) Name() string { return "metafiles" }

// Run discovers metafiles under the context root dirs, parses them, then
// applies the file filters and the media directory convention.
func (p *MetafilesProvider) Run(ctx *ScanContext) error {
	opts := p.Opts
	if opts.MaxIssues <= 0 {
		opts.MaxIssues = 100
	}
	var filters []*FileFilter
	for _, root := range ctx.RootDirs {
		for _, path := range findMetafiles(root) {
			filters = append(filters, p.parseFile(ctx, path, opts)...)
		}
	}
	p.applyFilters(ctx, filters)
	p.resolveMedia(ctx, filters)
	return nil
}

// IsMetadataFile reports whether a file name is a metafile.
func IsMetadataFile(name string) bool {
	return name == "metadata.pegasus.txt" || name == "metadata.txt" ||
		strings.HasSuffix(name, ".metadata.pegasus.txt") ||
		strings.HasSuffix(name, ".metadata.txt")
}

func findMetafiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() && IsMetadataFile(e.Name()) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

type filterGroup struct {
	extensions []string
	files      []string
	regex      *regexp.Regexp
}

// FileFilter is the per-collection include/exclude rule set.
type FileFilter struct {
	collection  *Collection
	baseDir     string
	directories []string
	include     filterGroup
	exclude     filterGroup
}

type fileState struct {
	ctx    *ScanContext
	opts   Options
	max    int
	path   string
	dir    string
	coll   *Collection
	game   *Game
	filter *FileFilter
	issues int
}

func (p *MetafilesProvider) parseFile(ctx *ScanContext, path string, opts Options) []*FileFilter {
	st := &fileState{ctx: ctx, opts: opts, max: opts.MaxIssues, path: path, dir: filepath.Dir(path)}
	var filters []*FileFilter

	warnf := func(format string, args ...any) {
		st.issues++
		if st.issues <= st.max {
			ctx.Warnf("%s: %s", path, fmt.Sprintf(format, args...))
		}
	}
	reader := metafile.Reader{
		OnEntry: func(e metafile.Entry) { st.applyEntry(e, &filters, warnf) },
		OnError: func(e metafile.Error) { warnf("line %d: %s", e.Line, e.Msg) },
	}
	if err := reader.ParseFile(path); err != nil {
		ctx.Warnf("%s: %v", path, err)
	}
	if st.issues > st.max {
		ctx.Warnf("%s: %d other issues omitted", path, st.issues-st.max)
	}
	return filters
}

var assetKeyRx = regexp.MustCompile(`^assets?\.(.+)$`)

func (st *fileState) applyEntry(e metafile.Entry, filters *[]*FileFilter, warnf func(string, ...any)) {
	switch e.Key {
	case "collection":
		coll := st.ctx.GetOrCreateCollection(st.firstLine(e, warnf))
		if coll.LaunchBaseDir == "" {
			coll.LaunchBaseDir = st.dir
		}
		st.coll, st.game = coll, nil
		f := &FileFilter{collection: coll, baseDir: st.dir, directories: []string{st.dir}}
		st.filter = f
		*filters = append(*filters, f)
		return
	case "game":
		g := st.ctx.CreateGame(st.firstLine(e, warnf))
		g.LaunchBaseDir = st.dir
		for _, coll := range st.ctx.collections {
			st.ctx.AddGameToCollection(g, coll)
		}
		st.game, st.coll = g, nil
		return
	}

	if st.coll == nil && st.game == nil {
		warnf("line %d: no `collection` or `game` defined yet, entry `%s` ignored", e.Line, e.Key)
		return
	}
	if key, ok := extraKey(e.Key); ok {
		st.applyExtra(key, e)
		return
	}
	if m := assetKeyRx.FindStringSubmatch(e.Key); m != nil {
		st.applyAsset(m[1], e, warnf)
		return
	}
	if st.game != nil {
		st.applyGameField(e, warnf)
	} else {
		st.applyCollectionField(e, warnf)
	}
}

func extraKey(key string) (string, bool) {
	if !strings.HasPrefix(key, "x-") {
		return "", false
	}
	k := strings.TrimPrefix(key, "x-")
	return k, k != ""
}

func (st *fileState) applyExtra(key string, e metafile.Entry) {
	var target map[string][]string
	if st.game != nil {
		if st.game.Extra == nil {
			st.game.Extra = map[string][]string{}
		}
		target = st.game.Extra
	} else {
		if st.coll.Extra == nil {
			st.coll.Extra = map[string][]string{}
		}
		target = st.coll.Extra
	}
	vals := make([]string, len(e.Values))
	copy(vals, e.Values)
	target[key] = vals // repeat = overwrite
}

func (st *fileState) applyAsset(typeKey string, e metafile.Entry, warnf func(string, ...any)) {
	t, ok := AssetTypeFromKey(typeKey)
	if !ok {
		warnf("line %d: unknown asset type `%s`, entry ignored", e.Line, typeKey)
		return
	}
	var target *AssetSet
	if st.game != nil {
		target = st.game.ensureAssets()
	} else {
		target = st.coll.ensureAssets()
	}
	for _, line := range e.Values {
		target.Add(t, st.assetLineToURL(line, e, warnf))
	}
}

func (st *fileState) assetLineToURL(line string, e metafile.Entry, warnf func(string, ...any)) string {
	if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
		return line
	}
	p := st.resolvePath(line)
	if st.opts.VerifyFiles {
		if _, err := os.Stat(p); err != nil {
			warnf("line %d: asset file `%s` doesn't seem to exist", e.Line, p)
			return ""
		}
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(p)}
	return u.String()
}

func (st *fileState) firstLine(e metafile.Entry, warnf func(string, ...any)) string {
	if len(e.Values) > 1 {
		warnf("line %d: expected a single line value for `%s`, but got more; the rest is ignored", e.Line, e.Key)
	}
	return e.Values[0]
}

func (st *fileState) mergedText(e metafile.Entry) string {
	return metafile.UnescapeNewlines(metafile.MergeLines(e.Values))
}

func (st *fileState) resolvePath(line string) string {
	if filepath.IsAbs(line) {
		return filepath.Clean(line)
	}
	return filepath.Clean(filepath.Join(st.dir, line))
}

func (st *fileState) applyCollectionField(e metafile.Entry, warnf func(string, ...any)) {
	base := e.Key
	group := &st.filter.include
	if strings.HasPrefix(base, "ignore-") {
		base = strings.TrimPrefix(base, "ignore-")
		group = &st.filter.exclude
	}

	switch base {
	case "shortname":
		st.coll.ShortName = st.firstLine(e, warnf)
	case "launch", "command":
		st.coll.LaunchCmd = st.mergedText(e)
	case "workdir", "cwd":
		st.coll.LaunchWorkdir = st.firstLine(e, warnf)
	case "summary":
		st.coll.Summary = st.mergedText(e)
	case "description":
		st.coll.Description = st.mergedText(e)
	case "sortby", "sort_by", "sort-by":
		st.coll.SortBy = st.firstLine(e, warnf)
	case "extension", "extensions":
		for _, line := range e.Values {
			for _, ext := range strings.Split(line, ",") {
				ext = strings.ToLower(strings.TrimSpace(ext))
				if ext != "" {
					group.extensions = append(group.extensions, ext)
				}
			}
		}
	case "file", "files":
		group.files = append(group.files, e.Values...)
	case "regex":
		rx, err := regexp.Compile(st.firstLine(e, warnf))
		if err != nil {
			warnf("line %d: invalid regular expression: %v", e.Line, err)
			return
		}
		group.regex = rx
	case "directory", "directories":
		for _, line := range e.Values {
			p := st.resolvePath(line)
			if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
				warnf("line %d: directory `%s` doesn't seem to exist", e.Line, p)
				continue
			}
			st.filter.directories = append(st.filter.directories, p)
		}
	default:
		warnf("line %d: unrecognized collection property `%s`, ignored", e.Line, e.Key)
	}
}

func (st *fileState) applyGameField(e metafile.Entry, warnf func(string, ...any)) {
	switch e.Key {
	case "file", "files":
		for _, line := range e.Values {
			if IsURI(line) {
				if g := st.ctx.GameByURI(line); g != nil {
					if g == st.game {
						warnf("line %d: duplicate URI entry detected: `%s`", e.Line, line)
					} else {
						warnf("line %d: this URI already belongs to a different game: `%s`", e.Line, line)
					}
					continue
				}
				st.ctx.RegisterFile(st.game, GameFile{Path: line, IsURI: true, Name: line})
				continue
			}
			p := st.resolvePath(line)
			if st.opts.VerifyFiles {
				if _, err := os.Stat(p); err != nil {
					warnf("line %d: game file `%s` doesn't seem to exist", e.Line, p)
					st.game.Missing = true
					if !st.opts.ShowMissing {
						continue
					}
				}
			}
			if g := st.ctx.GameByPath(p); g != nil {
				if g == st.game {
					warnf("line %d: duplicate file entry detected: `%s`", e.Line, line)
				} else {
					warnf("line %d: this file already belongs to a different game: `%s`", e.Line, line)
				}
				continue
			}
			st.ctx.RegisterFile(st.game, GameFile{Path: p, Name: FileDisplayName(p)})
		}
	case "launch", "command":
		st.game.LaunchCmd = st.mergedText(e)
	case "workdir", "cwd":
		st.game.LaunchWorkdir = st.firstLine(e, warnf)
	case "developer", "developers":
		st.game.Developers = append(st.game.Developers, e.Values...)
	case "publisher", "publishers":
		st.game.Publishers = append(st.game.Publishers, e.Values...)
	case "genre", "genres":
		st.game.Genres = append(st.game.Genres, e.Values...)
	case "tag", "tags":
		st.game.Tags = append(st.game.Tags, e.Values...)
	case "players":
		if n, ok := ParsePlayers(st.firstLine(e, warnf)); ok {
			st.game.PlayerCount = n
		}
	case "summary":
		st.game.Summary = st.mergedText(e)
	case "description":
		st.game.Description = st.mergedText(e)
	case "release":
		if d, ok := ParseCivilDate(st.firstLine(e, warnf)); ok {
			st.game.Release = &d
		} else {
			warnf("line %d: incorrect date format, should be YYYY, YYYY-MM or YYYY-MM-DD", e.Line)
		}
	case "rating":
		if r, ok := ParseRating(st.firstLine(e, warnf)); ok {
			st.game.Rating = r
		} else {
			warnf("line %d: failed to parse the rating value", e.Line)
		}
	case "slug":
		st.game.Slug = strings.ToLower(st.firstLine(e, warnf))
	case "sorttitle", "sortname", "sort_title", "sort_name",
		"sort-title", "sort-name", "sortby", "sort_by", "sort-by":
		st.game.SortBy = st.firstLine(e, warnf)
	default:
		warnf("line %d: unrecognized game property `%s`, ignored", e.Line, e.Key)
	}
}

func (p *MetafilesProvider) applyFilters(ctx *ScanContext, filters []*FileFilter) {
	for _, f := range filters {
		p.applyFilter(ctx, f)
	}
}

func (p *MetafilesProvider) applyFilter(ctx *ScanContext, f *FileFilter) {
	dirs := dedupe(f.directories)
	excludeFiles := toSet(resolveList(f.exclude.files, dirs))

	for _, path := range resolveList(f.include.files, dirs) {
		if excludeFiles[path] {
			continue
		}
		if p.Opts.VerifyFiles && !p.Opts.ShowMissing {
			if _, err := os.Stat(path); err != nil {
				continue
			}
		}
		p.acceptFile(ctx, f.collection, path)
	}

	if len(f.include.extensions) == 0 && f.include.regex == nil {
		return
	}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.Type().IsRegular() || IsMetadataFile(e.Name()) {
				continue
			}
			path := filepath.Join(dir, e.Name())
			if p.passes(path, f, excludeFiles) {
				p.acceptFile(ctx, f.collection, path)
			}
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if name := e.Name(); name == "media" || name == ".media" {
				continue
			}
			sub := filepath.Join(dir, e.Name())
			_ = filepath.WalkDir(sub, func(path string, d fs.DirEntry, err error) error {
				if err != nil || !d.Type().IsRegular() || IsMetadataFile(d.Name()) {
					return nil
				}
				if p.passes(path, f, excludeFiles) {
					p.acceptFile(ctx, f.collection, path)
				}
				return nil
			})
		}
	}
}

func (p *MetafilesProvider) passes(path string, f *FileFilter, excludeFiles map[string]bool) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if contains(f.exclude.extensions, ext) {
		return false
	}
	if excludeFiles[path] {
		return false
	}
	if f.exclude.regex != nil && f.exclude.regex.MatchString(path) {
		return false
	}
	if contains(f.include.extensions, ext) {
		return true
	}
	if f.include.regex != nil && f.include.regex.MatchString(path) {
		return true
	}
	return false
}

// acceptFile attaches the file to the collection, creating a game on first
// sight whose title falls back to the file name (auto-adoption).
func (p *MetafilesProvider) acceptFile(ctx *ScanContext, coll *Collection, path string) {
	if g := ctx.GameByPath(path); g != nil {
		ctx.AddGameToCollection(g, coll)
		return
	}
	name := FileDisplayName(path)
	g := ctx.CreateGame(name)
	g.SortBy = name
	if coll.LaunchBaseDir != "" {
		g.LaunchBaseDir = coll.LaunchBaseDir
	}
	ctx.RegisterFile(g, GameFile{Path: path, Name: name})
	ctx.AddGameToCollection(g, coll)
}

func resolveList(rels []string, dirs []string) []string {
	var out []string
	for _, dir := range dirs {
		for _, rel := range rels {
			out = append(out, resolveAgainst(dir, rel))
		}
	}
	return dedupe(out)
}

func resolveAgainst(dir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Clean(filepath.Join(dir, p))
}

func toSet(in []string) map[string]bool {
	m := make(map[string]bool, len(in))
	for _, s := range in {
		m[s] = true
	}
	return m
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
