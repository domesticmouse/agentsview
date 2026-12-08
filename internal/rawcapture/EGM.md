# internal/rawcapture

## Overview
Package `rawcapture` captures provider-owned raw source files and live SQLite databases into the local `rawcheckpoint.Store` outbox without parsing transcript contents, using root-scoped `*os.Root` containment, TOCTOU identity verification, append-only prefix optimization, and platform-specific SQLite online backups.

## Interface
- `[capturer.go:ErrSourceChanged]`, `[capturer.go:ErrUnsupportedSnapshot]`, `[capturer.go:ErrUnsupportedProvider]`: Sentinel errors for source mutation races, unsupported snapshot modes, and unsupported providers.
- `[capturer.go:Status]`, `[capturer.go:StatusCaptured]`, `[capturer.go:StatusUnchanged]`, `[capturer.go:StatusDegraded]`, `[capturer.go:StatusRejected]`, `[capturer.go:Result]`: Capture outcome status enum and result struct (`Status`, `CaptureID`, `Source`).
- `[capturer.go:Capturer]`, `[capturer.go:New]`, `[capturer.go:Capturer.Capture]`, `[capturer.go:Capturer.CaptureForBackfill]`: Main capture coordinator and its standard and backfill-bound entry points.
- `[sqlite_snapshot.go:SnapshotSQLite]`: Standalone SQLite online backup helper that writes a `PRAGMA journal_mode=DELETE` snapshot to a non-existent destination without using the upload spool.
- `[identity_unix.go]`, `[identity_linux.go]`, `[identity_windows.go]`: Build-tagged live file identity (`stableFileIdentity`) implementations (`!windows && (!linux || mips...)`, `linux && !mips...`, `windows`).
- `[checkpoint_identity_darwin.go]`, `[checkpoint_identity_other.go]`: Platform-specific persisted checkpoint identity (`checkpointFileIdentity`) implementations using `internal/volumeid` on Darwin and delegating to `stableFileIdentity` on `!darwin`.
- `[sqlite_snapshot_cgo.go]`, `[sqlite_snapshot_modernc.go]`, `[sqlite_snapshot_modernc_windows.go]`: Build-tagged SQLite online backup drivers (`!windows && cgo` via `go-sqlite3` and `windows` via `modernc.org/sqlite`).

## Invariants
- `[capturer.go:Capturer.CaptureForBackfill]`: Rejects empty `runID` with `rawcheckpoint.ErrBackfillConflict`; already-bound backfill members return `StatusUnchanged` with their bound `CaptureID` (or `ErrBackfillIncomplete` if `"invalidated"`).
- `[capturer.go:Capturer.capture]`: Enforces supported `(Shape, Snapshot)` capability pairs; converts `rawcheckpoint.ErrOutboxFull` into `StatusDegraded` and `rawsync.ErrCanonicalTooLarge` into `StatusRejected`; disables unchanged shortcuts when `base.PermanentlyRejected` is true; re-validates canonical manifest upload limits and releases reservations/objects under `context.WithoutCancel(ctx)` on uncommitted failure.
- `[capturer.go:Capturer.observePlan]`, `[files.go:openCapturePlanScope]`, `[files.go:(*Capturer).captureFile]`, `[files.go:(*Capturer).captureAppendFile]`, `[files.go:(*Capturer).captureReusedFile]`, `[files.go:(*Capturer).verifyCapturedFile]`: Confines all file reads within `*os.Root` scopes (`CaptureRoot`, `ConfiguredRoot`, `SidecarRoots`), requires regular non-negative files with matching `os.SameFile`, `stableFileInfo`, `stableFileIdentity`, and SHA-256 digests before and after reading (`ErrSourceChanged` on drift), and never overwrites existing spool objects with mismatched size or hash (`[files.go:(*Capturer).installObject]`).
- `[sqlite_snapshot.go:openSQLiteSnapshotSource]`, `[sqlite_snapshot.go:runSQLiteBackup]`, `[sqlite_snapshot.go:SnapshotSQLite]`, `[sqlite_snapshot_cgo.go:rawcaptureSQLiteIdentity]`: Pins the source FD and a `ReadOnly: true` snapshot transaction, checks driver connection identity (`sqlite3_sourceid` + `VFS` on CGO, `SQLITE_FCNTL_WIN32_GET_HANDLE` on Windows), enforces outbox size limits (`ErrOutboxFull`), and re-verifies source identity after backup.

## Side Effects
- `[capturer.go:Capturer.capture]`, `[files.go:(*Capturer).installObject]`: Resolves configured roots, records source observations, reserves/releases outbox capacity, creates/removes temporary spool files, fsyncs object directory hierarchies, atomically installs objects (`atomicfile.Replace`), commits or rolls back generations in `rawcheckpoint.Store`, triggers `CollectGarbage` when replacing rejected bases, and logs via `log.Printf` on oversized manifest rejection.
- `[sqlite_snapshot.go:(*Capturer).snapshotSQLitePlan]`, `[sqlite_snapshot.go:SnapshotSQLite]`, `[sqlite_snapshot_cgo.go:sqliteOnlineBackup]`, `[sqlite_snapshot_modernc.go:sqliteOnlineBackup]`: Creates temporary/destination SQLite files (`0o600`), runs online backups and `PRAGMA journal_mode=DELETE`, and allocates/frees C/TLS handle inspection state (`sqlite3_free`, `tls.Alloc`/`tls.Free`).

## Verification
- Run: `go test -tags fts5 ./internal/rawcapture`
