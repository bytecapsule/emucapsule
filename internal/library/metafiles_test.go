package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func scan(t *testing.T, dir string) *ScanContext {
	t.Helper()
	ctx := NewScanContext([]string{dir}, nil)
	prov := &MetafilesProvider{Opts: Options{VerifyFiles: true}}
	if err := prov.Run(ctx); err != nil {
		t.Fatalf("run: %v", err)
	}
	return ctx
}

func findGame(t *testing.T, ctx *ScanContext, title string) *Game {
	t.Helper()
	for _, g := range ctx.Games() {
		if g.Title == title {
			return g
		}
	}
	t.Fatalf("game %q not found", title)
	return nil
}

func optGame(ctx *ScanContext, title string) *Game {
	for _, g := range ctx.Games() {
		if g.Title == title {
			return g
		}
	}
	return nil
}

func TestSimple(t *testing.T) {
	ctx := scan(t, "testdata/simple")

	if len(ctx.Collections()) != 1 {
		t.Fatalf("expected 1 collection, got %d", len(ctx.Collections()))
	}
	coll := ctx.Collections()[0]
	if coll.Name != "Test Platform" || coll.ShortName != "testplat" {
		t.Errorf("collection: %+v", coll)
	}
	if coll.LaunchCmd != "echo {file.path}" {
		t.Errorf("launch cmd: %q", coll.LaunchCmd)
	}

	stardust := findGame(t, ctx, "Stardust Tale")
	if len(stardust.Files) != 1 || stardust.Files[0].Name != "stardust" {
		t.Errorf("stardust files: %+v", stardust.Files)
	}
	if len(stardust.Parents) != 1 || stardust.Parents[0].Name != "Test Platform" {
		t.Errorf("stardust parents: %+v", stardust.Parents)
	}

	// auto-adoption by extensions, title falls back to the file name
	auto := findGame(t, ctx, "auto")
	if len(auto.Files) != 1 || auto.SortBy != "auto" {
		t.Errorf("auto: %+v files=%+v", auto, auto.Files)
	}

	if optGame(ctx, "skip") != nil {
		t.Error("skip.me must not be adopted")
	}
}

func TestFields(t *testing.T) {
	ctx := scan(t, "testdata/fields")
	g := findGame(t, ctx, "Fully Declared Game")

	if strings.Join(g.Developers, "|") != "Moonlight Studio|Ah Ke" {
		t.Errorf("developers: %v", g.Developers)
	}
	if len(g.Genres) != 2 {
		t.Errorf("genres: %v", g.Genres)
	}
	if strings.Join(g.Tags, "|") != "pixel|single-player" {
		t.Errorf("tags: %v", g.Tags)
	}
	if g.PlayerCount != 4 {
		t.Errorf("players: %d", g.PlayerCount)
	}
	if g.Release == nil || g.Release.Year != 2024 || g.Release.Month != 5 || g.Release.Day != 20 {
		t.Errorf("release: %+v", g.Release)
	}
	if g.Rating < 0.919 || g.Rating > 0.921 {
		t.Errorf("rating: %v", g.Rating)
	}
	if g.Slug != "stardust-tale" {
		t.Errorf("slug: %q", g.Slug)
	}
	if g.SortBy != "Xingchen" {
		t.Errorf("sorttitle: %q", g.SortBy)
	}
	if g.Summary != "One-line summary." {
		t.Errorf("summary: %q", g.Summary)
	}
	wantDesc := "First paragraph.\n\nSecond paragraph\nwith a break."
	if g.Description != wantDesc {
		t.Errorf("description: %q, want %q", g.Description, wantDesc)
	}
	if g.LaunchCmd != "echo {file.basename}" {
		t.Errorf("launch: %q", g.LaunchCmd)
	}
	if g.Extra["source"] == nil || g.Extra["source"][0] != "ScreenScraper" {
		t.Errorf("x-source: %v", g.Extra["source"])
	}
	if strings.Join(g.Extra["controls"], "|") != "D-pad=move|Z=confirm" {
		t.Errorf("x-controls: %v", g.Extra["controls"])
	}
	if n := len(g.AssetsFor(AssetScreenshot)); n != 1 {
		t.Errorf("screenshots: %d", n)
	}
	logo := g.AssetsFor(AssetLogo)
	if len(logo) != 1 || !strings.HasPrefix(logo[0], "https://") {
		t.Errorf("logo: %v", logo)
	}
}

