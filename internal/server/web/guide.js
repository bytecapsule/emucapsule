/* EmuCapsule static content layer: bilingual UI dictionary + guide content (zh/en).
   Consumed by app.js based on the current language; refresh applies changes, no build. */

window.EC_LABELS = {
  zh: {
    tabLibrary: "游戏", tabFavorites: "收藏", tabHistory: "历史",
    btnScan: "重新扫描", btnGuide: "指南", btnSettings: "设置", btnLang: "English",
    search: "搜索标题 / 标签 / 开发商…",
    statusFmt: (g, p) => `${g} 个游戏 · ${p} 个平台`,
    emptyLibrary: "没有匹配的游戏",
    emptyFavorites: "还没有收藏 —— 在游戏库里点卡片左上角的 ☆",
    emptyHistory: "玩过一次就会出现在这里",
    emptyAll: "还没有游戏 —— 运行 emucapsule scan <目录> 后刷新",
    recentTitle: "最近游玩",
    launch: "启动", relaunch: "重新启动", stop: "停止",
    stopBtn: "停止", fav: "☆ 收藏", faved: "★ 已收藏",
    playersFmt: (n) => `${n} 人`, running: "运行中",
    toastPad: (name) => `🎮 手柄已连接：${name} — 十字键移动 · A 确认 · B 返回 · LB/RB 切频道`,
    modalGuideTitle: "指南", modalSettingsTitle: "设置",
    gTabQuick: "快速上手", gTabMeta: "元数据速查", gTabMedia: "媒体约定", gTabAI: "AI 协作",
    copy: "复制", copied: "已复制到剪贴板 ✓",
    settingsLang: "界面语言", settingsLangNote: "切换后立即生效，记忆在本浏览器",
    settingsDirs: "扫描目录", settingsRuntime: "运行时",
    settingsData: "数据文件", settingsBindings: "本机绑定",
    settingsHintSetup: "未检测到 RetroArch：运行 emucapsule setup 可自动下载所需 core",
    none: "（无）", coreCountFmt: (n) => `${n} 个已安装`,
    langName: "中文",
    viewFmtLibrary: "游戏库", viewFmtFavorites: "收藏", viewFmtHistory: "历史",
  },
  en: {
    tabLibrary: "Games", tabFavorites: "Favorites", tabHistory: "History",
    btnScan: "Rescan", btnGuide: "Guide", btnSettings: "Settings", btnLang: "中文",
    search: "Search title / tag / developer…",
    statusFmt: (g, p) => `${g} games · ${p} platforms`,
    emptyLibrary: "No matching games",
    emptyFavorites: "No favorites yet — click the ☆ on any card in Games",
    emptyHistory: "Play something and it will show up here",
    emptyAll: "Library is empty — run emucapsule scan <dir> then refresh",
    recentTitle: "Recently played",
    launch: "Launch", relaunch: "Relaunch", stop: "Stop",
    stopBtn: "Stop", fav: "☆ Favorite", faved: "★ Favorited",
    playersFmt: (n) => `${n} players`, running: "Running",
    toastPad: (name) => `🎮 Gamepad connected: ${name} — D-pad move · A select · B back · LB/RB channels`,
    modalGuideTitle: "Guide", modalSettingsTitle: "Settings",
    gTabQuick: "Quick start", gTabMeta: "Metadata cheat sheet", gTabMedia: "Media convention", gTabAI: "Working with AI",
    copy: "Copy", copied: "Copied to clipboard ✓",
    settingsLang: "Interface language", settingsLangNote: "Applies immediately, remembered in this browser",
    settingsDirs: "Scanned directories", settingsRuntime: "Runtime",
    settingsData: "Data files", settingsBindings: "Local bindings",
    settingsHintSetup: "RetroArch not detected: run emucapsule setup to download the cores you need",
    none: "(none)", coreCountFmt: (n) => `${n} installed`,
    langName: "中文",
    viewFmtLibrary: "Games", viewFmtFavorites: "Favorites", viewFmtHistory: "History",
  },
};

