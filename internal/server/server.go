// Package server exposes the library over a local HTTP API with SSE and
// serves the embedded web UI. It binds to loopback only.
package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	gortime "runtime"

	"github.com/bytecapsule/emucapsule/internal/index"
	"github.com/bytecapsule/emucapsule/internal/launch"
	"github.com/bytecapsule/emucapsule/internal/library"
	"github.com/bytecapsule/emucapsule/internal/runtime"
	"github.com/bytecapsule/emucapsule/internal/userdata"
)

//go:embed web
var webFS embed.FS

// Version is the reported build version (also surfaced by the CLI and
// /api/meta). Overridable at link time via
// -X github.com/bytecapsule/emucapsule/internal/server.Version=<tag>.
var Version = "0.1.0"

type runningProc struct {
	cancel  context.CancelFunc
	title   string
	slug    string
	started time.Time
}

// Event is one SSE message. Every event carries the current running map so
// clients can resync cheaply.
type Event struct {
	Type    string          `json:"type"` // hello | running | stopped | library
	Game    string          `json:"game,omitempty"`
	Running map[string]bool `json:"running,omitempty"`
}

// Server is the web backend.
type Server struct {
	mu       sync.Mutex
	lib      *index.Library
	bindings *runtime.Bindings
	ud       *userdata.Data
	running  map[string]*runningProc
	provider *library.MetafilesProvider

	subMu sync.Mutex
	subs  map[chan Event]struct{}
}

// New creates a server around a scanned library; ud may be nil.
func New(lib *index.Library, bindings *runtime.Bindings, ud *userdata.Data) *Server {
	return &Server{
		lib:      lib,
		bindings: bindings,
		ud:       ud,
		running:  map[string]*runningProc{},
		provider: &library.MetafilesProvider{Opts: library.Options{VerifyFiles: true}},
		subs:     map[chan Event]struct{}{},
	}
}

// Handler builds the HTTP routes.
func (s *Server) Handler() http.Handler {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic("server: embedded web missing: " + err.Error())
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServer(http.FS(sub)))
	mux.HandleFunc("GET /api/library", s.handleLibrary)
	mux.HandleFunc("GET /api/game", s.handleGame)
	mux.HandleFunc("POST /api/scan", s.handleScan)
	mux.HandleFunc("POST /api/launch", s.handleLaunch)
	mux.HandleFunc("POST /api/stop", s.handleStop)
	mux.HandleFunc("POST /api/favorite", s.handleFavorite)
	mux.HandleFunc("GET /api/meta", s.handleMeta)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /media", s.handleMedia)
	return mux
}

