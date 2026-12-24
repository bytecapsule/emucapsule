# RetroArch Runtime Setup

EmuCapsule does not bundle a runtime. **RetroArch is the default runtime**:
one binary plus a handful of cores covers ~90% of the platforms a library is
likely to contain, and RetroArch ships default keyboard mappings (arrows +
Z/X + A/S) and gamepad autoconfig, so games are playable with zero
configuration after install.

This guide covers: installing RetroArch, downloading exactly the cores your
library needs, placing BIOS files, and binding platforms that need standalone
emulators instead.

> All commands below can be run through the launcher itself —
> `emucapsule doctor` tells you what is missing and `emucapsule setup`
> downloads it. Nothing here is bundled or proxied by EmuCapsule.

[中文版](runtime-setup-CN.md)

## 1. Install RetroArch

| OS | Command | Notes |
|---|---|---|
| macOS | `brew install --cask retroarch` | official cask |
| Windows | `winget install -e --id Libretro.RetroArch` | official, digitally signed |
| Windows (alt) | `scoop bucket add games && scoop install retroarch` | |
| Linux | `flatpak install flathub org.libretro.RetroArch` | note the sandboxed paths below |
| Linux (alt) | libretro's official apt repository | see libretro docs |

You do **not** need RetroArch's themes, menu assets or shaders — EmuCapsule
launches content directly (`retroarch -L <core> <rom>`), so the menu is never
opened. The "minimal runtime" is: the binary + a `cores/` directory.

Detection paths (override with `EMUCAPSULE_RA_BIN` / `EMUCAPSULE_RA_CORES`):

- macOS: `/Applications/RetroArch.app`, cores at
  `~/Library/Application Support/RetroArch/cores`
- Windows: `%APPDATA%\RetroArch`, cores at `%APPDATA%\RetroArch\cores`
- Linux: `/usr/bin/retroarch`, cores at `~/.config/retroarch/cores`

## 2. Download the cores your library needs

One command:

```bash
emucapsule setup
```

It intersects three lists — your library's platforms, the built-in
platform→core table, and already-installed cores — and downloads **only the
difference** from the official libretro buildbot (the same source RetroArch's
own updater uses):

```
https://buildbot.libretro.com/nightly/<os>/<arch>/latest/<core>_libretro<ext>.zip
```

Representative cores (the built-in table in `internal/runtime/cores.json`):

| Platform | Core |
|---|---|
| NES | `nestopia_ue` (alt `fceumm`) |
| SNES | `snes9x` (alt `bsnes`) |
| GB / GBC | `gambatte` / `sameboy` |
| GBA | `mgba` |
| Mega Drive | `genesis_plus_gx` |
| PC Engine | `beetle_pce_fast` |
| PSX | `swanstation` (alts `beetle_psx_hw`, `pcsx_rearmed`) |
| N64 | `mupen64plus_next` |
| PSP | `PPSSPP` |
| Dreamcast | `flycast` |
| NDS | `melonds` / `desmume` |
| Arcade | `fbneo` / `mame2003_plus` |
| 3DO / Atari 2600 | `opera` / `stella` |

Rerun `emucapsule setup` any time; existing cores are skipped. `emucapsule
doctor` verifies the result and suggests fixes (including alternative cores).

## 3. BIOS files — the one thing that cannot be auto-installed

Some cores require copyrighted BIOS firmware. EmuCapsule never bundles or
proxies these. `doctor` and `setup` check for them and tell you where to put
the files (inside RetroArch's `system/` directory):

| Platform / core | Required files |
|---|---|
| PSX (`swanstation`, `beetle_psx_hw`) | `scph*.bin` (required; `pcsx_rearmed` has an HLE fallback) |
| PS2 (standalone PCSX2) | its own BIOS (PCSX2's installer guides you) |
| Dreamcast (`flycast`) | `dc/dc_boot.bin` + `dc/dc_flash.bin` |
| Sega CD | `bios_CD_E/U/J.bin` |
| PC Engine CD | `syscard3.pce` |
| 3DO (`opera`) | 3DO firmware (e.g. `fz10`) |
| NES / SNES / GB / GBA / MD / N64 / PSP / Arcade | generally none |

Exact file names follow the libretro documentation; the mapping ships with
EmuCapsule and is updated per release.

## 4. Platforms that need standalone emulators

Some systems have no viable libretro core — `setup` and `doctor` point at the
standalone emulator instead, and `bind` records the command:

| Platform | Standalone |
|---|---|
| PS2 | PCSX2 |
| GameCube / Wii | Dolphin (a core exists but is heavy) |
| Saturn | Mednafen / YabaSanshiro2 |
| 3DS | Citra-family standalone (e.g. Azahar) |
| Xbox | xemu |
| Switch | standalone emulators (no libretro core) |

## 5. Bind and verify

```bash
emucapsule bind nes retroarch:nestopia_ue          # pin a platform to a core
emucapsule bind ps2 standalone:"PCSX2 --nogui {file.path}"
emucapsule bind --list
emucapsule doctor                                  # full readiness report
```

Priority: game `launch:` > local binding > collection `launch:`. Pass
`--write-back` semantics are planned; today `bind` writes only the local
`runtimes.json`.
