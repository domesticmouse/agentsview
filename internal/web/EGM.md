# web

## Overview
Embeds the built frontend assets (`dist/`) and fallback HTML bundle (`fallback/`) into the Go binary and exposes them through an `fs.FS` accessor.

## Interface
- `[embed.go:Assets]` `func Assets() (fs.FS, error)` — Returns the `"dist"` sub-filesystem when `"index.html"` exists inside it, otherwise returns the `"fallback"` sub-filesystem.

## Invariants
- `[embed.go:assetFS]` Embeds both `all:dist` and `all:fallback` at compile time via `//go:embed`.
- `[embed.go:Assets]` Selects `"dist"` only when both `fs.Sub(assetFS, "dist")` and `fs.Stat(dist, "index.html")` succeed; otherwise returns `fs.Sub(assetFS, "fallback")`.

## Side Effects
- None

## Verification
- Run: `go test -tags fts5 ./internal/web`
