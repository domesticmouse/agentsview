# internal/rawtest

## Overview
Package `rawtest` provides synthetic provider transcript/database fixtures and local-oracle-to-hosted-PostgreSQL parity assertions used by integration tests.

## Interface
- `[fixtures.go:ClaudeID]`, `[fixtures.go:ZCodeID]`, `[fixtures.go:ZCodeBillableID]`, `[fixtures.go:CodexChildID]`, `[fixtures.go:CodexParentID]`, `[fixtures.go:CodexToolsID]`, `[fixtures.go:ClaudeChildID]`: Deterministic fixture session ID constants.
- `[fixtures.go:Claude]`, `[fixtures.go:AppendClaude]`, `[fixtures.go:ZCode]`, `[fixtures.go:CodexFork]`, `[fixtures.go:CodexParent]`, `[fixtures.go:CodexTools]`, `[fixtures.go:ClaudeChild]`: Synthetic transcript and SQLite DB fixture generators.
- `[parity.go:Oracle]`: Opens an isolated SQLite `*db.DB` and `agentsync.Engine` configured as a local oracle (`Machine: "capture-device"`, `Ephemeral: true`, `DisableFilesystemProjectDiscovery: true`, `FrictionEnabled: true`).
- `[parity.go:SyncOracle]`: Runs `SyncAll` followed by `BackfillFriction` on the oracle engine.
- `[parity.go:EqualStored]`, `[parity.go:EqualFriction]`, `[parity.go:EqualUsageEvents]`: Parity assertions comparing local oracle state against `db.Store` and PostgreSQL tables.

## Invariants
- `[fixtures.go:Claude]`: Derives the synthetic `ghp_` secret-scanner token deterministically from `sha256("hosted capture scanner fixture")` rather than embedding real credentials.
- `[parity.go:EqualStored]`, `[parity.go:EqualFriction]`, `[parity.go:EqualUsageEvents]`: Map local `DataVersion` via `db.MirrorDataVersion(..., false)`, strip custody/archive-local/unexported session fields, canonicalize message timestamps to UTC `RFC3339Nano` and `TokenUsage` JSON, compare `GetSessionUsage` and `ListSecretFindings`, and remap `physicalID` to `publicID` on `usage_events`.

## Side Effects
- `[fixtures.go]`: Creates directories (`0o700`), writes/appends synthetic JSONL/text fixtures (`0o600`), creates and populates a WAL-mode ZCode SQLite database closed on `t.Cleanup`, and fails tests via `require`.
- `[parity.go:Oracle]`, `[parity.go:SyncOracle]`, `[parity.go:EqualStored]`, `[parity.go:EqualFriction]`, `[parity.go:EqualUsageEvents]`: Open an isolated `oracle.db` in `t.TempDir()` (closed via `t.Cleanup`), execute local sync and friction backfill writes, and query SQLite/`db.Store`/PostgreSQL.

## Verification
- Run: `go test -tags fts5 ./internal/rawtest`
