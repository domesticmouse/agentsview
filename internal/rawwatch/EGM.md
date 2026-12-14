# internal/rawwatch

## Overview

Package `rawwatch` processes filesystem watcher batches and runs bounded or full
repair audits (`Auditor`, `Worker`), runs one-shot finite backfill runs
(`RunBackfill`), and maintains path-free operational status/error reporting
(`StatusBoard`, `ClassifyError`, `StatusLines`), capturing changed or missed
provider sources into `rawcheckpoint.Store` and draining outbox uploads without
invoking normalized transcript parsing.

## Interface

- `[auditor.go:AuditResult]`: Summary struct reporting discovery/capture counts
  (`Candidates`, `Changed`, `Unsupported`, `PassFinished`, `Visited`,
  `Captured`, `Unchanged`, `Tombstoned`, `Degraded`, `Complete`,
  `IncompleteReason`).
- `[auditor.go:Auditor]`, `[auditor.go:NewAuditor]`,
  `[auditor.go:Auditor.AuditProvider]`,
  `[auditor.go:Auditor.AuditProviderFull]`, `[auditor.go:Auditor.Close]`:
  Bounded incremental and full provider reconciliation auditor managing
  suspended streaming discovery goroutines.
- `[backfill.go:BackfillOptions]`, `[backfill.go:RunBackfill]`,
  `[backfill.go:NewBackfillAuditor]`: One-shot finite backfill runner and
  backfill-bound auditor (`runID` set, tombstones disabled).
- `[status.go:StallThreshold]`, `[status.go:UploadState]`,
  `[status.go:StateDisabled]`, `[status.go:StateOffNoSync]`,
  `[status.go:StateOffArchive]`, `[status.go:StateConfigError]`,
  `[status.go:StateStarting]`, `[status.go:StateRunning]`,
  `[status.go:StateRetrying]`, `[status.go:StateStalled]`,
  `[status.go:StateError]`, `[status.go:UploadStatus]`,
  `[status.go:UploadStatus.RetryablePending]`, `[status.go:StatusBoard]`,
  `[status.go:NewStatusBoard]`, `[status.go:NewStatusBoardWithClock]`,
  `[status.go:StatusBoard.SetState]`, `[status.go:StatusBoard.SetDeviceID]`,
  `[status.go:StatusBoard.RecordError]`, `[status.go:StatusBoard.ClearError]`,
  `[status.go:StatusBoard.SetCaptureError]`,
  `[status.go:StatusBoard.UpdateCheckpoint]`,
  `[status.go:StatusBoard.Snapshot]`, `[status.go:ClassifyError]`,
  `[status.go:StatusLines]`: Thread-safe path-free operational status board
  (`StallThreshold = 6h`), error classifier, and CLI status formatter.
- `[worker.go:ErrFullSyncIncomplete]`, `[worker.go:IsUploadError]`,
  `[worker.go:Worker]`, `[worker.go:NewWorker]`,
  `[worker.go:Worker.CaptureWarning]`, `[worker.go:Worker.HandleBatch]`,
  `[worker.go:Worker.AuditAll]`, `[worker.go:Worker.Drain]`: Mutex-serialized
  watch-batch handler, audit runner, upload drainer, upload-step error
  predicate, and per-provider capture warning tracker.

## Invariants

- `[auditor.go:NewAuditor]`: Clamps `maxWork <= 0` to `1`.
  `[auditor.go:Auditor.Close]` must not be called concurrently with an audit
  batch.
- `[auditor.go:Auditor.auditProviderBounded]`, `[worker.go:Worker.HandleBatch]`:
  Deduplicates physical sources per pass via
  `[worker.go:rawWatchSourceDedupKey]`. Watch bounded passes decrement work
  per `capturer.Capture` attempt, whereas backfill passes decrement per
  candidate including already-bound skips.
- `[auditor.go:Auditor.finishDiscoveryScan]`,
  `[auditor.go:Auditor.auditProviderFull]`: Tombstones absent sources only
  when discovery is complete and `[auditor.go:rawAuditRootsComplete]` succeeds
  for roots; skips tombstones in backfill mode; calls
  `CompleteRootReconciliation` only for non-degraded roots; aborts backfill on
  `"invalidated"` members (`rawcheckpoint.ErrBackfillIncomplete`); populates
  `AuditResult.IncompleteReason` via
  `[auditor.go:classifyAuditIncompleteReason]` and
  `[auditor.go:onlyNotExistError]` when `!result.Complete` (or `rejected` in
  full audit).
- `[backfill.go:RunBackfill]`, `[backfill.go:finalizeBackfillAttempt]`: Enforces
  `1 <= BatchSize <= 512` and exact equality between sorted deduplicated
  `options.Providers` and `Spec.Providers`
  (`rawcheckpoint.ErrBackfillConflict`); drains uploads before auditing and
  fails on pending uploads or `omittedSources`; always finalizes durable state
  via `defer` with a 5s `context.WithoutCancel(ctx)` timeout.
- `[status.go:StatusBoard.Snapshot]`, `[status.go:ClassifyError]`,
  `[status.go:StatusLines]`: Serializes board state under `b.mu`; returns
  `UploadStatus{Enabled: false, State: StateDisabled}` (and `nil` lines from
  `StatusLines`) when disabled; evaluates `StallThreshold` (`6 * time.Hour`)
  against `max(oldestPendingCapturedAt, LastAcceptedAt)` when
  `RetryablePending() > 0` (transitioning non-`StateError` active states to
  `StateStalled`); surfaces `captureError` and `degradedReason` independently
  of upload errors; maps only known sentinel/network/TLS/filesystem errors in
  `ClassifyError` (returning `""` for canceled or unrecognized plain errors so
  paths and payloads never leak).
- `[worker.go:Worker.HandleBatch]`, `[worker.go:Worker.AuditAll]`,
  `[worker.go:Worker.auditAllFullLocked]`,
  `[worker.go:Worker.CaptureWarning]`, `[worker.go:Worker.drainLocked]`:
  Serializes `HandleBatch`/`AuditAll`/`Drain`/`CaptureWarning` under `w.mu`;
  tracks path-free per-provider capture and incomplete-scan warnings across
  `HandleBatch`, `AuditAll`, and `auditAllFullLocked` (clearing on clean
  finished audits); skips unsupported providers; escalates `FullSync` to
  `AuditProviderFull` (returning `ErrFullSyncIncomplete` on
  degraded/incomplete results) and `ReconcileRoots`/`Renames`/missing paths to
  bounded audits; skips `rawupload.ErrPermanentFailure` while draining and
  wraps upload-step errors in `rawUploadStepError` matched by `IsUploadError`.

## Side Effects

- `[auditor.go:Auditor]`, `[worker.go:Worker.HandleBatch]`: Inspects filesystem
  roots and changed paths (`os.Stat`, `os.Open`/`Readdirnames`, `os.Lstat`),
  spawns/stops one background discovery goroutine per active provider scan,
  and mutates `rawcheckpoint.Store` (`QueueTombstone`,
  `QueueTombstoneIfLatest`, `CompleteRootReconciliation`).
- `[backfill.go:RunBackfill]`, `[worker.go:Worker]`: Triggers `capturer.Capture`
  / `CaptureForBackfill`, drains outbox uploads via `rawupload.Uploader`, and
  records backfill lifecycle/failure rows in `rawcheckpoint.Store`.

## Verification

- Run: `go test -tags fts5 ./internal/rawwatch`
