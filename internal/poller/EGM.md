# internal/poller

## Overview
Package `poller` runs interval-driven background jobs in dedicated per-job goroutines with jitter, per-job cooldown enforcement, exponential failure backoff, `RetryAfterError` scheduling overrides, bounded on-demand triggers, and thread-safe status snapshots.

## Interface
- `[poller.go:Job]`: Configuration struct specifying `Name`, `Interval`, `Jitter`, `Cooldown`, `RunAtStart`, and `Run func(context.Context) error`.
- `[poller.go:RetryAfterError]`: Error wrapper carrying `RetryAfter time.Duration` and underlying `Err error`, implementing `Error()` and `Unwrap()`.
- `[poller.go:Status]`: Snapshot struct reporting `Name`, `LastAttempt`, `LastSuccess`, `LastError`, `ConsecutiveFailures`, and `NextRun`.
- `[poller.go:Scheduler]`: Handle managing running job goroutines and status queries.
- `[poller.go:Start]`: Starts one goroutine per `Job` bound to `ctx` and returns `*Scheduler`.
- `[poller.go:Scheduler.Wait]`: Blocks until all job goroutines exit after `ctx` cancellation.
- `[poller.go:Scheduler.Status]`: Returns a slice of current `Status` snapshots across all jobs.
- `[poller.go:Scheduler.TriggerNow]`: Queues an immediate run of the named job, returning `[poller.go:ErrUnknownJob]` or `[poller.go:ErrTriggerPending]` on invalid name or saturated trigger slot.
- `[poller.go:ErrUnknownJob]`: Sentinel error for unknown job names in `TriggerNow`.
- `[poller.go:ErrTriggerPending]`: Sentinel error when a job already has a queued trigger waiting behind an active run.

## Invariants
- `[poller.go:Job]`: Callers must provide a unique `Name`, positive `Interval`, and a `Run` callback that returns promptly on `ctx` cancellation.
- `[poller.go:Start]`, `[poller.go:Scheduler.TriggerNow]`, `[poller.go:Scheduler.run]`: Each job runs serially in a single goroutine with a 1-slot buffered `trigger` channel; at most one on-demand trigger can queue behind an in-flight execution.
- `[poller.go:Scheduler.run]`, `[poller.go:RetryAfterError]`: Timer-driven runs occurring before `LastAttempt + Cooldown` are skipped and rescheduled to `cooldown + jitter(Jitter)`, whereas `TriggerNow` bypasses cooldown. Returning `*RetryAfterError` sets `NextRun = now.Add(retry.RetryAfter)` instead of `delay + jitter(Jitter)` while still preserving `Cooldown` on future scheduled ticks.
- `[poller.go:backoff]`: Failure delays double per consecutive failure starting at `Interval / 16` (`(interval / 16) << (failures - 1)`), capping at `Interval` when `failures >= 5` or `interval < 16*time.Nanosecond`.
- `[poller.go:job.publish]`, `[poller.go:Scheduler.Status]`: Per-job `status` mutations and reads are synchronized under the job's `sync.Mutex`.

## Side Effects
- `[poller.go:Start]`, `[poller.go:Scheduler.run]`: Spawns one goroutine per `Job` (`s.wg.Go`) and allocates/resets a `time.Timer` per job until `ctx.Done()`.
- `[poller.go:Scheduler.run]`: Invokes `j.Run(s.ctx)` and logs failures via `log.Printf` when `s.ctx.Err() == nil`.

## Verification
- Run: `go test -tags fts5 ./internal/poller`
