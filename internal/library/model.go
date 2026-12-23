// Package library implements the semantic layer of the self-declaration
// format: it turns metafile entries into collections and games, applies the
// file filters, and resolves the media directory convention.
//
// Behavior reference: ../../EMUCAPSULE.md §5.2-§5.3. The format semantics were
// independently derived from the Pegasus format analysis (../ANALYSIS.md);
// no Pegasus code or test data is used.
package library

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// GameFile is one runnable file (disc) of a game, or a URI entry.
type GameFile struct {
	Path  string `json:"path"` // absolute path, or the URI when IsURI
	IsURI bool   `json:"isUri"`
	Name  string `json:"name"` // file name without extension (or the URI)
}

// AssetType is the canonical name of an asset kind.
type AssetType string

const (
	AssetBoxFront    AssetType = "boxfront"
	AssetBoxBack     AssetType = "boxback"
	AssetBoxSpine    AssetType = "boxspine"
	AssetBoxFull     AssetType = "boxfull"
	AssetCartridge   AssetType = "cartridge"
	AssetLogo        AssetType = "logo"
	AssetMarquee     AssetType = "marquee"
	AssetBezel       AssetType = "bezel"
	AssetPanel       AssetType = "panel"
	AssetCabinetL    AssetType = "cabinetleft"
	AssetCabinetR    AssetType = "cabinetright"
	AssetTile        AssetType = "tile"
	AssetBanner      AssetType = "banner"
	AssetSteamGrid   AssetType = "steamgrid"
	AssetPoster      AssetType = "poster"
	AssetBackground  AssetType = "background"
	AssetMusic       AssetType = "music"
	AssetScreenshot  AssetType = "screenshot"
	AssetVideo       AssetType = "video"
	AssetTitleScreen AssetType = "titlescreen"
)

// assetAliases lists every accepted spelling of the asset kinds, in the order
// used for the prefix fallback (deterministic).
var assetAliases = []struct {
	name string
	t    AssetType
}{
	{"boxfront", AssetBoxFront}, {"boxart2d", AssetBoxFront}, {"box_front", AssetBoxFront},
	{"boxback", AssetBoxBack}, {"box_back", AssetBoxBack},
	{"boxspine", AssetBoxSpine}, {"box_spine", AssetBoxSpine},
	{"boxside", AssetBoxSpine}, {"box_side", AssetBoxSpine},
	{"boxfull", AssetBoxFull}, {"box", AssetBoxFull},
	{"cartridge", AssetCartridge}, {"disc", AssetCartridge}, {"cart", AssetCartridge},
	{"logo", AssetLogo}, {"wheel", AssetLogo},
	{"marquee", AssetMarquee},
	{"bezel", AssetBezel}, {"screenmarquee", AssetBezel}, {"border", AssetBezel},
	{"panel", AssetPanel},
	{"cabinetleft", AssetCabinetL}, {"cabinet_left", AssetCabinetL},
	{"cabinetright", AssetCabinetR}, {"cabinet_right", AssetCabinetR},
	{"tile", AssetTile}, {"banner", AssetBanner},
	{"steam", AssetSteamGrid}, {"steamgrid", AssetSteamGrid}, {"grid", AssetSteamGrid},
	{"poster", AssetPoster}, {"flyer", AssetPoster},
	{"background", AssetBackground},
	{"music", AssetMusic},
	{"screenshot", AssetScreenshot}, {"screenshots", AssetScreenshot},
	{"video", AssetVideo}, {"videos", AssetVideo},
	{"titlescreen", AssetTitleScreen},
}

// AssetTypeFromKey resolves an asset key (from "assets.<key>" or a media file
// name) to its canonical type. Exact match first, then a prefix fallback so
// "screenshot01" resolves to the screenshot kind.
func AssetTypeFromKey(key string) (AssetType, bool) {
	k := strings.ToLower(key)
	for _, a := range assetAliases {
		if k == a.name {
			return a.t, true
		}
	}
	for _, a := range assetAliases {
		if strings.HasPrefix(k, a.name) {
			return a.t, true
		}
	}
	return "", false
}

