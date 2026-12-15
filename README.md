<div align="center">

# Keyvibes

<strong>A lightweight, low-latency mechanical keyboard and mouse sound simulator built with Go and MyGo.</strong>

  <p>
    <a href="https://github.com/YoruAkio/Keyvibes/releases/latest">
      <img src="https://img.shields.io/github/v/release/YoruAkio/Keyvibes?color=6366f1&logo=github&label=Release" alt="Latest Release" />
    </a>
    <a href="https://github.com/YoruAkio/Keyvibes/actions/workflows/release.yml">
      <img src="https://github.com/YoruAkio/Keyvibes/actions/workflows/release.yml/badge.svg" alt="Release CI" />
    </a>
    <a href="https://github.com/YoruAkio/Keyvibes/blob/main/LICENSE">
      <img src="https://img.shields.io/github/license/YoruAkio/Keyvibes?color=10b981" alt="License" />
    </a>
  </p>

  <p>
    <a href="#installation">Installation</a> •
    <a href="#key-features">Key Features</a> •
    <a href="#development">Development</a> •
    <a href="#acknowledgments--credits">Credits</a>
  </p>

</div>

---

## Installation

### Linux

```bash
curl -fsSL https://github.com/YoruAkio/Keyvibes/releases/latest/download/install.sh | sh
```

> Global key and mouse capture on Linux reads `/dev/input/event*`. Make sure your user belongs to the `input` group (`sudo usermod -aG input $USER`, then log out and back in).

### Windows (PowerShell)

```powershell
irm https://github.com/YoruAkio/Keyvibes/releases/latest/download/install.ps1 | iex
```

### macOS

Download the `.dmg` manually from the [latest release](https://github.com/YoruAkio/Keyvibes/releases/latest) and drag **Keyvibes** into your Applications folder.

> Global key and mouse capture on macOS requires Input Monitoring permission. Enable **Keyvibes** in System Settings → Privacy & Security → Input Monitoring, then restart the app.

---

## Key Features

- **Low-Latency Pre-Sliced Audio Engine**:
  - Decodes WAV, OGG Vorbis, and MP3 assets into 44.1kHz 16-bit stereo PCM and caches sliced key samples in memory when a pack loads.
  - Uses explicit `oto/v3` low-latency buffers (`15ms` on Linux/Windows, `25ms` on macOS) and per-player `SetVolume` scaling for fast, polyphonic playback.
- **Separate Keyboard & Mouse Soundpacks**:
  - Independent pack selectors, volume sliders, mute switches, and randomizers for keyboard typing and mouse clicks.
  - Ships with bundled **Keyvibes Default Mechanical** and **Keyvibes Default Mouse** packs seeded into your user data folder on first launch.
  - Optional **Volume Boost (300%)** for quiet soundpacks.
- **Mechvibes V1 & Mechvibes-DX V2 Compatibility**:
  - Loads single-file and multi-file V1 configs as well as V2 multi-variation timing configs, with bidirectional W3C key name and numeric keycode resolution.
  - Supports raw folder packs plus `.zip` and `.mvs` archives via file picker, folder picker, or window-wide drag-and-drop, automatically routing keyboard and mouse packs into dedicated folders.
- **Global Input & System Tray Controls**:
  - Cross-platform global listeners: Linux `evdev`, Windows low-level keyboard/mouse hooks, and macOS `CGEventTap`, with 35ms deduplication, auto-repeat suppression, and touchpad gesture filtering.
  - Global `Ctrl+Alt+M` shortcut to toggle mute from any application.
  - Close-to-tray behavior with tray controls for show/hide, mute toggle, and checking for updates.
  - **Start at Login** toggle backed by XDG autostart on Linux, the user Run key on Windows, and login items on macOS.
- **Signed Automatic Updates**:
  - Built-in MyGo updater with Ed25519 signature verification, delta patching, and configurable background update checks in Settings.
- **Pure Go Core**:
  - Backend compiles with `CGO_ENABLED=0` and pairs a compact Go audio/input runtime with a React 19 and Tailwind CSS v4 interface.

---

## Development

Built with [MyGo](https://github.com/egoist/mygo), pure Go (`CGO_ENABLED=0`), React 19, and Tailwind CSS v4.

### Requirements

- [Bun](https://bun.sh) 1.2+
- [Go](https://go.dev) 1.27+
- WebKitGTK 4.1 & GTK 3 dev libraries (Linux only: `libwebkit2gtk-4.1-dev libgtk-3-dev`)

### Getting Started

1. **Install dependencies and sync Go modules**:

   ```bash
   bun install
   go mod tidy
   ```

2. **Run full desktop app with hot reload**:

   ```bash
   bun run dev
   ```

3. **Or run the Vite web frontend only (`http://localhost:5173`)**:

   ```bash
   bun run dev:web
   ```

4. **Regenerate TypeScript bindings after modifying Go services**:

   ```bash
   bun run generate
   ```

### Tests, Versioning, and Builds

```bash
# run go tests without cgo
CGO_ENABLED=0 go test ./...

# build frontend bundle into dist
bun run build:web

# build production desktop binary and update manifest
bun run build

# bump version (patch or minor) and scaffold CHANGELOG.md entry
bun run bump-version patch
```

---

## Acknowledgments & Credits

Keyvibes builds on soundpack conventions and open-source libraries from these projects:

- **[hainguyents13/mechvibes](https://github.com/hainguyents13/mechvibes)**: The original mechanical keyboard sound simulator and V1 soundpack format.
- **[hainguyents13/mechvibes-dx](https://github.com/hainguyents13/mechvibes-dx)**: Next-generation Rust/Dioxus rewrite that introduced the V2 soundpack format and key fallback conventions.
- **[MyGo](https://github.com/egoist/mygo)**: Pure Go desktop application framework and Ed25519-signed auto-updater.
- **[ebitengine/oto](https://github.com/ebitengine/oto)**: Cross-platform low-latency Go audio playback library.
- **[hajimehoshi/go-mp3](https://github.com/hajimehoshi/go-mp3)** & **[jfreymuth/oggvorbis](https://github.com/jfreymuth/oggvorbis)**: Pure Go MP3 and OGG Vorbis decoders.
