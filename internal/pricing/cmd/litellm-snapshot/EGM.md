# internal/pricing/cmd/litellm-snapshot

## Overview
CLI command `litellm-snapshot` (`package main`) generates, validates, and restores gzip-compressed LiteLLM pricing snapshot bundles (`internal/pricing/snapshot/litellm_snapshot.json.gz`). Generation merges an upstream LiteLLM commit with a pinned retained commit and curated model overlays; restore retrieves and SHA-256-verifies a committed artifact via `git` or HTTP fallback.

## Interface
- `[main.go:main]`: Entry point wiring `os.Interrupt` signal handling, parsing flags, and dispatching validate, restore, or generate mode.
- `[main.go:main]` CLI flags: `-out` (default `[main.go:defaultOutputPath]`), `-validate`, `-restore`, `-ref` (default `[main.go:defaultSnapshotRef]`), `-snapshot-file` (default `[main.go:defaultSnapshotFile]`), `-sha256` (default `[main.go:defaultSnapshotSHA256]`), `-branch` (default `[main.go:defaultSnapshotBranch]`), `-url` (default `[main.go:defaultSnapshotURL]()`), and `-litellm-ref` (default `[main.go:defaultLiteLLMSourceRef]`).
- `[main.go:snapshotBundle]`: JSON bundle struct with `version`, `source_ref`, `retained_source_ref`, and `models` (`[]catalog.ModelPricing`).
- `[main.go:validateSnapshotFile]`, `[main.go:restoreSnapshotFile]`, `[main.go:retainMissingModels]`, `[main.go:appendModelOverlay]`, `[main.go:computeVersion]`: Core validation, git/HTTP restore, model retention/overlay, and content-hash versioning helpers.

## Invariants
- `[main.go:immutableGitRefPattern]`, `[main.go:main]`, `[main.go:validateSnapshotFile]`: Source refs (`-litellm-ref`, `SourceRef`, and non-empty `RetainedSourceRef`) must match `^[0-9a-f]{40}$`.
- `[main.go:main]`, `[main.go:computeVersion]`: Merged models (`retainMissingModels` followed by `appendModelOverlay`) are sorted lexicographically by `ModelPattern`, existing patterns are never overwritten, and `Version` is `"litellm-" + hex(sha256(modelsJSON))[:12]`.
- `[main.go:validateSnapshotFile]`, `[main.go:readLimitedSnapshotJSON]`: Enforces `0 < compressedBytes <= 1 MiB` (`maxSnapshotCompressedBytes`), `decompressedJSON <= 8 MiB` (`maxSnapshotJSONBytes`), `1 <= len(Models) <= 100_000` (`maxSnapshotModels`), non-empty `Version`, non-whitespace `ModelPattern`, and valid `catalog.NormalizePricingBands` for every model.
- `[main.go:restoreSnapshotFile]`, `[main.go:downloadSnapshotFile]`: Requires non-empty `ref`, `snapshotPath`, and `expectedSHA256`; both existing-file fast paths and restored temp files must match `expectedSHA256` and pass `[main.go:validateSnapshotFile]`; HTTP fallback requires `200 OK` and `<= 1 MiB`.

## Side Effects
- `[main.go:main]`, `[main.go:downloadSnapshotFile]`, `[main.go:fetchGitRef]`: Fetches LiteLLM pricing over HTTPS (`catalog.FetchLiteLLMPricingAtRef`), downloads snapshot artifacts via HTTP GET (30s timeout), and runs `git fetch` against `origin` when restoring missing refs.
- `[main.go:restoreSnapshotFileFromGit]`, `[main.go:ensureGitCommit]`, `[main.go:gitCommand]`: Spawns `git` subprocesses (`cat-file`, `fetch`, `show`) via `consolewindow.CommandContext`.
- `[main.go:main]`, `[main.go:restoreSnapshotFile]`: Creates parent directories, writes temporary `.tmp` files, atomically replaces `*outPath` via `atomicfile.Replace` (or writes directly via `os.WriteFile` in generate mode), prints status lines to stdout, subscribes to `os.Interrupt`, and panics on errors.

## Verification
- Run: `go test -tags fts5 ./internal/pricing/cmd/litellm-snapshot`
