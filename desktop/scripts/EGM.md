# desktop/scripts

## Overview

Build, packaging, and launcher shell scripts supporting the Tauri desktop app:
compiling and staging the embedded Go sidecar binary, pinning Windows ARM64
build targets while restoring temporary version patches, and repairing Linux
AppImage `.DirIcon` and updater signature artifacts.

## Interface

- `[prepare-sidecar.sh:main]` Builds `frontend/` (unless
  `AGENTSVIEW_FRONTEND_PREBUILT=true`), embeds `frontend/dist` into
  `internal/web/dist`, restores pricing snapshots, compiles `./cmd/agentsview`
  with `-tags fts5`, patches `desktop/src-tauri/tauri.conf.json` version when
  semver-convertible, and stages
  `desktop/src-tauri/binaries/agentsview-<triple>[.exe]`. When executed
  directly (`BASH_SOURCE[0] == $0`), sources
  `../../scripts/lib/go-toolchain.sh` (running `agentsview_use_go_toolchain`)
  before calling `main`.
    - Functions: `[prepare-sidecar.sh:detect_host_triple]`,
      `[prepare-sidecar.sh:resolve_target_triple]`,
      `[prepare-sidecar.sh:map_go_target]`,
      `[prepare-sidecar.sh:resolve_version]`,
      `[prepare-sidecar.sh:version_to_semver]`,
      `[prepare-sidecar.sh:patch_tauri_version]`,
      `[prepare-sidecar.sh:restore_pricing_snapshot]`,
      `[prepare-sidecar.sh:install_frontend_deps]`,
      `[prepare-sidecar.sh:prepare_frontend]`.
    - Env vars: `TAURI_ENV_TARGET_TRIPLE`, `CARGO_BUILD_TARGET`,
      `AGENTSVIEW_VERSION`, `DOWNLOAD_RETRY`, `AGENTSVIEW_FRONTEND_PREBUILT`,
      `AGENTSVIEW_SIDECAR_TRIMPATH`, `AGENTSVIEW_GOROOT_BIN` (read/exported via
      `scripts/lib/go-toolchain.sh` on direct execution).
- `[repair-appimage-diricon.sh:repair_one]` CLI accepting one or more
  `<appimage>` paths; extracts SquashFS payload, copies `AgentsView.png` over
  `.DirIcon`, repacks the AppImage, and refreshes/re-signs `<appimage>.tar.gz`
  and `.sig` when present.
    - Functions: `[repair-appimage-diricon.sh:require_cmd]`,
      `[repair-appimage-diricon.sh:normalize_signature_file]`,
      `[repair-appimage-diricon.sh:find_squashfs_offset]`,
      `[repair-appimage-diricon.sh:refresh_updater_archive]`.
    - Env vars: `TAURI_SIGNING_PRIVATE_KEY`, `TAURI_SIGNING_PRIVATE_KEY_PATH`.
- `[run-tauri.sh:cleanup]` Wraps `tauri "$@"` to restore
  `desktop/src-tauri/tauri.conf.json` from `.orig` on exit and auto-inject
  `--target <triple>` on `build` runs without `--target`/`--target=*`
  (resolved from `TAURI_ENV_TARGET_TRIPLE`, `CARGO_BUILD_TARGET`, or
  `aarch64-pc-windows-msvc` host fallback).
    - Functions: `[run-tauri.sh:detect_host_triple]`,
      `[run-tauri.sh:resolve_build_target_arg]`,
      `[run-tauri.sh:has_explicit_target]`.
    - Env vars: reads `TAURI_ENV_TARGET_TRIPLE`, `CARGO_BUILD_TARGET` (and exports
      `TAURI_ENV_TARGET_TRIPLE` when auto-injecting).

## Invariants

- `[prepare-sidecar.sh:set]`, `[repair-appimage-diricon.sh:set]`,
  `[run-tauri.sh:set]` All three scripts run under `set -euo pipefail`.
- `[prepare-sidecar.sh:map_go_target]`,
  `[prepare-sidecar.sh:version_to_semver]`,
  `[prepare-sidecar.sh:patch_tauri_version]` Accepts only the 7 mapped Rust
  target triples (`aarch64-apple-darwin`, `x86_64-apple-darwin`,
  `x86_64-pc-windows-msvc`, `x86_64-pc-windows-gnu`,
  `aarch64-pc-windows-msvc`, `x86_64-unknown-linux-gnu`,
  `aarch64-unknown-linux-gnu`), rejects malformed numeric version tags, and
  creates `tauri.conf.json.orig` only if absent so repeated runs preserve the
  original version.
- `[repair-appimage-diricon.sh:find_squashfs_offset]`,
  `[repair-appimage-diricon.sh:normalize_signature_file]`,
  `[repair-appimage-diricon.sh:refresh_updater_archive]` Validates
  `unsquashfs -s -o` offset and root `AgentsView.png`, enforces valid base64
  signature length divisible by 4, and fails if an existing `.tar.gz.sig`
  cannot be re-signed because signing key env vars are absent.
- `[run-tauri.sh:resolve_build_target_arg]`,
  `[run-tauri.sh:has_explicit_target]` Injects `--target <triple>` (and
  exports `TAURI_ENV_TARGET_TRIPLE`) only for `build` subcommands when
  `--target`/`--target=*` is absent, resolving `<triple>` from
  `TAURI_ENV_TARGET_TRIPLE`, then `CARGO_BUILD_TARGET`, and falling back to
  `aarch64-pc-windows-msvc` only when the host triple is
  `aarch64-pc-windows-msvc`.

## Side Effects

- `[prepare-sidecar.sh:prepare_frontend]`,
  `[prepare-sidecar.sh:patch_tauri_version]`, `[prepare-sidecar.sh:main]` When
  executed directly (`BASH_SOURCE[0] == $0`), sources
  `scripts/lib/go-toolchain.sh` (`agentsview_use_go_toolchain`),
  reading/exporting `AGENTSVIEW_GOROOT_BIN` and prepending `$GOROOT/bin` to
  `PATH` before `main`; runs `npm ci`/`npm run build`, deletes and replaces
  `internal/web/dist`, runs
  `go run ./internal/pricing/cmd/litellm-snapshot -restore` and
  `go build -tags fts5 ./cmd/agentsview`, rewrites
  `desktop/src-tauri/tauri.conf.json` (saving `.orig`), and writes
  `desktop/src-tauri/binaries/agentsview-<triple>[.exe]`.
- `[repair-appimage-diricon.sh:repair_one]`,
  `[repair-appimage-diricon.sh:refresh_updater_archive]` Unpacks/repacks
  AppImage SquashFS trees via `unsquashfs`/`mksquashfs`, overwrites
  `<appimage>`, and when applicable rewrites `<appimage>.tar.gz` and invokes
  `npx tauri signer sign` to overwrite `.sig`.
- `[run-tauri.sh:cleanup]` Executes `tauri`, exports `TAURI_ENV_TARGET_TRIPLE`
  when auto-targeting, and restores `tauri.conf.json` from
  `tauri.conf.json.orig` on `EXIT`/`INT`/`TERM`.

## Verification

- Run: `go test -tags fts5 . -run TestPrepareSidecar`
- Run: `bash desktop/scripts/test-prepare-sidecar.sh`
- Run: `bash desktop/scripts/test-repair-appimage-diricon.sh`
