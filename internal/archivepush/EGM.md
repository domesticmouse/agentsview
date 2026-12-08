# internal/archivepush

## Overview
Package `archivepush` coordinates a single push from the local SQLite archive to a remote replica (PostgreSQL or ClickHouse). Both daemon HTTP push handlers and direct CLI push commands execute through `ReplicaSession` so pricing refresh, friction review, schema setup, and error-triggered reconnects behave identically across processes without holding the sync lock during the network push itself.

## Interface
- `type Stage string` `[archivepush.go:Stage]` — Progress stage identifier passed to `OnStage`:
  - `const StageConnect Stage = "connect"` `[archivepush.go:StageConnect]`
  - `const StageSchema Stage = "schema"` `[archivepush.go:StageSchema]`
  - `const StagePush Stage = "push"` `[archivepush.go:StagePush]`
- `func RefreshPricing(ctx context.Context, refresh func(context.Context) error) error` `[archivepush.go:RefreshPricing]` — Invokes `refresh(ctx)` if non-nil, logging non-context failures and returning only `ctx.Err()`.
- `type ReplicaSession struct` `[archivepush.go:ReplicaSession]` — Stateful push session holding an unexported `target storage.Pusher` across pushes, with callbacks `Connect`, `EnsurePricing`, `OnStage`, and `FrictionReview *syncpkg.Engine`.
- `func (s *ReplicaSession) Push(ctx context.Context, opts storage.PushOptions, onProgress func(storage.PushProgress)) (storage.PushResult, error)` `[archivepush.go:ReplicaSession.Push]` — Reviews stale friction (if configured), refreshes pricing, opens the replica connection, ensures schema, and runs the push.
- `func (s *ReplicaSession) Open(ctx context.Context) error` `[archivepush.go:ReplicaSession.Open]` — Lazily opens `s.target` via `s.Connect` under `StageConnect`.
- `func (s *ReplicaSession) Close()` `[archivepush.go:ReplicaSession.Close]` — Closes `s.target` (ignoring close errors) and clears `s.target = nil`.

## Invariants
- **Stage execution order**: `ReplicaSession.Push` executes strictly in order: (1) `FrictionReview.RunExclusiveCtx` -> `DrainStaleFrictionLocked` if `FrictionReview != nil`; (2) `RefreshPricing(ctx, s.EnsurePricing)`; (3) `s.Open(ctx)`; (4) `s.target.EnsureSchema(ctx)` (wrapped as `"schema: %w"`); (5) `s.target.PushWithOptions(ctx, opts, onProgress)` `[archivepush.go:ReplicaSession.Push]`.
- **Pricing refresh non-blocking**: `RefreshPricing` treats non-context errors from `refresh(ctx)` as warnings and returns `ctx.Err()` only `[archivepush.go:RefreshPricing]`.
- **Connection reuse & reset on failure**: `Open` is a no-op when `s.target != nil`; any error from `EnsureSchema` or `PushWithOptions` calls `s.Close()` so the next push opens a fresh connection `[archivepush.go:ReplicaSession.Open]`, `[archivepush.go:ReplicaSession.Push]`, `[archivepush.go:ReplicaSession.Close]`.
- **Partial result preservation**: `Push` returns the `storage.PushResult` from `PushWithOptions` alongside any error (e.g., if sessions pushed before a post-push vector step failed) `[archivepush.go:ReplicaSession.Push]`.
- **Stage completion hooks**: `done()` returned by `OnStage(StageConnect)` and `OnStage(StageSchema)` is called only when that stage succeeds; `StagePush` invokes `s.stage(StagePush)` without invoking its returned closure `[archivepush.go:ReplicaSession.Open]`, `[archivepush.go:ReplicaSession.Push]`.

## Side Effects
- **Logging**: `RefreshPricing` logs non-context pricing refresh failures via `log.Printf` `[archivepush.go:RefreshPricing]`.
- **Locking & local DB writes**: `ReplicaSession.Push` acquires `FrictionReview.RunExclusiveCtx` and calls `DrainStaleFrictionLocked` when `FrictionReview != nil` `[archivepush.go:ReplicaSession.Push]`.
- **External network/DB I/O**: Calls `Connect`, `EnsurePricing`, `target.EnsureSchema`, `target.PushWithOptions`, and `target.Close` `[archivepush.go:ReplicaSession.Open]`, `[archivepush.go:ReplicaSession.Push]`, `[archivepush.go:ReplicaSession.Close]`.

## Verification
- Run: `go test -tags fts5 ./internal/archivepush`
