# render-memory-plugin

## Overview
Provides a standalone CLI entrypoint (`package main`) that renders and writes the AgentsView memory plugin artifact tree to disk using `internal/skills`.

## Interface
- `[main.go:main]` `func main()` — CLI entrypoint parsing flags, calling `skills.RenderPluginPackage(version)`, and writing rendered plugin artifacts under the target output directory.
- `[main.go:-out]` `-out` string flag (default `"plugins/agentsview-memory"`) — Root output directory for generated plugin files.
- `[main.go:-version]` `-version` string flag (default `skills.MemoryPluginVersion`) — Plugin version passed to `skills.RenderPluginPackage`.

## Invariants
- None

## Side Effects
- `[main.go:main]` Parses process command-line flags via `flag.Parse()`.
- `[main.go:main]` Creates parent directories on disk with mode `0o755` via `os.MkdirAll`.
- `[main.go:main]` Writes or overwrites plugin artifact files on disk with mode `0o644` via `os.WriteFile`.
- `[main.go:main]` Writes errors to `os.Stderr` and terminates the process with `os.Exit(1)` if `skills.RenderPluginPackage`, `os.MkdirAll`, or `os.WriteFile` fails.

## Verification
- Run: `go test -tags fts5 ./internal/skills/cmd/render-memory-plugin`