// handleMeta reports library + runtime status for the settings panel.
func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	lib := s.lib
	s.mu.Unlock()
	inst := runtime.Detect()
	bindings := 0
	if s.bindings != nil {
		bindings = len(s.bindings.Platforms)
	}
	favorites, history := 0, 0
	if s.ud != nil {
		favs, hist := s.ud.Snapshot(100)
		favorites, history = len(favs), len(hist)
	}
	writeJSON(w, map[string]any{
		"version":     Version,
		"rootDirs":    lib.RootDirs,
		"games":       len(lib.Games),
		"collections": len(lib.Collections),
		"retroarch": map[string]any{
			"bin":      inst.Bin,
			"coresDir": inst.CoresDir,
			"cores":    len(inst.Cores),
		},
		"bindings":  bindings,
		"favorites": favorites,
		"history":   history,
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleLibrary(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	lib := s.lib
	running := map[string]bool{}
	for id := range s.running {
		running[id] = true
	}
	s.mu.Unlock()
	favorites, history := []string{}, []userdata.PlayEntry{}
	if s.ud != nil {
		favorites, history = s.ud.Snapshot(100)
	}
	writeJSON(w, map[string]any{
		"collections": lib.Collections,
		"games":       lib.Games,
		"running":     running,
		"favorites":   favorites,
		"history":     history,
	})
}

func (s *Server) handleFavorite(w http.ResponseWriter, r *http.Request) {
	if s.ud == nil {
		http.Error(w, "userdata unavailable", http.StatusInternalServerError)
		return
	}
	var req struct {
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Slug == "" {
		http.Error(w, "missing slug", http.StatusBadRequest)
		return
	}
	fav, err := s.ud.ToggleFavorite(req.Slug)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "favorite": fav})
}

func (s *Server) handleGame(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range s.lib.Games {
		if g.ID == id {
			writeJSON(w, g)
			return
		}
	}
	http.Error(w, "unknown game id", http.StatusNotFound)
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	roots := append([]string{}, s.lib.RootDirs...)
	s.mu.Unlock()

	ctx := library.NewScanContext(roots, nil)
	if err := s.provider.Run(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.mu.Lock()
	s.lib.Collections = ctx.Collections()
	s.lib.Games = ctx.Games()
	for _, g := range s.lib.Games {
		for _, c := range g.Parents {
			g.ParentNames = append(g.ParentNames, c.Name)
		}
	}
	index.AssignIDs(s.lib)
	lib := s.lib
	s.mu.Unlock()
	if err := index.Save(lib); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.broadcast(Event{Type: "library"})
	writeJSON(w, map[string]any{"ok": true, "games": len(lib.Games)})
}

type launchReq struct {
	ID   string `json:"id"`
	File int    `json:"file"`
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) {
	var req launchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	var g *library.Game
	for _, gg := range s.lib.Games {
		if gg.ID == req.ID {
			g = gg
			break
		}
	}
	if g == nil {
		s.mu.Unlock()
		http.Error(w, "unknown game id", http.StatusNotFound)
		return
	}
	if _, busy := s.running[req.ID]; busy {
		s.mu.Unlock()
		http.Error(w, "game already running", http.StatusConflict)
		return
	}
	target, err := launch.ResolveWith(g, req.File, s.bindings.AsSource())
	if err == nil {
		var expanded string
		expanded, err = target.Expand()
		if err == nil {
			ctx, cancel := context.WithCancel(context.Background())
			var cmd *exec.Cmd
			if gortime.GOOS == "windows" {
				cmd = exec.CommandContext(ctx, "cmd", "/S", "/C", expanded)
			} else {
				cmd = exec.CommandContext(ctx, "sh", "-c", expanded)
			}
			if target.Workdir != "" {
				cmd.Dir = target.Workdir
			}
			cmd.Stdout = io.Discard
			cmd.Stderr = io.Discard
			s.running[req.ID] = &runningProc{cancel: cancel, title: g.Title, slug: g.SlugOrTitle(), started: time.Now()}
			if err = cmd.Start(); err != nil {
				delete(s.running, req.ID)
			} else {
				go func(id, slug string, started time.Time) {
					_ = cmd.Wait()
					if s.ud != nil { // process exited → backfill the play duration
						_ = s.ud.SetDurationOnLast(slug, int(time.Since(started).Seconds()))
					}
					s.mu.Lock()
					delete(s.running, id)
					s.mu.Unlock()
					s.broadcast(Event{Type: "stopped", Game: id})
				}(req.ID, g.SlugOrTitle(), time.Now())
			}
		}
	}
	s.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.ud != nil {
		_ = s.ud.RecordPlay(g.SlugOrTitle()) // play history (title when the game has no slug)
	}
	s.broadcast(Event{Type: "running", Game: req.ID})
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	var req launchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	p, ok := s.running[req.ID]
	if ok {
		delete(s.running, req.ID)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "not running", http.StatusNotFound)
		return
	}
	p.cancel()
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ch := s.subscribe()
	defer s.unsubscribe(ch)

	send := func(ev Event) {
		ev.Running = s.runningMap()
		b, _ := json.Marshal(ev)
		fmt.Fprintf(w, "data: %s\n\n", b)
		fl.Flush()
	}
	send(Event{Type: "hello"})
	for {
		select {
		case ev := <-ch:
			send(ev)
		case <-r.Context().Done():
			return
		}
	}
}

// handleMedia serves a local file only when it is a registered game file or
// asset of the current library (allowlist, no arbitrary file access).
func (s *Server) handleMedia(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "missing path", http.StatusBadRequest)
		return
	}
	if !s.allowedPaths()[path] {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, path)
}

func (s *Server) allowedPaths() map[string]bool {
	allowed := map[string]bool{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range s.lib.Games {
		for _, f := range g.Files {
			allowed[f.Path] = true
		}
		for _, list := range g.Assets.All() {
			for _, u := range list {
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					allowed[u] = true
				}
			}
		}
	}
	for _, c := range s.lib.Collections {
		for _, list := range c.Assets.All() {
			for _, u := range list {
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					allowed[u] = true
				}
			}
		}
	}
	return allowed
}

func (s *Server) runningMap() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := map[string]bool{}
	for id := range s.running {
		m[id] = true
	}
	return m
}

func (s *Server) subscribe() chan Event {
	ch := make(chan Event, 16)
	s.subMu.Lock()
	s.subs[ch] = struct{}{}
	s.subMu.Unlock()
	return ch
}

func (s *Server) unsubscribe(ch chan Event) {
	s.subMu.Lock()
	delete(s.subs, ch)
	s.subMu.Unlock()
}

func (s *Server) broadcast(ev Event) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- ev:
		default: // slow client: drop
		}
	}
}