func TestOwnershipAndFilters(t *testing.T) {
	ctx := scan(t, "testdata/multi")

	dual := findGame(t, ctx, "Dual Membership Game")
	if len(dual.Parents) != 2 {
		t.Errorf("dual parents: %d", len(dual.Parents))
	}
	rx := findGame(t, ctx, "Regex Game")
	if len(rx.Parents) != 2 || len(rx.Files) != 1 {
		t.Errorf("regex game: parents=%d files=%d", len(rx.Parents), len(rx.Files))
	}
	virtual := findGame(t, ctx, "Virtual Game")
	if len(virtual.Files) != 1 || !virtual.Files[0].IsURI {
		t.Errorf("virtual: %+v", virtual.Files)
	}
	nested := findGame(t, ctx, "nested")
	if len(nested.Parents) != 2 {
		t.Errorf("nested parents: %d (extensions + files list)", len(nested.Parents))
	}
	if optGame(ctx, "buggy") != nil {
		t.Error("ignored file must not become a game")
	}
}

func TestMissingFile(t *testing.T) {
	ctx := scan(t, "testdata/missing")
	g := findGame(t, ctx, "Ghost Game")
	if !g.Missing {
		t.Error("expected missing flag")
	}
	if len(g.Files) != 0 {
		t.Errorf("missing file should not be registered, got %+v", g.Files)
	}
}

func TestMediaConvention(t *testing.T) {
	ctx := scan(t, "testdata/media")
	g := findGame(t, ctx, "Media Game")

	if n := len(g.AssetsFor(AssetScreenshot)); n != 2 {
		t.Errorf("screenshots: %d, want 2 (numbered prefix match)", n)
	}
	if n := len(g.AssetsFor(AssetBoxFront)); n != 1 {
		t.Errorf("box front: %d", n)
	}
	if n := len(g.AssetsFor(AssetVideo)); n != 1 {
		t.Errorf("video: %d", n)
	}
	if n := len(g.AssetsFor(AssetLogo)); n != 1 {
		t.Errorf("logo (by title key): %d", n)
	}
	if n := len(g.AssetsFor(AssetBackground)); n != 0 {
		t.Errorf("unknown asset name must be skipped, got %d", n)
	}
}

func TestLaunchPriority(t *testing.T) {
	// game-level launch overrides the collection-level one
	ctx := scan(t, "testdata/fields")
	g := findGame(t, ctx, "Fully Declared Game")
	if g.LaunchCmd != "echo {file.basename}" {
		t.Fatalf("game launch: %q", g.LaunchCmd)
	}
	if g.Parents[0].LaunchCmd != "echo {file.path}" {
		t.Fatalf("collection launch: %q", g.Parents[0].LaunchCmd)
	}
}

// TestUtf8Titles keeps one deliberate non-ASCII case: CJK titles and
// collection names must survive parsing and matching unchanged.
func TestUtf8Titles(t *testing.T) {
	dir := t.TempDir()
	meta := "collection: 测试平台\n\n" +
		"game: 星尘物语\n" +
		"file: x.rom\n"
	if err := os.WriteFile(filepath.Join(dir, "metadata.pegasus.txt"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.rom"), []byte("placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx := scan(t, dir)
	if len(ctx.Collections()) != 1 || ctx.Collections()[0].Name != "测试平台" {
		t.Errorf("collection: %+v", ctx.Collections())
	}
	g := findGame(t, ctx, "星尘物语")
	if len(g.Files) != 1 {
		t.Errorf("utf8 game files: %+v", g.Files)
	}
}
