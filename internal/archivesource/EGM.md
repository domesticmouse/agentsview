# internal/archivesource

## Overview

Package `archivesource` reads, validates, indexes, drains, and materializes
retained provider history from configured archive sources
(`config.ArchiveSource`), supporting both Docbank backup repositories/snapshots
and local archive directories without restoring an entire vault. It caches
compact read-only SQLite index catalogs under `cacheDir`, coordinates
single-flight scheduled and manual attachment draining into a receiving `*db.DB`
and `*syncer.Engine`, wires archive contributors into archive rebuilds, and
materializes raw session trees on demand for recovery/derivation.

## Interface

- Index & Queries (`index.go`, `reader.go`):
    - `type Index struct` (`Info docbank.BackupReaderInfo`, `ArchiveID string`)
      `[index.go:Index]`
    - `type Source struct` (`db.RawArchiveSource`, `Root db.RawArchiveRoot`)
      `[index.go:Source]`
    - `type Coverage struct` (`SupportedSources`, `SupplementalFiles`,
      `DeletionRules`) `[index.go:Coverage]`
    - `func OpenIndex(ctx context.Context, source config.ArchiveSource, cacheDir string, progress func(string)) (index *Index, retErr error)`
      `[index.go:OpenIndex]`
    - `func (i *Index) Close() error` `[index.go:Index.Close]`
    - `func (i *Index) OpenReader(ctx context.Context, path string) (*docbank.BackupReader, error)`
      `[reader.go:OpenReader]`
    - `func (i *Index) Sources(ctx context.Context, after string, limit int) ([]Source, error)`
      `[index.go:Index.Sources]`
    - `func (i *Index) Coverage(ctx context.Context) (Coverage, error)`
      `[index.go:Index.Coverage]`
    - `func (i *Index) Suppressions(ctx context.Context, deviceID string) ([]db.RawArchiveSuppression, error)`
      `[index.go:Index.Suppressions]`
- Drain Manager (`manager.go`):
    - `type DrainError struct { Err error }` + `Error() string`, `Unwrap() error`
      `[manager.go:DrainError]`
    - `type Manager struct` `[manager.go:Manager]`
    - `func NewManager(ownerCtx context.Context, cfg config.Config, database *db.DB, engine *syncer.Engine, beforeSource func(context.Context) error) (*Manager, error)`
      `[manager.go:NewManager]`
    - `func (m *Manager) Close()` `[manager.go:Manager.Close]`
    - `func (m *Manager) Drain(ctx context.Context, progress syncer.ProgressFunc) (syncer.SyncStats, error)`
      `[manager.go:Manager.Drain]`
    - `func (m *Manager) DrainScheduled(ctx context.Context) (syncer.SyncStats, error)`
      `[manager.go:Manager.DrainScheduled]`
- Rebuild, Snapshot & Retained Materialization (`rebuild.go`, `materialize.go`,
  `codex_ancestry.go`, `retained.go`):
    - `func RebuildContributors(ctx context.Context, cfg config.Config) (syncer.RebuildOptions, error)`
      `[rebuild.go:RebuildContributors]`
    - `type CodexAncestry func(context.Context, string, string) ([]string, error)`
      `[codex_ancestry.go:CodexAncestry]`
    - `var ErrSnapshotUnavailable = errors.New("owning snapshot unavailable")`
      `[materialize.go:ErrSnapshotUnavailable]`
    - `func MaterializeSnapshot(ctx context.Context, sources []config.ArchiveSource, owners []db.ArchiveSessionProvenance, provider string, limit int64) (tree *rawderive.Materialization, primary string, snapshot string, retErr error)`
      `[materialize.go:MaterializeSnapshot]`
    - `func ReadCodexSnapshot(ctx context.Context, sources []config.ArchiveSource, owners []db.ArchiveSessionProvenance, limit int64, use func(map[string]bool, []string, []string, func(context.Context, string, int64) ([]byte, error), CodexAncestry) error) (string, error)`
      `[materialize.go:ReadCodexSnapshot]`
    - `func HasRetainedSession(ctx context.Context, cfg config.Config, database *db.DB, session *db.Session, provider, native string) (bool, error)`
      `[retained.go:HasRetainedSession]`
    - `func Retained(ctx context.Context, cfg config.Config, database *db.DB, sessionID, device, native, provider, stored string, owners []db.ArchiveSessionProvenance, limit int64, use codexReadCallback) (tree *rawderive.Materialization, primary, source string, retErr error)`
      `[retained.go:Retained]`

## Invariants

- **Configuration & archive-only guard**: `OpenIndex` validates `source` before
  acquiring `cacheMu` `[index.go:OpenIndex]`. `NewManager` rejects receiving
  databases where `IsArchiveOnly` is true when `len(cfg.ArchiveSources) > 0`
  (`db.ErrArchiveOnly`) `[manager.go:NewManager]`.
