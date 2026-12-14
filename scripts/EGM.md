# scripts

## Overview

Operational build, release-installation, docs-validation/deployment,
test-harness, and developer-tooling scripts for AgentsView across POSIX shells,
Python, and PowerShell, plus specialized subpackages for shared shell helpers,
live memory E2E verification, and QwenPaw fixture generation.

## Interface

- Build, packaging & dev scripts:
    - `[build-simple-fts.sh:output_dir]`, `[build-simple-fts.sh:cleanup]` Builds
      pinned `wangfenjin/simple` + `cppjieba` SQLite FTS extension via CMake
      into `$1` (default `dist/agentsview-simple`) with dictionaries, licenses,
      and `VERSIONS`.
    - `[build_wheels.py:main]`, `[build_wheels.py:build_all_wheels]`,
      `[build_wheels.py:build_wheel]`, `[build_wheels.py:extract_binary]`,
      `[build_wheels.py:parse_archive_filename]`,
      `[build_wheels.py:PLATFORM_MAP]` Packages `.tar.gz`/`.zip` release
      archives into `py3-none-<wheel_tag>` PyPI wheels (`--version`,
      `--input-dir`, `--output-dir`, `--readme`, `--require-all`).
    - `[dev-backend-build.sh:CGO_ENABLED]` Air-invoked `sh` helper that sources
      `[lib/go-toolchain.sh:agentsview_use_go_toolchain]` at startup, restores
      pricing snapshots, and builds `./tmp/agentsview` (`-tags fts5`).
    - `[desktop-dev.ps1:SkipBuild]`, `[desktop-dev.ps1:ConvertTo-Semver]`,
      `[desktop-dev.ps1:Update-TauriVersion]`,
      `[desktop-dev.ps1:Restore-TauriVersion]` Windows PowerShell Tauri dev
      launcher (`-SkipBuild`) that builds frontend/sidecar, temporarily patches
      `tauri.conf.json`, and runs `cargo run`.
- Release installers:
    - `[install.sh:main]`, `[install.sh:install_from_release]`,
      `[install.sh:verify_checksum]` macOS/Linux release installer verifying
      `SHA256SUMS` (unless `AGENTSVIEW_SKIP_CHECKSUM=1`) and ad-hoc codesigning
      on macOS.
    - `[install.ps1:Install-Agentsview]`, `[install.ps1:Resolve-ReleaseArch]`,
      `[install.ps1:Add-ToPath]` Windows PowerShell installer (`amd64`/`arm64`
      fallback, `SHA256SUMS` verification via `AGENTSVIEW_SKIP_CHECKSUM`,
      `AGENTSVIEW_INSTALL_DIR`, `AGENTSVIEW_NO_MODIFY_PATH`).
- Docs & CI/test orchestration:
    - `[check-docs.sh:fail]`, `[check-docs.sh:find_media_refs]`,
      `[check-docs.sh:without_asset_paths]` Validates docs/README asset hygiene,
      hydrates assets, and runs Zensical/Vercel checks when `uv` is available.
    - `[update-docs.sh:usage]`, `[update-docs.sh:run]`,
      `[update-docs.sh:require_clean_tracked_tree]` Imports/pushes reviewed
      capture assets (`--source`, `--dry-run`), rebuilds docs, and deploys to
      Vercel.
    - `[e2e-server.sh:restore_pricing_snapshot]` Sources
      `[lib/go-toolchain.sh:agentsview_use_go_toolchain]` at startup, provisions
      synthetic DB (`cmd/testfixture`), isolates parser env vars parsed from
      `internal/parser/types.go`, optionally runs an auth server
      (`AGENTSVIEW_E2E_AUTH_PORT`/`TOKEN`), and `exec`s
      `agentsview serve --port $E2E_PORT`.
    - `[macos-watcher-tests.sh:$#]` Emits a `go test -run` regex covering
      `watch*_test.go`, `*_darwin_test.go`, and `//go:build darwin` tests.
    - `[test-lease.sh:forward]` Creates an `flock`-locked lease under
      `$HOME/.local/state/test-service-leases`, runs commands in a new session
      with `TEST_SERVICE_LEASE`, and tears down matching Docker Compose
      projects/containers after all FD holders exit.
    - `[test-postgres-shards.sh:cleanup]` Sources
      `[lib/go-toolchain.sh:agentsview_use_go_toolchain]` at startup, shards
      `go tool gotestsum` targets across `N` parallel processes sharing
      `TEST_PG_URL`, and merges shard JSON into `gotestsum/$suite.json`.
    - `[test-service-compose.sh:service]` Starts a leased `postgres` or
      `clickhouse` container via Docker Compose and `exec`s the given command
      with `TEST_PG_URL` / `TEST_CLICKHOUSE_URL` overrides.
- Subdirectories:
    - `lib`: [`./lib/EGM.md`](./lib/EGM.md) — Shared POSIX `sh` helper
      (`[lib/go-toolchain.sh:agentsview_use_go_toolchain]`) that resolves
      `GOROOT` via `go env GOROOT`, prepends `$GOROOT/bin` to `PATH`, and
      exports `AGENTSVIEW_GOROOT_BIN` (if not already set) to bypass Go
      version-manager shims.
    - `memory-e2e`: [`./memory-e2e/EGM.md`](./memory-e2e/EGM.md) — Opt-in Go E2E
      runner evaluating live Claude Code and Codex memory recall against
      `agentsview serve` and MCP.
    - `qwenpaw-fixtures`: [`./qwenpaw-fixtures/EGM.md`](./qwenpaw-fixtures/EGM.md)
      — AST-verified synthetic QwenPaw session fixture generator (`gen.py`).

