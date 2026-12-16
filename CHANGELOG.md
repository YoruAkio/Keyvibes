# Changelog

All notable changes to Keyvibes will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.7.0] - 2026-12-16

### Changed

- Rebuilt the interface with MyGo's native UI toolkit, removing the React/Vite frontend, Bun tooling, and webview dependency.
- Moved the interface into components under `src/ui` while preserving soundpack selection, imports, drag-and-drop, settings, tray controls, and updates.
- Switched the update window to native UI and dropped WebKitGTK from Linux packages.
- Replaced the TypeScript version bump script with a Go utility.

## [0.6.0] - 2026-12-16

### Added

- Cross-platform global input capture: Linux `evdev`, Windows low-level keyboard/mouse hooks, and macOS `CGEventTap` with 35 ms deduplication and auto-repeat suppression.
- Start at Login setting backed by XDG autostart on Linux, the user Run key on Windows, and login items on macOS.

### Changed

- Split the input listener into platform-specific implementations with shared keycode mappings for Windows virtual keys and macOS virtual keycodes.
- Input listener startup errors are now logged instead of silently ignored, including missing macOS Input Monitoring permission.
- Documented the macOS Input Monitoring requirement in the README.

## [0.5.4] - 2026-12-12

### Changed

- Capitalized the application display name (`Name=Keyvibes`) in `mygo.config.ts` so Linux launchers list **Keyvibes** instead of `keyvibes`.
- Simplified the Settings Updates card descriptions to plain user-facing text.

## [0.5.3] - 2026-12-12

### Changed

- Cropped excess transparent padding around `resources/icon.png` and centered the keycap at 472x472 within the 512x512 canvas so it displays larger in Waybar, launchers, and the window header.
- Increased the title bar icon size in the UI header from 16px (`w-4 h-4`) to 20px (`w-5 h-5`).

## [0.5.2] - 2026-12-12

### Changed

- Replaced `resources/icon.png` with the resized 512x512 Keyvibes icon and embedded it directly into the binary.

### Fixed

- Fixed missing Waybar tray and taskbar icons on Wayland by setting `g_set_prgname("keyvibes")` and loading the embedded icon for both the window and system tray.
- Fixed tray **Quit** being blocked by Close to Tray, and ensured the tray indicator and input listener clean up on exit.

## [0.5.1] - 2026-12-12

### Fixed

- Synced persisted keyboard and mouse mute flags to the audio engine on startup so muted channels stay silent after restarting.
- Preserved saved `0%` keyboard and mouse volumes across restarts and skipped spawning players when volume is zero.

## [0.5.0] - 2026-12-12

### Added

- Automatic OTA updates and delta patching powered by the MyGo updater plugin (`v0.7.4`).
- `UpdateService` backend bindings (`checkForUpdates`, `availableVersion`, `automaticChecks`, `setAutomaticChecks`) and a system tray menu update trigger.
- Updates card in the Settings tab with a manual **Check for Updates** button and an **Automatic Update Checks** toggle.
- GitHub Actions release workflow (`.github/workflows/release.yml`) for signed macOS, Windows, and Linux builds.
- Version bump script (`scripts/bump-version.ts`) and `CHANGELOG.md`.

## [0.4.1] - 2026-12-12

### Changed

- Configured explicit low-latency `oto/v3` audio buffer sizes (`15ms` on Linux and Windows, `25ms` on macOS) instead of the 50ms-139ms driver defaults.
- Switched playback to `oto.Player.SetVolume` to eliminate per-keypress PCM slice allocations.
- Set the PulseAudio/PipeWire client application name to `Keyvibes`.

## [0.4.0] - 2026-10-30

### Added

- Global `Ctrl+Alt+M` mute shortcut captured across applications.

### Changed

- Refreshed the application icon.

### Fixed

- Fixed thread safety during concurrent application state updates.

## [0.3.2] - 2026-10-30

### Added

- Platform-specific application data directory resolution (`~/.local/share/keyvibes` on Linux, Application Support on macOS, `%APPDATA%\keyvibes` on Windows).
- Dedicated `soundpacks` and `mousepacks` folders with automatic first-run seeding of bundled packs.

### Changed

- Renamed default bundled packs to `Keyvibes Default Mechanical` and `Keyvibes Default Mouse`.

## [0.3.1] - 2026-10-30

### Added

- Soundpack reload backend method and refresh button in the Sound Pack tab.
- Bundled default mouse click soundpack.

### Changed

- Added category icons to Sound Pack sub-tabs.

## [0.3.0] - 2026-10-29

### Added

- Separate keyboard and mouse soundpack type detection and independent active selection.
- Multi-pack `.zip` and `.mvs` archive extraction with automatic routing by pack type.

### Changed

- Exposed pack type and active selection state in `AppStateDTO` and separated keyboard and mouse selectors in the UI.

## [0.2.1] - 2026-10-29

### Added

- Soundpack deletion and native file explorer folder opening from the Sound Pack tab.
- Bidirectional W3C key name and Mechvibes V1 numeric keycode resolution with fallback playback.

### Changed

- Added soundpack deduplication and integrity checks during archive and folder imports.

## [0.2.0] - 2026-10-29

### Added

- Go audio engine using `oto/v3` with WAV, OGG, and MP3 decoding and pre-sliced in-memory PCM caching.
- Global Linux `evdev` input listener with auto-repeat suppression and event deduplication.
- Mechvibes V1 and Mechvibes-DX V2 soundpack parser, discovery, and drag-and-drop/dialog import.
- Three-tab React 19 interface with volume sliders, 300% volume boost, mute toggles, dark/light mode, system tray behavior, and `settings.json` persistence.

## [0.1.0] - 2026-10-29

### Added

- Initial Keyvibes desktop application scaffold with Go, MyGo, Vite, React, and Tailwind CSS.
