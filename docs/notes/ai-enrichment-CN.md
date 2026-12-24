# 游戏库刮削与 AI 增强 · 工具、站点、方法整理 + 场景分析

> 前置阅读: [../library-integration.md](../../library-integration.md)（自我声明格式参考）
> 目标场景: 手里已有各平台 ROM，用**刮削工具打底 + AI 增强**，批量生成一份独属于自己的
> 中文个性化游戏库（即 Pegasus 的自我声明式 `metadata.pegasus.txt` + `media/`）
> 调研日期: 2026-12-22

---

## 0. TL;DR —— 推荐路线

```
ROM 库（各平台目录）
  → ① Skyscraper 批量刮削      在线数据库 → 本地资源缓存（媒体+元数据）
  → ② Skyscraper -f pegasus    每个平台目录生成 metadata.pegasus.txt + media/
  → ③ AI 增强层（LLM 批处理）    简介中文化 / 中文标签 / 个性化集合设计 / 推荐语
  → ④ 写回 metadata.pegasus.txt 原生字段与 x- 私有字段分流
  → ⑤ Pegasus 刷新             主题里呈现"你的"游戏库
```

**一句话原则: 刮削工具管"事实与媒体"，AI 管"语言、组织与个性化"。**
不要让 AI 编造游戏事实——它做的应该是翻译、归类、设计和润色。

---

## 1. 刮削是什么

ROM 文件名通常是 `Super Mario Bros. (USA).nes` 这类命名。刮削器（scraper）做的事：
按**文件校验和 / 文件名**去在线游戏数据库反查，把封面、截图、logo、预览视频、
简介、发行日期、评分、开发商批量下载回来，按目标前端的目录约定摆放。
没有刮削器，"自我声明"就只能手写；有了它，几百个游戏一晚上成型。

---

## 2. 数据源站点盘点

