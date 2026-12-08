# cmd/perfsim

## Overview
Synthetic workload generator and performance benchmark harness (`package main`) that constructs deterministic Claude/Codex JSONL or OpenCode v1/v2 SQLite producer corpora and drives `internal/sync` (`syncengine.Engine`) and `internal/db` (`db.DB`) across cold ingest, active incremental appends/child edits, warm reconciliation, SQLite metadata scans, analytics/search queries, and closed-writer WAL recovery. Records per-operation wall-clock timings and `runtime.MemStats` allocation deltas into `results.json`, `bench.txt`, and `steady.cpu.pprof` (or `sources.json` under `-generate-only`).

## Interface
- `[main.go:main]`, `[main.go:execute]` CLI entrypoint parsing flags, validating options, generating corpora, and driving the simulation lifecycle:
  - `-generate-only` (`bool`, default `false`): write synthetic producer sources and `sources.json` without running sync or queries.
  - `-provenance-note` (`string`, default `""`): freeform note stored in `options.ProvenanceNote`.
  - `-source-format` (`string`, default `"jsonl"`): producer corpus layout (`"jsonl"`, `"opencode"`, `"opencode-v2"`).
  - `-sessions` (`int`, default `1000`), `-turns` (`int`, default `20`), `-active-turns` (`int`, default `0`), `-active` (`int`, default `2`), `-iterations` (`int`, default `10`), `-empty` (`int`, default `0`), `-reconcile-every` (`int`, default `1`), `-query-every` (`int`, default `1`), `-message-bytes` (`int`, default `512`).
  - `-output-dir` (`string`, default `""`): non-existent target output directory (defaults to a temp dir `agentsview-perfsim-*`).
  - `-keep-data` (`bool`, default `false`): retain generated `data/` directory after completion.
- `[main.go:options]`, `[corpus.go:source]`, `[provenance.go:buildProvenance]`, `[run.go:observation]`, `[run.go:report]` Core harness structs for configuration, synthetic producer handles, build provenance, and captured metrics.
- `[corpus.go:corpus]`, `[corpus.go:source.appendTurns]` JSONL corpus builder and incremental appender for Claude and Codex formats.
- `[opencode.go:openCodeCorpus]`, `[opencode.go:source.writeSQLiteTurns]`, `[opencode.go:source.editSQLitePart]`, `[opencode.go:pollSQLiteSessions]`, `[opencode.go:measureSQLiteScans]`, `[opencode.go:syncSQLiteChildEdits]`, `[opencode_v2.go:source.writeSQLiteV2Turns]` OpenCode v1/v2 SQLite corpus builders, child-part editors, and scan/sync drivers.
- `[opencode.go:openCodeSchema]`, `[opencode.go:sqliteEditedText]`, `[opencode_v2.go:openCodeV2Schema]` Upstream-matching OpenCode SQLite DDL strings and child-edit sentinel text.
- `[provenance.go:provenance]`, `[main.go:cpuProfile]`, `[run.go:report.measure]`, `[run.go:report.ingest]`, `[run.go:run]` Provenance capture, CPU profiling, measurement wrapper, and simulation runner.

## Invariants
- `[main.go:execute]` Requires `-source-format` in `{"jsonl", "opencode", "opencode-v2"}`, rejects `-empty != 0` for SQLite formats, and enforces `Sessions >= 2`, `Turns >= 1`, `Iterations >= 1`, `ContentBytes >= 1`, `1 <= Active <= Sessions`, `ActiveTurns >= 0`, `Empty >= 0`, `ReconcileEvery >= 0`, and `QueryEvery >= 0`.
- `[main.go:execute]` Requires `-output-dir` (when explicitly provided) not to exist prior to `os.Mkdir(o.Output, 0o700)`.
- `[main.go:main]`, `[run.go:run]` Traps `os.Interrupt` and `syscall.SIGTERM` via `signal.NotifyContext` and checks `ctx.Err()` at each iteration boundary.
- `[run.go:ingest]`, `[run.go:run]` Requires cold `SyncAll` to report `Failed == 0 && !Aborted`, warm `ReconcileWatchRootsWithStats` to report `Synced == 0`, initial counts to match exact configured session/message totals, and final counts to equal initial totals plus `Active * Iterations * 2` messages.
- `[opencode.go:openCodeCorpus]`, `[opencode.go:openCodeSchema]`, `[opencode_v2.go:openCodeV2Schema]` Configures producer SQLite with `SetMaxOpenConns(1)`, `WAL`, and `foreign_keys=ON`, omitting non-upstream watermark indexes so scan costs match upstream tables.
- `[opencode.go:pollSQLiteSessions]`, `[opencode.go:measureSQLiteScans]`, `[opencode.go:syncSQLiteChildEdits]` Asserts non-zero `parser.OpenCodeSourceMtime`, exact source count across watermark/session metadata scans, advancing watermarks after child `part` edits, and final message content matching `sqliteEditedText`.
- `[main.go:execute]`, `[run.go:run]` Excludes `Phase == "cold"` observations from `bench.txt` and starts `steady.cpu.pprof` only after cold ingest and cold queries complete.

## Side Effects
- `[main.go:execute]`, `[corpus.go:corpus]`, `[corpus.go:source.appendTurns]` Creates output and `data/` directories (`0o700`), writes JSONL corpus files (`0o600`), writes `sources.json` or `results.json`/`bench.txt`/`steady.cpu.pprof`, and removes `data/` on exit unless `-keep-data` or `-generate-only` is set.
- `[opencode.go:openCodeCorpus]`, `[opencode.go:source.writeSQLiteTurns]`, `[opencode.go:source.editSQLitePart]`, `[opencode_v2.go:source.writeSQLiteV2Turns]` Creates and mutates `data/opencode/opencode.db` SQLite WAL database.
- `[run.go:ingest]`, `[run.go:run]` Opens isolated archive `data/sessions.db` via `db.OpenIsolated`, runs `syncengine.Engine` syncs, and executes `db.DB` stats/sidebar/analytics/search/message queries.
- `[provenance.go:provenance]`, `[run.go:report.measure]`, `[main.go:cpuProfile]` Hashes `os.Executable()` via SHA-256, samples `runtime.ReadMemStats`, writes CPU pprof data, logs output location/errors to stderr, and calls `os.Exit(1)` on failure.

## Verification
- Run: `go test -tags fts5 ./cmd/perfsim`
