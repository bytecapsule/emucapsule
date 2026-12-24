# RetroArch 运行时安装指南

EmuCapsule 不捆绑运行时。**RetroArch 是默认运行时**：一个主程序加少量 core
即可覆盖约 90% 的常见平台，而且 RetroArch 自带默认键盘映射（方向键 + Z/X +
A/S）和手柄自动配置——装好即玩，零配置。

本指南覆盖：安装 RetroArch、按需下载 core、放置 BIOS 文件，以及为需要
独立模拟器的平台做绑定。

> 下面的命令大多可以由启动器代劳 —— `emucapsule doctor` 报告缺什么，
> `emucapsule setup` 负责下载。EmuCapsule 不打包、不代理任何运行时组件。

[English](runtime-setup.md)

## 1. 安装 RetroArch

| 系统 | 命令 | 备注 |
|---|---|---|
| macOS | `brew install --cask retroarch` | 官方 cask |
| Windows | `winget install -e --id Libretro.RetroArch` | 官方发布，数字签名 |
| Windows（备选） | `scoop bucket add games && scoop install retroarch` | |
| Linux | `flatpak install flathub org.libretro.RetroArch` | 注意沙盒路径 |
| Linux（备选） | libretro 官方 apt 源 | 见 libretro 文档 |

不需要 RetroArch 的主题、菜单资源与着色器——EmuCapsule 用
`retroarch -L <core> <rom>` 直接启动内容，永远不会打开 RA 的菜单。
"精简运行时" = 主程序 + 一个 `cores/` 目录。

探测路径（可用 `EMUCAPSULE_RA_BIN` / `EMUCAPSULE_RA_CORES` 覆盖）：

- macOS：`/Applications/RetroArch.app`，cores 在
  `~/Library/Application Support/RetroArch/cores`
- Windows：`%APPDATA%\RetroArch`，cores 在 `%APPDATA%\RetroArch\cores`
- Linux：`/usr/bin/retroarch`，cores 在 `~/.config/retroarch/cores`

## 2. 只下载库需要的 core

一条命令：

```bash
emucapsule setup
```

它对三个清单求交——库的平台、内置"平台→core"映射表、已安装的 core——然后
**只把差集**从 libretro 官方 buildbot 下载下来（与 RetroArch 自带更新器同源）：

```
https://buildbot.libretro.com/nightly/<os>/<arch>/latest/<core>_libretro<ext>.zip
```

代表性 core（内置表见 `internal/runtime/cores.json`）：

| 平台 | Core |
|---|---|
| NES | `nestopia_ue`（备选 `fceumm`） |
| SNES | `snes9x`（备选 `bsnes`） |
| GB / GBC | `gambatte` / `sameboy` |
| GBA | `mgba` |
| Mega Drive | `genesis_plus_gx` |
| PC Engine | `beetle_pce_fast` |
| PSX | `swanstation`（备选 `beetle_psx_hw`、`pcsx_rearmed`） |
| N64 | `mupen64plus_next` |
| PSP | `PPSSPP` |
| Dreamcast | `flycast` |
| NDS | `melonds` / `desmume` |
| 街机 | `fbneo` / `mame2003_plus` |
| 3DO / Atari 2600 | `opera` / `stella` |

随时可以重跑 `emucapsule setup`，已装的 core 会跳过。`emucapsule doctor`
负责验收，并给出备选 core 等修复建议。

## 3. BIOS 文件 —— 唯一无法自动安装的部分

部分 core 需要有版权的 BIOS 固件。EmuCapsule 绝不打包也不代理下载。
`doctor` 与 `setup` 会检查缺失并提示放置位置（RetroArch 的 `system/` 目录）：

| 平台 / core | 所需文件 |
|---|---|
| PSX（`swanstation`、`beetle_psx_hw`） | `scph*.bin`（必须；`pcsx_rearmed` 有 HLE 兜底） |
| PS2（独立 PCSX2） | 自有 BIOS（其安装器引导） |
| Dreamcast（`flycast`） | `dc/dc_boot.bin` + `dc/dc_flash.bin` |
| Sega CD | `bios_CD_E/U/J.bin` |
| PC Engine CD | `syscard3.pce` |
| 3DO（`opera`） | 3DO 固件（fz10 等） |
| NES / SNES / GB / GBA / MD / N64 / PSP / 街机 | 一般不需要 |

具体文件名以 libretro 官方文档为准；映射数据随 EmuCapsule 版本更新。

## 4. 需要独立模拟器的平台

部分系统没有可用的 libretro core——`setup` 与 `doctor` 会指向独立模拟器，
`bind` 负责记录启动命令：

| 平台 | 独立模拟器 |
|---|---|
| PS2 | PCSX2 |
| GameCube / Wii | Dolphin（core 存在但较重） |
| Saturn | Mednafen / YabaSanshiro2 |
| 3DS | Citra 系独立版（如 Azahar） |
| Xbox | xemu |
| Switch | 独立模拟器（无 libretro core） |

## 5. 绑定与验收

```bash
emucapsule bind nes retroarch:nestopia_ue          # 把平台钉到某个 core
emucapsule bind ps2 standalone:"PCSX2 --nogui {file.path}"
emucapsule bind --list
emucapsule doctor                                  # 完整就绪度报告
```

优先级：游戏 `launch:` > 本机绑定 > 集合 `launch:`。`--write-back`（把绑定
写回声明文件）已规划；当前 `bind` 只写本地 `runtimes.json`。
