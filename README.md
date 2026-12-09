# Magpie Pulse

**English** | [简体中文](README.zh-CN.md)

A lightweight, native desktop quota monitor for **Magpie** — macOS first, with experimental Windows and Linux builds — built with [MyGo](https://github.com/egoist/mygo) and inspired by the floating rail UI of [Pulse](https://github.com/qunqin24/Pulse).

Magpie Pulse docks cleanly along any edge of your screen (or floats anywhere), tracks multi-provider subscription quotas in real time, and supports one-click signed updates straight from GitHub Releases.

<p align="center">
  <img src="docs/images/magpie-pulse-dock-and-card.png" alt="Magpie Pulse Floating Rail and Detail Card" width="460" />
</p>

## Features

- **Pulse-Inspired Floating Rail & Flyout Card**
  - Dock to the **Right / Left / Top / Bottom** screen edge or use **Floating** mode.
  - **Liquid Glass** (default), **Dark**, and **Light** surfaces with adjustable glass transparency, round/flat ends, compact/standard/large sizing, and optional edge auto-collapse.
  - Hover or click any slot to open its detail card with window progress bars (segmented ticks by default, or a continuous capsule), reset countdowns, token/cost breakdown, history sparkline, and Today / 7d / 30d usage totals.
  - **Account Privacy** (on by default) partially masks account names and emails in the detail card, so screenshots and screen sharing stay safe.
  - **Time-segmented bars & pace hint**: segmented bars split by window length (`5 hours` → 5 segments, `7 days` → 7), a marker shows where "now" sits in the reset window, and a one-line hint tells you whether you are under or over an even pace — with spare segments, or the projected time until the quota runs out.
- **Unified Short & Long Cycle Logic**
  - **Outer ring** always represents the **shorter cycle** (e.g., `5 hours`, `24 hours`).
  - **Inner ring** represents the **longer cycle** (e.g., `7 days`).
  - **Detail card** lists short-cycle windows on top and long-cycle windows below.
  - Optional outer **reset clock arc** visualizes elapsed time in the active reset window.
- **Multi-Provider & Pool Support**
  - Supports Antigravity (with optional multi-pool splitting, off by default), Claude, Codex, Gemini Web, Google AI Studio, GitHub Copilot, Kiro, ZCode, and offline/cached account fallback.
  - Per-account visibility switches and custom ring tint presets.
- **Native Settings & System Tray**
  - Native macOS window with centered titlebar pill tabs, live Magpie connection testing (local Magpie or a remote Gateway with an API key), polling interval selector (`15s` / `30s` / `60s` / `5m`), threshold alerts, and menu bar tray controls.
- **Signed Auto-Updates via GitHub Releases**
  - Integrated with MyGo's native updater (`updater/native`) and Ed25519 signature verification.
  - Automatically checks for updates on launch / daily, or manually via **Settings → 检查更新** or the tray menu (**Check for Updates…**), and installs updates directly.

## Screenshots

| General & Updates | Appearance & Panel | Accounts Overview |
| :---: | :---: | :---: |
| ![General Settings](docs/images/magpie-pulse-settings-general.png) | ![Appearance Settings](docs/images/magpie-pulse-settings-appearance.png) | ![Accounts Overview](docs/images/magpie-pulse-settings-accounts.png) |

## Installation

Download the latest package for your platform from [GitHub Releases](https://github.com/jae-jae/magpie-pulse/releases), then make sure **Magpie** is running locally (default endpoint `http://127.0.0.1:3425`, configurable in **Settings → General**) or that you can reach a remote Magpie Gateway (see [Connecting to a remote Magpie Gateway](#connecting-to-a-remote-magpie-gateway)).

### macOS

1. Download the `.dmg` for your architecture:
   - Apple Silicon: `magpie-pulse-<version>-arm64.dmg`
   - Intel Mac: `magpie-pulse-<version>-amd64.dmg`
2. Drag **Magpie Pulse.app** into `/Applications` and launch it.

### Windows (experimental)

1. Download `magpie-pulse-setup-<version>-amd64.exe` (or `-arm64.exe` for ARM devices) and run the installer.
2. The installer is not code-signed yet, so SmartScreen may warn about an unknown publisher: choose **More info → Run anyway**.

### Linux (experimental)

- Debian / Ubuntu: `sudo apt install ./magpie-pulse_<version>_amd64.deb`
- Fedora / openSUSE: `sudo dnf install ./magpie-pulse-<version>-1.x86_64.rpm`
- Any distribution, no root needed (installs to `~/.local` and supports auto-updates):

  ```bash
  curl -fsSL https://github.com/jae-jae/magpie-pulse/releases/latest/download/install.sh | sh
  ```

ARM64 packages (`arm64` / `aarch64`) are published alongside. Windows and Linux builds are produced by CI but have not been extensively tested yet — please report issues.

### Connecting to a remote Magpie Gateway

Magpie Pulse can also read quotas from Magpie running on another machine or behind a reverse proxy:

1. Open **Settings → General** and set the Magpie API URL to the Gateway API address, for example `http://192.168.1.20:3425` or `https://example.com/magpie` (path prefixes are supported).
2. Fill in **Gateway API Key**. It is sent as `Authorization: Bearer <key>`; leave it empty for a local Magpie.
3. Click **Test Connection**.

Use the Gateway API address, not the Magpie Web UI link that contains `?k=` — Magpie Pulse rejects that URL with an explanatory error. When connected to a non-loopback server, local `~/.config/magpie` cache files are not merged in.

## Development

### Prerequisites

- Go `1.27.3+` (`CGO_ENABLED=0` — MyGo compiles pure Go with no cgo)
- macOS for building `.app` / `.dmg` bundles locally

### Common Commands

```bash
# Run all unit, UI, and headless E2E tests
CGO_ENABLED=0 go test -race ./...

# Run MyGo static checks
CGO_ENABLED=0 go tool mygo vet .

# Run in development mode
CGO_ENABLED=0 go tool mygo dev

# Build macOS app & dmg locally
CGO_ENABLED=0 go tool mygo build -platform darwin/arm64
```
