package runtime

import (
	"strings"
	"testing"
)

func TestBuildbotURL(t *testing.T) {
	cases := []struct {
		osPath, ext, core, want string
	}{
		{"apple/osx/arm64", ".dylib", "nestopia_ue",
			"https://buildbot.libretro.com/nightly/apple/osx/arm64/latest/nestopia_ue_libretro.dylib.zip"},
		{"windows/x86_64", ".dll", "snes9x",
			"https://buildbot.libretro.com/nightly/windows/x86_64/latest/snes9x_libretro.dll.zip"},
	}
	for _, c := range cases {
		if got := buildbotURL(c.osPath, c.ext, c.core); got != c.want {
			t.Errorf("buildbotURL = %s, want %s", got, c.want)
		}
	}
}

func TestOsPathFor(t *testing.T) {
	if osPath, ext, err := osPathFor("darwin", "arm64"); err != nil ||
		osPath != "apple/osx/arm64" || ext != ".dylib" {
		t.Errorf("darwin/arm64 → %s %s %v", osPath, ext, err)
	}
	if _, _, err := osPathFor("plan9", "arm"); err == nil {
		t.Error("expected error for unsupported platform")
	}
}

func TestPlanSetup(t *testing.T) {
	inst := Install{Cores: []string{"snes9x"}}
	plan := PlanSetup([]string{"SNES", "nes", "ps2", "mystery-platform"}, inst)

	if len(plan.Download) != 1 || plan.Download[0].Core != "nestopia_ue" {
		t.Errorf("download: %+v", plan.Download)
	}
	if len(plan.UpToDate) != 1 || !strings.Contains(plan.UpToDate[0], "snes9x") {
		t.Errorf("uptodate: %v", plan.UpToDate)
	}
	if len(plan.Standalone) != 1 || !strings.Contains(plan.Standalone[0], "PCSX2") {
		t.Errorf("standalone: %v", plan.Standalone)
	}
	if len(plan.Unknown) != 1 {
		t.Errorf("unknown: %v", plan.Unknown)
	}
}
