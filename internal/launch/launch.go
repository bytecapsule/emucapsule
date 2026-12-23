// Package launch resolves the launch command declared in the self-declaration
// metadata and executes it.
package launch

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/bytecapsule/emucapsule/internal/library"
)

// Target is a resolved launch request.
type Target struct {
	RawCommand string // command with placeholders unexpanded
	Workdir    string
	File       library.GameFile
}

// CommandSource injects machine-local runtime bindings into resolution; it
// receives the game and returns a command template (and optional workdir).
type CommandSource func(g *library.Game) (cmd, workdir string, ok bool)

// Resolve picks the effective command and working directory.
// Command priority: game > collection. Workdir priority: game > collection >
// the declaring directory. fileIndex selects the disc of multi-file games.
func Resolve(g *library.Game, fileIndex int) (Target, error) {
	return ResolveWith(g, fileIndex, nil)
}

// ResolveWith is Resolve plus an optional machine-local binding source.
// Command priority: game > local binding > collection.
func ResolveWith(g *library.Game, fileIndex int, source CommandSource) (Target, error) {
	if len(g.Files) == 0 {
		return Target{}, fmt.Errorf("game %q has no files to launch", g.Title)
	}
	if fileIndex < 0 || fileIndex >= len(g.Files) {
		return Target{}, fmt.Errorf("file index %d out of range (game has %d files)", fileIndex, len(g.Files))
	}
	f := g.Files[fileIndex]

	var coll *library.Collection
	if len(g.Parents) > 0 {
		coll = g.Parents[0]
	}

	cmd := g.LaunchCmd
	workdir := g.LaunchWorkdir
	baseDir := g.LaunchBaseDir
	if cmd == "" && source != nil {
		if c, w, ok := source(g); ok {
			cmd = c
			if w != "" && workdir == "" {
				workdir = w
			}
		}
	}
	if cmd == "" && coll != nil {
		cmd = coll.LaunchCmd
		if workdir == "" {
			workdir = coll.LaunchWorkdir
		}
		if baseDir == "" {
			baseDir = coll.LaunchBaseDir
		}
	}
	if cmd == "" {
		return Target{}, fmt.Errorf("game %q has no launch command", g.Title)
	}

	if workdir == "" {
		workdir = baseDir
	}
	if workdir != "" && !f.IsURI && !filepath.IsAbs(workdir) {
		workdir = filepath.Join(filepath.Dir(f.Path), workdir)
	}

	return Target{RawCommand: cmd, Workdir: workdir, File: f}, nil
}

var (
	filePhRx = regexp.MustCompile(`\{file\.(path|uri|name|basename|dir)\}`)
	envPhRx  = regexp.MustCompile(`\{env\.([A-Za-z_][A-Za-z0-9_]*)\}`)
)

// Expand replaces the supported placeholders in the command:
// {file.path} {file.uri} {file.name} {file.basename} {file.dir} {env.VAR}.
// Unknown placeholders are left untouched; missing env vars expand to "".
func (t Target) Expand() (string, error) {
	f := t.File
	if filePhRx.MatchString(t.RawCommand) && f.Path == "" {
		return "", fmt.Errorf("launch command uses {file.*} but no file is selected")
	}
	cmd := filePhRx.ReplaceAllStringFunc(t.RawCommand, func(m string) string {
		switch m {
		case "{file.path}":
			return f.Path
		case "{file.uri}":
			if f.IsURI {
				return f.Path
			}
			u := url.URL{Scheme: "file", Path: filepath.ToSlash(f.Path)}
			return u.String()
		case "{file.name}":
			if f.IsURI {
				return f.Path
			}
			return filepath.Base(f.Path)
		case "{file.basename}":
			if f.IsURI {
				return f.Path
			}
			return library.FileDisplayName(f.Path)
		case "{file.dir}":
			if f.IsURI {
				return ""
			}
			return filepath.Dir(f.Path)
		}
		return m
	})
	cmd = envPhRx.ReplaceAllStringFunc(cmd, func(m string) string {
		sub := envPhRx.FindStringSubmatch(m)
		if sub == nil {
			return m
		}
		return os.Getenv(sub[1])
	})
	return cmd, nil
}

// Execute runs the command in a shell, attached to the current terminal.
func (t Target) Execute(ctx context.Context) error {
	expanded, err := t.Expand()
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/S", "/C", expanded)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", expanded)
	}
	if t.Workdir != "" {
		cmd.Dir = t.Workdir
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
