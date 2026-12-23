// Command emucapsule is the headless core of the EmuCapsule launcher: it
// scans self-declared game directories, lists and searches the library, and
// runs games through their declared launch commands.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	gortime "runtime"

	"github.com/bytecapsule/emucapsule/internal/index"
	"github.com/bytecapsule/emucapsule/internal/launch"
	"github.com/bytecapsule/emucapsule/internal/library"
	"github.com/bytecapsule/emucapsule/internal/runtime"
	"github.com/bytecapsule/emucapsule/internal/server"
	"github.com/bytecapsule/emucapsule/internal/userdata"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "scan":
		err = cmdScan(os.Args[2:])
	case "list":
		err = cmdList(os.Args[2:])
	case "search":
		err = cmdSearch(os.Args[2:])
	case "run":
		err = cmdRun(os.Args[2:])
	case "doctor":
		err = cmdDoctor(os.Args[2:])
	case "setup":
		err = cmdSetup(os.Args[2:])
	case "bind":
		err = cmdBind(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "version":
		fmt.Println("emucapsule", server.Version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`emucapsule — self-declared multi-platform game launcher (headless core)

Usage:
  emucapsule scan <dir>...              scan and index game directories (reads metadata.pegasus.txt)
  emucapsule list [--platform p] [--json] [--missing]
  emucapsule search <query> [--tag tag] [--json]
  emucapsule run <slug|title> [--file N] [--dry]
  emucapsule doctor                     check RetroArch / cores / platform bindings
  emucapsule setup [--install-ra] [--cores-dir dir]
                                        prepare the runtime: download only the cores your library needs
  emucapsule bind <platform> retroarch:<core> | standalone:"<command template>"
  emucapsule bind [--list] | [--remove <platform>]   machine-local runtime binding
  emucapsule serve [--addr 127.0.0.1:7373] [--no-open]   start the Web UI
  emucapsule version
`)
}

func dedupeStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// splitArgs partitions args into flags and positionals so they can be
// interleaved freely (`run <title> --dry` ≡ `run --dry <title>`). Bool flags
// are recognized by their "true"/"false" default; any other flag consumes the
// next argument as its value.
func splitArgs(fs *flag.FlagSet, args []string) (flags []string, positional []string) {
	isBool := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) {
		if f.DefValue == "true" || f.DefValue == "false" {
			isBool[f.Name] = true
		}
	})
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}
		flags = append(flags, a)
		if eq := strings.IndexByte(a, '='); eq >= 0 {
			continue
		}
		name := strings.TrimLeft(a, "-")
		if !isBool[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positional
}

func cmdScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	recursive := fs.Bool("recursive", false, "also treat each direct subdirectory of the arguments as a game directory (platform-folder layout)")
	flags, positional := splitArgs(fs, args)
	_ = fs.Parse(flags)
	dirs := positional
	if len(dirs) == 0 {
		return fmt.Errorf("usage: emucapsule scan <dir>...")
	}
	var abs []string
	for _, d := range dirs {
		a, err := filepath.Abs(d)
		if err != nil {
			return err
		}
		if fi, err := os.Stat(a); err != nil || !fi.IsDir() {
			return fmt.Errorf("not a directory: %s", d)
		}
		abs = append(abs, a)
		if *recursive {
			entries, err := os.ReadDir(a)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if e.IsDir() {
					abs = append(abs, filepath.Join(a, e.Name()))
				}
			}
		}
	}

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil {
		lib = &index.Library{}
	}
	lib.RootDirs = dedupeStrings(append(lib.RootDirs, abs...))

	warn := func(msg string) { fmt.Fprintln(os.Stderr, "warning:", msg) }
	ctx := library.NewScanContext(lib.RootDirs, warn)
	prov := &library.MetafilesProvider{Opts: library.Options{VerifyFiles: true}}
	if err := prov.Run(ctx); err != nil {
		return err
	}
	lib.Collections = ctx.Collections()
	lib.Games = ctx.Games()
	for _, g := range lib.Games {
		for _, c := range g.Parents {
			g.ParentNames = append(g.ParentNames, c.Name)
		}
	}
	index.AssignIDs(lib)
	lib.ScannedAt = time.Now()
	if err := index.Save(lib); err != nil {
		return err
	}

	withFiles := 0
	for _, g := range lib.Games {
		if len(g.Files) > 0 {
			withFiles++
		}
	}
	fmt.Printf("Scan complete: %d collections, %d games (%d runnable)\n",
		len(lib.Collections), len(lib.Games), withFiles)
	return nil
}

