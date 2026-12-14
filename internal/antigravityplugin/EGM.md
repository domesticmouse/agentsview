# antigravityplugin

## Overview

Manages the config-only, project-scoped Antigravity trace-review plugin
(`plugin.json` and `mcp_config.json`) under
`<project>/.agents/plugins/agentsview-traces/` with pure deterministic JSON
rendering, semantic classification, symlink confinement, sibling name collision
detection, and atomic preflight lifecycle operations.

## Interface

- `[plugin.go:PluginName]` `const PluginName = "agentsview-traces"` — Plugin
  directory and manifest `name`.
- `[plugin.go:ServerName]` `const ServerName = "agentsview"` — MCP server key
  written to `mcp_config.json` (exposed by Antigravity at runtime as
  `agentsview-traces_agentsview`).
- `[plugin.go:SchemaVersion]` `const SchemaVersion = "0.1.0"` — Pinned plugin
  manifest version string, independent of the CLI binary release version.
- `[plugin.go:PluginFileName]` / `[plugin.go:MCPConfigFileName]` — Managed
  filenames (`"plugin.json"`, `"mcp_config.json"`).
- `[plugin.go:FileState]` `type FileState string` — Individual file state
  (`StateMissing`, `StateCurrent`, `StateStale`, `StateModified`,
  `StateInvalid`).
- `[plugin.go:PluginStatus]` `type PluginStatus string` — Aggregate plugin state
  (`StatusReady`, `StatusMissing`, `StatusOutdated`, `StatusModified`,
  `StatusInvalid`).
- `[plugin.go:FileReport]` / `[plugin.go:Report]` — Structured JSON/human report
  types describing action, aggregate status, canonical project root, plugin
  directory, schema version, change state, per-file results, and optional
  sibling `CollisionDir`.
- `[plugin.go:ConflictError]`
  `type ConflictError struct { Path string; Reason string }` — Typed refusal
  error returned when `Install` or `Remove` encounters modified/invalid files,
  sibling name collisions, or unexpected entries without `force`.
- `[plugin.go:RenderPluginJSON]` / `[plugin.go:RenderMCPConfigJSON]` — Pure
  deterministic `encoding/json/v2` renderers with 2-space indent and trailing
  newline.
- `[plugin.go:ClassifyPluginFile]` / `[plugin.go:ClassifyMCPConfigFile]` /
  `[plugin.go:AggregateStatus]` — Semantic JSON classifiers and aggregate
  status resolver.
- `[plugin.go:Check]` `func Check(projectRoot string) (Report, error)` —
  Strictly read-only inspection of plugin files, states, and sibling
  collisions.
- `[plugin.go:Install]`
  `func Install(projectRoot string, force bool) (Report, error)` —
  Atomic-preflight install/upgrade of `plugin.json` and `mcp_config.json` via
  `atomicfile.WriteFile`.
- `[plugin.go:Remove]`
  `func Remove(projectRoot string, force bool) (Report, error)` — Safe removal
  of `agentsview-traces/` and its managed files without deleting
  `.agents/plugins/` or `.agents/`.

## Invariants

- `[plugin.go:RenderPluginJSON]` / `[plugin.go:RenderMCPConfigJSON]` Never read
  environment variables, `os.Executable()`, `internal/config`, or CLI build
  versions; `mcp_config.json` always emits `"command": "agentsview"` and
  `"args": ["mcp"]` without `"env"` or `"env_vars"`, and `plugin.json` pins
  `SchemaVersion`.
- `[plugin.go:ClassifyPluginFile]` / `[plugin.go:ClassifyMCPConfigFile]` Nil
  bytes classify as `StateMissing`; empty non-nil bytes, malformed JSON, and
  non-regular files (directories, symlinks, special files) classify as
  `StateInvalid`; semantically equivalent JSON matches `StateCurrent` and
  leaves whitespace-only edits untouched unless `force` is true.
- `[plugin.go:confinePluginPaths]` / `[plugin.go:checkConfinedComponent]`
  Rejects any symlink in `.agents`, `.agents/plugins`,
  `.agents/plugins/agentsview-traces`, `plugin.json`, or `mcp_config.json`
  that resolves outside the canonical project root (via
  `pathutil.ResolveAbsolute` and `pathutil.LocalComparisonKey`).
- `[plugin.go:Install]` Preflights sibling collisions and both target files
  before creating directories or writing either file; refuses `*ConflictError`
  on `StateModified`/`StateInvalid` or sibling `"name": "agentsview-traces"`
  collisions when `force` is false, and rejects directory targets even when
  `force` is true.
- `[plugin.go:Remove]` Refuses `*ConflictError` without `force` when either
  managed file is `StateModified`/`StateInvalid` or unexpected entries exist
  inside `agentsview-traces/`; never deletes `.agents/plugins/` or `.agents/`.

## Side Effects

- `[plugin.go:Check]` Performs read-only `os.Lstat`, `os.Stat`, `os.ReadDir`,
  and `os.ReadFile` operations inside `projectRoot`.
- `[plugin.go:Install]` Creates `.agents/plugins/agentsview-traces/` (`0o755`)
  and atomically writes `plugin.json` and `mcp_config.json` (`0o644`) via
  `atomicfile.WriteFile` (removing confined regular-file symlinks before write
  only when `force` is true).
- `[plugin.go:Remove]` Deletes managed files and `agentsview-traces/` via
  `os.Remove` (or `os.RemoveAll` when `force` is true).

## Verification

- Run: `go test -tags fts5 ./internal/antigravityplugin`
