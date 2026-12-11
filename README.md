<p align="center">
  <img src="resources/icon.png" width="128" height="128" alt="Lark Icon" />
</p>

<h1 align="center">Lark</h1>

<p align="center">
  一款安静、低占用、纯粹的本地音乐播放器，基于 Go 与 <a href="https://github.com/egoist/mygo">MyGo</a> 构建。
</p>

<p align="center">
  <code>macOS 13.0+</code> · <code>Go 1.27+</code> · <code>GOMEMLIMIT ≤ 96MiB</code>
</p>

<p align="center">
  <a href="#-安装与使用">安装与使用</a> ·
  <a href="#-核心特性">核心特性</a> ·
  <a href="#-快捷键">快捷键</a> ·
  <a href="#-开发与维护">开发与维护</a>
</p>

---

## ✨ 核心特性

- **双形态窗口 + 状态栏常驻**
  - **完整主窗口**：多文件夹曲库管理、即时搜索、我的最爱、跨文件夹自定义歌单（如白噪音、睡前、夜跑），以及封面与同步歌词视图。
  - **迷你小窗（兼状态栏下拉）**：参考 Apple Music MiniPlayer 的三行式超紧凑设计（`316 × 132`），支持多屏光标定位、图钉固定桌面悬浮，以及可折叠的音量、同步歌词与待播清单抽屉。
  - **原生系统集成**：支持切换仅状态栏驻留（隐藏 Dock 图标），深度联动 macOS Now Playing 与系统媒体键。
- **原生低占用音频引擎**
  - macOS 优先调用原生 `AVFoundation`（`AVAudioPlayer` / CoreAudio 硬件解码）播放 `MP3`、`FLAC`、`M4A`、`AAC`、`WAV`、`ALAC`，对 `OGG` 等格式自动回退纯 Go 解码。
  - 仅按整秒与歌词切换行刷新界面，隐藏或暂停时定时器完全休眠并主动释放内存（默认 `GOMEMLIMIT=96MiB`）。
- **多文件夹曲库与歌词封面**
  - 支持同时管理多个本地音乐目录，自由组建跨文件夹播放列表并本地持久化。
  - 自动读取音频内嵌封面、同目录封面图，以及 `.lrc` 与内嵌同步歌词，点击歌词即可跳转进度。
- **午夜蓝 × 暖橘视觉体系**
  - 默认采用与图标一致的午夜蓝深色主题，侧边栏底部支持一键切换深色 / 浅色 / 跟随系统外观。

## 📦 安装与使用

### 直接下载

前往本仓库的 **Releases** 页面下载最新的 `lark-x.y.z-arm64.dmg`，拖入 `Applications` 即可使用。

### 从源码安装

```bash
make install
```

## ⌨️ 快捷键

| 快捷键 | 功能 |
| :---: | :--- |
| `⌘⇧M` | 完整主窗口 ↔ 迷你小窗双向切换 |
| `Space` | 播放 / 暂停 |
| `⌘→` / `⌘←` | 下一首 / 上一首 |
| `⌘↑` / `⌘↓` | 音量 `+10%` / `-10%` |
| `⌘L` | 切换歌词视图（小窗中展开 / 收起歌词） |
| `⌘U` | 小窗展开 / 收起待播清单与歌单 |
| `⌘F` | 主窗口聚焦搜索 |
| `Esc` | 关闭歌词 / 收起小窗抽屉或隐藏小窗 |

## 🛠️ 开发与维护

项目内置 `Makefile` 统一管理日常开发、图标替换与发版流程（运行 `make` 可查看全部命令）：

| 命令 | 说明 |
| :--- | :--- |
| `make dev` | 开发模式直接运行（`go run .`） |
| `make build` | 使用 MyGo 打包 `.app` 与 `.dmg` |
| `make install` | 打包并安装到 `/Applications/Lark.app` |
| `make check` | 提交前执行 `go vet` 与 `go test ./...` |
| `make version [v=x.y.z]` | 查看当前版本号或更新 `mygo.config.ts` 版本 |
| `make icon SRC=icon.jpeg` | 自动转为 `1024×1024` PNG 并生成 macOS `.icns` 图标 |
| `make release v=x.y.z` | 更新版本号、检查、打包 `.dmg`、打 tag、自动生成 commit 日志并发布 GitHub Release |
| `make publish [v=x.y.z]` | 将本地已打 tag 的版本推送并发布到 GitHub Release |

## 📁 项目结构

```text
lark/
├── main.go                    # 应用入口
├── mygo.config.ts             # MyGo 打包配置与版本号
├── Makefile                   # 开发、打包、图标与发版命令
├── resources/
│   ├── icon.png               # 1024×1024 原始图标
│   └── icon.icns              # macOS 多分辨率圆角应用图标
├── scripts/
│   ├── make-icns.sh           # 生成无白边 macOS .icns 图标脚本
│   └── release.sh             # 自动生成更新日志并发布 GitHub Release
└── internal/
    ├── app/                   # 主窗口、迷你小窗、状态栏、主题色与偏好设置
    ├── local/                 # 多文件夹本地扫描、曲库与跨文件夹歌单持久化
    ├── lyrics/                # .lrc 与内嵌歌词解析
    ├── music/                 # 曲目 / 歌单数据结构与元数据读取
    └── player/                # macOS 原生 AVAudioPlayer 引擎与纯 Go 解码兜底
```
