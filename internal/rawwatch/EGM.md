# internal/rawwatch

## Overview
Package `rawwatch` processes filesystem watcher batches and runs bounded or full repair audits (`Auditor`, `Worker`) as well as one-shot finite backfill runs (`RunBackfill`), capturing changed or missed provider sources into `rawcheckpoint.Store` and draining outbox uploads without invoking normalized transcript parsing.

## Interface
- `[auditor.go:AuditResult]`: Summary struct reporting discovery/capture counts (`Candidates`, `Changed`, `Unsupported`, `PassFinished`, `Visited`, `Captured`, `Unchanged`, `Tombstoned`, `Degraded`, `Complete`).
- `[auditor.go:Auditor]`, `[auditor.go:NewAuditor]`, `[auditor.go:Auditor.AuditProvider]`, `[auditor.go:Auditor.AuditProviderFull]`, `[auditor.go:Auditor.Close]`: Bounded incremental and full provider reconciliation auditor managing suspended streaming discovery goroutines.
- `[backfill.go:BackfillOptions]`, `[backfill.go:RunBackfill]`, `[backfill.go:NewBackfillAuditor]`: One-shot finite backfill runner and backfill-bound auditor (`runID` set, tombstones disabled).
- `[worker.go:ErrFullSyncIncomplete]`, `[worker.go:Worker]`, `[worker.go:NewWorker]`, `[worker.go:Worker.HandleBatch]`, `[worker.go:Worker.AuditAll]`, `[worker.go:Worker.Drain]`: Mutex-serialized watch-batch handler, audit runner, and upload drainer.

## Invariants
- `[auditor.go:NewAuditor]`: Clamps `maxWork <= 0` to `1`. `[auditor.go:Auditor.Close]` must not be called concurrently with an audit batch.
- `[auditor.go:Auditor.auditProviderBounded]`, `[worker.go:Worker.HandleBatch]`: Deduplicates physical sources per pass via `[worker.go:rawWatchSourceDedupKey]`. Watch bounded passes decrement work per `capturer.Capture` attempt, whereas backfill passes decrement per candidate including already-bound skips.
- `[auditor.go:Auditor.finishDiscoveryScan]`, `[auditor.go:Auditor.auditProviderFull]`: Tombstones absent sources only when discovery is complete and `[auditor.go:rawAuditRootsComplete]` succeeds for roots; skips tombstones in backfill mode; calls `CompleteRootReconciliation` only for non-degraded roots; aborts backfill on `"invalidated"` members (`rawcheckpoint.ErrBackfillIncomplete`).
- `[backfill.go:RunBackfill]`, `[backfill.go:finalizeBackfillAttempt]`: Enforces `1 <= BatchSize <= 512` and exact equality between sorted deduplicated `options.Providers` and `Spec.Providers` (`rawcheckpoint.ErrBackfillConflict`); drains uploads before auditing and fails on pending uploads or `omittedSources`; always finalizes durable state via `defer` with a 5s `context.WithoutCancel(ctx)` timeout.
- `[worker.go:Worker.HandleBatch]`, `[worker.go:Worker.drainLocked]`: Serializes `HandleBatch`/`AuditAll`/`Drain` under `w.mu`; skips unsupported providers; escalates `FullSync` to `AuditProviderFull` (returning `ErrFullSyncIncomplete` on degraded/incomplete results) and `ReconcileRoots`/`Renames`/missing paths to bounded audits; skips `rawupload.ErrPermanentFailure` while draining.

## Side Effects
- `[auditor.go:Auditor]`, `[worker.go:Worker.HandleBatch]`: Inspects filesystem roots and changed paths (`os.Stat`, `os.Open`/`Readdirnames`, `os.Lstat`), spawns/stops one background discovery goroutine per active provider scan, and mutates `rawcheckpoint.Store` (`QueueTombstone`, `QueueTombstoneIfLatest`, `CompleteRootReconciliation`).
- `[backfill.go:RunBackfill]`, `[worker.go:Worker]`: Triggers `capturer.Capture` / `CaptureForBackfill`, drains outbox uploads via `rawupload.Uploader`, and records backfill lifecycle/failure rows in `rawcheckpoint.Store`.

## Verification
- Run: `go test -tags fts5 ./internal/rawwatch`
