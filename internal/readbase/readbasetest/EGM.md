# readbasetest

## Overview
Provides test-only query observation helpers over `readbase.SessionsBackend` implementations so tests can inspect tool ordinals fetched during session reads without changing the query results returned to callers.

## Interface
- `RecordingSessions`: Test wrapper struct embedding `readbase.SessionsBackend` with `T testing.TB` and `ToolOrdinals [][]int` to record tool ordinals read per query `[sessions.go:RecordingSessions]`.
- `RecordingSessions.QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)`: Wraps `SessionsBackend.QueryContext`, captures column-0 `int` ordinals when `len(columns) >= 2 && columns[1] == "call_index"`, closes the initial cursor, and re-executes the query to return a fresh `*sql.Rows` `[sessions.go:RecordingSessions.QueryContext]`.

## Invariants
- Returns `nil, err` immediately if the wrapped `SessionsBackend.QueryContext` call fails `[sessions.go:RecordingSessions.QueryContext]`.
- Leaves non-matching result sets (`len(columns) < 2 || columns[1] != "call_index"`) untouched `[sessions.go:RecordingSessions.QueryContext]`.
- Requires zero errors on `rows.Columns()`, `rows.Scan(...)`, `rows.Err()`, and `rows.Close()` via `require.NoError(s.T, ...)` `[sessions.go:RecordingSessions.QueryContext]`.
- Initializes `ordinals := []int{}` as a non-nil slice even when a matching query yields zero rows `[sessions.go:RecordingSessions.QueryContext]`.
- Closes the observation `*sql.Rows` cursor before issuing the replay query `[sessions.go:RecordingSessions.QueryContext]`.

## Side Effects
- Executes `SessionsBackend.QueryContext` twice (observation pass plus replay pass) for queries with `columns[1] == "call_index"`, and once otherwise `[sessions.go:RecordingSessions.QueryContext]`.
- Appends each captured `[]int` ordinal list to `s.ToolOrdinals` `[sessions.go:RecordingSessions.QueryContext]`.
- Fails/aborts `s.T` via `require.NoError` if column inspection, scanning, row iteration, or closing returns an error `[sessions.go:RecordingSessions.QueryContext]`.

## Verification
- Run: `go test -tags fts5 ./internal/readbase/readbasetest`
