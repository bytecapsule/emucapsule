// Package index persists the scanned library snapshot as JSON.
package index

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bytecapsule/emucapsule/internal/library"
)

// Library is the persisted scan result.
type Library struct {
	RootDirs    []string               `json:"rootDirs"`
	Collections []*library.Collection  `json:"collections"`
	Games       []*library.Game        `json:"games"`
	ScannedAt   time.Time              `json:"scannedAt"`
}

// DefaultPath returns the index file location; EMUCAPSULE_HOME overrides
// the default ~/.emucapsule/ directory.
func DefaultPath() (string, error) {
	if p := os.Getenv("EMUCAPSULE_HOME"); p != "" {
		return filepath.Join(p, "library.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".emucapsule", "library.json"), nil
}

// Load reads the index; a missing file returns (nil, nil).
func Load() (*Library, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var lib Library
	if err := json.Unmarshal(b, &lib); err != nil {
		return nil, err
	}
	// Rebuild the live game → collection links (Parents is not serialized).
	byName := map[string]*library.Collection{}
	for _, c := range lib.Collections {
		byName[c.Name] = c
	}
	for _, g := range lib.Games {
		for _, n := range g.ParentNames {
			if c, ok := byName[n]; ok {
				g.Parents = append(g.Parents, c)
			}
		}
	}
	return &lib, nil
}

// AssignIDs gives every game a stable-within-scan id (g001, g002, …).
// Call it after every rebuild of lib.Games; the Web UI keys on it.
func AssignIDs(lib *Library) {
	for i, g := range lib.Games {
		g.ID = fmt.Sprintf("g%03d", i+1)
	}
}

// Save writes the index atomically enough for a single-user tool.
func Save(lib *Library) error {
	path, err := DefaultPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(lib, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
