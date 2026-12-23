# Library Integration Guide

How to organize a game library so EmuCapsule (and Pegasus, and Skyscraper)
understand it. One directory per platform; one declaration file per directory.

```
games/
├── nes/
│   ├── metadata.pegasus.txt     ← declares the collection + every game
│   ├── Super Mario Bros. 3.nes
│   └── media/
│       └── super-mario-bros-3/  ← artwork by ROM file name
│           ├── box_front.png
│           └── screenshot01.png
├── snes/
│   └── ...
└── psx/
    └── ...
```

Scan it with `emucapsule scan --recursive games` (or scan each platform
directory). The same layout works in Pegasus and is what
`Skyscraper -f pegasus` generates.

## 1. Metadata quick reference

```
collection: Nintendo Entertainment System   ← starts a collection
shortname: nes                              ← short name (bindings/themes use it)
extension: nes, zip                         ← adopts matching files, recursively
launch: retroarch -L cores/nestopia_libretro.dylib "{file.path}"
workdir: .
summary: One paragraph about the collection.
description: Longer text, indented to continue.
  .                                          ← a lone "." line = paragraph break
  Line breaks inside text are written as\n.

game: Super Mario Bros. 3                   ← starts a game
file: super-mario-bros-3.nes                ← relative path; repeat for multi-disc
developer: Nintendo
genre: Platform
players: 1-2
release: 1988-10-23
rating: 92%
slug: super-mario-bros-3                    ← stable id for play history
sorttitle: Super Mario Bros. 3              ← sort alias
summary: One-line summary.
description: Multi-line description (see above).
launch: echo "{file.basename}"              ← per-game override (optional)

assets.boxfront: media/super-mario-bros-3/box_front.png
assets.screenshot: https://example.com/shot.png
x-charlie-note: personal blurb, free-form    ← x- fields pass through untouched
```

Rules: keys are case-insensitive; repeated list fields append, repeated
single-value fields overwrite; `#` starts a comment; unknown keys warn without
failing; anything custom goes under `x-`.

## 2. Launch commands

Placeholders: `{file.path}` `{file.uri}` `{file.name}` `{file.basename}`
`{file.dir}` `{env.VAR}`. A game's `launch:` overrides the collection's.
Machine-local overrides (per platform, without touching the file) live in
`emucapsule bind`:

```bash
emucapsule bind nes retroarch:nestopia_ue
emucapsule bind ps2 standalone:"PCSX2 --nogui {file.path}"
```

Default keyboard controls inside RetroArch need no setup: arrows = D-pad,
Z = B, X = A, A = Y, S = X, Enter = Start.

## 3. Media convention

`media/<key>/` where `<key>` is the ROM file name without extension, or the
game title. File names are asset types; numbered screenshots stack:

| File | Asset |
|---|---|
| `box_front.png` | cover |
| `screenshot01.png`, `screenshot02.png` | screenshots |
| `video.mp4` | preview video |
| `logo.png` | logo |
| `titlescreen.png` | title screen |

Whitelists: images png/jpg/webp/apng · video webm/mp4/avi · audio mp3/ogg/wav.

## 4. Working with AI

The in-app **Guide → AI** tab ships two copy-ready prompts:

1. **Organize a directory** — paste a `tree` output, get the self-declaration
   layout (per-platform folders + metadata files);
2. **Enrich metadata** — translate summaries, keep originals in
   `x-scraper-description`, infer `x-controls` from platform conventions, write
   one-line blurbs into `x-charlie-note`, mark uncertain facts with
   `x-ai-confidence: low`, and never modify lines outside
   `summary/description/tags/x-*`.

Ground game facts with a scraper first (`Skyscraper -f pegasus`); let AI do
translation, classification and copywriting.
