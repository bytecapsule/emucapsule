# EmuCapsule · 多平台自我声明式游戏启动器 · 设计思路

> 存档位置: `docs/notes/`（中文工作笔记）。英文工程文档见
> [../technical.md](../technical.md) 与 [../library-integration.md](../library-integration.md)。

> 定位: [doscapsule](https://github.com/bytecapsule/doscapsule) 的兄弟项目 —— 面向"模拟器 + 主机/掌机 ROM"的自托管启动器
> 素材来源: Pegasus 机制的格式逆向分析（要点已并入 [../library-integration.md](../library-integration.md)；
> 源码级分析按项目边界移除）、[ai-enrichment-CN.md](ai-enrichment-CN.md)（刮削与 AI 增强）、
> [samples/](samples/)（格式样例）
> 设计前提: 游戏库已按"平台目录 + `metadata.pegasus.txt` 自我声明 + `media/` 约定"组织好
> 日期: 2026-12-22

---

## 0. 一句话定位

**数据带语义，启动器只做三件事: 索引、展示、执行。**
启动器本身不认识任何模拟器、不认识任何平台 —— "NES 用什么 core 怎么开"全部写在声明文件里。
这是 Pegasus metafile 机制 + doscapsule 已验证架构的自然合流。

### 非目标（明确不做）

- ❌ 不是模拟器（调起外部模拟器进程，如 RetroArch/Dolphin/PPSSPP）
- ❌ 不是刮削器（数据由 Skyscraper/Skraper + AI 管道提前生成，见 ai-enrichment-CN.md）
- ❌ 不做 ROM 管理（压缩转换、重命名、去重）
- ❌ 不做联网账户/云同步/社交

---

## 1. 为什么是现在、为什么成立

| 已验证的资产 | 来源 | 在 EmuCapsule 中的角色 |
|---|---|---|
| "每目录自我声明"模型跑通 | doscapsule（`@launcher.json` + `play.bat`） | 架构范式: 数据带语义 |
| Go + SolidJS + go:embed 单二进制 | doscapsule | 直接复用的技术栈与工程骨架 |
| CLI + HTTP API + 浏览器 UI 三合一 | doscapsule | 同一模式横向扩展到多平台 |
| brew tap / scoop bucket 分发 | doscapsule | 发布通道现成 |
| metafile 格式规范 + 行为语义 | Pegasus 格式逆向（要点见 ../library-integration.md） | 数据层事实标准 |
| 全套测试语料（边界场景目录） | Pegasus 仓库 tests/ | 解析器行为对拍的参考（注意许可边界，见 §8） |
| 批量生成工具链 | Skyscraper `-f pegasus` / Skraper | 游戏库数据的持续供给 |
| AI 增强管道设计 | ai-enrichment-CN.md | Phase 3 的差异化功能 |

关键洞察: doscapsule 的 DOS 模式是"**每游戏一目录，游戏自己声明一切**"；
ROM 库的现实是"**每平台一目录，平台集中声明所有游戏**"（声明文件只扫游戏目录根部，见 ../library-integration.md ——
几百个 FC 游戏只需一行 `extension: nes`，标题自动取文件名）。
两者不冲突，是 Provider 模式下的两种数据源。

---

## 2. 技术栈决策

**沿用 doscapsule 栈，不换。**

| 决策 | 结论 | 理由 |
|---|---|---|
| 后端 | **Go**（沿用 `internal/{app,httpapi,cli}` 分层） | os/exec 起模拟器进程是 Go 强项；单二进制；已有工程骨架 |
| 前端 | **SolidJS / TS / Vite**，`go:embed` 进二进制 | 已有组件（卡片/搜索/筛选/i18n）可改造；视频是浏览器原生能力 |
| 交付形态 | **本地服务 + 自动开浏览器**（不包 WebView 壳） | 已验证；全屏 kiosk = 浏览器 F11；避开 WKWebView/WebView2 的手柄与行为差异 |
| GUI 框架（Wails/Tauri/Fyne/Electron） | 否决 | Wails 边际收益低；Tauri 要换 Rust；Fyne 视频与手柄生态差；Electron 太重 |
| 手柄 | 浏览器 Gamepad API（Chrome/Edge 轮询）足够 UI 导航 | SDL 级支持（热插拔/按键映射/TV 模式）推迟到 Phase 3 |

---

## 3. 总体架构

```
┌──────────────────── 单二进制 emucapsule ────────────────────┐
│                                                             │
│  CLI: scan / list / search / run        internal/cli        │
│  HTTP API + SSE                         internal/httpapi    │
│                                                             │
│  ┌─ Provider 接口 ────────────────────────────────────┐     │
│  │ metafiles   读 metadata.pegasus.txt（主力，ROM 库） │     │
│  │ doslauncher 读 @launcher.json（DOS 库，共存）        │     │
│  │ (future)    steam / itch / playnite 导入            │     │
│  └────────────────────────────────────────────────────┘     │
│                                                             │
│  internal/metafile   语法层: "key: value" 文本 → Entry 流   │
│  internal/library    语义层: Entry → Collection/Game/Asset  │
│  internal/media      媒体解析: 约定目录 + assets.* + URL    │
│  internal/launch     执行器: 占位符替换 + workdir + 进程     │
│  internal/index      索引与持久化（复用 doscapsule 扫描存储）│
│                                                             │
└──────────────────────────────────────────────────────────────┘
          ▲ SSE 推送（扫描进度/运行状态）      │
          └──────── 浏览器 UI（SolidJS）◄──────┘
```

### 3.1 Provider 接口（学 Pegasus 的插件化）

```go
type Provider interface {
    Name() string
    Run(ctx *ScanContext) error   // ctx 提供根目录、集合/游戏注册表、进度回调
}
```

每个 Provider 独立运行、写入同一个 `ScanContext`，互不阻塞、失败互不影响 ——
对应 Pegasus 的 `Provider`/`ProviderManager` 设计模式。

---

## 4. 数据模型

```go
type Collection struct {
    Name, ShortName, SortBy       string
    Summary, Description          string
    CommonLaunch                  LaunchSpec           // 集合级默认启动方式
    Assets                        AssetSet
    Extra                         map[string][]string  // x- 字段
}

type Game struct {
    Title, SortBy, Slug           string
    Summary, Description          string
    Developers, Publishers        []string
    Genres, Tags                  []string
    PlayerCount                   int
    Release                       *civil.Date          // YYYY / YYYY-MM / YYYY-MM-DD
    Rating                        float32              // 0..1
    Launch                        *LaunchSpec          // nil = 用集合级
    Files                         []GameFile           // 路径或 URI；多文件 = 多盘
    Assets                        AssetSet             // 按类型分组、可多张
    Missing                       bool                 // 声明了但文件不存在
    Extra                         map[string][]string
}

type GameFile struct {
    Path  string // 绝对路径
    IsURI bool   // virtual: 等非文件条目（v1: 识别并保留，不执行）
}

type LaunchSpec struct {
    Command string // 含 {file.path} 等占位符
    Workdir string
    BaseDir string // 声明文件所在目录（相对路径的基准）
}
```

---

## 5. 核心模块设计

### 5.1 internal/metafile —— 语法层（逐条对照 MetaFile.cpp）

```go
type Entry struct {
    Key    string   // 已转小写
    Values []string // 首行 + 缩进续行；空串元素 = 段落分隔 "."
    Line   int      // 1-based，报错定位用
}

func Read(r io.Reader, onEntry func(Entry), onError func(line int, msg string)) error
```

语法规则（完整版见 ../library-integration.md，实现必须逐条覆盖）:

| # | 规则 |
|---|---|
| 1 | 条目 = `key: value`；`:` 必须有，key 非空 |
| 2 | key 统一转小写 |
| 3 | 缩进（空格/tab）开头且有内容的行 = 当前条目的续行 |
| 4 | 缩进行内容为单独 `.` = 空段落占位（存空串） |
| 5 | `#` 开头 = 注释；空行结束当前条目 |
| 6 | `key:` 后无值合法（值全在续行） |
| 7 | 行首缩进但无活跃条目 / 非条目行 = 报错但**继续解析** |
| 8 | UTF-8 固定编码 |

文本合成语义（对应 `merge_lines`）: 续行以空格拼接；空串元素输出 `\n\n`；
未转义 `\n` → 换行、`\\n` → 字面 `\n`。

### 5.2 internal/library —— 语义层（扫描器）

**字段映射表**（对照 PegasusMetadata.cpp 的枚举，v1 支持全集）:

- Collection: `collection` `shortname` `launch/command` `workdir/cwd` `extension(s)` `file(s)`
  `regex` `directory/ies` `ignore-*` `summary` `description` `sortby`
- Game: `game` `file(s)`（路径或 URI）`launch/command` `workdir/cwd` `developer(s)`
  `publisher(s)` `genre(s)` `tag(s)` `players` `release` `rating` `slug`
  `sorttitle`/`sortname`/`sortby` 等 9 种排序别名 `summary` `description`
- 通用: `assets.<类型>: 值`（别名表见 ../library-integration.md，值 = 相对路径或 http(s) URL）
  与 `x-<自由键>`（存入 Extra，透传给 UI）

**必须复刻的四条行为语义**:

1. **重复 key**: 列表字段**追加**、单值字段**覆盖**（`file/developer/genre/tag/extension` 追加，
   `summary/description/launch/release/rating/slug/sortby` 覆盖）；
2. **归属**: 条目属于"最近声明的 collection 或 game"；`game:` 声明时挂入**此前**所有集合；
   文件开头的 game 由集合过滤器兜底收编；
3. **收编**: `extensions/regex` 递归扫描平台目录（跳过 `media/`、`.media/`），未显式声明的
   文件自动成为游戏，**标题回退为文件名去扩展名**（对应 SearchContext.cpp:153-156）；
4. **过滤**: include（extension/file/regex/directory）与 `ignore-*` 一对，**exclude 优先**；
   `verify` 开关控制缺失文件是"标 Missing 保留"还是"隐藏"。

**宽容性（照抄 Pegasus）**: 未知 key 只告警不失败；非法 rating/date/players 只丢弃该值；
每个声明文件独立解析，单文件损坏不拖垮全库；错误日志封顶（如 100 条后折叠）。

### 5.3 internal/media —— 媒体解析（三条来源汇入同一 AssetSet）

| 来源 | 规则 |
|---|---|
| 显式声明 | `assets.screenshot: shots/1.png`、`assets.logo: https://...` |
| 约定目录 | `<平台目录>/media/`（及 `.media/`）下 `<匹配键>/<类型>.<扩展名>`，递归 |
| 匹配键 | ① 游戏文件路径去扩展名 ② 所在目录+游戏标题 ③ 平台根+游戏标题（子目录游戏） |
| 文件名 | 即资产类型（`box_front`/`screenshot01`…），截图可编号成多张 |
| 扩展名 | 图 png/jpg/webp/apng；视频 webm/mp4/avi；音频 mp3/ogg/wav |

### 5.4 internal/launch —— 执行器（启动器唯一"认识"游戏的部分）

```
启动优先级:  game.launch > collection.commonLaunch > （无 → 标记不可启动）
占位符:      {file.path} {file.uri} {file.name} {file.basename} {file.dir} {env.VAR}
workdir:     显式声明 > 文件所在目录
进程管理:    复用 doscapsule 的运行徽标/停止（进程组 + 轮询退出）
```

**EmuCapsule 自有扩展**（Pegasus 没有、多机用户需要）: 每平台/每游戏的按操作系统启动命令 ——
通过 `x-` 通道实现，如 `x-launch-macos: open -a RetroArch {file.path}`、
`x-launch-windows: retroarch.exe {file.path}`，执行器按 `runtime.GOOS` 择优。
这是 `x-` 扩展通道"第三方数据合法落位"设计的直接收益。

### 5.5 index / API / CLI 草案

```
API: GET  /api/collections
     GET  /api/games?collection=&q=&tag=&sort=
     GET  /api/games/{id}            （含 Extra/x- 与资产列表）
     POST /api/scan                  （SSE 推进度）
     POST /api/games/{id}/launch?file=2
     POST /api/launches/{pid}/stop
CLI: emucapsule scan [dir]... | list --platform nes --json | search zelda --tag 聚会
     | run <slug> [--file 2]
```

UI 页面: 平台墙（多集合）→ 游戏网格（封面/徽标）→ 详情页（中文简介/标签/截图轮播/
视频 `<video>`/推荐语）→ 收藏与最近游玩（复用 doscapsule）。

### 5.6 internal/runtime —— 运行时层: "精简 RetroArch"是可行的主路线

**依赖问题的正确答案**: 启动指令不天然依赖 RetroArch —— `launch:` 写什么就执行什么。
当前库里的 RetroArch 命令来自"RetroPie 上 Skyscraper 的默认值"，是可替换的数据，不是约束。

**双层运行时策略**:

| 层 | 内容 | 存放 |
|---|---|---|
| 便携层 | 声明文件里的 launch 命令（库随目录走） | `metadata.pegasus.txt` |
| 本机层 | 运行时绑定: 平台 → 引擎 + core + 二进制路径 | EmuCapsule 本地配置（`runtimes.json`） |

解析顺序: 本机游戏级覆盖 → metadata `game.launch` → **本机平台绑定** → metadata
`collection.launch` → 无 → 标记不可启动。

**精简 RetroArch 运行时**（一个二进制 + 一把 cores 覆盖约 90% 平台）:

| 平台 | 推荐 core（目录名） |
|---|---|
| NES | `nestopia_ue` / `fceumm`（保真选 `mesen`） |
| SNES | `snes9x`（保真选 `bsnes`） |
| GB / GBC | `gambatte` / `sameboy` |
| GBA | `mgba` |
| MD / 32X / SC-D | `genesis_plus_gx`（32X 用 `picodrive`） |
| PC Engine | `beetle_pce_fast` |
| PSX | `swanstation` / `beetle_psx_hw`（弱机选 `pcsx_rearmed`） |
| N64 | `mupen64plus_next` |
| PSP | `PPSSPP` |
| Dreamcast | `flycast` |
| NDS | `melonds` / `desmume` |
| 街机 | `fbneo` / `mame2003_plus` |
| 3DO / A2600 | `opera` / `stella` |

**需要独立模拟器的平台**（RA 无可用 core 或 core 不稳）:
PS2 → PCSX2; GC/Wii → Dolphin 独立版（libretro core 存在但重）;
Saturn → Mednafen / YabaSanshiro2; 3DS → Citra 系独立版（如 Azahar）;
Xbox → xemu; Switch → 独立模拟器。

**精简方式**: RA 主程序 + 精选 cores 目录即可; 用 `-L <core> <rom>` 直启内容，
不进 RA 自身菜单，因此**主题/菜单资源包可以完全不装**（运行时化使用的标准姿势）。
分发合规: EmuCapsule 不打包 RetroArch（GPLv3），照搬 doscapsule 对 dosbox-staging
的做法 —— 声明依赖 + 文档指路 + doctor 检测; 或 setup 向导从官方源下载所选 cores。

**runtime doctor / bind（CLI + API）**:

```
emucapsule doctor
  ✔ retroarch: /Applications/RetroArch.app
  ✔ cores: 14 个已装 (nestopia_ue, snes9x, mgba, ...)
  ✘ ps2:   未找到 PCSX2        → 建议 brew install --cask pcsx2
  ✘ nes:   绑定的 core "mesen" 未安装 → 建议 emucapsule bind nes retroarch:nestopia_ue

emucapsule bind <platform> retroarch:<core> | standalone:"<命令模板>"
emucapsule bind --write-back    # 可选: 把本机绑定写回 metadata（便携化）
```

- core 检测 = 列 cores 目录的 `.dylib/.so/.dll`（macOS/Linux/Windows 标准路径各写一个探测点）;
- 内置"平台 → 推荐 core"映射数据文件（纯事实数据，随仓库版本化，MIT 无碍）;
- `--write-back` 走 §7.4 的字段级 patch，保持库的便携性由用户自己决定。

**一键安装: `emucapsule setup`（向导）** —— 单条命令: 装运行时 → 下载所需 cores →
BIOS 体检 → 生成绑定 → doctor 终检:

```
emucapsule setup
  ① 扫描库: 统计每个平台需要的运行时（默认全部指向 RetroArch 标准）
  ② 安装 RetroArch（按 OS 选渠道，已装则跳过）
  ③ 按"库实际需要的平台"下载对应 cores（libretro buildbot 官方源）
  ④ BIOS 体检: 列缺失清单 + 摆放路径指引（有版权，绝不自动下载）
  ⑤ 生成 runtimes.json 绑定 + doctor 终检
```

RetroArch 安装渠道（均为官方/受信渠道）:

| OS | 命令 | 备注 |
|---|---|---|
| macOS | `brew install --cask retroarch` | doscapsule 同款模式（formula 也可 `depends_on`） |
| Windows | `winget install -e --id Libretro.RetroArch` | 官方发布，数字签名，免 SmartScreen 告警 |
| Windows（备选） | scoop games bucket 的 `retroarch` | 与 scoop 分发链一致 |
| Linux | `flatpak install flathub org.libretro.RetroArch` 或 libretro 官方 apt 源 | flatpak 的路径探测需单独处理（沙盒目录） |

cores 程序化下载 —— buildbot URL 模式即 libretro 官方文档写明的手动安装法
（与 RA 内置更新器同源）:

```
https://buildbot.libretro.com/nightly/<os>/<arch>/latest/<core>_libretro.<ext>.zip
  windows/x86_64 → .dll    apple/osx/arm64 → .dylib    linux/x86_64 → .so
同目录 .index-extended = core 清单 + 时间戳 → 可做增量更新
```

- **只下载"你的库用得到的" core**（§5.6 推荐表 × 库平台清单求交集），不全量拉取;
- 更新做成 `emucapsule update`: 同 URL 重拉 + 时间戳对比。

**"只下所需"的实现要点 —— 三个清单求交，无特殊机制**:

```
① 库平台清单     扫描索引里现成的（collection = 平台）: [nes, snes, gba, psx, dc...]
② 平台→core 表   内置数据文件 cores.json（首选 + alts，随仓库版本化）
③ 已装清单       ls cores 目录: 文件名即 core 名（nestopia_ue_libretro.dylib）

needed = dedupe( ②[①] 的首选 ) − ③        # 20 平台 → 通常 ~15 个唯一 core
url    = buildbot/nightly/<os>/<arch>/latest/<core>_libretro.<ext>.zip
         （os/arch 由 runtime.GOOS/GOARCH 决定） → 并发下载 → 解压入 cores/
增量:  同目录 .index-extended（文件名+时间戳）对比本地 mtime，一致跳过
```

尺寸账: ~15 core × 平均 8MB ≈ 100-300MB（对比全量 2GB+）; 本质是 RA 内置
core 更新器的 headless 版本（同样的清单比对与下载源，只是圈定"你的库"子集）。
边界: 单 core 下载失败 → doctor 报告、`bind` 指向 alts 备选; 未知平台 → 不猜、
报告未绑定; PS2 等 RA 缺位平台 → 转独立模拟器安装建议。

**BIOS —— 唯一不能一键装的部分**（版权文件，不打包、不代理下载）:

| 平台 / core | 需要的文件（放 RA system 目录） |
|---|---|
| PSX（swanstation / beetle_psx_hw） | `scph*.bin`（必须; `pcsx_rearmed` 有 HLE 兜底，可选） |
| PS2（独立 PCSX2） | 自有 BIOS（其安装器引导） |
| Dreamcast（flycast） | `dc/dc_boot.bin` + `dc/dc_flash.bin` |
| Sega CD | `bios_CD_E/U/J.bin` |
| PC Engine CD | `syscard3.pce` |
| 3DO（opera） | 3DO 固件（fz10 等） |
| NES / SNES / GB / GBA / MD / N64 / PSP / 街机 | 一般不需要 |

- doctor 把"BIOS 缺失"作为一等公民报告（✘ 缺失 → 指引放置路径 + 提示自行获取）;
- 具体文件名以 libretro 官方文档为准，映射数据随 EmuCapsule 版本化。

**"以 RetroArch 为标准"的定位**: 标准运行时 = `setup` 的默认选择 + doctor 的首要检测
对象 + 绑定模板的默认值; 但**标准 ≠ 独占** —— 上表中 RA 的弱项平台仍走独立模拟器，
`bind` 随时可覆盖任何平台。

### 5.7 internal/input —— USB 手柄策划案

**三权分立**（整个输入设计的纲）:

| 场景 | 谁接管 | 机制 |
|---|---|---|
| 启动器 UI 导航 | EmuCapsule（浏览器 Gamepad API） | 本节 v1 输入栈 |
| 游戏运行中 | 游戏窗口（模拟器自己的输入栈） | 焦点天然隔离 + UI 显式暂停轮询 |
| 模拟器内的手柄识别 | RetroArch autoconfig 等 | Phase 3 "controller clinic" 补漏 |

**游戏内输入为什么零配置 —— RetroArch 缺省就有键盘映射**（libretro 官方文档确认）：
RA 把一切输入抽象成 **RetroPad 虚拟手柄**，出厂即带一套键盘映射，装上 RA + core
不用任何配置就能用键盘玩；每个 core 再把 RetroPad 翻译成模拟器系统的按键，
常见手柄也有内置 autoconfig：

| 键盘 | RetroPad | | 键盘 | RetroPad |
|---|---|---|---|---|
| 方向键 | 十字键 | | A | Y |
| Z | B | | S | X |
| X | A | | Enter | Start |
| Q / W | L / R | | 右Shift | Select |

推论：**模拟器层"缺省即玩"是免费的**；启动器真正缺的是"per-game 键位说明"
（任何刮削源都没有结构化数据，街机 MAME controls 是唯一例外）——
这正是 `x-controls` 字段 + AI 推断（ai-enrichment-CN.md §5.4）的存在理由，
controller clinic 只负责把真实手柄补进 RA autoconfig。

**v1 输入栈（纯浏览器，零依赖）**:

- 生命周期: `gamepadconnected` → 设备注册/匹配 Profile → rAF 轮询;
  `gamepaddisconnected` → 顶部提示; 页面失焦或存在运行中游戏 → 暂停导航
  （rAF 后台节流是天然保险，显式 gate 是双保险）;
- 逻辑动作抽象（物理 → 动作，映射层唯一约定）:
  `up/down/left/right`、`A(确认)`、`B(返回)`、`X/Y`、`L1/R1(切平台)`、`L2/R2`、
  `Start(菜单)`、`Select(搜索)`、`Guide(长按=退出 kiosk)`;
- **空间导航器**（SolidJS hook `useSpatialNav`，本模块的核心工作量）:
  DOM 节点标 `data-nav-region` / `row` / `col` → 2D 网格寻路 + 边缘环绕 +
  区域间切换（平台栏 ↔ 网格 ↔ 侧栏）; 滚动容器自动 `scrollIntoView`; 焦点环样式;
- **每设备映射 Profile**: 按 `vendor/product/id` 匹配，存 EmuCapsule 配置
  （走 API 持久化，清浏览器数据不丢，CLI 模式同源）; UI 提供"按 A 键"式映射向导;
  无匹配 Profile 时回退 W3C standard mapping。

**已知坑清单**（实现前读一遍）:

| 坑 | 对策 |
|---|---|
| Chrome 出于安全在首次按键前不上报设备 | 首帧引导层: "按任意键开始" |
| "standard mapping" 名不副实，非标手柄 `mapping: ""` | Profile 层 + 模糊匹配（前缀/厂商名） |
| Chrome 通常最多暴露 4 只手柄 | UI 只用 1 号导航; 多人数量显示即可 |
| Safari 实现质量一般 | kiosk 场景文档建议 Chrome/Edge |
| 蓝牙休眠重连后设备 id 可能变化 | Profile 匹配允许降级（厂商名一致即复用） |
| 游戏全屏抢焦点后浏览器仍收得到轮询数据 | 显式 gate（存在活跃 launch 即冻结 UI 导航） |

**进阶（可选，Phase 3+，默认不做）**:

1. **Controller Clinic**: 用 Gamepad API 已读到的设备生成 RetroArch autoconfig `.cfg`
   写入 RA 配置目录，解决"游戏里手柄没反应"的常见痛点（RA 本有内置 autoconfig，
   此功能只做补漏与映射统一）;
2. **Input Bridge 守护进程**（仅当浏览器路线撞硬墙才上）: Go 侧 SDL/evdev 读取 →
   SSE 推给 UI; 收益 = 后台输入/非标设备/震动; 代价 = 常驻进程 + 系统权限
   （macOS 输入监控）;
3. **Home 键全局拦截**: 需 OS 级 hook（uinput / CGEventTap），权限敏感，
   仅在"掌机整机"场景考虑，独立小项目。

**AI 增强的自动映射: "接入即配好"** —— 原则是 **AI 在环上编排，不在环内产生映射事实**
（按钮映射是肌肉记忆级正确性数据，猜错比不配更糟）:

```
手柄接入（id / vendor·productId / 按钮数 / 轴数 / mapping 标记）
 ① 精确命中: 内置 SDL GameControllerDB 快照（zlib 许可）或 standard mapping
             → 直接生成 Profile（无 AI，毫秒级）
 ② 长尾设备: LLM 读设备字符串 → 归入三大常规布局之一（Xbox / Nintendo / 街机 6 键）
             + 置信度; 低置信不直接采用
 ③ 校准向导（ground truth）: "依次按 A/B/X/Y/L1/Start…" 实测修正模板差异
 ④ 派生全家桶: UI 导航 Profile + RetroArch autoconfig .cfg（写入 RA 配置目录）
 ⑤ 库级键位文档: LLM 按平台惯例 + genre 为每游戏生成 x-controls
   （NES: A=跳跃/确认, B=攻击/取消; 格斗: 轻/中/重拳脚; 低置信打 x-ai-confidence）
```

- "最常规的模式"本体 = 三大布局模板（Xbox ≈ W3C standard; Nintendo = A/B 对调;
  街机 6 键）——AI 的任务从"无限映射空间"收敛为"三选一 + 填空";
- 校准向导不可省: 采集 12 个按键 ≈ 15 秒且绝对正确; AI 的价值是"把 15 秒变成 0 秒"
  （高置信长尾给初始值），不是替代采集;
- 边界: 游戏内按键映射归模拟器输入栈管; 启动器派生的只有三样 ——
  UI Profile、RA autoconfig、x-controls 文档。

**测试矩阵**: Xbox Series（Windows/XInput）、DualSense（macOS+Win）、
Switch Pro、8BitDo（XInput/DInput/Switch 三种模式）、某非标杂牌手柄;
每项验证链路: 连接唤醒 → UI 导航 → 启动游戏 → 焦点隔离 → 退出回到 UI → 断连提示。

---

## 6. 与 doscapsule 的关系

| 层 | 处置 |
|---|---|
| Makefile / CI / brew / scoop / README 模式 | 直接复刻 |
| internal/{app,httpapi,cli} 骨架、扫描存储、进程管理、收藏/历史 | 直接复用（泛化 platform 维度） |
| SolidJS 卡片/搜索/筛选/i18n 组件 | 改造复用（加平台维度与详情页） |
| `@launcher.json` 格式 | 保留为 `doslauncher` Provider 的私有格式，两库共存于同一界面 |
| DOS 的"游戏自己会跑"假设 | 移入 doslauncher Provider，不污染通用模型 |

---

## 7. 与 Pegasus 生态的关系

1. **同一份声明文件，两个读者**: EmuCapsule 与 Pegasus 读同一份 `metadata.pegasus.txt`，
   互为对方的"格式验证器"（你的库在 Pegasus 里坏没坏，一看便知）；
2. **数据供给不断**: Skyscraper `-f pegasus` / Skraper 继续供数，AI 增强管道（ai-enrichment-CN.md §5）
   产出的中文简介与 `x-` 字段原样生效；
3. **编辑器复用**: pegasus-metadata-editor 可当作手工精修工具；
4. **EmuCapsule 可以比 Pegasus 走半步**: 写回（AI 落库）时**保留未知条目与注释**——
   Pegasus 解析会丢弃未知行，EmuCapsule 的写回器应做"字段级 patch"而非"全文重写"，
   这样 Skyscraper 重跑与手工编辑不互相破坏。

---

## 8. 许可证边界（重要）

Pegasus 是 **GPLv3**。为确保 EmuCapsule 可自由选择许可（如延续 doscapsule 的 MIT）:

| 可用 | 不可用 |
|---|---|
| metafile **格式本身**（键名/语法，格式不受版权保护） | 直接复制 Pegasus **源码**（含 MetaFile.cpp 翻译稿） |
| 依据 library-integration.md 描述的**行为语义**自行实现 + 自写测试 | 直接复制其**测试数据目录**（tests/... 是 GPL 仓库的一部分） |
| 引用其文档 URL 作出处 | 复制 QML 主题等资产 |

做法: 自建等价测试用例（先 game 后 collection、多文件、URI、非法值、ignore 优先……
tests/ 场景清单已逐条覆盖），对拍目标是"行为语义"而非"代码与数据"。

---

## 9. 路线图

```
Phase 0  脚手架（0.5 天）    ✅ 已完成 —— charlie/emucapsule/（骨架 + Provider 形态已就位）
Phase 1  无头核心（1-2 周末） ✅ 已完成 —— metafile 解析器（自建用例）/ 扫描器 / 执行器 /
                            CLI scan·list·search·run·doctor / setup·bind（本机绑定 +
                            buildbot 下载已实测）/ 索引持久化
Phase 2  Web UI（1-2 周末）   ✅ 已完成 —— serve + HTTP API + SSE + media 白名单 +
                            零构建原生 JS 前端（频道制：游戏/收藏★/历史；
                            卡片模糊装裱 + 低饱和静置；x- 展示）+ userdata
                            （收藏/逐次游玩历史，slug 键控跨扫描持久）；
                            SolidJS 迁移留待复用 doscapsule 前端时（API 契约不变）；
                            另有应用内指南（元数据速查 / AI 协作提示词复制）与
                            设置弹窗（双语 / 扫描目录 / 运行时状态，/api/meta）
Phase 3  体验（按需迭代）     ◐ 进行中 —— 手柄导航 v1 已实现（§5.7: Gamepad API +
                            空间导航器 + 静置降饱和→焦点回彩 + 运行中冻结 + 按住重复）；
                            待做: kiosk 全屏、多盘选择 UI、AI 增强页、controller clinic
Phase 3  体验（按需迭代）     kiosk 全屏 + 手柄导航 v1（§5.7，✅ 已完成）；CSS 主题；
                            多盘选择 UI；AI 增强页（缺口报告→批量中文化→字段级写回）
                            controller clinic（§5.7 进阶 1）
```

验收基线（Phase 1 完成的定义）: ✅ 解析/扫描/媒体/执行链路已由 `internal/library`
测试与 CLI 冒烟覆盖；`setup` 已实测从 buildbot 下载真实 core（stella 3.2MB）。
剩余对拍项: 用 Skyscraper 生成的真实大库（如 GBA 几百个 ROM）与 Pegasus 显示比对。

---

## 10. 风险与对策

| 风险 | 对策 |
|---|---|
| GPLv3 污染 | §8 边界表: 只学行为，不抄代码/数据 |
| 多平台 launch 命令跨 OS 不通用 | `x-launch-<goos>` 自有扩展（§5.4） |
| 街机 MAME 大集合（上万个 zip） | 过滤器 + 分页/懒加载；索引放内存足够，UI 分页 |
| 多盘游戏选择 | GameFile 列表 + `?file=` 参数 + 详情页选择 UI |
| URI 条目（virtual:）无法执行 | v1 识别保留、标记"不支持启动"，不丢弃（不破坏数据） |
| 声明文件被多工具写坏 | 字段级 patch 写回（§7.4）+ 每文件独立解析故障隔离 |
| 手柄体验不及 Pegasus/ES | 三权分立（§5.7）: v1 浏览器栈 + 焦点隔离；SDL 守护进程默认不做 |
| 中文乱码 | 全链路 UTF-8（语法层固定，§5.1 规则 8） |
| BIOS 版权文件不可分发 | 不打包、不代理下载; setup 体检缺失 + 指引摆放路径（§5.6） |

---

## 11. 设计哲学备忘（为什么它会长成一个"好"的项目）

1. **声明式**: 元数据在游戏旁边，拷走即全部带走；启动器无平台知识，生态工具（Skyscraper、
   编辑器、AI 管道）都围绕同一份文件工作；
2. **宽容**: 未知字段告警不失败、`x-` 通道给生态留座位、错误封顶、故障隔离；
3. **约定优先**: 能自动的（extensions 收编、文件名即标题、media/ 即封面）绝不要求手写；
4. **小核心**: 启动器只做索引/展示/执行，刮削、AI、压缩、管理全在库外完成 ——
   单一职责让单二进制保持克制，也符合 doscapsule"不将就、不绑架游戏库"的初衷。