func cmdList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	platform := fs.String("platform", "", "filter by platform (shortname or name)")
	asJSON := fs.Bool("json", false, "output JSON")
	missing := fs.Bool("missing", false, "only show games without runnable files")
	flags, _ := splitArgs(fs, args)
	_ = fs.Parse(flags)

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil {
		return fmt.Errorf("nothing scanned yet: emucapsule scan <dir>")
	}
	games := filterGames(lib.Games, *platform, "", *missing)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(games)
	}
	for _, g := range games {
		printGame(g)
	}
	fmt.Printf("-- %d games\n", len(games))
	return nil
}

func cmdSearch(args []string) error {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	tag := fs.String("tag", "", "filter by tag")
	asJSON := fs.Bool("json", false, "output JSON")
	flags, positional := splitArgs(fs, args)
	_ = fs.Parse(flags)
	query := strings.Join(positional, " ")
	if query == "" && *tag == "" {
		return fmt.Errorf("usage: emucapsule search <query> [--tag tag]")
	}

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil {
		return fmt.Errorf("nothing scanned yet: emucapsule scan <dir>")
	}
	games := filterGames(lib.Games, "", query, false)
	if *tag != "" {
		var out []*library.Game
		for _, g := range games {
			for _, t := range g.Tags {
				if strings.Contains(strings.ToLower(t), strings.ToLower(*tag)) {
					out = append(out, g)
					break
				}
			}
		}
		games = out
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(games)
	}
	for _, g := range games {
		printGame(g)
	}
	fmt.Printf("-- %d games\n", len(games))
	return nil
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	fileIdx := fs.Int("file", 0, "disc index for multi-file games (0-based)")
	dry := fs.Bool("dry", false, "print the command instead of launching")
	flags, positional := splitArgs(fs, args)
	_ = fs.Parse(flags)
	key := strings.Join(positional, " ")
	if key == "" {
		return fmt.Errorf("usage: emucapsule run <slug|title>")
	}

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil {
		return fmt.Errorf("nothing scanned yet: emucapsule scan <dir>")
	}

	var found *library.Game
	for _, g := range lib.Games {
		if strings.EqualFold(g.Slug, key) || strings.EqualFold(g.Title, key) {
			found = g
			break
		}
	}
	if found == nil {
		var cands []*library.Game
		for _, g := range lib.Games {
			if strings.Contains(strings.ToLower(g.Title), strings.ToLower(key)) {
				cands = append(cands, g)
			}
		}
		switch len(cands) {
		case 0:
			return fmt.Errorf("game not found: %s", key)
		case 1:
			found = cands[0]
		default:
			fmt.Println("Multiple matches:")
			for _, g := range cands {
				fmt.Printf("  %s\n", g.Title)
			}
			return fmt.Errorf("be more specific, or use the slug")
		}
	}

	bindings, err := runtime.LoadBindings()
	if err != nil {
		return err
	}
	target, err := launch.ResolveWith(found, *fileIdx, bindings.AsSource())
	if err != nil {
		return err
	}
	if *dry {
		expanded, err := target.Expand()
		if err != nil {
			return err
		}
		fmt.Println(expanded)
		if target.Workdir != "" {
			fmt.Println("workdir:", target.Workdir)
		}
		return nil
	}
	fmt.Println("Launching:", found.Title)
	return target.Execute(context.Background())
}

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	flags, _ := splitArgs(fs, args)
	_ = fs.Parse(flags)

	inst := runtime.Detect()
	if inst.Bin != "" {
		fmt.Println("✔ RetroArch:", inst.Bin)
	} else {
		fmt.Println("✘ RetroArch not found (set EMUCAPSULE_RA_BIN to override)")
		fmt.Println("   macOS:   brew install --cask retroarch")
		fmt.Println("   Windows: winget install -e --id Libretro.RetroArch")
	}
	if inst.CoresDir != "" {
		fmt.Printf("✔ cores directory: %s (%d installed)\n", inst.CoresDir, len(inst.Cores))
	} else {
		fmt.Println("✘ cores directory not found (set EMUCAPSULE_RA_CORES to override)")
	}

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil || len(lib.Collections) == 0 {
		fmt.Println("(library not scanned yet: emucapsule scan <dir>)")
		return nil
	}
	bindings, err := runtime.LoadBindings()
	if err != nil {
		return err
	}
	for _, coll := range lib.Collections {
		short := strings.ToLower(coll.ShortNameOrName())
		if bind, ok := bindings.Get(short); ok {
			switch bind.Engine {
			case "retroarch":
				if runtime.HasCore(inst, bind.Core) {
					fmt.Printf("✔ [%s] local binding retroarch:%s\n", short, bind.Core)
				} else {
					fmt.Printf("✘ [%s] local binding retroarch:%s, but the core is not installed\n", short, bind.Core)
				}
			case "standalone":
				fmt.Printf("→ [%s] local binding (standalone): %s\n", short, bind.Command)
			}
			continue
		}
		if pc, ok := runtime.Data.PlatformCores[short]; ok {
			if runtime.HasCore(inst, pc.Core) {
				fmt.Printf("✔ [%s] core %s\n", short, pc.Core)
			} else {
				msg := "✘ [" + short + "] missing core " + pc.Core
				if len(pc.Alts) > 0 {
					msg += " (alternatives: " + strings.Join(pc.Alts, ", ") + ")"
				}
				fmt.Println(msg)
			}
			continue
		}
		if s, ok := runtime.Data.Standalone[short]; ok {
			fmt.Printf("→ [%s] standalone emulator suggested: %s\n", short, s)
			continue
		}
		fmt.Printf("? [%s] unknown platform, no runtime binding\n", short)
	}
	return nil
}

func cmdSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	installRA := fs.Bool("install-ra", false, "when RetroArch is missing, run the package-manager install command")
	coresDir := fs.String("cores-dir", "", "override the cores directory location")
	flags, _ := splitArgs(fs, args)
	_ = fs.Parse(flags)

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil || len(lib.Collections) == 0 {
		return fmt.Errorf("nothing scanned yet: emucapsule scan <dir>")
	}
	inst := runtime.Detect()
	if *coresDir != "" {
		inst.CoresDir = *coresDir
	}

	if inst.Bin == "" {
		fmt.Println("✘ RetroArch not found")
		var hint string
		switch gortime.GOOS {
		case "darwin":
			hint = "brew install --cask retroarch"
		case "windows":
			hint = "winget install -e --id Libretro.RetroArch"
		default:
			hint = "flatpak install flathub org.libretro.RetroArch"
		}
		if *installRA {
			fmt.Println("→ running:", hint)
			var cmd *exec.Cmd
			switch gortime.GOOS {
			case "windows":
				cmd = exec.Command("winget", "install", "-e", "--id", "Libretro.RetroArch")
			case "darwin":
				cmd = exec.Command("brew", "install", "--cask", "retroarch")
			default:
				cmd = exec.Command("flatpak", "install", "flathub", "org.libretro.RetroArch")
			}
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("RetroArch install failed: %w", err)
			}
			inst = runtime.Detect()
			if *coresDir != "" {
				inst.CoresDir = *coresDir
			}
		} else {
			fmt.Println("  install command:", hint, "(or pass --install-ra to run it)")
		}
	}
	if inst.CoresDir == "" {
		return fmt.Errorf("cores directory not found: launch RetroArch once, or point at it with --cores-dir / EMUCAPSULE_RA_CORES")
	}

	var platforms []string
	for _, c := range lib.Collections {
		platforms = append(platforms, c.ShortNameOrName())
	}
	plan := runtime.PlanSetup(platforms, inst)
	for _, u := range plan.UpToDate {
		fmt.Println("✔ already installed:", u)
	}
	for _, s := range plan.Standalone {
		fmt.Println("→ standalone emulator:", s, "(setup will not install it)")
	}
	for _, u := range plan.Unknown {
		fmt.Println("? unknown platform:", u)
	}
	if len(plan.Download) == 0 {
		fmt.Println("No cores need downloading.")
		return nil
	}
	fmt.Printf("Downloading %d cores → %s\n", len(plan.Download), inst.CoresDir)
	if err := os.MkdirAll(inst.CoresDir, 0o755); err != nil {
		return err
	}
	failed := 0
	for _, pc := range plan.Download {
		fmt.Print("↓ ", pc.Core, " … ")
		if err := runtime.DownloadCore(inst.CoresDir, pc.Core); err != nil {
			fmt.Println("failed:", err)
			failed++
			continue
		}
		fmt.Println("done")
	}
	if failed > 0 {
		return fmt.Errorf("%d core downloads failed (rerun emucapsule setup to retry)", failed)
	}
	fmt.Println("Runtime ready. Run emucapsule doctor to verify.")
	return nil
}

