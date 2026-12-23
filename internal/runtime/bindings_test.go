package runtime

import (
	"strings"
	"testing"
)

func TestBindingsRoundtrip(t *testing.T) {
	t.Setenv("EMUCAPSULE_HOME", t.TempDir())

	b, err := LoadBindings()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Platforms) != 0 {
		t.Fatalf("expected empty bindings, got %+v", b.Platforms)
	}

	b.Set("NES", Binding{Engine: "retroarch", Core: "nestopia_ue"})
	b.Set("ps2", Binding{Engine: "standalone", Command: `pcsx2 "{file.path}"`})
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}

	b2, err := LoadBindings()
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := b2.Get("nes"); !ok || got.Core != "nestopia_ue" {
		t.Errorf("nes binding: %+v ok=%v", got, ok)
	}
	if !b2.Remove("NES") {
		t.Error("remove should report removal")
	}
	if _, ok := b2.Get("nes"); ok {
		t.Error("binding should be gone")
	}
}

func TestCommandForRetroArch(t *testing.T) {
	t.Setenv("EMUCAPSULE_RA_BIN", "/fake/retroarch")
	t.Setenv("EMUCAPSULE_RA_CORES", "/fake/cores")

	b := &Bindings{Platforms: map[string]Binding{}}
	b.Set("snes", Binding{Engine: "retroarch", Core: "snes9x"})

	cmd, _, ok := b.CommandFor("SNES")
	if !ok {
		t.Fatal("expected a command")
	}
	if !strings.Contains(cmd, "/fake/retroarch") ||
		!strings.Contains(cmd, "/fake/cores/snes9x_libretro.dylib") ||
		!strings.Contains(cmd, "{file.path}") {
		t.Errorf("unexpected command: %s", cmd)
	}
}
