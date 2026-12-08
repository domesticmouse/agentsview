# internal/rawupload

## Overview
Package `rawupload` drains finalized raw-capture generations from the durable laptop outbox (`*rawcheckpoint.Store`) over an injected upload `Transport`, negotiating missing objects, uploading staged files, binding server commit receipts, and classifying transient, conflict, or permanent failures.

## Interface
- `[uploader.go:ErrPermanentFailure]`: Sentinel error joined onto unrecoverable upload/manifest rejection errors.
- `[uploader.go:Transport]`: Interface defining `MissingObjects`, `UploadObject`, and `CommitManifest`.
- `[uploader.go:Result]`: Summary struct (`CaptureID`, `ManifestID`, `Receipt`, `Generation`, `Uploaded`, `UploadedBytes`) containing no source content or credentials.
- `[uploader.go:Uploader]`, `[uploader.go:New]`, `[uploader.go:Uploader.UploadNext]`, `[uploader.go:Uploader.UploadNextForBackfill]`: Uploader constructor and single-generation drain entry points (standard and backfill-scoped).

## Invariants
- `[uploader.go:Uploader.UploadNextForBackfill]`: Rejects an empty `runID` with `rawcheckpoint.ErrBackfillConflict`.
- `[uploader.go:Uploader.uploadNext]`, `[uploader.go:missingObjects]`: Finalizes the next ready manifest; if `store.FinalizedCommit` is already recorded, skips upload/commit and proceeds straight to `AcknowledgeGeneration`. Otherwise deduplicates `manifest.Entries[*].Objects`, queries `MissingObjects` in chunks of `2048` (`missingObjectBatchSize`), uploads missing objects, commits the manifest, persists the commit receipt via `BindFinalizedCommit`, and only then acknowledges the generation.
- `[uploader.go:Uploader.recordFailure]`, `[uploader.go:transientBackoff]`: Maps `rawclient.CodeHeadConflict` to `GenerationFailureParentReceiptConflict` and immediately calls `ResumeGeneration`; maps `CodeInvalidRequest`, `CodeChecksumMismatch`, or HTTP 413 (`Code != CodeInternal`) to `GenerationFailurePermanent` returning `errors.Join(ErrPermanentFailure, cause)`; maps all other errors to `GenerationFailureTransient` with exponential backoff starting at `1m`, doubling per attempt, and capped at `1h`.

## Side Effects
- `[uploader.go:Uploader.uploadNext]`: Opens staged object files read-only via `os.Open(u.store.ObjectPath(object))` and performs network calls via `Transport` (`MissingObjects`, `UploadObject`, `CommitManifest`).
- `[uploader.go:Uploader.uploadNext]`, `[uploader.go:Uploader.recordFailure]`: Mutates `*rawcheckpoint.Store` (`FinalizeNextManifest`, `FinalizeNextManifestForBackfill`, `BindFinalizedCommit`, `AcknowledgeGeneration`, `ResumeGeneration`, `RecordGenerationFailure`).

## Verification
- Run: `go test -tags fts5 ./internal/rawupload`