// AssetSet holds asset URIs grouped by canonical type, keeping insertion order.
type AssetSet struct {
	items map[AssetType][]string
}

func (a *AssetSet) ensure() {
	if a.items == nil {
		a.items = map[AssetType][]string{}
	}
}

// Add appends a URI under the type; empty URIs are ignored.
func (a *AssetSet) Add(t AssetType, uri string) {
	if uri == "" {
		return
	}
	a.ensure()
	a.items[t] = append(a.items[t], uri)
}

// List returns the URIs of one type (nil-safe).
func (a *AssetSet) List(t AssetType) []string {
	if a == nil {
		return nil
	}
	return a.items[t]
}

// Empty reports whether there is no asset at all (nil-safe).
func (a *AssetSet) Empty() bool {
	return a == nil || len(a.items) == 0
}

// All returns a shallow copy of the whole set (nil-safe).
func (a *AssetSet) All() map[AssetType][]string {
	if a == nil {
		return nil
	}
	out := make(map[AssetType][]string, len(a.items))
	for k, v := range a.items {
		out[k] = v
	}
	return out
}

func (a *AssetSet) MarshalJSON() ([]byte, error) {
	if a == nil || len(a.items) == 0 {
		return []byte("null"), nil
	}
	return json.Marshal(a.items)
}

func (a *AssetSet) UnmarshalJSON(b []byte) error {
	var m map[AssetType][]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	a.items = m
	return nil
}

// Collection is a group of games (usually one platform).
type Collection struct {
	Name          string              `json:"name"`
	ShortName     string              `json:"shortName,omitempty"`
	SortBy        string              `json:"sortBy,omitempty"`
	Summary       string              `json:"summary,omitempty"`
	Description   string              `json:"description,omitempty"`
	LaunchCmd     string              `json:"launchCmd,omitempty"`
	LaunchWorkdir string              `json:"launchWorkdir,omitempty"`
	LaunchBaseDir string              `json:"launchBaseDir,omitempty"`
	Assets        *AssetSet           `json:"assets,omitempty"`
	Extra         map[string][]string `json:"extra,omitempty"`
}

func (c *Collection) ShortNameOrName() string {
	if c.ShortName != "" {
		return c.ShortName
	}
	return c.Name
}

func (c *Collection) ensureAssets() *AssetSet {
	if c.Assets == nil {
		c.Assets = &AssetSet{}
	}
	return c.Assets
}

// Game is one declared (or auto-adopted) game.
type Game struct {
	ID            string              `json:"id,omitempty"` // assigned at scan time
	Title         string              `json:"title"`
	SortBy        string              `json:"sortBy,omitempty"`
	Slug          string              `json:"slug,omitempty"`
	Summary       string              `json:"summary,omitempty"`
	Description   string              `json:"description,omitempty"`
	Developers    []string            `json:"developers,omitempty"`
	Publishers    []string            `json:"publishers,omitempty"`
	Genres        []string            `json:"genres,omitempty"`
	Tags          []string            `json:"tags,omitempty"`
	PlayerCount   int                 `json:"playerCount,omitempty"`
	Release       *CivilDate          `json:"release,omitempty"`
	Rating        float32             `json:"rating,omitempty"`
	LaunchCmd     string              `json:"launchCmd,omitempty"`
	LaunchWorkdir string              `json:"launchWorkdir,omitempty"`
	LaunchBaseDir string              `json:"launchBaseDir,omitempty"`
	Files         []GameFile          `json:"files"`
	Assets        *AssetSet           `json:"assets,omitempty"`
	Missing       bool                `json:"missing,omitempty"`
	Extra         map[string][]string `json:"extra,omitempty"`
	Parents       []*Collection       `json:"-"`
	// ParentNames mirrors Parents for persistence (filled by the index layer;
	// during a scan Parents carries the live pointers).
	ParentNames []string `json:"parentNames,omitempty"`
}

