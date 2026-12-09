# Magpie Pulse

[English](README.md) | **简体中文**

一款轻量的原生桌面额度监控工具，为 **Magpie** 打造（以 macOS 为主，Windows 与 Linux 版本为实验性支持），基于 [MyGo](https://github.com/egoist/mygo) 构建，悬浮侧栏的设计灵感来自 [Pulse](https://github.com/qunqin24/Pulse)。

Magpie Pulse 可以停靠在屏幕任意一边（也可以自由悬浮），实时追踪多家服务商的订阅额度，并支持从 GitHub Releases 一键安装带签名的更新。

<p align="center">
  <img src="docs/images/magpie-pulse-dock-and-card.png" alt="Magpie Pulse 悬浮侧栏与详情卡片" width="460" />
</p>

## 功能特性

- **Pulse 风格的悬浮侧栏与弹出卡片**
  - 可停靠在屏幕 **右 / 左 / 上 / 下** 边缘，或使用 **悬浮** 模式。
  - 提供 **液态玻璃**（默认）、**深色** 和 **浅色** 三种外观，可调节玻璃透明度、圆角/平直端点、紧凑/标准/大号尺寸，并支持贴边自动收起。
  - 悬停或点击任一槽位即可打开详情卡片，包括各窗口进度条（默认分段，也可切换为连续胶囊）、重置倒计时、Token/费用明细、历史趋势图，以及今日 / 7 天 / 30 天用量汇总。
  - **账号隐私保护**（默认开启）：在详情卡片中对账号名称和邮箱进行部分打码，截图和共享屏幕更安心。
  - **按时间分段的进度条与节奏提示**：分段进度条按窗口时长切分（`5 小时` → 5 段，`7 天` → 7 段），竖线标出“现在”在重置周期中的位置，并用一句话提示你比匀速用多了还是用少了：用少了显示余量约几段，用多了显示按当前速度预计多久用尽。
- **统一的短周期 / 长周期逻辑**
  - **外环** 始终表示 **较短周期**（如 `5 小时`、`24 小时`）。
  - **内环** 表示 **较长周期**（如 `7 天`）。
  - **详情卡片** 中短周期窗口在上，长周期窗口在下。
  - 可选的外圈 **重置时钟弧** 显示当前重置周期已经过去的时间。
- **多服务商与额度池支持**
  - 支持 Antigravity（可选按额度池拆分，默认关闭）、Claude、Codex、Gemini Web、Google AI Studio、GitHub Copilot、Kiro、ZCode，以及离线/缓存账号兜底。
  - 支持按账号开关显示，并可自定义圆环配色。
- **原生设置窗口与菜单栏托盘**
  - macOS 原生窗口，标题栏居中药丸式标签页；支持实时测试 Magpie 连接（本机 Magpie 或填写 API Key 的远程 Gateway）、选择轮询间隔（`15s` / `30s` / `60s` / `5m`）、阈值提醒，以及菜单栏托盘控制。
- **通过 GitHub Releases 签名自动更新**
  - 集成 MyGo 原生更新器（`updater/native`）与 Ed25519 签名校验。
  - 启动时及每天自动检查更新，也可在 **设置 → 检查更新** 或托盘菜单（**检查更新…**）中手动检查，并直接安装。

## 截图

| 通用与更新 | 外观与面板 | 账号概览 |
| :---: | :---: | :---: |
| ![通用设置](docs/images/magpie-pulse-settings-general.png) | ![外观设置](docs/images/magpie-pulse-settings-appearance.png) | ![账号概览](docs/images/magpie-pulse-settings-accounts.png) |

## 安装

从 [GitHub Releases](https://github.com/jae-jae/magpie-pulse/releases) 下载对应平台的最新安装包，并确保本机已运行 **Magpie**（默认地址 `http://127.0.0.1:3425`，可在 **设置 → 通用与连接** 中修改），或可以访问远程 Magpie Gateway（见 [连接远程 Magpie Gateway](#连接远程-magpie-gateway)）。

### macOS

1. 下载对应架构的 `.dmg`：
   - Apple Silicon：`magpie-pulse-<version>-arm64.dmg`
   - Intel Mac：`magpie-pulse-<version>-amd64.dmg`
2. 将 **Magpie Pulse.app** 拖入 `/Applications` 并启动。

### Windows（实验性）

1. 下载 `magpie-pulse-setup-<version>-amd64.exe`（ARM 设备选 `-arm64.exe`）并运行安装程序。
2. 安装程序暂未进行代码签名，SmartScreen 可能提示“未知发布者”，点击 **更多信息 → 仍要运行** 即可。

### Linux（实验性）

- Debian / Ubuntu：`sudo apt install ./magpie-pulse_<version>_amd64.deb`
- Fedora / openSUSE：`sudo dnf install ./magpie-pulse-<version>-1.x86_64.rpm`
- 任意发行版，无需 root（安装到 `~/.local`，支持自动更新）：

  ```bash
  curl -fsSL https://github.com/jae-jae/magpie-pulse/releases/latest/download/install.sh | sh
  ```

同时提供 ARM64（`arm64` / `aarch64`）安装包。Windows 与 Linux 版本由 CI 自动构建，尚未经过充分测试，遇到问题欢迎反馈。

### 连接远程 Magpie Gateway

Magpie Pulse 也可以读取运行在其他电脑或反向代理后的 Magpie：

1. 打开 **设置 → 通用与连接**，将 Magpie API 地址设为 Gateway API 地址，例如 `http://192.168.1.20:3425` 或 `https://example.com/magpie`（支持路径前缀）。
2. 填写 **Gateway API Key**。密钥会以 `Authorization: Bearer <key>` 请求头发送；连接本机 Magpie 时可留空。
3. 点击 **测试连接**。

请填写 Gateway API 地址，不要粘贴带 `?k=` 的 Magpie Web UI 链接，否则应用会提示错误并说明原因。连接非本机服务时，不会合并本机 `~/.config/magpie` 下的缓存文件。

## 开发

### 环境要求

- Go `1.27.3+`（`CGO_ENABLED=0`，MyGo 以纯 Go 编译，不依赖 cgo）
- 本地构建 `.app` / `.dmg` 需要 macOS

### 常用命令

```bash
# 运行全部单元测试、UI 测试与无头 E2E 测试
CGO_ENABLED=0 go test -race ./...

# 运行 MyGo 静态检查
CGO_ENABLED=0 go tool mygo vet .

# 以开发模式运行
CGO_ENABLED=0 go tool mygo dev

# 本地构建 macOS 应用与 dmg
CGO_ENABLED=0 go tool mygo build -platform darwin/arm64
```
