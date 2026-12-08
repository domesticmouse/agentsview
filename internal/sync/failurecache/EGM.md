# failurecache

## Overview
`internal/sync/failurecache` provides an in-memory, concurrency-safe cache with SQLite persistence for tracking source files whose parsing failed in a way that will not change until the underlying file changes. This allows sync passes to skip repeatedly failing sources without re-parsing them.

## Interface
- `Identity`: type alias for `db.SourceFailure` representing the source file identity used for staleness checks (`[failurecache.go:Identity]`).
- `Cache`: concurrency-safe cache struct whose zero value is ready to use (`[failurecache.go:Cache]`).
- `(*Cache).Load(ctx context.Context, source *db.DB) error`: replaces in-memory entries with persisted failures loaded from `source` (`[failurecache.go:Cache.Load]`).
- `(*Cache).Lookup(key string) (Identity, bool)`: returns the cached `Identity` for `key` if present (`[failurecache.go:Cache.Lookup]`).
- `(*Cache).Merge(other *Cache)`: clones entries from `other` and records them into the receiver (`[failurecache.go:Cache.Merge]`).
- `(*Cache).Check(key string, id Identity) bool`: returns `true` when `key` matches `id`; evicts stale entries with a mismatched identity (`[failurecache.go:Cache.Check]`).
- `(*Cache).Record(key string, id Identity)`: stores or updates a failure identity for a non-empty `key` (`[failurecache.go:Cache.Record]`).
- `(*Cache).Clear(key string)`: removes `key` from the cache if present (`[failurecache.go:Cache.Clear]`).
- `(*Cache).Reset()`: clears all cached entries (`[failurecache.go:Cache.Reset]`).
- `(*Cache).Flush(ctx context.Context, target *db.DB) error`: persists the current cache snapshot to `target` when `target` or `revision` changed since the last flush (`[failurecache.go:Cache.Flush]`).
- Subdirectories: None.

## Invariants
- Memory is authoritative over archive rows because entries describe source files rather than archive state and remain valid across database switches (`[failurecache.go:Cache]`).
- Empty keys (`key == ""`) are ignored and never recorded (`[failurecache.go:Cache.Record]`).
- `Check` treats any identity mismatch (`recorded != id`) as stale, deletes the entry, bumps `revision`, and returns `false` (`[failurecache.go:Cache.Check]`).
- `revision` increments on every state change (`Load`, stale eviction in `Check`, `Record`, `Clear`, `Reset`), and `Flush` is a no-op when `target == flushedTo && revision == flushedRevision` (`[failurecache.go:Cache.Flush]`).
- `Flush` acquires `flushMu` before taking a snapshot under `mu` so an older snapshot cannot overwrite a newer flush (`[failurecache.go:Cache.Flush]`).

## Side Effects
- Acquires `sync.Mutex` locks (`mu` for in-memory map access and `flushMu` to serialize database flushes) (`[failurecache.go:Cache]`).
- Mutates in-memory cache map and revision/flush tracking fields (`[failurecache.go:Cache]`).
- Reads from SQLite via `source.LoadSourceFailures(ctx)` in `Load` and writes to SQLite via `target.ReplaceSourceFailures(ctx, snapshot)` in `Flush` (`[failurecache.go:Cache.Load]`, `[failurecache.go:Cache.Flush]`).

## Verification
- Run: `go test -tags fts5 ./internal/sync/failurecache`
