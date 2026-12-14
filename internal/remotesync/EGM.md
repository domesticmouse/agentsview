# remotesync

## Overview

Implements remote-host transcript synchronization over HTTP or SSH (`Source`),
including target authorization and forbidden-root exclusion (`ResolveTargets`,
`SelectAllowedTargets`, `SelectAllowedFiles`), manifest building and bounded
streaming decode (`BuildManifest`, `DecodeManifest`), PAX tar archive streaming
with SQLite online snapshots and `.jsonl` append deltas, fail-closed archive
extraction, persistent mirror locking/diffing/journaling
(`MirrorChangeJournal`), origin metadata serving, and atomic multi-host
preparation and rebuild/active-import lifecycle management
(`PrepareRemoteSyncs`, `RemoteSync`).

## Interface

- Preparation & Lifecycle (`prepare.go`, `http.go`, `cleanup_registry.go`):
  `ErrDuplicateMirrorLock`, `ErrPreparedInUse`, `ErrPreparedClosed`,
  `HostError`, `PreparedRemoteSyncs` (`BorrowRebuildOptions`, `Close`,
  `Commit`), `PreparedRemote` (`Root`, `Targets`, `ImportActive`,
  `RebuildContributor`, `Commit`, `Close`), `PrepareRemoteSyncs`,
  `PrepareAvailableRemoteSyncs`, `RemoteSync` (`Run`, `Prepare`),
  `RemoteSyncLifecycle`, `PreparedCleanupError` (`RetryCleanup`),
  `PendingCleanupError`, `CleanupRegistry` (`Run`, `RunCtx`)
  `[prepare.go:PrepareRemoteSyncs]`,
  `[prepare.go:PrepareAvailableRemoteSyncs]`,
  `[prepare.go:PreparedRemoteSyncs]`, `[prepare.go:PreparedRemote]`,
  `[http.go:RemoteSync]`, `[cleanup_registry.go:CleanupRegistry]`,
  `[cleanup_registry.go:CleanupRegistry.RunCtx]`.
- Target Resolution & Serve Authorization (`resolve.go`, `serve.go`):
  `ResolveTargets`, `TargetSetAllowed`, `SelectAllowedTargets`,
  `SelectAllowedFiles`, `ErrTargetNotAllowed`, `ErrFileNotAllowed`,
  `ErrManifestUnsupported`, `ServeManifest`, `ArchivePlan` (`Write`),
  `PlanArchive` `[resolve.go:ResolveTargets]`,
  `[resolve.go:SelectAllowedTargets]`, `[resolve.go:SelectAllowedFiles]`,
  `[serve.go:ServeManifest]`, `[serve.go:PlanArchive]`.
- Transport, Protocol & Compression (`source.go`, `http_source.go`,
  `protocol.go`, `zstd.go`): `Source`, `ProgressReporter`,
  `OriginMetadataSource`, `ArchiveEncoding` (`ArchiveEncodingNone`,
  `ArchiveEncodingGzip`, `ArchiveEncodingZstd`), `ArchiveStream`, `HTTPSource`
  (`Archive`, `Manifest`, `Targets`, `OriginMetadata`), `StatusError`,
  `IncompatibleProtocolError`, `ProtocolVersion` (`2`), `ProtocolHeader`,
  `SetProtocolHeader`, `ValidateProtocolHeader`, `NewZstdReader`,
  `NewZstdWriter` `[source.go:Source]`, `[http_source.go:HTTPSource]`,
  `[protocol.go:ProtocolVersion]`, `[zstd.go:NewZstdReader]`,
  `[zstd.go:NewZstdWriter]`.
- Manifest, Mirror & Journal (`manifest.go`, `manifest_decode.go`, `mirror.go`,
  `mirror_journal.go`): `ManifestEntry`, `Manifest`, `BuildManifest`,
  `DecodeManifest`, `MirrorDir`, `MirrorDelta` (`Close`),
  `ApplyMirrorDeletions`, `RemoveMirrorTypeConflicts`,
  `RemoveMirrorFetchFiles`, `MirrorLockHandle`, `AcquireMirrorLock`,
  `ErrUnsupportedMirrorJournal`, `ErrUnreadableMirrorJournal`,
  `ErrMalformedMirrorJournal`, `FullImportReason`, `MirrorChangeEntry`,
  `MirrorChangeJournal`, `JournalMergeStats` `[manifest.go:BuildManifest]`,
  `[manifest_decode.go:DecodeManifest]`, `[mirror.go:AcquireMirrorLock]`,
  `[mirror_journal.go:MirrorChangeJournal]`.
