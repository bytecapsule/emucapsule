package runtime

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"

	gortime "runtime"
)

// SetupPlan describes what a `setup` run will do — the "three lists"
// intersection from the design doc (§5.6): library platforms × binding data ×
// installed cores.
type SetupPlan struct {
	Download   []PlatformCore // retroarch cores to fetch
	UpToDate   []string       // platform/core already installed
	Standalone []string       // suggestions for platforms without a core
	Unknown    []string       // platforms with no binding data
}

// PlanSetup computes the plan for the given platform shortnames.
func PlanSetup(platforms []string, inst Install) SetupPlan {
	var plan SetupPlan
	seen := map[string]bool{}
	for _, p := range platforms {
		short := normalizePlatform(p)
		if short == "" || seen[short] {
			continue
		}
		seen[short] = true
		if pc, ok := Data.PlatformCores[short]; ok {
			if HasCore(inst, pc.Core) {
				plan.UpToDate = append(plan.UpToDate, short+" ("+pc.Core+")")
			} else {
				plan.Download = append(plan.Download, pc)
			}
			continue
		}
		if s, ok := Data.Standalone[short]; ok {
			plan.Standalone = append(plan.Standalone, short+" → "+s)
			continue
		}
		plan.Unknown = append(plan.Unknown, short)
	}
	sort.Strings(plan.UpToDate)
	sort.Strings(plan.Standalone)
	sort.Strings(plan.Unknown)
	return plan
}

// osPathFor maps GOOS/GOARCH to the buildbot directory layout and the core
// file extension.
func osPathFor(goos, goarch string) (osPath, ext string, err error) {
	switch goos {
	case "darwin":
		if goarch == "arm64" {
			return "apple/osx/arm64", ".dylib", nil
		}
		return "apple/osx/x86_64", ".dylib", nil
	case "windows":
		return "windows/x86_64", ".dll", nil
	case "linux":
		switch goarch {
		case "arm64":
			return "linux/aarch64", ".so", nil
		case "amd64":
			return "linux/x86_64", ".so", nil
		}
	}
	return "", "", fmt.Errorf("unsupported platform %s/%s", goos, goarch)
}

// buildbotURL constructs the official core download URL — the same source the
// RetroArch built-in updater uses (documented by libretro for manual installs).
func buildbotURL(osPath, ext, core string) string {
	return fmt.Sprintf("https://buildbot.libretro.com/nightly/%s/latest/%s_libretro%s.zip",
		osPath, core, ext)
}

// DownloadCore fetches one core from the libretro buildbot and extracts the
// core file into coresDir.
func DownloadCore(coresDir, core string) error {
	osPath, ext, err := osPathFor(gortime.GOOS, gortime.GOARCH)
	if err != nil {
		return err
	}
	u := buildbotURL(osPath, ext, core)
	resp, err := http.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, u)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("bad zip from %s: %w", u, err)
	}
	want := core + "_libretro" + ext
	for _, zf := range zr.File {
		if filepath.Base(zf.Name) != want {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(filepath.Join(coresDir, want))
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("zip from %s does not contain %s", u, want)
}
