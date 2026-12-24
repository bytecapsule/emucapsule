# EmuCapsule — Technical Notes

Architecture, design decisions and the reasoning behind them. The companion
piece for library authors is [library-integration.md](library-integration.md).

## 0. One-line positioning

**Data carries the semantics; the launcher only indexes, presents and executes.**
EmuCapsule knows nothing about emulators or platforms — which core to use and
how is declared in the library itself.

Non-goals: not an emulator, not a scraper, not a ROM manager, no accounts.

## 1. Why this shape works

| Validated asset | Source | Role here |
|---|---|---|
| "Self-declaration per directory" model | doscapsule (`@launcher.json`) | architectural template |
| Go + embedded vanilla JS, single binary | doscapsule | reused stack |
| CLI + HTTP API + browser UI in one binary | doscapsule | same pattern, scaled to N platforms |
| `metadata.pegasus.txt` format + behavior semantics | Pegasus (reverse-engineered, see below) | data-layer standard |
| Batch generation tooling | Skyscraper `-f pegasus`, Skraper | continuous data supply |

Key insight: DOS games declare themselves **per game folder**; ROM libraries
declare themselves **per platform folder** (`extension: nes` adopts hundreds of
files; titles fall back to file names). Both are providers over one model.

## 2. Architecture

```
┌──────────────────── single binary: emucapsule ───────────────────┐
│  CLI: scan / list / search / run / doctor / setup / bind         │
│  HTTP API + SSE                          internal/httpapi-ish    │
│  ┌─ Provider interface ────────────────────────────────┐         │
│  │ metafiles   metadata.pegasus.txt (ROM libraries)    │         │
│  │ (future)    steam / itch / playnite import          │         │
│  └─────────────────────────────────────────────────────┘         │
│  internal/metafile   syntax: "key: value" text → Entry stream    │
│  internal/library    semantics: Entry → Collection/Game/assets   │
│  internal/launch     executor: placeholders + workdir + process  │
│  internal/runtime    RetroArch detection + bindings + setup      │
│  internal/userdata   favorites + play history (slug-keyed)       │
│  internal/index      library snapshot persistence                │
└───────────────────────────────────────────────────────────────────┘
         ▲ SSE (scan progress / running state)      │
         └──────── browser UI (embedded, no build) ◄┘
```

Launch priority: **game command > machine-local binding > collection command**.
Machine bindings live in `<EMUCAPSULE_HOME>/runtimes.json` and are materialized
into RetroArch command lines (`"ra" -L "<cores>/<core>_libretro<ext>" {file.path}`).

## 3. Must-keep semantics of the declaration format

1. Repeated keys: list fields **append**, single-value fields **overwrite**;
2. Ownership: entries belong to the most recently declared collection/game;
   `game:` attaches to every collection declared *before* it;
3. Adoption: `extensions`/`regex` walk the platform directory recursively
   (skipping `media/`, `.media/` and metadata files); adopted titles fall back
   to the file name;
4. Filtering: include (`extension`/`file`/`regex`/`directory`) vs `ignore-*`,
   exclusion wins.

Robustness: unknown keys warn without failing; malformed values are dropped
per-field; each metadata file parses independently (one broken file never
takes down the scan); issue logs are capped (100 per file).

## 4. Media: two paths, one asset list

- Explicit: `assets.screenshot: shots/1.png` or an `https://` URL;
- Convention: `<dir>/media/<key>/<type>.<ext>` where `<key>` matches the ROM
  file stem, `<dir>/<title>`, or `<root>/<title>` (games in subdirectories);
  numbered screenshots (`screenshot01.png`) become multiple entries.

Whitelists: images png/jpg/webp/apng, video webm/mp4/avi, audio mp3/ogg/wav.

## 5. Runtime strategy

Step-by-step installation (per-OS channels, core downloads, BIOS placement):
[runtime-setup.md](runtime-setup.md) / [runtime-setup-CN.md](runtime-setup-CN.md).

RetroArch is the **default runtime** (not an exclusive one):

- One binary + a handful of cores covers ~90% of platforms; `setup` downloads
  only the cores the library needs, from the official libretro buildbot (the
  same source RetroArch's own updater uses — no API, no rate limits);
- Platforms without a viable core (PS2, GC/Wii, Saturn, 3DS, Xbox, Switch)
  fall back to standalone emulators via `bind`;
- In-game input needs **zero configuration**: RetroArch abstracts everything
  into a RetroPad and ships default keyboard mappings (arrows + Z/X + A/S/Q/W),
  plus built-in gamepad autoconfig. The launcher deliberately stays out of that
  layer; `controller clinic` (future) only writes autoconfig files for
  unrecognized pads.

## 6. Web UI

Local server on loopback + embedded static frontend (no build step, no Node at
runtime). Channels: Games / Favorites★ / History. Cards use a uniform 3:4
frame: blurred same-image background + contained foreground (any aspect ratio
composes), desaturated at rest and full-color on focus — which doubles as the
gamepad focus indicator. Gamepad navigation polls the Gamepad API (D-pad +
A/B + LB/RB to switch channels) and freezes while a game is running.

User data (favorites, play history with durations) is slug-keyed and survives
rescans; durations are backfilled when the emulator process exits.

## 7. License boundary

The format (key names, grammar) is used freely; **no Pegasus code or test data
is copied** — Pegasus is GPLv3, EmuCapsule is MIT. Behavior was derived from an
independent reverse-engineering pass and locked down with original tests
(see docs/design-notes-CN.md for the full analysis, in Chinese).
