package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gortime "runtime"

	"github.com/bytecapsule/emucapsule/internal/launch"
	"github.com/bytecapsule/emucapsule/internal/library"
)

// Binding is one machine-local platform binding: either a RetroArch core or a
// standalone command template. Local bindings override the collection-level
// `launch:` of the portable metadata (game-level still wins).
type Binding struct {
	Engine  string `json:"engine"` // "retroarch" | "standalone"
	Core    string `json:"core,omitempty"`
	Command string `json:"command,omitempty"` // standalone template
	Note    string `json:"note,omitempty"`
}

// Bindings is the persisted set of local platform bindings
// (<EMUCAPSULE_HOME>/runtimes.json).
type Bindings struct {
	Platforms map[string]Binding `json:"platforms"`
}

// BindingsPath returns the local binding file location.
func BindingsPath() (string, error) {
	if p := os.Getenv("EMUCAPSULE_HOME"); p != "" {
		return filepath.Join(p, "runtimes.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".emucapsule", "runtimes.json"), nil
}

// LoadBindings reads the bindings; a missing file yields an empty set.
func LoadBindings() (*Bindings, error) {
	path, err := BindingsPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Bindings{Platforms: map[string]Binding{}}, nil
		}
		return nil, err
	}
	var out Bindings
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	if out.Platforms == nil {
		out.Platforms = map[string]Binding{}
	}
	return &out, nil
}

// Save writes the bindings file.
func (b *Bindings) Save() error {
	path, err := BindingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func normalizePlatform(p string) string {
	return strings.ToLower(strings.TrimSpace(p))
}

// Get returns the binding of a platform (case-insensitive).
func (b *Bindings) Get(platform string) (Binding, bool) {
	bind, ok := b.Platforms[normalizePlatform(platform)]
	return bind, ok
}

// Set stores a binding for the platform.
func (b *Bindings) Set(platform string, bind Binding) {
	if b.Platforms == nil {
		b.Platforms = map[string]Binding{}
	}
	b.Platforms[normalizePlatform(platform)] = bind
}

// Remove deletes a binding; reports whether one existed.
func (b *Bindings) Remove(platform string) bool {
	key := normalizePlatform(platform)
	if _, ok := b.Platforms[key]; !ok {
		return false
	}
	delete(b.Platforms, key)
	return true
}

// CommandFor materializes a binding into a command template with the same
// {file.*} placeholders as the metadata format.
func (b *Bindings) CommandFor(platform string) (cmd, workdir string, ok bool) {
	bind, found := b.Get(platform)
	if !found {
		return "", "", false
	}
	switch bind.Engine {
	case "retroarch":
		if bind.Core == "" {
			return "", "", false
		}
		inst := Detect()
		if inst.Bin == "" || inst.CoresDir == "" {
			return "", "", false
		}
		corePath := filepath.Join(inst.CoresDir, bind.Core+"_libretro"+coreExt())
		return fmt.Sprintf("\"%s\" -L \"%s\" {file.path}", inst.Bin, corePath), "", true
	case "standalone":
		if bind.Command == "" {
			return "", "", false
		}
		return bind.Command, "", true
	}
	return "", "", false
}

func coreExt() string {
	switch gortime.GOOS {
	case "windows":
		return ".dll"
	case "darwin":
		return ".dylib"
	default:
		return ".so"
	}
}

// AsSource adapts the bindings to the launch resolver: the platform is taken
// from the game's first collection.
func (b *Bindings) AsSource() launch.CommandSource {
	return func(g *library.Game) (string, string, bool) {
		if b == nil || len(g.Parents) == 0 {
			return "", "", false
		}
		return b.CommandFor(g.Parents[0].ShortNameOrName())
	}
}
