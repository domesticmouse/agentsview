# scripts/lib

## Overview

Shared POSIX `sh` helper library sourced by repository build, test, and sidecar
scripts (`scripts/dev-backend-build.sh`, `scripts/e2e-server.sh`,
`scripts/test-postgres-shards.sh`, and `desktop/scripts/prepare-sidecar.sh`) to
resolve `GOROOT` once and bypass Go version-manager shims across nested `go` and
tool invocations.

## Interface

- `[go-toolchain.sh:agentsview_use_go_toolchain]` POSIX `sh` function (invoked
  immediately when `[go-toolchain.sh]` is sourced) that puts the resolved Go
  toolchain's `bin` directory on `PATH` and caches it in
  `AGENTSVIEW_GOROOT_BIN`.
    - Env vars: reads and exports `AGENTSVIEW_GOROOT_BIN` and `PATH`.

## Invariants

- `[go-toolchain.sh:agentsview_use_go_toolchain]` When `AGENTSVIEW_GOROOT_BIN`
  is already set, never re-invokes `go env GOROOT`; only prepends
  `AGENTSVIEW_GOROOT_BIN` to `PATH` if not already present in `:$PATH:`,
  preserving any earlier `PATH` entry (such as a test stub `go`).
- `[go-toolchain.sh:agentsview_use_go_toolchain]` Leaves `PATH` and
  `AGENTSVIEW_GOROOT_BIN` untouched when `go` is absent from `PATH`,
  `go env GOROOT` fails, `GOROOT` is not an absolute POSIX path (`/*`, such as
  a Windows path under Git Bash), or `"$GOROOT/bin/go"` is not executable.
- `[go-toolchain.sh:1]` Remains POSIX `sh`-compatible (`# shellcheck shell=sh`)
  so both `sh` and `bash` callers can source it cleanly.

## Side Effects

- `[go-toolchain.sh:agentsview_use_go_toolchain]` Invokes `go env GOROOT` once
  when `AGENTSVIEW_GOROOT_BIN` is unset, prepends `$GOROOT/bin` (or inherited
  `AGENTSVIEW_GOROOT_BIN`) to `PATH`, and exports `AGENTSVIEW_GOROOT_BIN` and
  `PATH` in the sourcing shell environment.

## Verification

- Run: `go test -tags fts5 . -run TestGoToolchainHelper`
