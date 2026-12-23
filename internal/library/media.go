package library

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var imageExts = []string{"png", "jpg", "webp", "apng"}

var mediaExtWhitelist = map[AssetType][]string{
	AssetVideo: {"webm", "mp4", "avi"},
	AssetMusic: {"mp3", "ogg", "wav"},
}

// AllowedMediaExt reports whether ext is valid for the asset kind under the
// media directory convention (images for most kinds, dedicated lists for
// video and audio).
func AllowedMediaExt(t AssetType, ext string) bool {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	if exts, ok := mediaExtWhitelist[t]; ok {
		return contains(exts, ext)
	}
	return contains(imageExts, ext)
}

// resolveMedia implements the zero-declaration asset path: it walks
// <dir>/media and <dir>/.media under every known game directory and attaches
// files whose parent directory (with the media segment removed) matches a
// game's file path, directory+title, or root+title key.
func (p *MetafilesProvider) resolveMedia(ctx *ScanContext, filters []*FileFilter) {
	gameDirs := dedupe(append([]string{}, ctx.RootDirs...))
	for _, f := range filters {
		gameDirs = append(gameDirs, f.directories...)
	}
	gameDirs = dedupe(gameDirs)

	lookup := map[string]*Game{}
	// priority 1+2: file path without extension; directory + title
	for _, g := range ctx.games {
		for _, f := range g.Files {
			if f.IsURI {
				continue
			}
			dir := filepath.Dir(f.Path)
			putLookup(lookup, noExtPath(f.Path), g)
			putLookup(lookup, filepath.Join(dir, g.Title), g)
		}
	}
	// priority 3 (lowest): root dir + title, for games in subdirectories
	for _, g := range ctx.games {
		for _, f := range g.Files {
			if f.IsURI {
				continue
			}
			dir := filepath.Dir(f.Path)
			for _, root := range gameDirs {
				if !isUnder(dir, root) {
					continue
				}
				key := filepath.Join(root, g.Title)
				if _, ok := lookup[key]; !ok {
					lookup[key] = g
				}
			}
		}
	}

	for _, base := range gameDirs {
		for _, mediaName := range []string{"media", ".media"} {
			mediaRoot := filepath.Join(base, mediaName)
			if fi, err := os.Stat(mediaRoot); err != nil || !fi.IsDir() {
				continue
			}
			_ = filepath.WalkDir(mediaRoot, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(mediaRoot, path)
				if err != nil {
					return nil
				}
				relDir := filepath.Dir(rel)
				key := base
				if relDir != "." {
					key = filepath.Join(base, relDir)
				}
				g, ok := lookup[key]
				if !ok {
					return nil
				}
				t, ok := AssetTypeFromKey(FileDisplayName(path))
				if !ok {
					return nil
				}
				if !AllowedMediaExt(t, filepath.Ext(path)) {
					return nil
				}
				g.ensureAssets().Add(t, path)
				return nil
			})
		}
	}
}

func putLookup(m map[string]*Game, k string, g *Game) {
	if _, ok := m[k]; !ok {
		m[k] = g
	}
}

func noExtPath(p string) string {
	return filepath.Join(filepath.Dir(p), FileDisplayName(p))
}

func isUnder(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