## Invariants

- `[build-simple-fts.sh:actual_commit]`, `[build-simple-fts.sh:actual_cppjieba]`
  Pins exact `simple` (`4ed008934495fc55ff4bf6620bba58311988b23e`) and
  `cppjieba` (`194c144d8b5ed1baf3190d07c5226e804454ab47`) commits and aborts
  on mismatch.
- `[build_wheels.py:build_all_wheels]`, `[build_wheels.py:extract_binary]`,
  `[build_wheels.py:build_wheel]` Validates archive version == `--version`,
  enforces `EXPECTED_PLATFORMS` completeness under `--require-all`, sets
  executable `0o755` permissions on bundled binaries, and writes SHA-256
  `RECORD` hashes.
- `[check-docs.sh:tracked_media]`, `[check-docs.sh:without_asset_paths]` Forbids
  tracked media under `docs/` (except `docs/website/favicon.svg`), forbids
  tracked files under `docs/assets/{static,generated}`, and requires
  docs/README media links to point to `/assets/static/` or
  `/assets/generated/`.
- `[update-docs.sh:require_clean_tracked_tree]` Requires a completely clean git
  working tree (including untracked files) when running without `--dry-run`.
- `[e2e-server.sh:E2E_PORT]`, `[e2e-server.sh:agent_env]` Enforces valid ports
  (`1..65535`), requires `AGENTSVIEW_E2E_AUTH_TOKEN` when
  `AGENTSVIEW_E2E_AUTH_PORT` is set, and requires `> 10` `EnvVar` overrides
  parsed from `internal/parser/types.go`.
- `[install.sh:verify_checksum]`, `[install.ps1:Install-Agentsview]` Refuses
  32-bit/unsupported OS or architectures and enforces `SHA256SUMS` match
  unless `AGENTSVIEW_SKIP_CHECKSUM` is enabled;
  `[install.ps1:Invoke-WebRequestCompat]` enforces TLS 1.2 on PowerShell
  `< 6`.
- `[test-lease.sh:directory]`, `[test-lease.sh:lock]`,
  `[test-postgres-shards.sh:tests]`, `[desktop-dev.ps1:Update-TauriVersion]`
  Enforces owner-only `0700` lease dir and `flock` serialization before Docker
  cleanup, requires `discovered tests >= shards` with
  `TEST_PG_URL`/`TEST_TAGS` set, and always restores `tauri.conf.json` from
  `.orig` in `finally`.

## Side Effects

- `[build-simple-fts.sh:cleanup]`, `[check-docs.sh:find_media_refs]`,
  `[update-docs.sh:run]` Clones GitHub repos and runs CMake builds, invokes
  `git`/`python`/`uv`/Vercel CLI, pushes `docs-generated-assets`, and writes
  `dist/agentsview-simple`.
- `[build_wheels.py:main]`, `[dev-backend-build.sh:CGO_ENABLED]`,
  `[desktop-dev.ps1:Update-TauriVersion]`,
  `[e2e-server.sh:restore_pricing_snapshot]` Writes `.whl` archives, builds Go
  (`-tags fts5`) and Svelte binaries, restores LiteLLM pricing snapshots,
  spawns `agentsview serve` and `testfixture`, and mutates `internal/web/dist`
  and `desktop/src-tauri/tauri.conf.json`.
- `[install.sh:install_from_release]`, `[install.ps1:Install-Agentsview]`,
  `[install.ps1:Add-ToPath]` Fetches GitHub release archives, installs
  `agentsview` into `/usr/local/bin`, `$HOME/.local/bin`, or
  `%USERPROFILE%\.agentsview\bin` (using `sudo` on Unix if needed, `codesign`
  on macOS), and modifies Windows User `Path`.
- `[test-lease.sh:cleanup]`, `[test-postgres-shards.sh:pending]`,
  `[test-service-compose.sh:address]` Manages `flock` lease files,
  starts/tears down Docker Compose Postgres/ClickHouse containers, and runs
  parallel `gotestsum` shards writing reports under `gotestsum/`.
- `[dev-backend-build.sh:CGO_ENABLED]`, `[e2e-server.sh:ROOT]`,
  `[test-postgres-shards.sh:cleanup]`,
  `[lib/go-toolchain.sh:agentsview_use_go_toolchain]` Sources
  `scripts/lib/go-toolchain.sh` at startup, mutating `PATH` (prepending
  `$GOROOT/bin` or inherited `AGENTSVIEW_GOROOT_BIN` when absent from
  `:$PATH:`) and exporting `AGENTSVIEW_GOROOT_BIN` (when unset and
  `go env GOROOT` resolves to a valid executable toolchain).

## Verification

- Run:
  `go test -tags fts5 . -run 'Test(DevBackendBuild|E2EServer|DesktopDevPowerShell)'`
- Run: `go test -tags fts5 ./scripts/...`