// SortTitle returns the sort alias or the title.
func (g *Game) SortTitle() string {
	if g.SortBy != "" {
		return g.SortBy
	}
	return g.Title
}

// SlugOrTitle returns the stable slug or the title.
func (g *Game) SlugOrTitle() string {
	if g.Slug != "" {
		return g.Slug
	}
	return g.Title
}

// AssetsFor returns the URIs of one asset kind (nil-safe).
func (g *Game) AssetsFor(t AssetType) []string {
	return g.Assets.List(t)
}

func (g *Game) ensureAssets() *AssetSet {
	if g.Assets == nil {
		g.Assets = &AssetSet{}
	}
	return g.Assets
}

// CivilDate is a partial date: month and day may be unknown (0).
type CivilDate struct {
	Year  int `json:"year"`
	Month int `json:"month,omitempty"` // 1-12, 0 = unknown
	Day   int `json:"day,omitempty"`   // 1-31, 0 = unknown
}

func (d CivilDate) String() string {
	if d.Month == 0 {
		return strconv.Itoa(d.Year)
	}
	if d.Day == 0 {
		return fmt.Sprintf("%04d-%02d", d.Year, d.Month)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

var civilDateRx = regexp.MustCompile(`^(\d{4})(?:-(\d{1,2}))?(?:-(\d{1,2}))?$`)

// ParseCivilDate accepts YYYY, YYYY-MM and YYYY-MM-DD; out-of-range parts are
// clamped, impossible dates (e.g. Feb 31) are rejected.
func ParseCivilDate(s string) (CivilDate, bool) {
	m := civilDateRx.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return CivilDate{}, false
	}
	y, err := strconv.Atoi(m[1])
	if err != nil || y < 1 {
		return CivilDate{}, false
	}
	d := CivilDate{Year: y}
	if m[2] != "" {
		mo, _ := strconv.Atoi(m[2])
		if mo < 1 {
			mo = 1
		}
		if mo > 12 {
			mo = 12
		}
		d.Month = mo
		if m[3] != "" {
			day, _ := strconv.Atoi(m[3])
			if day < 1 {
				day = 1
			}
			if day > 31 {
				day = 31
			}
			d.Day = day
		}
	}
	if d.Day > 0 && d.Day > daysIn(d.Year, d.Month) {
		return CivilDate{}, false
	}
	return d, true
}

func daysIn(y, m int) int {
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	}
	return 0
}

var ratingPercentRx = regexp.MustCompile(`^\d+%$`)
var ratingFloatRx = regexp.MustCompile(`^\d(\.\d+)?$`)

// ParseRating accepts "0-100%" percentages and 0-1 decimals.
func ParseRating(s string) (float32, bool) {
	s = strings.TrimSpace(s)
	if ratingPercentRx.MatchString(s) {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 32)
		if err != nil {
			return 0, false
		}
		return float32(v) / 100, true
	}
	if ratingFloatRx.MatchString(s) {
		v, err := strconv.ParseFloat(s, 32)
		if err != nil {
			return 0, false
		}
		return float32(v), true
	}
	return 0, false
}

var playersRx = regexp.MustCompile(`^(\d+)(?:-(\d+))?$`)

// ParsePlayers accepts "N" or "N-M" and returns the larger value.
func ParsePlayers(s string) (int, bool) {
	m := playersRx.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	a, _ := strconv.Atoi(m[1])
	if m[2] != "" {
		b, _ := strconv.Atoi(m[2])
		if b > a {
			a = b
		}
	}
	return a, true
}

var uriRx = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+\-.]+:.+`)

// IsURI reports whether a file value is a URI entry (e.g. "virtual:xxx")
// rather than a filesystem path.
func IsURI(s string) bool {
	return uriRx.MatchString(s)
}

// FileDisplayName returns a friendly name: the file name without its last
// extension ("multi.a.ext" → "multi.a").
func FileDisplayName(p string) string {
	base := filepath.Base(p)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