- **Compact index identity, schema & pagination**: Compact backup indexes key by
  `sha256(indexVersion || RepositoryID || SnapshotID)` and directory indexes
  by `directory-<sha256(archiveID)>-<sha256(index.db)>.db`
  `[index.go:OpenIndex]`, `[directory.go:publishDirectoryIndex]`.
  `openCompactIndex` requires `version == indexVersion` (`1`), matching
  `RepositoryID`/`SnapshotID`, and non-empty `archiveID`
  `[index.go:openCompactIndex]`. `Index.Sources` rejects
  `limit <= 0 || limit > 10000` `[index.go:Index.Sources]`.
- **Saved SQLite & recovery validation**: `validateSavedDatabase` verifies exact
  column types across the 7 archive tables, `PRAGMA user_version`
  (`archiveOnly == true`), `archive_metadata` (`archive_only == "1"`,
  non-empty `archive_id`), valid `device_id`s, unique `ParserID` suppressions
  (`"trashed"`/`"deleted"`), canonical manifest auth/match, and object
  availability `[schema.go:validateSavedDatabase]`,
  `[schema.go:checkSavedSchema]`, `[schema.go:validateSources]`.
  `readRecoveryMetadata` enforces size bounds (`32 MiB` / `1024 B`) and single
  occurrences of `sessions.db`, `telemetry-install-id`, and
  `recovery-settings.json` in `application/inventory.json`
  `[recovery.go:readRecoveryMetadata]`.
- **Directory layouts, locking & lock ordering**: `directoryLayout` supports
  both flat (`sessions.db` + `raw-archive/artifacts`) and nested
  (`application/sessions.db` + vault root) directory layouts
  `[directory.go:directoryLayout]`. `openDirectoryIndex` takes a non-blocking
  exclusive `TryLock` on `application/db.write.lock` (`errDirectoryBusy` if
  held), runs `checkSavedQuiescent` (rejecting `db.CompactRecoveryPending`),
  opens `sessions.db` with `immutable=1` when quiescent or falls back to
  `?mode=ro` when SQLite sidecars (`-wal`/`-shm`/`-journal`) exist under the
  exclusive lock, and holds the lock + `artifact.Repository` until
  `Index.Close()` `[directory.go:openDirectoryIndex]`,
  `[retained.go:checkSavedQuiescent]`, `[index.go:Index.Close]`.
  `openRetainedDirectory` / `openDirectoryCandidate` take a shared `TryRLock`
  on `application/db.write.lock` and enforce strict `checkSavedQuiescent`
  (rejecting both `db.CompactRecoveryPending` and `-wal`/`-shm`/`-journal`
  sidecars) before opening `sessions.db` with `immutable=1`
  `[retained.go:openRetainedDirectory]`, `[retained.go:openDirectoryCandidate]`,
  `[retained.go:checkSavedQuiescent]`. `Manager.openIndex` opens backup
  indexes outside `engine.RunExclusive` and directory indexes inside
  `engine.RunExclusive` to prevent lock inversion
  `[manager.go:Manager.openIndex]`. `OpenReader` rejects repository ID drift
  (`db.ErrArchiveSourceConflict`) `[reader.go:OpenReader]`.
- **Scratch limits, identity & suppression policy**: Scratch materialization
  enforces `sourceScratchBytes = 16 << 30`, exact
  `object.Bytes == ref.Length`, canonical
  `"archive://<rootID>/<escapedSourceKey>"` paths, rejection of `"~"` in parser
  native IDs, suppression filtering, and `s.ID == deviceID + "~" + native`
  (`db.ErrArchiveSourceConflict` on mismatch)
  `[source.go:sourceScratchBytes]`, `[source.go:syncSource]`.
  `MaterializeSnapshot` ignores directory sources, verifies
  ownership/inventory, and binds one covered primary entry via
  `snapshotPrimaryPath` and `selectedInventory` (`nativeID + ".jsonl"` or
  `codex:` native IDs matched via `parser.CodexSessionUUIDFromFilename` +
  `parser.CodexSourceKey`), validating covered or single-version supplemental
  `tool-results/` and `subagents/` entries via `inventoryEntries`
  `[materialize.go:MaterializeSnapshot]`,
  `[materialize.go:snapshotPrimaryPath]`, `[materialize.go:selectedInventory]`,
  `[materialize.go:inventoryEntries]`.
- **Retained-archive & unbound local recovery**: `Retained` reads either a
  configured directory attachment (`"directory:" + archiveID`) or the local
  `<DataDir>/raw-archive/artifacts` vault under `database.BeginReadTx`
  (`"retained:" + archiveID`) and validates
  `"archive://<rootID>/<escapedSourceKey>"` bindings when present
  `[retained.go:Retained]`. For unbound local `"claude"` / `"codex"` sessions
  (non-`archive://`, no `"~"` in native ID), `HasRetainedSession` and
  `Retained` fall back via `unboundRetainedSource` only when `pg_sync_state`
  `artifact_local_installation_id` (if present) matches `cfg.InstallationID`,
  `rawarchive.MachineOwnedBy` confirms ownership, and
  `rawarchive.EquivalentSourcePaths` yields a unique matching accepted source
  `[retained.go:HasRetainedSession]`,
  `[seed_source.go:unboundRetainedSource]`.