func cmdBind(args []string) error {
	fs := flag.NewFlagSet("bind", flag.ExitOnError)
	remove := fs.Bool("remove", false, "remove a binding")
	list := fs.Bool("list", false, "list bindings")
	flags, positional := splitArgs(fs, args)
	_ = fs.Parse(flags)

	b, err := runtime.LoadBindings()
	if err != nil {
		return err
	}
	if *list {
		if len(b.Platforms) == 0 {
			fmt.Println("(no bindings)")
			return nil
		}
		for _, k := range sortedKeys(b.Platforms) {
			v := b.Platforms[k]
			if v.Engine == "retroarch" {
				fmt.Printf("%s → retroarch:%s\n", k, v.Core)
			} else {
				fmt.Printf("%s → standalone: %s\n", k, v.Command)
			}
		}
		return nil
	}
	if *remove {
		if len(positional) != 1 {
			return fmt.Errorf("usage: emucapsule bind --remove <platform>")
		}
		if !b.Remove(positional[0]) {
			fmt.Println("no such binding:", positional[0])
			return nil
		}
		if err := b.Save(); err != nil {
			return err
		}
		fmt.Println("removed binding:", positional[0])
		return nil
	}
	if len(positional) != 2 {
		return fmt.Errorf(`usage: emucapsule bind <platform> retroarch:<core> | standalone:"<command template>"`)
	}
	platform, spec := positional[0], positional[1]
	var bind runtime.Binding
	switch {
	case strings.HasPrefix(spec, "retroarch:"):
		core := strings.TrimPrefix(spec, "retroarch:")
		if core == "" {
			return fmt.Errorf("missing core name")
		}
		bind = runtime.Binding{Engine: "retroarch", Core: core}
	case strings.HasPrefix(spec, "standalone:"):
		cmdline := strings.Trim(strings.TrimPrefix(spec, "standalone:"), `"'`)
		if cmdline == "" {
			return fmt.Errorf("missing command template")
		}
		bind = runtime.Binding{Engine: "standalone", Command: cmdline}
	default:
		return fmt.Errorf("unrecognized binding format %q (expected retroarch:<core> or standalone:\"<command>\")", spec)
	}
	b.Set(platform, bind)
	if err := b.Save(); err != nil {
		return err
	}
	fmt.Printf("bound %s → %s\n", strings.ToLower(platform), spec)
	return nil
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:7373", "listen address")
	noOpen := fs.Bool("no-open", false, "do not open a browser")
	flags, _ := splitArgs(fs, args)
	_ = fs.Parse(flags)

	lib, err := index.Load()
	if err != nil {
		return err
	}
	if lib == nil || len(lib.Games) == 0 {
		return fmt.Errorf("library is empty: run emucapsule scan <dir> first")
	}
	bindings, err := runtime.LoadBindings()
	if err != nil {
		return err
	}
	ud, err := userdata.Load()
	if err != nil {
		return err
	}
	srv := server.New(lib, bindings, ud)
	url := "http://" + *addr
	fmt.Println("EmuCapsule running at:", url, "(Ctrl+C to quit)")
	if !*noOpen {
		switch gortime.GOOS {
		case "darwin":
			_ = exec.Command("open", url).Start()
		case "windows":
			_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		default:
			_ = exec.Command("xdg-open", url).Start()
		}
	}
	return http.ListenAndServe(*addr, srv.Handler())
}

func sortedKeys(m map[string]runtime.Binding) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func filterGames(games []*library.Game, platform, query string, missingOnly bool) []*library.Game {
	var out []*library.Game
	for _, g := range games {
		if missingOnly && len(g.Files) > 0 {
			continue
		}
		if platform != "" && !matchPlatform(g, platform) {
			continue
		}
		if query != "" && !matchQuery(g, query) {
			continue
		}
		out = append(out, g)
	}
	return out
}

func matchPlatform(g *library.Game, platform string) bool {
	p := strings.ToLower(platform)
	for _, c := range g.Parents {
		if strings.ToLower(c.ShortNameOrName()) == p {
			return true
		}
	}
	return false
}

func matchQuery(g *library.Game, q string) bool {
	q = strings.ToLower(q)
	contains := func(ss []string) bool {
		for _, s := range ss {
			if strings.Contains(strings.ToLower(s), q) {
				return true
			}
		}
		return false
	}
	return strings.Contains(strings.ToLower(g.Title), q) ||
		strings.Contains(strings.ToLower(g.Summary), q) ||
		strings.Contains(strings.ToLower(g.Description), q) ||
		contains(g.Tags) || contains(g.Genres) || contains(g.Developers)
}

func printGame(g *library.Game) {
	platform := "-"
	if len(g.Parents) > 0 {
		platform = g.Parents[0].ShortNameOrName()
	}
	marker := ""
	if len(g.Files) == 0 {
		marker = "  [no runnable files]"
	}
	fmt.Printf("[%s] %s (%d files)%s\n", platform, g.Title, len(g.Files), marker)
}
