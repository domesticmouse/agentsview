# desktop

## Overview
Desktop packaging subsystem wrapping the Go `agentsview` daemon and embedded Svelte UI inside a native Tauri v2 application (`io.agentsview.desktop`). Coordinates npm build/bundle entrypoints (`[package.json:scripts]` for `prepare-sidecar`, `tauri:dev`, `tauri:build`, and platform bundle scripts), the startup splash UI (`[ui/index.html:window.__setStage]`, `[ui/index.html:window.__setStatus]`, and the `3000ms` first-paint hold inline script whose SHA-256 must match the `'sha256-...'` hash in `app.security.csp` (`script-src`) of `src-tauri/tauri.conf.json` and `holdFirstPaintScriptHash` in `internal/server/server.go`), sidecar/packaging shell helpers, and the Rust Tauri crate.

## Subdirectories & Boundaries
- `scripts`: [./scripts/EGM.md](./scripts/EGM.md) - Shell tooling (`prepare-sidecar.sh`, `run-tauri.sh`, `repair-appimage-diricon.sh`) that builds frontend/Go sidecar binaries, patches and restores `tauri.conf.json` version via `.orig`, pins Windows ARM64 targets, and repairs Linux AppImage icons/updater signatures.
- `src-tauri`: [./src-tauri/EGM.md](./src-tauri/EGM.md) - Rust Tauri crate, compile-time minisign updater key validator (`build.rs`), capability manifests (`default` loopback vs. `claude-auth` remote), and desktop shell managing sidecar lifecycle, `serve --check-data-version` preflight, menus/tray, `agentsview://` deep links, navigation guard, redacted logging, auto-updates, and `claude-auth` fetch bridge.
