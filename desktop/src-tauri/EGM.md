# desktop/src-tauri

## Overview
Cargo crate (`agentsview-desktop` / `agentsview_desktop_lib`), Tauri v2 bundle configuration, capability permissions, and build-time verification for the AgentsView desktop application. Wraps the Rust implementation in `./src` with compile-time updater public key verification (`build.rs`), CSP/window/bundle settings (`tauri.conf.json`), macOS hardened runtime entitlements (`Entitlements.plist`), and scoped IPC capability policies (`capabilities/`).

## Interface
- `[Cargo.toml:package]` Crate manifest (`name = "agentsview-desktop"`, `version = "0.1.0"`, `edition = "2021"`, `tauri = "2.12.5"`, `tauri-plugin-updater = "2.14.1"`), including macOS `image-png`/`tray-icon` and Windows `tray-icon`/`zip`/`flate2` features.
- `[build.rs:main]`, `[build.rs:check_updater_pubkey]` Compile-time build script registering `tauri_build::AppManifest` commands (`claude_auth_connect`, `claude_auth_fetch`, `claude_auth_close`, `claude_auth_fetch_result`) and validating `plugins.updater.pubkey` via `src/updater_key.rs`.
- `[tauri.conf.json:productName]`, `[tauri.conf.json:app]`, `[tauri.conf.json:bundle]`, `[tauri.conf.json:plugins]` Tauri v2 configuration defining `io.agentsview.desktop`, `frontendDist: "../ui"`, `main` window (`1440x900`, min `1024x700`, `zoomHotkeysEnabled: false`), strict CSP with pinned inline script hash, `externalBin: ["binaries/agentsview"]`, `createUpdaterArtifacts: "v1Compatible"`, `deep-link` scheme `"agentsview"`, and GitHub updater endpoint/pubkey.
- `[Entitlements.plist:com.apple.security.cs.allow-jit]`, `[Entitlements.plist:com.apple.security.cs.allow-unsigned-executable-memory]` macOS hardened runtime entitlements enabling WebKit JavaScriptCore JIT execution.
- `[capabilities/default.json:default]`, `[capabilities/claude-auth.json:claude-auth]` Window-scoped Tauri capability manifests (`main` on loopback URLs with `claude-auth-{connect,fetch,close}` + zoom/core; `claude-auth` on `https://claude.ai/*` with `local: false` and `allow-claude-auth-fetch-result`).
- `src`: [`./src/EGM.md`](./src/EGM.md) — Core Rust desktop shell (`main.rs`, `lib.rs`, `updater_key.rs`) implementing sidecar lifecycle, menus/tray, deep links, navigation guard, logging, updater, and Claude.ai browser fetch bridge.

## Invariants
- `[build.rs:check_updater_pubkey]`, `[tauri.conf.json:plugins]` Build fails (`panic!`) unless `plugins.updater.pubkey` (after merging optional `TAURI_CONFIG`) decodes as a valid base64 UTF-8 minisign public key; `build.rs` tracks `tauri.conf.json` and `TAURI_CONFIG` via `cargo:rerun-if-*`.
- `[tauri.conf.json:app]` `app.security.csp` (`script-src`) pins the exact SHA-256 hash (`'sha256-Eym3PxQdYuGzQsfi2PA2bxFhXVJD9GuQ/Ig3m6m3of8='`) of the inline first-paint script in `../ui/index.html` and enforces `object-src 'none'; base-uri 'none'; frame-ancestors 'none'`.
- `[capabilities/default.json:default]`, `[capabilities/claude-auth.json:claude-auth]` IPC permissions remain strictly partitioned between the local loopback `main` window and the remote `https://claude.ai/*` `claude-auth` window (`local: false`).

## Side Effects
- `[build.rs:main]`, `[build.rs:check_updater_pubkey]` Reads `tauri.conf.json` and `TAURI_CONFIG` during Cargo compilation, emits `cargo:rerun-if-*` directives to stdout, and generates Tauri build metadata/permission artifacts.

## Verification
- Run: `cargo test --manifest-path desktop/src-tauri/Cargo.toml`