| 站点 | 覆盖 | 语言 | 接入 | 备注 |
|---|---|---|---|---|
| [ScreenScraper](https://www.screenscraper.fr/) | 150+ 系统，社区驱动，**最大最全** | 多语言（中文简介覆盖有限） | HTTP API；注册免费账户可显著提高限额 | Skyscraper / Skraper 的默认主力源 |
| [TheGamesDB](https://thegamesdb.net/) | 主机/掌机为主 | 英文 | 开放 API | 数据质量好，量比 ScreenScraper 小 |
| [ArcadeDB](https://adb.arcadeitalia.net/) | 街机（MAME 集合） | 英/意 | HTTP API | 街机 ROM 的 MAME 命名唯一可靠源 |
| World of Spectrum | ZX Spectrum | 英 | 网页 | 垂直站 |
| [OpenVGDB](https://github.com/OpenVGDB/OpenVGDB) | 广覆盖 | 英 | **本地 SQLite，离线** | 快但更新慢，适合先跑一遍兜底 |
| LaunchBox Database | 广覆盖 | 英 | 商业（BigBox 生态） | Skyscraper 有对应导入模块 |
| MobyGames | 广覆盖 | 英 | 商业 API（限额） | 长文简介质量高 |
| ES gamelist 存量 | 你的历史积累 | 任意 | **不是站点，是现成数据** | 老玩家手工刮过的 `gamelist.xml` 可被 Pegasus 直接读取，或用 Skyscraper 的 `esgamelist` 模块吸进缓存 |

选型建议: **ScreenScraper 注册账户 + 专心用它**，街机单独加 ArcadeDB，中文内容靠 AI 层补齐（见第 5 节）。

---

## 3. 工具盘点

| 工具 | 形态 | 输出格式 | 特点 |
|---|---|---|---|
| [Skyscraper](https://github.com/muldjord/skyscraper)（~566★） | CLI（Qt/C++，Linux/macOS/Win；RetroPie 内置） | ES gamelist / RetroBat / Attract-Mode / **Pegasus** | 本地资源缓存 + 来源优先级 + **自定义字段保留**，可完全脚本化 —— **首选** |
| [Skraper](https://www.skraper.net/) | GUI（Windows） | 各前端；"Generic Frontend" 输出兼容 Pegasus | 零命令行，混合图预设好看；不可脚本化 |
| [bellerophon](https://github.com/valsou/bellerophon) | Python CLI | Pegasus metadata | 轻量，适合小库 |
| [sselph/scraper](https://github.com/sselph/scraper) | CLI | ES gamelist | 老牌 ES 刮削器，Pegasus 可直接读它的产物 |
| [pegasus-metadata-editor](https://github.com/mmatyas/pegasus-metadata-editor) | GUI | Pegasus metadata | 官方图形编辑器，适合**收尾手工微调**少数游戏 |

---

## 4. 核心方法：Skyscraper 三阶段

### 4.1 命令流

```bash
# ① 抓取入缓存：ScreenScraper 账户（免费注册）提高限额；先跑一个小平台验证
Skyscraper -p nes -s screenscraper -u <user>:<pass>

# ② 缓存合成：用本地缓存里所有来源合成最完整的结果（不再联网）
Skyscraper -p nes -s localdb

# ③ 输出 Pegasus：为每个平台目录生成 metadata.pegasus.txt + media/
Skyscraper -p nes -f pegasus

# 实际可循环跑全部平台
for p in nes snes megadrive psx psp n64 gba nds dreamcast; do
  Skyscraper -p $p -s localdb -f pegasus
done
```

常用参数（完整见官方 `CLIHELP.md`）: `-p` 平台、`-s` 刮削源、`-f` 目标前端、
`-u` 数据库账户、`-o` 输出目录、`--gamedir`/`--startat` 控制范围；
`config.ini` 可固化全部选项（含 `[pegasus] launch=...` 自定义启动命令）。

### 4.2 Pegasus 输出的四个关键行为（来自 Skyscraper 官方 FRONTENDS.md）

1. **每个平台 rom 目录一份 `metadata.pegasus.txt`** —— 正好契合 Pegasus"目录级声明"的粒度设计
   （声明文件只扫游戏目录根部，平台子目录布局用 scan --recursive），不需要你做任何合并；
2. **重新生成时保留 header / 条目里的自定义键值对** —— `x-` 私有字段可安全共存（AI 层的基础，见 5.4）；
3. **原生字段会被覆盖** —— 生成前确认备份（config.ini 开 `gameListBackup`）；
4. 记得把各平台目录**逐个加入 Pegasus 的游戏目录**；建议在设置里暂时关掉其他数据源，避免同一游戏多来源混入。

### 4.3 媒体目录结构（两种 Pegasus 都认）

| 结构 | 长相 | 来源 |
|---|---|---|
| 按游戏 | `<roms>/media/<游戏名>/box_front.png`、`screenshot01.png`、`video.mp4` | Skyscraper / Pegasus 原生 |
| 按类型 | `<roms>/media/<TYPE>/<游戏名>.png` | Skraper 风格 |

### 4.4 不想碰命令行: Skraper GUI 流程

选平台 → 选数据源（ScreenScraper 账户）→ 媒体类型勾选 → 输出选
**Generic Frontend**（或直接支持的 Pegasus 项）→ 指向平台 rom 目录 → 批量执行。
缺点：不可脚本化，几十个平台要点几十次。

---

## 5. 场景分析：构建"独属于我"的中文个性化游戏库

### 5.1 目标定义

不止"有图有简介"，而是四层个性化：

1. **全库中文简介**（刮削源没有中文，AI 补齐）；
2. **我自己的分类体系**——不照搬英文 genre，按"我玩它的理由"重新打中文标签；
3. **个性化集合**——"陪娃 30 分钟"、"聚会本地双人"、"电影化叙事"、"像素神作"、"下班解压"；
4. **每游戏一句我的推荐语**（私人数据，走 `x-` 通道）。

### 5.2 流水线总览

```
                 ┌── 媒体: <roms>/media/<游戏名>/…（封面/截图/视频）
ROM ─ Skyscraper ┤
                 └── metadata.pegasus.txt（英文事实，每平台一份）
                           │
                     AI 增强脚本（LLM 批处理，按平台分批）
                     ├─ 简介翻译摘要  → 写回原生 summary / description
                     ├─ 英文原文      → 挪到 x-scraper-description（保留对照）
                     ├─ 中文标签      → 写回原生 tags（"聚会/亲子/解压/神作"）
                     ├─ 全库清单分析  → 生成个性化 collection: 段落（regex/file 过滤）
                     └─ 一句推荐语    → x-charlie-note
                           │
                     Pegasus（重启/刷新，主题呈现中文内容）
```

### 5.3 第一步: 批量刮削（无 AI 参与）

按 4.1 命令循环跑完全部平台。验收标准：
每个平台目录下有 `metadata.pegasus.txt`（`game:` 条目齐全）和 `media/<游戏名>/` 有封面。
此时 Pegasus 里已经是"能看"的库，AI 层是让它变成"我的"库。

### 5.4 第二步: AI 增强（核心创新层）

**落位策略表** —— 决定 AI 产出写到哪里：

| AI 产出 | 写到哪 | 为什么 |
|---|---|---|
| 中文简介 | 原生 `summary` / `description` | 主题直接显示的就是这两个字段 |
| 刮削原文 | `x-scraper-description` | 保留原文对照；Skyscraper 重跑不会动 x- 字段 |
| 中文标签 | 原生 `tags:`（追加） | 主题可筛选；列表字段天然支持追加 |
| 个性化集合 | 新增 `collection:` 段落 + `file:`/`regex:` | 集合 = 目录级声明，同文件写多段即可；一个游戏可属多个集合 |
| 一句推荐语 | `x-charlie-note` | 私人数据走 `x-` 通道，与工具数据隔离 |

**脚本骨架**（Python 示意，格式极简，完整语法见 [../library-integration.md](../../library-integration.md)；
实际可以让 AI 助手按该规范直接生成完整的解析/写回脚本）：

```python
entries = parse_metafile("roms/nes/metadata.pegasus.txt")   # 遵守: 单值覆盖/多值追加语义
for game in games_of(entries):
    desc = game.get("description") or game.get("summary")
    zh = llm(f"把游戏简介译成中文并压缩到100字内，语气轻松:\n{desc}")
    game["x-scraper-description"] = desc      # 原文留档
    game["summary"] = zh                      # 中文化写回原生字段
    game["x-ai-confidence"] = "high"          # LLM 自评，冷门游戏标 low 供人工复核
write_metafile("roms/nes/metadata.pegasus.txt", entries)
```

**四个实战要点**：

1. **批量与成本**：按平台分批，一次请求带 20~50 个游戏（文件名+简介），要求输出结构化 JSON，
   再由脚本写回；比逐个游戏调用便宜一个数量级；
2. **街机特殊处理**：MAME 命名（如 `smsplus`）对 LLM 无意义，先让 AI 做
   "文件名 → 游戏名"的辨识（ArcadeDB 数据可交叉校验），再进入翻译流程；
3. **防编造**：简介缺失的游戏让 AI 输出 `unknown` 并标 `x-ai-confidence: low`，
   绝不凭游戏名脑补内容；街机 BIOS/克隆版文件直接让 AI 建议进 `ignore-file:`;
4. **集合设计的正确用法**：把"全库清单（文件名 + genre + players + 你的玩法偏好）"发给 LLM，
   让它输出若干 `collection:` + `regex:`/`file:` 方案，**人工过目后**再合并进 metadata——
   regex 匹配错误最多丢集合成员，不会丢游戏。

### 5.5 第三步: 写回与展示

- Pegasus 设置 → 逐个添加平台目录为游戏目录；关掉暂不用的数据源（Steam/GOG 等按需）；
- 主题对中文和 `x-` 扩展的展示能力取决于主题本身（Pegasus 的 QML 模型已把 extra 数据透传给主题，
  见 ../library-integration.md）；选主题时留意其对 `tags`、`extra` 的支持；
- 重启或手动刷新游戏列表验收；个别重点游戏用 pegasus-metadata-editor 手工精修。

### 5.6 最小可行版本（一个下午）

1. 挑 1 个游戏数适中的平台（如 NES 或 GBA）；
2. Skyscraper 三条命令跑通（注册 ScreenScraper 账户）；
3. 让 AI 助手按 [library-integration.md](../../library-integration.md) 的格式规范写出"读改写 metadata"脚本；
4. LLM 批量中文化该平台；
5. Pegasus 里验收效果 → 满意后 for 循环铺开全部平台 → 最后做个性化集合层。

### 5.7 坑与对策

| 坑 | 对策 |
|---|---|
| Skyscraper 重新生成覆盖手工修改 | config.ini 开 `gameListBackup`；AI 内容尽量走 `x-`；原生字段改动前备份 |
| ScreenScraper 匿名限额很快用完 | 注册免费账户 `-u`；分批跑；老库先 `esgamelist`/`import` 吸进缓存 |
| MAME 街机命名对不上 | 用 ArcadeDB 源；先让 AI 做文件名→游戏名辨识 |
| AI 编造冷门游戏信息 | 刮削数据打底；缺失标 `unknown`；`x-ai-confidence` 字段供人工复核 |
| 同一游戏多来源字段冲突 | 控制**写入顺序**：工具先写、AI 层最后写（Pegasus 单值字段是"后者覆盖"） |
| 中文乱码 | 解析器固定 UTF-8（MetaFile.cpp:49），确保脚本读写均为 UTF-8 |
| 媒体目录结构不匹配 | "按游戏"和"按类型"两种 Pegasus 都认（4.3），无需强行转换 |

---

## 6. 相关文件

| 文件 | 内容 |
|---|---|
| [../library-integration.md](../../library-integration.md) | 自我声明格式规范（语法/字段/粒度/生态） |
| [samples/metadata.pegasus.txt](samples/metadata.pegasus.txt) | 全字段自我声明样例（含 `x-` 用法） |
| [samples/media-layout.md](samples/media-layout.md) | 媒体目录约定 |
