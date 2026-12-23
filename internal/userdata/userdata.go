// Package userdata stores per-user state that must survive rescans:
// favorite games and play history, keyed by slug (stable across scans).
package userdata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// PlayEntry records one launch of a game.
type PlayEntry struct {
	Slug     string    `json:"slug"`
	At       time.Time `json:"at"`
	Duration int       `json:"duration,omitempty"` // seconds; backfilled when the process exits cleanly
}

// Data is the persisted user state.
type Data struct {
	mu        sync.Mutex
	path      string
	Favorites []string    `json:"favorites"`
	History   []PlayEntry `json:"history"`
}

// Path returns the userdata file location (<EMUCAPSULE_HOME>/userdata.json).
func Path() (string, error) {
	if p := os.Getenv("EMUCAPSULE_HOME"); p != "" {
		return filepath.Join(p, "userdata.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".emucapsule", "userdata.json"), nil
}

// Load reads the userdata; a missing file yields an empty set.
func Load() (*Data, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	d := &Data{path: path}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return d, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, err
	}
	return d, nil
}

// Save writes the userdata file.
func (d *Data) Save() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.saveLocked()
}

func (d *Data) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(d.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(d.path, b, 0o644)
}

// IsFavorite reports whether the slug is favorited.
func (d *Data) IsFavorite(slug string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, f := range d.Favorites {
		if f == slug {
			return true
		}
	}
	return false
}

// ToggleFavorite flips the favorite state and persists; returns the new state.
func (d *Data) ToggleFavorite(slug string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, f := range d.Favorites {
		if f == slug {
			d.Favorites = append(d.Favorites[:i], d.Favorites[i+1:]...)
			return false, d.saveLocked()
		}
	}
	d.Favorites = append(d.Favorites, slug)
	return true, d.saveLocked()
}

// RecordPlay appends a play entry (capped) and persists.
func (d *Data) RecordPlay(slug string) error {
	if slug == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.History = append(d.History, PlayEntry{Slug: slug, At: time.Now()})
	if len(d.History) > 500 {
		d.History = d.History[len(d.History)-500:]
	}
	return d.saveLocked()
}

// SetDurationOnLast backfills the duration (seconds) of the game's most recent play entry.
func (d *Data) SetDurationOnLast(slug string, seconds int) error {
	if slug == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := len(d.History) - 1; i >= 0; i-- {
		if d.History[i].Slug == slug {
			d.History[i].Duration = seconds
			return d.saveLocked()
		}
	}
	return nil
}

// Snapshot returns a consistent copy of favorites and the play history
// (capped at historyN latest entries, oldest first).
func (d *Data) Snapshot(historyN int) (favorites []string, history []PlayEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	favorites = append([]string{}, d.Favorites...)
	if len(d.History) > historyN {
		history = append([]PlayEntry{}, d.History[len(d.History)-historyN:]...)
	} else {
		history = append([]PlayEntry{}, d.History...)
	}
	return favorites, history
}