- Archive Streaming, Extraction, Paths & Errors (`archive.go`, `extract.go`,
  `paths.go`, `failure.go`): `WriteArchive`, `WriteArchiveFiles`,
  `ExtractTarStream`, `RemapToRemotePath`, `RemappedDir`,
  `SafeRemappedRemotePath`, `PathWithinForbiddenRoots`, `FailureSummary`,
  `IsHostUnavailable`, `IsConnectionRefused` `[archive.go:WriteArchive]`,
  `[archive.go:WriteArchiveFiles]`, `[extract.go:ExtractTarStream]`,
  `[paths.go:SafeRemappedRemotePath]`, `[failure.go:FailureSummary]`.
- Import, Delta Execution, Origin Metadata & Types (`import.go`,
  `delta_import.go`, `origin_metadata.go`, `types.go`): `Importer`
  (`ImportExtracted`, `PreparePending`), `HostIDPrefix`, `JournalOutcome`,
  `DeltaImportRequest`, `CachePruneStats`, `PreparedDeltaImport` (`Execute`),
  `OriginMetadataRequest`, `OriginMetadataResponse`, `ServeOriginMetadata`,
  `SyncStats` (`ArchiveChanged`, `ChangedArchive`, `ProcessingComplete`,
  `MarshalJSONTo`, `UnmarshalJSONFrom`), `TargetSet` (`AllExtraFiles`,
  `HasFileScopedAgents`, `HasSanitizedFileScopedAgents`, `IsEmpty`,
  `SplitFileScoped`, `DeltaAllowedRoots`), `ArchiveRequest`, `DeltaAppend`
  `[import.go:Importer.ImportExtracted]`,
  `[delta_import.go:Importer.PreparePending]`,
  `[delta_import.go:PreparedDeltaImport.Execute]`,
  `[origin_metadata.go:ServeOriginMetadata]`, `[types.go:SyncStats]`,
  `[types.go:SyncStats.ChangedArchive]`, `[types.go:TargetSet]`.

## Invariants

- Target resolution and serve authorization fail closed: symlinked
  roots/escapes, unsafe Aider home roots, remote-host-blocked agents,
  non-local `SourceMachines`, sanitized file-scoped manifests
  (`ErrManifestUnsupported`), and unauthorized `TargetSet` or `DeltaFiles`
  selections are rejected; forbidden-root filtering deletes both `Dirs[agent]`
  and `Files[agent]` on file-scoped loss rather than degrading to raw
  directories `[resolve.go:ResolveTargets]`,
  `[resolve.go:SelectAllowedTargets]`, `[resolve.go:SelectAllowedFiles]`,
  `[serve.go:ServeManifest]`, `[serve.go:PlanArchive]`.
- Path remapping and tar extraction enforce strict confinement
  (`SafeRemappedRemotePath`, `PathWithinForbiddenRoots`, `ExtractTarStream`):
  `..` traversal is rejected, symlinks and special files are skipped, only
  self-referential hardlinks are tolerated, partial files are deleted on short
  writes, and archives require a trailing 1024-byte zero end marker
  `[extract.go:ExtractTarStream]`, `[paths.go:SafeRemappedRemotePath]`,
  `[paths.go:PathWithinForbiddenRoots]`.
- Archive deltas and SQLite snapshots preserve consistency: `.jsonl` appends
  require positive offset and 64 KiB tail-SHA256 match and truncate back on
  write failure; SQLite snapshots (`state.db`, `threads.db`, summaries DB) use
  online backup under a pinned `BEGIN`/`ROLLBACK` transaction capped at 1,000
  stall steps; Windsurf exports strip WAL/SHM and sanitize state
  `[append.go:writeArchiveAppend]`, `[archive.go:WriteArchive]`,
  `[sqlite_snapshot.go:writeSQLiteSnapshot]`.
- Protocol, HTTP, and decode bounds are pinned:
  `X-AgentsView-Remote-Sync-Version` must equal `"2"`, zstd window is capped
  at 8 MiB, manifest decode caps each entry at 256 KiB, `StatusError.Detail`
  reads cap at 4 KiB, HTTPS idle read timeouts disable HTTP/2 keepalives for
  per-connection deadlines, and `FailureSummary` scrubs remote URLs/bodies
  `[protocol.go:ValidateProtocolHeader]`, `[zstd.go:NewZstdReader]`,
  `[manifest_decode.go:DecodeManifest]`, `[http_source.go:HTTPSource]`,
  `[failure.go:FailureSummary]`.
