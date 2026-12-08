# internal/parsertest/hermesfixture

## Overview
Package `hermesfixture` constructs synthetic SQLite state and usage-ledger databases in tests to mirror the pinned Hermes agent schema without importing `internal/parser`.

## Interface
- `[ledger.go:CreateLedger]`: Creates the `session_model_usage` table on the supplied `*sql.DB`.
- `[ledger.go:CreateWatcherSchema]`: Alters `sessions` to add `transcript_revision`, creates `idx_messages_session` and `idx_messages_session_id`, creates and seeds `schema_version` (`33`), and installs update triggers `messages_transcript_revision_update` and `messages_display_revision_update` on `messages`.
- `[state.go:OpenState]`: Opens a `"sqlite3"` database at `filepath.Join(home, "state.db")`, configures `PRAGMA journal_mode=WAL`, creates `sessions` and `messages` tables, initializes the usage ledger via `[ledger.go:CreateLedger]`, and returns the open `*sql.DB`.

## Invariants
- `[ledger.go:CreateLedger]`, `[ledger.go:CreateWatcherSchema]`, `[state.go:OpenState]`: Every helper marks itself with `t.Helper()` and aborts the test immediately via `require.NoError` on any open or SQL execution failure.
- `[ledger.go:CreateWatcherSchema]`: Assumes `sessions` and `messages` already exist on `conn` without `transcript_revision`, `idx_messages_session_id`, `schema_version`, or the revision update triggers.
- `[state.go:OpenState]`: Expects a `"sqlite3"` `database/sql` driver to be registered in the test binary and leaves the returned writer `*sql.DB` open until `t.Cleanup`.

## Side Effects
- `[state.go:OpenState]`: Creates or opens `state.db` (and SQLite WAL sidecar files via `PRAGMA journal_mode=WAL`) inside `home`, creates `sessions`, `messages`, and `session_model_usage` tables, and registers a `t.Cleanup` hook that closes the database and asserts no error.
- `[ledger.go:CreateLedger]`, `[ledger.go:CreateWatcherSchema]`: Executes DDL and seed DML statements on the caller's `*sql.DB`.

## Verification
- Run: `go test -tags fts5 ./internal/parsertest/hermesfixture`
