# t3test

## Overview

`internal/t3code/t3test` builds synthetic T3 Code `userdata/statev2.sqlite`
SQLite databases populated with provider-thread run rows for `internal/t3code`
tests.

## Interface

- `Row`: synthetic provider-thread run specification (`ThreadID`, `Ordinal`,
  `NullOrdinal`, `UpdatedAt`, `NativeID`, `NoNativeID`) (`[fixture.go:Row]`).
- `Write(tb testing.TB, home string, rows ...Row) string`: creates
  `<home>/userdata/statev2.sqlite` with the
  `orchestration_v2_projection_provider_threads` schema and index, inserts
  `rows`, and returns the database file path (`[fixture.go:Write]`).
- Subdirectories: None.

## Invariants

- **Schema parity with T3 Code**: `Write` creates
  `orchestration_v2_projection_provider_threads` with nullable `thread_id` and
  `last_run_ordinal` columns, indexes `thread_id` via
  `orchestration_v2_projection_provider_threads_thread_idx`, and encodes
  `payload_json` as `{"nativeThreadRef":{"nativeId":...}}` (or `{}` when
  `NoNativeID` is set) (`[fixture.go:Write]`, `[fixture.go:Row]`).
- **Deterministic row identity and fail-fast setup**: Each row receives
  synthetic primary key `"pt-"+string(rune('a'+i))`, DDL/inserts run with
  `tb.Context()`, and any filesystem, JSON marshaling, or SQLite failure
  aborts the test immediately via `require.NoError` (`[fixture.go:Write]`).

## Side Effects

- Creates `<home>/userdata` directories (`0o755`), opens/creates
  `<home>/userdata/statev2.sqlite` via `sql.Open("sqlite3", path)`, executes
  schema DDL and `INSERT` statements, and closes the database handle
  (`[fixture.go:Write]`).

## Verification

- Run: `go test -tags fts5 ./internal/t3code/...`
