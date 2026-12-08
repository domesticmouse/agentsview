# internal/lockctx

## Overview
Package `lockctx` provides a context-cancellable wrapper around `sync.Locker` acquisition that avoids lock-starvation ordering issues while honoring context cancellation `[lockctx.go:Lock]`.

## Interface
- `Lock(ctx context.Context, mu sync.Locker) error` `[lockctx.go:Lock]`

## Invariants
- Returns `ctx.Err()` immediately without touching `mu.Lock()` if `ctx.Err() != nil` on entry `[lockctx.go:Lock]`.
- When `Lock` returns `nil`, the caller owns `mu` and is responsible for calling `mu.Unlock()`; when `ctx.Done()` fires before acquisition completes, `Lock` returns `ctx.Err()` and guarantees `mu.Unlock()` is called once the pending `mu.Lock()` succeeds `[lockctx.go:Lock]`.

## Side Effects
- Spawns a goroutine to invoke `mu.Lock()`, and on early context cancellation spawns a second goroutine that waits for acquisition and calls `mu.Unlock()` `[lockctx.go:Lock]`.

## Verification
- Run: `go test -tags fts5 ./internal/lockctx`
