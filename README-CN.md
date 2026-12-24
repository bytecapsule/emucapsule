# EmuCapsule

自我声明式多平台游戏启动器 —— [DOS Capsule](https://github.com/bytecapsule/doscapsule)
的兄弟项目。DOS Capsule 管 DOS 游戏（每游戏一个目录，`@launcher.json` + `play.bat`），
EmuCapsule 管**模拟器主机库**：每平台一个目录、一份 `metadata.pegasus.txt` 声明全部游戏、
一套 `media/` 约定存放图片。

启动器只做三件事：**索引、展示、执行**。它不认识任何模拟器——用哪个 core、怎么启动，
全部写在库的声明文件里，整个生态（Skyscraper、编辑器、AI 助手）和启动器读写同一份文件。

格式与 Pegasus 兼容：任何能写 `metadata.pegasus.txt` 的工具（如 `Skyscraper -f pegasus`）
都在给 EmuCapsule 供数；EmuCapsule 和 Pegasus 可以并排读同一个库。

## 状态

Phase 1 + Phase 2 完成，Phase 3 进行中：

- [x] 元数据解析器（语法层）与库扫描器（语义层），测试完备
- [x] 启动执行器：占位符（`{file.path}` …）、工作目录、优先级（游戏 > 本机绑定 > 集合）
- [x] CLI：`scan` / `list` / `search` / `run` / `doctor` / `setup` / `bind` / `serve`
- [x] Web UI：频道制（游戏 / 收藏★ / 历史）、模糊装裱卡片、低饱和静置 → 焦点全彩、
      中英双语、应用内指南（含可复制的 AI 提示词）、设置面板
- [x] 手柄导航 v1：十字键 + A/B 空间导航、LB/RB 切频道、游戏运行中冻结导航
- [x] 运行时：RetroArch 探测、本机绑定、`setup` 从官方 buildbot 只下载库需要的 core
- [x] mock 库生成器：七平台 180 个真实游戏 + 真实封面截图，ROM 为占位数据
- [ ] kiosk 全屏、controller clinic、AI 增强页 —— 见 docs/technical.md

## 从源码构建

- Go 1.24+（零外部依赖——纯标准库）
- 运行时可选：RetroArch（默认运行时）+ 库需要的 core；`emucapsule setup`
  会从 libretro 官方 buildbot 只下载用得到的那些

```bash
make build          # → out/emucapsule
make test           # 后端测试
make smoke          # UI 渲染路径冒烟（node）
```

## RetroArch 运行时

RetroArch 是默认运行时——一个主程序 + 库需要的 core，键盘（方向键 + Z/X）开箱即玩：

```bash
brew install --cask retroarch                     # macOS
winget install -e --id Libretro.RetroArch         # Windows
emucapsule setup                                  # 下载库需要的 core
emucapsule doctor                                 # 验收
```

完整指南——各系统安装渠道、BIOS 摆放、独立模拟器、绑定：
[docs/runtime-setup-CN.md](docs/runtime-setup-CN.md) · [English](docs/runtime-setup.md)

## 开始使用

```bash
out/emucapsule scan --recursive ~/games   # 每平台一个目录，元数据在目录里
out/emucapsule setup                      # 下载库需要的 core
out/emucapsule serve                      # 打开 http://127.0.0.1:7373
```

还没有库？先生成一个 mock 的（180 个真实游戏，ROM 占位）：

```bash
make genmock && ./out/genmock -out mocklib
out/emucapsule scan --recursive mocklib
out/emucapsule serve
```

## 命令行

```bash
out/emucapsule scan --recursive ~/games   # 建索引
out/emucapsule list --platform nes        # 按平台过滤
out/emucapsule search zelda               # 搜标题 / 标签 / 开发商
out/emucapsule run "A Link to the Past" --dry   # 预览命令
out/emucapsule run "A Link to the Past"          # 启动
out/emucapsule doctor                     # 检查 RetroArch / cores / 绑定
out/emucapsule bind nes retroarch:nestopia_ue    # 本机运行时绑定
```

## 平台目录需要什么

每平台一个目录。根部一份 `metadata.pegasus.txt` 声明集合、游戏与启动方式；
图片放 `media/`：

```
games/nes/
├── metadata.pegasus.txt     ← 自我声明（集合 + 游戏 + 启动方式）
├── Super Mario Bros. 3.nes  ← ROM（EmuCapsule 绝不改动）
└── media/
    └── super-mario-bros-3/
        ├── box_front.png
        └── screenshot01.png
```

整理一面墙只需要几行——`collection` + `extension` 自动收编全部匹配文件，
标题自动回退为文件名。完整格式参考（含帮你建库的 AI 提示词）在应用内
**指南**弹窗，或 [docs/library-integration-CN.md](docs/library-integration-CN.md)。

## 特性

- **自我声明库**：元数据在游戏旁边，拷目录即拷库；宽容解析——未知字段只警告、
  单个坏文件不拖垮扫描、`x-` 是正式扩展通道
- **零声明媒体**：`media/` 约定自动挂接封面/截图/视频，一个字都不用写
- **运行时无关启动**：平台级启动命令 + `{file.path}` 占位符；本机绑定可按平台覆盖
- **Web UI**：频道制、搜索、收藏、带时长的游玩历史、详情页、运行徽标、双语界面、手柄导航
- **游玩记录**：按 slug 记录每次启动，模拟器退出时回填时长
- **跨平台**：Windows、macOS（Apple Silicon + Intel）、Linux；UI 内嵌——单二进制，运行时无需 Node

## 开发

```bash
make help        # 全部目标
make test        # go test ./...
make smoke       # UI 渲染路径冒烟（node scripts/dom-smoke.js）
make genmock     # 构建 mock 库生成器
make zip-all     # 打包 macOS arm64 + x64
```

架构、设计决策与输入/运行时策略见
[docs/technical.md](docs/technical.md)；格式逆向的深度分析笔记在
[docs/design-notes-CN.md](docs/design-notes-CN.md)（中文）。

## 许可

[MIT](LICENSE)
