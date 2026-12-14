# internal/rawcheckpoint

## Overview

Package `rawcheckpoint` manages the local SQLite transport-state database and
content-addressed object spool for hosted raw sync. It owns device enrollment
fencing, outbox capacity reservations, immutable generation publication,
upload/manifest finalization, server receipt acknowledgement, resumable backfill
coordination, startup spool recovery, and read-only operational/evidence
reporting.

## Interface

- `[store.go:SourceHead]`, `[store.go:Store]`, `[store.go:Open]`,
  `[store.go:OpenReadOnly]`, `[outbox.go:Options]`,
  `[outbox.go:OpenWithOptions]`, `[store.go:Store.Close]`,
  `[store.go:Store.BeginObjectPublication]`: Store constructors, locking
  lifecycle, and object-publication guard.
- `[store.go:ErrMissingReceipt]`, `[store.go:ErrHeadConflict]`,
  `[store.go:ErrDeviceNotConfigured]`, `[store.go:ErrDeviceMismatch]`,
  `[store.go:Store.SetDevice]`, `[store.go:Store.EnsureDevice]`,
  `[store.go:Store.Device]`, `[store.go:Store.SourceHead]`,
  `[store.go:Store.AdvanceHead]`: Device identity fencing and acknowledged
  source-head advancement.
- `[outbox.go:ErrOutboxFull]`, `[outbox.go:ErrCaptureConflict]`,
  `[outbox.go:ErrReservationMissing]`, `[outbox.go:ErrReservationTooSmall]`,
  `[outbox.go:ErrConfiguredRootUnavailable]`, `[outbox.go:ErrSpoolMismatch]`,
  `[outbox.go:CoverageComplete]`, `[outbox.go:CoverageDegraded]`,
  `[outbox.go:CoverageStatus]`, `[outbox.go:CoverageState]`,
  `[outbox.go:Reservation]`, `[outbox.go:SourceIdentity]`,
  `[outbox.go:SourceCheckpoint]`, `[outbox.go:CapturedEntry]`,
  `[outbox.go:CapturedGeneration]`, `[outbox.go:CaptureBaseState]`,
  `[outbox.go:OutboxUsage]`, `[outbox.go:GarbageCollectionReport]`,
  `[outbox.go:ConfiguredRoot]`, `[outbox.go:CaptureMetadataCharge]`,
  `[outbox.go:Store.ResolveConfiguredRoot]`, `[outbox.go:Store.ObjectPath]`,
  `[outbox.go:Store.CaptureTempDir]`, `[outbox.go:Store.ReserveCapture]`,
  `[outbox.go:Store.ReserveSourceCapture]`,
  `[outbox.go:Store.RecordSourceObservation]`,
  `[outbox.go:Store.ReleaseReservation]`,
  `[outbox.go:Store.CompleteUnchangedCapture]`,
  `[outbox.go:Store.CompleteUnchangedCaptureForBackfill]`,
  `[outbox.go:Store.CompleteRootReconciliation]`,
  `[outbox.go:Store.OutboxUsage]`, `[outbox.go:Store.Coverage]`,
  `[outbox.go:Store.CommitCapture]`,
  `[outbox.go:Store.CommitCaptureForBackfill]`,
  `[outbox.go:Store.QueueTombstone]`,
  `[outbox.go:Store.QueueTombstoneIfLatest]`, `[outbox.go:Store.CaptureBase]`,
  `[outbox.go:Store.ConfiguredRootSources]`,
  `[outbox.go:Store.ConfiguredRootSourcesPage]`,
  `[outbox.go:Store.NextGeneration]`, `[outbox.go:Store.CollectGarbage]`,
  `[outbox.go:Store.DiscardUnreferencedObjects]`: Outbox reservations, capture
  commits, coverage tracking, and spool garbage collection.
