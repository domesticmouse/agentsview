# plugins/agentsview-memory/scripts

## Overview

POSIX shell lifecycle hook wrapper invoked by client `SessionStart` hooks
(`startup`, `resume`, `clear`, `compact`) to delegate session initialization and
memory diagnostics to `agentsview memory session-start` in a fail-open manner.

## Interface

- `[session-start.sh:1]` Entrypoint `#!/bin/sh` script invoked with environment
  variables `PLUGIN_ROOT` (preferred) or `CLAUDE_PLUGIN_ROOT` (fallback).
- `[session-start.sh:plugin_root]` Resolves
  `${PLUGIN_ROOT:-${CLAUDE_PLUGIN_ROOT:-}}` and invokes
  `agentsview memory session-start --hook` (appending
  `--plugin-root "$plugin_root"` when non-empty).

## Invariants

- `[session-start.sh:3-6]` Fail-open on missing CLI: checks
  `command -v agentsview`; if absent from `PATH`, writes a warning to stderr
  and exits `0` so host agent session startup is never blocked.
- `[session-start.sh:8-11]` Precedence & flag gating: `PLUGIN_ROOT` overrides
  `CLAUDE_PLUGIN_ROOT`, and `--plugin-root` is passed only when
  `-n "$plugin_root"` holds.

## Side Effects

- `[session-start.sh:4-5]` Writes
  `"agentsview memory hook: agentsview is not installed or not on PATH"` to
  stderr (`>&2`) when `agentsview` is unavailable.
- `[session-start.sh:10-12]` Replaces the shell process via
  `exec agentsview memory session-start --hook ...`, delegating
  stdout/stderr/exit status to `agentsview`.

## Verification

- Run: `go test -tags fts5 ./internal/skills/...`