- Multi-host preparation detects duplicate canonical mirror lock paths
  (`ErrDuplicateMirrorLock`), acquires mirror locks in deterministic sorted
  order with `<= 4` concurrent workers, enforces borrow/close guards
  (`ErrPreparedInUse`, `ErrPreparedClosed`), and retains failed cleanups via
  `CleanupRegistry` (`*PendingCleanupError`, `*PreparedCleanupError`) until
  `RetryCleanup()` succeeds; `CleanupRegistry.RunCtx` acquires `r.mu` via
  `lockctx.Lock` so waiting callers cancel with `ctx`
  `[prepare.go:PrepareRemoteSyncs]`,
  `[prepare.go:PreparedRemoteSyncs.BorrowRebuildOptions]`,
  `[prepare.go:PreparedRemoteSyncs.Close]`,
  `[cleanup_registry.go:CleanupRegistry.Run]`,
  `[cleanup_registry.go:CleanupRegistry.RunCtx]`,
  `[http.go:PreparedCleanupError.RetryCleanup]`.
- Mirror change journals validate schema version `1`, reject unknown JSON
  fields, enforce strictly ascending unique paths within 8,192 entries / 2 MiB
  (overflowing large deltas to full imports), and retire or update
  `RequiredDataVersion` only on complete processing (`ProcessingComplete()`);
  `SyncStats.ArchiveChanged` (`json:"-"`, exposed via `ChangedArchive()`)
  tracks archive mutations from `engineStats.ChangedArchive()`
  (`ImportExtracted`, `PreparedDeltaImport.Execute`) and
  `applyActiveOriginMetadata` `[mirror_journal.go:MirrorChangeJournal]`,
  `[delta_import.go:Importer.PreparePending]`,
  `[delta_import.go:PreparedDeltaImport.Execute]`,
  `[import.go:Importer.ImportExtracted]`,
  `[prepare.go:PreparedRemote.applyActiveOriginMetadata]`,
  `[types.go:SyncStats.ChangedArchive]`.

## Side Effects

- Performs outbound HTTP/HTTPS requests (`Targets`, `Manifest`, `Archive`,
  `OriginMetadata`) with per-connection idle read deadlines and progress
  callbacks `[http_source.go:HTTPSource]`, `[http.go:RemoteSync.Run]`.
- Reads/walks local agent roots and stats SQLite DBs/WALs; writes temporary
  SQLite online snapshots, sanitized Windsurf DBs, spill lists, spool
  archives, extracted mirror trees, appended `.jsonl` files, atomic
  `.changes.json` journals with parent directory `fsync`, and
  `<mirrorRoot>.lock` `flock` files `[archive.go:WriteArchive]`,
  `[extract.go:ExtractTarStream]`, `[mirror.go:AcquireMirrorLock]`,
  `[mirror_journal.go:MirrorChangeJournal]`, `[transfer.go:Close]`.
- Reads and writes SQLite sync/archive state (`RecordRemoteMachineOrigin`,
  `LoadRemoteOriginMetadataCursor`, `ApplyRemoteOriginMetadata`,
  `LoadRemoteSkippedFiles*`, `ReplaceRemoteSkippedFiles`,
  `ApplyRemoteSkippedFileChanges`, `SetRemoteImportDataVersion`,
  `RecordRemoteSyncOutcome`, `GetSyncState`/`SetSyncState`) serialized under
  `syncpkg.HoldWriteTurn` `[prepare.go:RemoteSync.Prepare]`,
  `[import.go:Importer.ImportExtracted]`,
  `[delta_import.go:PreparedDeltaImport.Execute]`,
  `[origin_metadata.go:ServeOriginMetadata]`, `[write_turn.go:serialize]`.
- Spawns up to 4 concurrent preparation workers, uses `sync.Mutex` (including
  `lockctx.Lock` in `CleanupRegistry.RunCtx`) and lock-ordering channels, and
  logs sync/cleanup diagnostics via `log.Printf`
  `[prepare.go:PrepareRemoteSyncs]`,
  `[cleanup_registry.go:CleanupRegistry.Run]`,
  `[cleanup_registry.go:CleanupRegistry.RunCtx]`, `[http.go:RemoteSync.Run]`.

## Verification

- Run: `go test -tags fts5 ./internal/remotesync`