- `[ack.go:ErrAcknowledgeConflict]`, `[ack.go:ErrGenerationFailureConflict]`,
  `[ack.go:GenerationFailureClass]`, `[ack.go:GenerationFailureTransient]`,
  `[ack.go:GenerationFailureParentReceiptConflict]`,
  `[ack.go:GenerationFailurePermanent]`, `[ack.go:AcknowledgeResult]`,
  `[ack.go:Store.BindFinalizedCommit]`, `[ack.go:Store.FinalizedCommit]`,
  `[ack.go:Store.FinalizeNextManifest]`,
  `[ack.go:Store.FinalizeNextManifestForBackfill]`,
  `[ack.go:Store.RecordGenerationFailure]`,
  `[ack.go:Store.GenerationAttempts]`,
  `[ack.go:Store.DiscardRejectedGeneration]`,
  `[ack.go:Store.ResumeGeneration]`, `[ack.go:Store.AcknowledgeGeneration]`:
  Generation finalization, retry/conflict classification, and acknowledgement
  compaction.
- `[backfill.go:ErrBackfillConflict]`, `[backfill.go:ErrBackfillIncomplete]`,
  `[backfill.go:BackfillSelection]`, `[backfill.go:BackfillRoot]`,
  `[backfill.go:BackfillEntry]`, `[backfill.go:BackfillRunSpec]`,
  `[backfill.go:BackfillProgress]`, `[backfill.go:BackfillMember]`,
  `[backfill.go:BackfillPassResult]`, `[backfill.go:Store.BeginBackfill]`,
  `[backfill.go:Store.BackfillProgress]`,
  `[backfill.go:Store.BackfillSource]`,
  `[backfill.go:Store.BackfillProviderComplete]`,
  `[backfill.go:Store.FinishBackfillProvider]`,
  `[backfill.go:Store.RecordBackfillFailure]`,
  `[backfill.go:Store.SealBackfill]`, `[backfill.go:Store.CompleteBackfill]`,
  `[backfill.go:Store.BackfillRoots]`, `[backfill.go:Store.BackfillRejected]`:
  Durable backfill run/member state machine.
- `[destination.go:ErrDestinationMismatch]`,
  `[destination.go:ErrDestinationUnknown]`,
  `[destination.go:Store.EnsureDestination]`, `[lock.go:ErrStoreLocked]`:
  Server destination normalization/binding and `flock` error.
- `[recovery.go:RecoveryReport]`, `[recovery.go:Store.Recover]`,
  `[recovery.go:Store.VerifyObject]`, `[status.go:ClientSourceStatus]`,
  `[status.go:ClientStatus]`, `[status.go:Store.ClientStatus]`,
  `[status.go:Store.ClientSummary]`, `[archive_evidence.go:ArchiveEvidence]`,
  `[archive_evidence.go:ArchiveRoot]`, `[archive_evidence.go:ArchiveSource]`,
  `[archive_evidence.go:Store.ArchiveEvidence]`: Startup spool recovery, full
  object verification, opaque client status (including `LastAcceptedAt` and
  `OldestPendingCapturedAt`) and summary snapshots, and archive evidence
  export.
- `[driver_cgo.go]`, `[driver_modernc.go]`: Build-tagged SQLite drivers
  (`!windows && cgo` `sqlite3` vs. `windows || !cgo` `sqlite`).

## Invariants

- `[schema.go:Store.init]`, `[current_schema.go:currentSchema]`,
  `[driver_cgo.go:checkpointDSN]`, `[driver_modernc.go:checkpointDSN]`:
  Enforces `PRAGMA user_version <= 11` (`schemaVersion = 11`, running
  `[schema.go:versionElevenMigrationStatements]` to add
  `head_acknowledged_at`, `last_captured_at`,
  `raw_sources_last_captured_at_idx`, and
  `raw_sources_head_acknowledged_at_idx`), percent-encodes `file:` URIs with
  foreign keys and 5s busy timeout, and opens read-only handles without locks,
  migrations, or recovery (`[store.go:OpenReadOnly]`).
