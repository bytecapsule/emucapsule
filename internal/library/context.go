package library

import "fmt"

// ScanContext accumulates everything discovered by providers during a scan.
type ScanContext struct {
	RootDirs []string

	collections []*Collection
	games       []*Game
	byName      map[string]*Collection
	byPath      map[string]*Game
	byURI       map[string]*Game

	warn func(string)
}

// NewScanContext creates a context; a nil warn callback discards warnings.
func NewScanContext(rootDirs []string, warn func(string)) *ScanContext {
	if warn == nil {
		warn = func(string) {}
	}
	return &ScanContext{
		RootDirs: rootDirs,
		byName:   map[string]*Collection{},
		byPath:   map[string]*Game{},
		byURI:    map[string]*Game{},
		warn:     warn,
	}
}

func (c *ScanContext) Warnf(format string, args ...any) {
	c.warn(fmt.Sprintf(format, args...))
}

func (c *ScanContext) Collections() []*Collection { return c.collections }
func (c *ScanContext) Games() []*Game             { return c.games }

// GetOrCreateCollection returns the collection with this name, creating it on
// first use; same-name collections across files merge into one.
func (c *ScanContext) GetOrCreateCollection(name string) *Collection {
	if coll, ok := c.byName[name]; ok {
		return coll
	}
	coll := &Collection{Name: name}
	c.collections = append(c.collections, coll)
	c.byName[name] = coll
	return coll
}

func (c *ScanContext) CreateGame(title string) *Game {
	g := &Game{Title: title}
	c.games = append(c.games, g)
	return g
}

// AddGameToCollection attaches a game to a collection (idempotent); one game
// may belong to many collections.
func (c *ScanContext) AddGameToCollection(g *Game, coll *Collection) {
	for _, p := range g.Parents {
		if p == coll {
			return
		}
	}
	g.Parents = append(g.Parents, coll)
}

func (c *ScanContext) GameByPath(p string) *Game { return c.byPath[p] }
func (c *ScanContext) GameByURI(u string) *Game  { return c.byURI[u] }

func (c *ScanContext) RegisterFile(g *Game, f GameFile) {
	if f.IsURI {
		c.byURI[f.Path] = g
	} else {
		c.byPath[f.Path] = g
	}
	g.Files = append(g.Files, f)
}
