# 约定式媒体目录（零声明的资产路径）

除了在 metadata 里写 `assets.*:` 显式声明，Pegasus 还有一条**完全不用声明**的资产路径：
按目录约定放置文件，由 `MediaProvider` 自动扫描挂接（`src/backend/providers/pegasus_media/MediaProvider.cpp`）。
这是"声明越少越好，约定兜底"思想的体现。

## 目录布局

```
games/                          ← 在 Pegasus 设置里添加的「游戏目录」
├── metadata.pegasus.txt        ← （可选）文本元数据
├── stardust_tale.pck           ← 游戏文件
├── media/                      ← 约定式资产目录（也可叫 .media/）
│   ├── stardust_tale/          ← 匹配键①: 游戏文件名去掉扩展名
│   │   ├── box_front.png       ← 文件名 = 资产类型（见别名表）
│   │   ├── screenshot01.png    ← 截图可编号，自动识别为多张
│   │   ├── screenshot02.png
│   │   └── video.mp4
│   ├── 星尘物语/                ← 匹配键②: 游戏标题（中文标题同样有效）
│   │   └── logo.png
│   └── ...
└── subdir/
    └── deep_game.pck           ← 子目录里的游戏也能被 media 找到（匹配键③）
```

## 匹配键（MediaProvider.cpp `create_lookup_map`）

media/ 下的子目录名会依次尝试与以下三个键比对，命中即挂接：

| 优先级 | 匹配键 | 说明 |
|---|---|---|
| 1 | `<游戏文件路径去扩展名>` | 同目录、同名的文件最优先 |
| 2 | `<游戏文件所在目录>/<游戏标题>` | 按游戏标题匹配 |
| 3 | `<游戏目录根>/<游戏标题>` | 专为"子目录中的游戏"设计，最后加入、优先级最低 |

## 文件名 = 资产类型（常见别名，完整表见 docs/library-integration.md）

| 写法 | 资产 |
|---|---|
| `box_front` / `boxfront` / `boxart2d` | 封面（正面） |
| `logo` / `wheel` | 标志 |
| `screenshot` / `screenshot01`… | 截图（前缀匹配，可多张） |
| `video` | 预览视频 |
| `background` | 背景 |
| `titlescreen` | 标题画面 |
| `music` | 主题曲 |

## 扩展名白名单

| 类型 | 允许的扩展名 |
|---|---|
| 图片 | png, jpg, webp, apng |
| 视频 | webm, mp4, avi |
| 音频 | mp3, ogg, wav |

## 与显式声明的关系

`assets.*:` 显式声明的 URI 和约定式发现的文件都会进入同一个游戏资产列表（按类型分组、追加），
两者可共存；同一类型有多张时（如多张截图），由主题决定如何展示。
