# sessionwatch

## Overview
Polls a session's database version, watch state, or tree snapshot on a fixed interval and monitors source-file mtime to trigger a fallback direct sync if file watching misses an update, emitting change notifications over a channel for SSE streams and CLI `session watch`.

## Interface
- `PollInterval` (`1500ms`), `HeartbeatTicks` (`20`), `SyncFallbackDelay` (`5s`): Timing constants for DB polling, keepalive cadence, and mtime fallback sync delay `[watcher.go:PollInterval]`, `[watcher.go:HeartbeatTicks]`, `[watcher.go:SyncFallbackDelay]`.
- `SetTimingsForTest(pollIntervalOverride, syncFallbackDelayOverride time.Duration) func()`, `SetSourceMissingObserverForTest(observer func(string)) func()`: Atomic test hooks returning restore callbacks `[watcher.go:SetTimingsForTest]`, `[watcher.go:SetSourceMissingObserverForTest]`.
- `Watcher`, `New(d db.Store, engine *sync.Engine) *Watcher`: Session watcher bound to a `db.Store` and optional `*sync.Engine` `[watcher.go:Watcher]`, `[watcher.go:New]`.
- `Watcher.Events(ctx context.Context, sessionID string) <-chan struct{}`, `Watcher.TreeEvents(ctx context.Context, sessionID string) <-chan struct{}`: Return unbuffered channels signaled on session or session-tree changes `[watcher.go:Watcher.Events]`, `[watcher.go:Watcher.TreeEvents]`.
- `StatMtime(path string) int64`: Returns `ModTime().UnixNano()` for `path`, or `0` on stat error `[watcher.go:StatMtime]`.

## Invariants
- Package `init()` initializes `sourceMissingObserver` to a non-nil no-op function so atomic loads never panic `[watcher.go:Watcher]`.
- Returned `<-chan struct{}` channels are unbuffered and always closed when the watcher goroutine exits `[watcher.go:Watcher.Events]`, `[watcher.go:Watcher.TreeEvents]`.
- When `w.db` implements `db.SessionWatchStateStore`, non-`db.SessionWatchResolved` states emit at most one event before exiting; if the initial read errored, the first successful read establishes the baseline and emits once; on change, watch state is re-read before updating the baseline `[watcher.go:Watcher.Events]`.
- When `w.engine == nil` (nil-engine / read-only mode), source-file mtime tracking and fallback sync are skipped `[watcher.go:Watcher.Events]`.
- A DB parent version change clears any pending `fileMtimeChangedAt`; fallback sync (`w.engine.SyncSingleSessionContext`) fires only after `syncFallbackDelay` has elapsed since `fileMtimeChangedAt`, then clears the pending timestamp and re-checks the DB `[watcher.go:Watcher.Events]`.
- Missing source paths or `mtime == 0` reset tracked source state and notify `sourceMissingObserver`; `StatMtime` returns `0` on any `os.Stat` error `[watcher.go:StatMtime]`, `[watcher.go:SetSourceMissingObserverForTest]`.

## Side Effects
- `init()` and test hooks read/mutate package-level atomics (`pollIntervalNanos`, `syncFallbackDelayNanos`, `sourceMissingObserver`) `[watcher.go:SetTimingsForTest]`, `[watcher.go:SetSourceMissingObserverForTest]`.
- `Events` and `TreeEvents` spawn a goroutine per call, create and stop a `time.NewTicker`, send on and close `chan struct{}` `[watcher.go:Watcher.Events]`, `[watcher.go:Watcher.TreeEvents]`.
- Queries `w.db` (`GetSessionTreeMarker`, `GetSessionVersion`, `GetSessionWatchState`), queries/invokes `w.engine` (`FindSourceFile`, `SourceMtime`, `SyncSingleSessionContext`), stats files (`os.Stat`), and logs fallback sync errors via `log.Printf` `[watcher.go:Watcher.Events]`, `[watcher.go:StatMtime]`.

## Verification
- Run: `go test -tags fts5 ./internal/sessionwatch`
