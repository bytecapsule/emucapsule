// Package runtime detects the game runtime (RetroArch and its cores) and
// holds the platform → core binding facts. EmuCapsule treats RetroArch as the
// default runtime but never bundles it (GPLv3); see ../../EMUCAPSULE.md §5.6.
package runtime

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	gortime "runtime"
	"sort"
	"strings"
)

//go:embed cores.json
var coresData []byte

// PlatformCore is the recommended libretro core (plus alternatives) for one
// platform shortname.
type PlatformCore struct {
	Core string   `json:"core"`
	Alts []string `json:"alts,omitempty"`
	Note string   `json:"note,omitempty"`
}

type platformData struct {
	PlatformCores map[string]PlatformCore `json:"platformCores"`
	Standalone    map[string]string       `json:"standalone"`
}

// Data holds the versioned platform binding facts (pure data, no logic).
var Data platformData

func init() {
	Data = platformData{
		PlatformCores: map[string]PlatformCore{},
		Standalone:    map[string]string{},
	}
	if err := json.Unmarshal(coresData, &Data); err != nil {
		panic("runtime: bad embedded cores.json: " + err.Error())
	}
}

// Install describes a detected RetroArch installation.
type Install struct {
	Bin      string
	CoresDir string
	Cores    []string // core names found in CoresDir
}

// Detect locates the RetroArch binary and cores directory. The environment
// variables EMUCAPSULE_RA_BIN and EMUCAPSULE_RA_CORES override detection.
func Detect() Install {
	var inst Install
	inst.Bin = os.Getenv("EMUCAPSULE_RA_BIN")
	inst.CoresDir = os.Getenv("EMUCAPSULE_RA_CORES")
	home, _ := os.UserHomeDir()

	switch gortime.GOOS {
	case "darwin":
		if inst.Bin == "" {
			const p = "/Applications/RetroArch.app/Contents/MacOS/RetroArch"
			if fileExists(p) {
				inst.Bin = p
			}
		}
		if inst.CoresDir == "" {
			p := filepath.Join(home, "Library", "Application Support", "RetroArch", "cores")
			if dirExists(p) {
				inst.CoresDir = p
			}
		}
	case "windows":
		if inst.Bin == "" {
			for _, p := range []string{
				filepath.Join(os.Getenv("APPDATA"), "RetroArch", "retroarch.exe"),
				`C:\RetroArch\retroarch.exe`,
			} {
				if fileExists(p) {
					inst.Bin = p
					break
				}
			}
		}
		if inst.CoresDir == "" {
			p := filepath.Join(os.Getenv("APPDATA"), "RetroArch", "cores")
			if dirExists(p) {
				inst.CoresDir = p
			}
		}
	default:
		if inst.Bin == "" {
			for _, p := range []string{"/usr/bin/retroarch", "/usr/local/bin/retroarch", "/snap/bin/retroarch"} {
				if fileExists(p) {
					inst.Bin = p
					break
				}
			}
		}
		if inst.CoresDir == "" {
			p := filepath.Join(home, ".config", "retroarch", "cores")
			if dirExists(p) {
				inst.CoresDir = p
			}
		}
	}
	inst.Cores = listCores(inst.CoresDir)
	return inst
}

func listCores(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		if name, ok := CoreNameFromFile(e.Name()); ok {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// CoreNameFromFile extracts the core name from "snes9x_libretro.dylib" style
// core files.
func CoreNameFromFile(name string) (string, bool) {
	for _, ext := range []string{".dylib", ".so", ".dll"} {
		suffix := "_libretro" + ext
		if strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix), true
		}
	}
	return "", false
}

// HasCore reports whether the core is installed (case-insensitive match).
func HasCore(inst Install, core string) bool {
	for _, c := range inst.Cores {
		if strings.EqualFold(c, core) {
			return true
		}
	}
	return false
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