window.EC_GUIDE = {
  zh: [
    {
      id: "quick", title: "快速上手",
      html: `
<p>EmuCapsule 只做三件事：<b>索引、展示、执行</b>。游戏库按下面的约定组织后，扫描即用。</p>
<ol>
  <li>每个平台一个目录（如 <code>nes/</code>、<code>psx/</code>），目录根部放一个 <code>metadata.pegasus.txt</code>；</li>
  <li>在 EmuCapsule 里 <code>scan --recursive &lt;总目录&gt;</code>（或逐个 scan 平台目录）；</li>
  <li><code>serve</code> 打开界面，点封面启动。</li>
</ol>
<p>启动命令写在声明文件里（<code>launch:</code> + <code>{file.path}</code> 占位符），启动器本身不认识任何模拟器。RetroArch 缺省自带键盘映射（方向键 + Z/X），装好即玩。</p>`,
    },
    {
      id: "runtime", title: "运行时安装",
      html: `
<p>RetroArch 是默认运行时：一个主程序 + 按需 core 覆盖约 90% 平台，键盘（方向键 + Z/X）开箱即玩，无需任何配置。</p>
<table class="cheat">
<tr><th>系统</th><th>安装命令</th></tr>
<tr><td>macOS</td><td><code>brew install --cask retroarch</code></td></tr>
<tr><td>Windows</td><td><code>winget install -e --id Libretro.RetroArch</code></td></tr>
<tr><td>Linux</td><td><code>flatpak install flathub org.libretro.RetroArch</code></td></tr>
</table>
<p>然后一条命令下载"你的库用得到的"core（官方 buildbot 源，与 RA 内置更新器同源；已装的自动跳过）：</p>
<div class="ai-block"><div class="ai-head">安装 + 验证 <button class="nav-btn" data-copy="promptRuntime">复制脚本</button></div>
<pre id="promptRuntime"># 1) 安装 RetroArch（按系统二选一）
brew install --cask retroarch                 # macOS
winget install -e --id Libretro.RetroArch     # Windows
# 2) 下载库需要的 core（只下差集）
emucapsule setup
# 3) 验收
emucapsule doctor</pre></div>
<p>PS2 / GC / Wii / Saturn / 3DS / Xbox / Switch 需要独立模拟器（PCSX2、Dolphin 等）；
PSX / DC / Sega CD 等需要 BIOS 文件，放入 RA 的 <code>system/</code> 目录——
EmuCapsule 不打包也不代下载。完整指南：<code>docs/runtime-setup-CN.md</code>。</p>`,
    },
    {
      id: "meta", title: "元数据速查",
      html: `
<table class="cheat">
<tr><th>层级</th><th>字段</th><th>说明</th></tr>
<tr><td rowspan="3">集合</td><td><code>collection / shortname</code></td><td>平台名 / 短名（主题与绑定用它）</td></tr>
<tr><td><code>extension / file / regex</code></td><td>三种收录方式，配 <code>ignore-*</code> 排除</td></tr>
<tr><td><code>launch / workdir</code></td><td>集合级启动命令与工作目录</td></tr>
<tr><td rowspan="4">游戏</td><td><code>game / file / files</code></td><td>标题 / 单文件 / 多碟列表</td></tr>
<tr><td><code>developer / genre / tags</code></td><td>列表字段，重复=追加</td></tr>
<tr><td><code>players / release / rating / slug</code></td><td>人数 / 日期 / 评分 / 稳定 ID</td></tr>
<tr><td><code>summary / description</code></td><td>简介（缩进续行，"."分段）</td></tr>
<tr><td>通用</td><td><code>assets.类型 / x-自定义</code></td><td>显式资产（路径或 URL）/ 自由扩展字段</td></tr>
</table>
<p>键名大小写不敏感；列表字段重复=追加，单值字段重复=覆盖；未知键名只警告不失败。</p>`,
    },
    {
      id: "media", title: "媒体约定",
      html: `
<p>零声明的第二条资产路径：把文件放进 <code>media/</code>（或 <code>.media/</code>）即可自动挂接。</p>
<pre>games/
├── stardust.pck
└── media/
    ├── stardust/          ← 按 ROM 文件名（去扩展名）
    │   ├── box_front.png
    │   ├── screenshot01.png   ← 编号即多张
    │   └── video.mp4
    └── 星尘物语/           ← 也可按游戏标题
        └── logo.png</pre>
<p>图片 png/jpg/webp/apng，视频 webm/mp4/avi，音频 mp3/ogg/wav。
与元数据里的 <code>assets.*:</code> 显式声明可共存，都进同一资产列表。</p>`,
    },
    {
      id: "ai", title: "AI 协作",
      html: `
<p>两条成熟的 AI 用法：整理目录（让 AI 帮你建库）与增强元数据（中文化/键位/推荐语）。
点按钮复制提示词，连同你的目录清单或文件内容一起发给任意 AI 即可。</p>
<div class="ai-block">
  <div class="ai-head">① 整理散乱目录成自我声明库 <button class="nav-btn" data-copy="promptOrganize">复制提示词</button></div>
  <pre id="promptOrganize">我在整理游戏启动器 EmuCapsule 的游戏库。请把下面我的目录/文件清单，
整理成 Pegasus 兼容的自我声明结构：

1. 每个平台一个目录（如 nes/、psx/），根部放 metadata.pegasus.txt；
2. 文件开头写 collection: <平台名>、shortname: <平台小写>、extension: <扩展名列表>、
   launch: <启动命令，用 {file.path} 占位符>；
3. 每个游戏写 game: 标题 与 file: 相对路径，已知信息补
   developer/genre/players/release/rating/summary/description
   （多行文本缩进续行，单独一个"."的缩进行代表分段，换行转义用\\n）；
4. 格式规则：键名小写；列表字段重复=追加、单值字段重复=覆盖；
   自定义信息用 x- 开头的键；# 是注释。
我的目录清单如下：
（在此粘贴 tree 或 ls 输出）</pre>
</div>
<div class="ai-block">
  <div class="ai-head">② 元数据增强（中文化 / 键位 / 推荐语）<button class="nav-btn" data-copy="promptEnrich">复制提示词</button></div>
  <pre id="promptEnrich">下面是游戏库的 metadata.pegasus.txt 片段，请做增强并按原格式输出：

1. summary/description 翻译成中文（每个游戏 ≤100 字，语气轻松）；
2. 原文完整保留到 x-scraper-description 字段；
3. 按平台惯例推断每个游戏的键位说明，写入 x-controls
   （如 NES：方向键=移动 / A=跳跃确认 / B=攻击取消；PS：×○□△）；
4. 为每个游戏写一句个性化推荐语，存入 x-charlie-note；
5. 没把握的信息写 unknown 并标 x-ai-confidence: low，绝不编造。
格式规则：只修改 summary/description/tags 与 x- 开头的字段，
其余行（包括注释与未知字段）必须原样保留。
片段如下：
（在此粘贴 metadata 内容）</pre>
</div>
<p class="dim">提示：AI 只做翻译、归类与文案；游戏事实以刮削数据打底（推荐 Skyscraper -f pegasus），缺失就标 unknown。</p>`,
    },
  ],
  en: [
    {
      id: "quick", title: "Quick start",
      html: `
<p>EmuCapsule does three things: <b>index, present, launch</b>. Organize your library as below, scan, done.</p>
<ol>
  <li>One directory per platform (e.g. <code>nes/</code>, <code>psx/</code>) with a <code>metadata.pegasus.txt</code> at its root;</li>
  <li>Run <code>scan --recursive &lt;root&gt;</code> (or scan each platform directory);</li>
  <li><code>serve</code> opens the UI — click a cover to launch.</li>
</ol>
<p>Launch commands live in the declaration files (<code>launch:</code> + <code>{file.path}</code> placeholders); the launcher itself knows nothing about emulators. RetroArch ships default keyboard mappings (arrows + Z/X) — playable out of the box.</p>`,
    },
    {
      id: "runtime", title: "Runtime setup",
      html: `
<p>RetroArch is the default runtime: one binary + on-demand cores covers ~90% of platforms, and the keyboard (arrows + Z/X) works out of the box.</p>
<table class="cheat">
<tr><th>OS</th><th>Install command</th></tr>
<tr><td>macOS</td><td><code>brew install --cask retroarch</code></td></tr>
<tr><td>Windows</td><td><code>winget install -e --id Libretro.RetroArch</code></td></tr>
<tr><td>Linux</td><td><code>flatpak install flathub org.libretro.RetroArch</code></td></tr>
</table>
<p>Then one command downloads the cores your library needs (official buildbot source, same as RA's own updater; installed ones are skipped):</p>
<div class="ai-block"><div class="ai-head">Install + verify <button class="nav-btn" data-copy="promptRuntime">Copy script</button></div>
<pre id="promptRuntime"># 1) Install RetroArch (pick one for your OS)
brew install --cask retroarch                 # macOS
winget install -e --id Libretro.RetroArch     # Windows
# 2) Download the cores your library needs (only the difference)
emucapsule setup
# 3) Verify
emucapsule doctor</pre></div>
<p>PS2 / GC / Wii / Saturn / 3DS / Xbox / Switch need standalone emulators (PCSX2, Dolphin, ...);
PSX / DC / Sega CD need BIOS files placed in RA's <code>system/</code> directory —
EmuCapsule never bundles or proxies them. Full guide: <code>docs/runtime-setup.md</code>.</p>`,
    },
    {
      id: "meta", title: "Metadata cheat sheet",
      html: `
<table class="cheat">
<tr><th>Scope</th><th>Fields</th><th>Notes</th></tr>
<tr><td rowspan="3">Collection</td><td><code>collection / shortname</code></td><td>Platform name / short name</td></tr>
<tr><td><code>extension / file / regex</code></td><td>Three ways to include files, <code>ignore-*</code> to exclude</td></tr>
<tr><td><code>launch / workdir</code></td><td>Collection-level command and working dir</td></tr>
<tr><td rowspan="4">Game</td><td><code>game / file / files</code></td><td>Title / single file / multi-disc list</td></tr>
<tr><td><code>developer / genre / tags</code></td><td>List fields, repeat = append</td></tr>
<tr><td><code>players / release / rating / slug</code></td><td>Players / date / rating / stable id</td></tr>
<tr><td><code>summary / description</code></td><td>Text (indent to continue, lone "." = paragraph)</td></tr>
<tr><td>Common</td><td><code>assets.type / x-custom</code></td><td>Explicit assets (path or URL) / free-form extensions</td></tr>
</table>
<p>Keys are case-insensitive; repeated list fields append, single-value fields overwrite; unknown keys only warn.</p>`,
    },
    {
      id: "media", title: "Media convention",
      html: `
<p>The zero-declaration asset path: drop files under <code>media/</code> (or <code>.media/</code>) and they attach automatically.</p>
<pre>games/
├── stardust.pck
└── media/
    ├── stardust/          ← by ROM file name (extension stripped)
    │   ├── box_front.png
    │   ├── screenshot01.png   ← numbered = multiple shots
    │   └── video.mp4
    └── Stardust Tale/     ← or by game title
        └── logo.png</pre>
<p>Images png/jpg/webp/apng, video webm/mp4/avi, audio mp3/ogg/wav.
Coexists with explicit <code>assets.*:</code> declarations in metadata.</p>`,
    },
    {
      id: "ai", title: "Working with AI",
      html: `
<p>Two proven AI workflows: organizing a messy directory into a declared library, and enriching metadata (translation / tags / control hints). Copy a prompt, add your data, send it to any AI.</p>
<div class="ai-block">
  <div class="ai-head">① Organize a directory into a declared library <button class="nav-btn" data-copy="promptOrganize">Copy prompt</button></div>
  <pre id="promptOrganize">I am organizing the game library for EmuCapsule, a launcher. Please turn my
directory/file listing below into a Pegasus-compatible self-declaration layout:

1. One directory per platform (nes/, psx/, ...) with metadata.pegasus.txt at its root;
2. Start with collection: <platform>, shortname: <lowercase>, extension: <ext list>,
   launch: <command using the {file.path} placeholder>;
3. One game: entry per game with file: relative path, plus developer/genre/players/
   release/rating/summary/description where known (multi-line text is indented,
   a lone "." indented line is a paragraph break, "\\n" is an escaped line break);
4. Rules: keys are lowercased; repeated list fields append, single-value fields
   overwrite; custom data uses x- prefixed keys; # starts a comment.
My listing:
(paste tree or ls output here)</pre>
</div>
<div class="ai-block">
  <div class="ai-head">② Metadata enrichment (translation / controls / blurbs) <button class="nav-btn" data-copy="promptEnrich">Copy prompt</button></div>
  <pre id="promptEnrich">Below is a metadata.pegasus.txt fragment. Enrich it and output it in the same format:

1. Translate summary/description into Chinese (≤100 words each, friendly tone);
2. Keep the original text in an x-scraper-description field;
3. Infer per-game control hints from platform conventions into x-controls
   (e.g. NES: D-pad=move / A=jump-confirm / B=attack-cancel; PS: ×○□△);
4. Write a one-line personalized blurb into x-charlie-note;
5. Mark uncertain info as unknown with x-ai-confidence: low — never invent facts.
Rules: only modify summary/description/tags and x- fields; every other line
(including comments and unknown fields) must be kept verbatim.
Fragment:
(paste metadata here)</pre>
</div>
<p class="dim">Tip: let AI do translation, classification and copywriting only; ground game facts with scraped data (Skyscraper -f pegasus recommended) and mark gaps as unknown.</p>`,
    },
  ],
};
