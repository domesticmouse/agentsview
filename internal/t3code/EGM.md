# t3code

## Overview

`internal/t3code` resolves T3 Code thread links or thread IDs to the underlying
agent's native session ID by querying T3 Code's live SQLite state database on
demand without persisting any mapping state.

## Interface

- `NativeSession(ctx context.Context, statePath, input string) (string, error)`:
  resolves a T3 link (`.../threads/<workspace>/<thread>`) or raw thread ID
  against the T3 Code SQLite database at `statePath`, returning the newest
  run's `nativeThreadRef.nativeId` (`[threads.go:NativeSession]`).
- Internal helpers and constants: `linkThread(input string) string`
  (`[threads.go:linkThread]`), `threadID(input string) string`
  (`[threads.go:threadID]`), `busyTimeoutMS` (`3000`)
  (`[threads.go:busyTimeoutMS]`).
- Subdirectories:
    - `./t3test/EGM.md`: Synthetic T3 Code state database
      (`userdata/statev2.sqlite`) fixture builder for tests.

## Invariants

- **Read-only, stateless lookup**: `NativeSession` opens `statePath` read-only
  via `parser.OpenSQLiteReadOnly(statePath, busyTimeoutMS)` and closes the
  handle before returning; nothing is cached or written to T3 Code's database
  (`[threads.go:NativeSession]`, `[threads.go:busyTimeoutMS]`).
- **Missing-state tolerance**: When `statePath` does not exist
  (`os.ErrNotExist`), `orchestration_v2_projection_provider_threads` is absent
  from `sqlite_master`, or no row matches `thread_id`, `NativeSession` returns
  `("", nil)`; every other stat, open, or query error is returned
  (`[threads.go:NativeSession]`).
- **Newest-run precedence without stale fallback**: Runs for `thread_id` are
  ordered by `last_run_ordinal DESC LIMIT 1` so `NULL`-ordinal queued
  placeholder rows sort last under SQLite ordering and cannot beat real runs,
  and if the newest run has no `$.nativeThreadRef.nativeId`, `NativeSession`
  returns `""` rather than falling back to an older run
  (`[threads.go:NativeSession]`).
- **Thread link parsing**: `linkThread` extracts and single-unescapes
  (`url.PathUnescape`) the third segment only when `input` contains `"://"`,
  parses as a URL, and has three non-empty slash-trimmed escaped path segments
  beginning with `"threads"`; all other inputs resolve to
  `strings.TrimSpace(input)` via `threadID` (`[threads.go:linkThread]`,
  `[threads.go:threadID]`).

## Side Effects

- Calls `os.Stat` on `statePath` and opens and queries the live SQLite database
  at `statePath` read-only via `parser.OpenSQLiteReadOnly`
  (`[threads.go:NativeSession]`).

## Verification

- Run: `go test -tags fts5 ./internal/t3code/...`
