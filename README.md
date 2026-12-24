# EmuCapsule

A self-declared multi-platform game launcher — the sibling project of
[DOS Capsule](https://github.com/bytecapsule/doscapsule). While DOS Capsule
handles DOS games (one folder per game, `@launcher.json` + `play.bat`),
EmuCapsule handles **emulated console libraries**: one folder per platform,
one `metadata.pegasus.txt` declaring every game, one `media/` convention for
artwork.

[中文说明](README-CN.md)

The launcher does three things: **index, present, launch**. It knows nothing
about emulators — which core to use and how to run it is declared in the
library itself, so the whole ecosystem (Skyscraper, editors, AI assistants)
works on the same files EmuCapsule reads.

The format is Pegasus-compatible: anything that writes
`metadata.pegasus.txt` (e.g. `Skyscraper -f pegasus`) feeds EmuCapsule, and
EmuCapsule and Pegasus can read the same library side by side.

## Status

Phase 1 + Phase 2 complete, Phase 3 in progress:

- [x] Metadata parser (syntax layer) and library scanner (semantic layer), fully tested
- [x] Launch executor: placeholders (`{file.path}` …), workdir, game > binding > collection priority
- [x] CLI: `scan` / `list` / `search` / `run` / `doctor` / `setup` / `bind` / `serve`
- [x] Web UI: channels (Games / Favorites★ / History), blur-matted cards, desaturated
      rest → full-color focus, bilingual interface (EN/中文), in-app guide with
      copy-to-clipboard AI prompts, settings panel
- [x] Gamepad navigation v1: D-pad + A/B spatial navigation, LB/RB switches channels,
      navigation freezes while a game runs
- [x] Runtime: RetroArch detection, local bindings, `setup` downloads only the cores
      your library needs (from the official libretro buildbot)
- [x] Mock library generator: 180 real games across 7 platforms with real artwork,
      placeholder ROMs
- [ ] kiosk mode, controller clinic, AI enrichment page — see docs/technical.md

## Building from source

- Go 1.24+ (no external dependencies — stdlib only)
- Optional at runtime: RetroArch (the default runtime) plus the cores your
  library needs; `emucapsule setup` fetches exactly those from the official
  libretro buildbot

```bash
make build          # → out/emucapsule
make test           # backend tests
make smoke          # UI render-path smoke test (node)
```

## The RetroArch runtime

RetroArch is the default runtime — one binary plus the cores your library
needs, and the keyboard (arrows + Z/X) works out of the box:

```bash
brew install --cask retroarch                     # macOS
winget install -e --id Libretro.RetroArch         # Windows
emucapsule setup                                  # download needed cores
emucapsule doctor                                 # verify
```

Full guide — per-OS channels, BIOS placement, standalone emulators, bindings:
[docs/runtime-setup.md](docs/runtime-setup.md) · [中文](docs/runtime-setup-CN.md)

## Getting started

```bash
out/emucapsule scan --recursive ~/games   # one folder per platform, metadata inside
out/emucapsule setup                      # download the cores your library needs
out/emucapsule serve                      # opens http://127.0.0.1:7373
```

Or without a library yet — generate a mock one (180 real games, placeholder ROMs):

```bash
make genmock && ./out/genmock -out mocklib
out/emucapsule scan --recursive mocklib
out/emucapsule serve
```

## Command line

```bash
out/emucapsule scan --recursive ~/games   # index the library
out/emucapsule list --platform nes        # filter by platform
out/emucapsule search zelda               # search title / tags / developer
out/emucapsule run "A Link to the Past" --dry   # preview the command
out/emucapsule run "A Link to the Past"          # launch
out/emucapsule doctor                     # check RetroArch / cores / bindings
out/emucapsule bind nes retroarch:nestopia_ue    # machine-local binding
```

## What each platform folder needs

One directory per platform. At its root, a `metadata.pegasus.txt` declaring the
collection, the games and how to launch them; artwork goes under `media/`:

```
games/nes/
├── metadata.pegasus.txt     ← the self-declaration (collection + games + launch)
├── Super Mario Bros. 3.nes  ← ROM (EmuCapsule never touches it)
└── media/
    └── super-mario-bros-3/
        ├── box_front.png
        └── screenshot01.png
```

A few lines are enough for a whole shelf — `collection` + `extension` adopts
every matching file automatically and titles fall back to file names. The full
format reference (including AI prompts that build this for you) is in-app
under **Guide**, and in [docs/library-integration.md](docs/library-integration.md).

## Features

- **Self-declared library**: metadata lives next to the games; move the folder,
  move the library. Tolerant parser: unknown fields warn, one broken file never
  takes down the scan, `x-` fields are a formal extension channel.
- **Zero-declaration artwork**: the `media/` convention attaches covers,
  screenshots and videos with no metadata at all.
- **Runtime-agnostic launching**: per-platform launch commands with
  `{file.path}`-style placeholders; machine-local bindings override them
  per platform (`emucapsule bind`).
- **Web UI**: channels, search, favorites, play history with durations, detail
  pages, running badges, bilingual interface, gamepad navigation.
- **Play-time aware**: launches are recorded per slug with durations backfilled
  when the emulator exits.
- **Cross platform**: Windows, macOS (Apple Silicon + Intel), Linux; embedded
  UI — a single binary, no Node at runtime.

## Development

```bash
make help        # all targets
make test        # go test ./...
make smoke       # UI render-path smoke test (node scripts/dom-smoke.js)
make genmock     # build the mock library generator
make zip-all     # package macOS arm64 + x64 zips
```

Architecture, design decisions and the input/runtime strategy are documented in
[docs/technical.md](docs/technical.md). Deep-dive notes from the original
format reverse-engineering live in [docs/design-notes-CN.md](docs/design-notes-CN.md) (Chinese).

## License

[MIT](LICENSE)
