# internal/skills/cmd

## Overview
Intermediate command directory grouping standalone CLI tools that generate and materialize `internal/skills` plugin artifacts on disk.

## Subdirectories & Boundaries
- `render-memory-plugin`: [`./render-memory-plugin/EGM.md`](./render-memory-plugin/EGM.md) — CLI binary (`main.go`) that parses `-out` and `-version` flags, invokes `skills.RenderPluginPackage`, and writes rendered memory plugin files to disk.
