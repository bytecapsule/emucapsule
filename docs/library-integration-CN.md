# 游戏库接入指南

如何组织游戏库，让 EmuCapsule（以及 Pegasus、Skyscraper）都能读懂。
每平台一个目录，每目录一份声明文件。

```
games/
├── nes/
│   ├── metadata.pegasus.txt     ← 声明集合 + 全部游戏 + 启动方式
│   ├── Super Mario Bros. 3.nes
│   └── media/
│       └── super-mario-bros-3/  ← 按 ROM 文件名存放图片
│           ├── box_front.png
│           └── screenshot01.png
├── snes/
└── psx/
```

用 `emucapsule scan --recursive games` 扫描（或逐个扫描平台目录）。
同样的布局 Pegasus 直接可读，也是 `Skyscraper -f pegasus` 的输出格式。

## 1. 元数据速查

```
collection: Nintendo Entertainment System   ← 开启一个集合
shortname: nes                              ← 短名（绑定与主题使用）
extension: nes, zip                         ← 递归收编匹配文件
launch: retroarch -L cores/nestopia_libretro.dylib "{file.path}"
workdir: .
summary: 集合的一句话简介。
description: 长文本，缩进续行。
  .                                          ← 单独一个"."的行 = 分段
  文本内断行写作\n。

game: Super Mario Bros. 3                   ← 开启一个游戏
file: super-mario-bros-3.nes                ← 相对路径；多碟写多行
developer: Nintendo
genre: Platform
players: 1-2
release: 1988-10-23
rating: 92%
slug: super-mario-bros-3                    ← 游玩历史的稳定 ID
sorttitle: Super Mario Bros. 3              ← 排序别名
summary: 一句话简介。
description: 多行简介（同上）。
launch: echo "{file.basename}"              ← 游戏级覆盖（可选）

assets.boxfront: media/super-mario-bros-3/box_front.png
assets.screenshot: https://example.com/shot.png
x-charlie-note: 自由扩展字段，原样透传
```

规则：键名大小写不敏感；列表字段重复=追加，单值字段重复=覆盖；
`#` 是注释；未知键名只警告不失败；自定义信息一律放 `x-` 前缀下。

## 2. 启动命令

占位符：`{file.path}` `{file.uri}` `{file.name}` `{file.basename}`
`{file.dir}` `{env.VAR}`。游戏级 `launch:` 覆盖集合级。
机器本地的覆盖放在 `emucapsule bind`（不动声明文件）：

```bash
emucapsule bind nes retroarch:nestopia_ue
emucapsule bind ps2 standalone:"PCSX2 --nogui {file.path}"
```

RetroArch 内部的键盘控制无需配置：方向键 = 十字键，Z = B，X = A，A = Y，S = X，Enter = Start。

## 3. 媒体约定

`media/<键>/`，`<键>` 是 ROM 文件名（去扩展名）或游戏标题。
文件名即资产类型；编号截图自动成为多张：

| 文件 | 资产 |
|---|---|
| `box_front.png` | 封面 |
| `screenshot01.png`、`screenshot02.png` | 截图 |
| `video.mp4` | 预览视频 |
| `logo.png` | 标志 |
| `titlescreen.png` | 标题画面 |

白名单：图片 png/jpg/webp/apng · 视频 webm/mp4/avi · 音频 mp3/ogg/wav。

## 4. 与 AI 协作

应用内 **指南 → AI** 页签内置两条可复制的提示词：

1. **整理目录** —— 粘贴 `tree` 输出，得到自我声明布局（平台目录 + 元数据文件）；
2. **增强元数据** —— 翻译简介、原文存入 `x-scraper-description`、按平台惯例
   推断 `x-controls`、给 `x-charlie-note` 写推荐语、没把握的标
   `x-ai-confidence: low`，并且绝不修改 `summary/description/tags/x-*`
   之外的行。

游戏事实先用刮削器打底（`Skyscraper -f pegasus`）；AI 只做翻译、归类与文案。