- **Synchronous Codex catalog reading & ancestry**: `ReadCodexSnapshot` (and
  `Retained` when given a callback) keeps its backing reader/transaction open
  through `readCodexCatalog` for synchronous callback-leased reads, exposing
  `codexCatalogReader` (on-demand size-bounded single-file materialization
  capped at `min(limit, requested)` and rejecting `conflicts`),
  `codexCompanions` (manifest-authenticated rollouts outside the root
  inventory), `codexSnapshotPathArchived` / `codexSnapshotEntryArchived`
  (`archived_sessions` detection including `raw_archive_files` lookup for
  synthetic `replay-parent-*` paths), and `codexAncestry` /
  `codexAncestorWalk` `[materialize.go:ReadCodexSnapshot]`,
  `[materialize.go:readCodexCatalog]`, `[materialize.go:codexCatalogReader]`,
  `[materialize.go:codexCompanions]`,
  `[codex_ancestry.go:codexSnapshotPathArchived]`,
  `[codex_ancestry.go:codexSnapshotEntryArchived]`,
  `[codex_ancestry.go:codexAncestorWalk]`.
- **Single-flight drain, backoff & rebuilds**: `Manager` executes at most one
  `drainRun`; manual `Drain` awaits any active scheduled run rather than
  sharing its backoff, and errors wrap in `DrainError`
  `[manager.go:Manager.start]`. Non-transient source failures enter
  exponential backoff from `1h` up to `24h`
  (`sourceRetryInitial`..`sourceRetryMax`) keyed by completion `target`,
  bypassing immediately if `target` changes
  `[manager.go:Manager.recordFailure]`, `[targets.go:completionTarget]`.
  `waitForRepository` retries `archiveBusy` errors infinitely with `250ms..5s`
  backoff during rebuilds `[rebuild.go:waitForRepository]`.
  `RebuildContributors` populates `options.UnavailableContributorIDPrefixes`
  from non-empty `cfg.RemoteHosts` via `remotesync.HostIDPrefix`
  `[rebuild.go:RebuildContributors]`.

## Side Effects

- **Filesystem & permissions**: Creates `cacheDir` and
  `<DataDir>/archive-sources/scratch` (`0o700`), creates `.bootstrap-*`
  scratch dirs, writes SQLite files (`0o600`, exclusive open), atomically
  renames/syncs published index files, prunes stale `directory-*.db` catalogs,
  and materializes/cleans temporary snapshot trees and single-file Codex
  rollouts in `os.TempDir()` / scratch `[index.go:prepareCache]`,
  `[index.go:copyDatabase]`, `[index.go:publishIndex]`,
  `[directory.go:publishDirectoryIndex]`,
  `[manager.go:Manager.drainAttachment]`,
  `[materialize.go:MaterializeSnapshot]`, `[materialize.go:codexCatalogReader]`.
- **File locks**: Acquires `flock` on `<cache>.lock`, `<scratch>/.active`, and
  `<application>/db.write.lock` (exclusive `TryLock` in `openDirectoryIndex`;
  shared `TryRLock` in `openDirectoryCandidate`) `[index.go:withCacheLock]`,
  `[index.go:newBootstrapScratch]`, `[directory.go:openDirectoryIndex]`,
  `[retained.go:openDirectoryCandidate]`.
- **SQLite & repository I/O**: Opens read-only/immutable connections to saved
  and compact SQLite DBs, writes compact index tables via `ATTACH`/`DETACH`,
  reads Docbank snapshots/extras, `artifact.Repository`, and
  `docbank.ContentReader` vaults (`<DataDir>/raw-archive/artifacts` or
  directory vaults), queries `database.Reader()` / `database.BeginReadTx` for
  retained ownership (`HasRetainedSession`/`Retained`), and updates receiving
  `*db.DB` attachment targets, errors (truncated to `64 KiB`), `pg_sync_state`
  machine labels, and synced sessions via `syncer.Engine`
  `[schema.go:writeCompactIndex]`, `[registration.go:register]`,
  `[manager.go:Manager.drainAttachment]`, `[source.go:syncSource]`,
  `[retained.go:HasRetainedSession]`, `[retained.go:Retained]`.
- **Concurrency & logging**: Uses package `cacheMu` mutex, `Manager` background
  goroutines + mutexes, `syncer.Engine.RunExclusive`, `log.Printf` for
  unavailable/busy rebuild sources, and optional `progress` / `beforeSource`
  callbacks `[index.go:OpenIndex]`, `[manager.go:Manager.start]`,
  `[rebuild.go:RebuildContributors]`.

## Verification

- Run: `go test -tags fts5 ./internal/archivesource`