- `[lock.go:acquireStoreLocks]`, `[outbox.go:bindSpool]`: Canonicalizes and
  sorts checkpoint/spool lock paths (`flock` non-blocking, returning
  `ErrStoreLocked`) and binds `outbox_config.spool_path` (`ErrSpoolMismatch`
  on mismatch).
- `[store.go:Store.AdvanceHead]`, `[ack.go:requireConfiguredDeviceConn]`,
  `[ack.go:Store.AcknowledgeGeneration]`: Fences mutations against
  `device_config (id = 1)` and validates `rawsync.CommitResult`, parent
  receipt lineage, and monotonic generation increments.
- `[outbox.go:reserveCapture]`, `[outbox.go:commitCapture]`,
  `[outbox.go:validateCapturedGeneration]`: Enforces `MaxOutboxBytes`
  (recycling unreserved permanent-failure suffixes), valid `rawpath.Validate`
  entry paths with summed object sizes, reservation and observation-revision
  fencing, and non-`remote` regular spool files matching `ObjectRef` lengths.
- `[ack.go:Store.FinalizeNextManifest]`,
  `[ack.go:Store.RecordGenerationFailure]`, `[ack.go:Store.ResumeGeneration]`:
  Selects oldest unblocked eligible generation in FIFO order (`predecessor`
  acknowledged), enforces transient vs. zero-`retryAt` permanent/conflict
  rules, and preserves idempotent replay on compacted heads.
- `[backfill.go:Store.BeginBackfill]`,
  `[backfill.go:Store.FinishBackfillProvider]`,
  `[backfill.go:Store.SealBackfill]`, `[backfill.go:Store.CompleteBackfill]`,
  `[destination.go:Store.EnsureDestination]`: Enforces normalized
  `http`/`https` destination binding, immutable
  `(device_id, destination, selection)` per `RunID`, closed failure
  vocabulary, and `SealBackfill`/`CompleteBackfill` invariants backed by
  SQLite triggers (`[backfill_schema.go:versionNineMigrationStatements]`).
- `[recovery.go:Store.Recover]`, `[recovery.go:Store.VerifyObject]`,
  `[status.go:Store.ClientStatus]`, `[status.go:Store.ClientSummary]`,
  `[archive_evidence.go:Store.ArchiveEvidence]`: Preserves acknowledged heads
  and `remote` objects during recovery, verifies full SHA-256 on
  `VerifyObject`, exports path-free opaque `SourceID` hashes in `ClientStatus`
  (alongside `LastAcceptedAt` and `OldestPendingCapturedAt`), and serves
  `[status.go:Store.ClientSummary]` with aggregate counts, outbox usage,
  timestamps, and degraded-only `raw_coverage` rows without scanning
  per-source rows.

## Side Effects

- `[driver_cgo.go]`, `[driver_modernc.go]`: Registers `"sqlite3"` or `"sqlite"`
  driver with `database/sql` at package init.
- `[outbox.go:OpenWithOptions]`, `[lock.go:acquireStoreLocks]`,
  `[lock.go:releaseStoreLocks]`: Creates `<spoolDir>/objects/sha256` and
  `.tmp` (`0o700`), creates/chmods (`0o600`) and acquires/releases `flock`
  advisory lock files, and executes schema migrations
  (`[schema.go:Store.init]`).
- `[store.go]`, `[outbox.go]`, `[ack.go]`, `[backfill.go]`, `[destination.go]`,
  `[recovery.go]`: Execute `BEGIN IMMEDIATE` SQLite transactions mutating
  device config, roots, reservations, generations, objects, coverage,
  destinations, and backfill tables/triggers; `[outbox.go:CollectGarbage]`,
  `[outbox.go:DiscardUnreferencedObjects]`, and `[recovery.go:Store.Recover]`
  unlink temporary and unreferenced spool files on disk.
- `[store.go:Store.BeginObjectPublication]`, `[outbox.go]`, `[recovery.go]`:
  Acquire `publicationMu` and `objectMu` mutexes across spool/database
  transitions.

## Verification

- Run: `go test -tags fts5 ./internal/rawcheckpoint`
