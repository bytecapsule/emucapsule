package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytecapsule/emucapsule/internal/index"
	"github.com/bytecapsule/emucapsule/internal/library"
	"github.com/bytecapsule/emucapsule/internal/userdata"
)

func testServer(t *testing.T) (*Server, string) {
	t.Helper()
	t.Setenv("EMUCAPSULE_HOME", t.TempDir())
	dir := t.TempDir()
	rom := filepath.Join(dir, "mgame.rom")
	if err := os.WriteFile(rom, []byte("rom-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	shot := filepath.Join(dir, "media", "shot.png")
	if err := os.MkdirAll(filepath.Dir(shot), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shot, []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	coll := &library.Collection{Name: "Test Platform", ShortName: "testplat"}
	g := &library.Game{
		ID: "g001", Title: "Stardust Tale", LaunchCmd: "echo hi",
		Files: []library.GameFile{{Path: rom, Name: "mgame"}},
	}
	g.Assets = &library.AssetSet{}
	g.Assets.Add(library.AssetScreenshot, shot)
	g.Parents = []*library.Collection{coll}
	lib := &index.Library{
		RootDirs:    []string{dir},
		Collections: []*library.Collection{coll},
		Games:       []*library.Game{g},
	}
	ud, err := userdata.Load()
	if err != nil {
		t.Fatal(err)
	}
	return New(lib, nil, ud), shot
}

func TestLibraryAPI(t *testing.T) {
	s, _ := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/library")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload struct {
		Collections []*library.Collection `json:"collections"`
		Games       []*library.Game       `json:"games"`
		Running     map[string]bool       `json:"running"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Games) != 1 || payload.Games[0].Title != "Stardust Tale" {
		t.Errorf("games: %+v", payload.Games)
	}
	if len(payload.Collections) != 1 {
		t.Errorf("collections: %+v", payload.Collections)
	}
}

func TestMediaAllowlist(t *testing.T) {
	s, shot := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/media?path=" + shot)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("registered asset should serve, got %d", resp.StatusCode)
	}

	resp2, err := http.Get(ts.URL + "/media?path=/etc/hosts")
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Errorf("unregistered path must be forbidden, got %d", resp2.StatusCode)
	}
}

func TestLaunchUnknownID(t *testing.T) {
	s, _ := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/launch", "application/json",
		strings.NewReader(`{"id":"nope"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown id should 404, got %d", resp.StatusCode)
	}
}

func TestFavoriteAndHistory(t *testing.T) {
	s, _ := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	// favorite toggle
	resp, err := http.Post(ts.URL+"/api/favorite", "application/json",
		strings.NewReader(`{"slug":"chrono-trigger"}`))
	if err != nil {
		t.Fatal(err)
	}
	var favResp struct {
		Favorite bool `json:"favorite"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&favResp)
	resp.Body.Close()
	if !favResp.Favorite {
		t.Error("first toggle should favorite")
	}

	// the payload carries favorites
	lib, _ := http.Get(ts.URL + "/api/library")
	var payload struct {
		Favorites []string            `json:"favorites"`
		History   []userdata.PlayEntry `json:"history"`
	}
	_ = json.NewDecoder(lib.Body).Decode(&payload)
	lib.Body.Close()
	if len(payload.Favorites) != 1 || payload.Favorites[0] != "chrono-trigger" {
		t.Errorf("favorites: %v", payload.Favorites)
	}

	// launching lands in history (title when the game has no slug)
	lr, err := http.Post(ts.URL+"/api/launch", "application/json",
		strings.NewReader(`{"id":"g001"}`))
	if err != nil {
		t.Fatal(err)
	}
	lr.Body.Close()

	lib2, _ := http.Get(ts.URL + "/api/library")
	_ = json.NewDecoder(lib2.Body).Decode(&payload)
	lib2.Body.Close()
	found := false
	for _, h := range payload.History {
		if h.Slug == "Stardust Tale" {
			found = true
		}
	}
	if !found {
		t.Errorf("history should contain played title, got %+v", payload.History)
	}
}

func TestLaunchAndStop(t *testing.T) {
	s, _ := testServer(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/launch", "application/json",
		strings.NewReader(`{"id":"g001"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("launch should succeed, got %d", resp.StatusCode)
	}

	// after echo exits, stop must report not running (poll for process exit)
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp2, err := http.Post(ts.URL+"/api/stop", "application/json",
			strings.NewReader(`{"id":"g001"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp2.Body.Close()
		if resp2.StatusCode == 404 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("stale stop should eventually 404, got %d", resp2.StatusCode)
		}
		time.Sleep(30 * time.Millisecond)
	}
}
