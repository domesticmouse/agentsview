# internal/pricing/cmd/genai-snapshot

## Overview
CLI command `genai-snapshot` (`package main`) fetches GenAI Prices v2 JSON at a pinned 40-character Git commit SHA via `internal/pricing/catalog`, normalizes and validates it, wraps it in a versioned metadata bundle, and writes a gzip-compressed snapshot file for embedding in `internal/pricing`.

## Interface
- `[main.go:main]`: CLI entry point registering flags and writing the compressed snapshot bundle.
- `[main.go:main]` flag `-out`: Output snapshot file path (default `internal/pricing/snapshot/genai_prices.json.gz`).
- `[main.go:main]` flag `-genai-ref`: 40-character lowercase Git commit SHA for `pydantic/genai-prices` (default `[main.go:defaultGenAISourceRef]`).
- `[main.go:defaultGenAISourceRef]`, `[main.go:immutableGitRefPattern]`: Default pinned GenAI commit SHA and `^[0-9a-f]{40}$` validation pattern.
- `[main.go:snapshotBundle]`: JSON bundle struct containing `version`, `source_ref`, and `data` (`jsontext.Value`).

## Invariants
- `[main.go:immutableGitRefPattern]`, `[main.go:main]`: `-genai-ref` must match `^[0-9a-f]{40}$`; otherwise `main` panics.
- `[main.go:main]`: Raw JSON from `prices.RawJSON()` is re-marshaled through `json.Marshal(jsontext.Value(...))` and re-validated via `catalog.ParseGenAIPrices` before writing.
- `[main.go:main]`: Output is gzip-compressed JSON encoding of `[main.go:snapshotBundle]` written with mode `0o644`.

## Side Effects
- `[main.go:main]`: Performs an outbound HTTP GET via `catalog.FetchGenAIPricesAtRef(context.Background(), *sourceRef)`.
- `[main.go:main]`: Writes the gzip-compressed snapshot to `*outPath` via `os.WriteFile(..., 0o644)` and prints `"wrote ..."` and `"snapshot version: ..."` to stdout; panics on validation or I/O errors.

## Verification
- Run: `go test -tags fts5 ./internal/pricing/cmd/genai-snapshot`
