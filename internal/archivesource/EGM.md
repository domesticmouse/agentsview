# internal/archivesource

## Overview
Package `archivesource` reads, validates, indexes, drains, and materializes retained provider history from configured archive sources (`config.ArchiveSource`), supporting both Docbank backup repositories/snapshots and local archive directories without restoring an entire vault. It caches compact read-only SQLite index catalogs under `cacheDir`, coordinates single-flight scheduled and manual attachment draining into a receiving `*db.DB` and `*syncer.Engine`, wires archive contributors into archive rebuilds, and materializes raw session trees on demand for recovery/derivation.

## Interface
- Index & Queries (`index.go`, `reader.go`):
  - `type Index struct` (`Info docbank.BackupReaderInfo`, `ArchiveID string`) `[index.go:Index]`
  - `type Source struct` (`db.RawArchiveSource`, `Root db.RawArchiveRoot`) `[index.go:Source]`
  - `type Coverage struct` (`SupportedSources`, `SupplementalFiles`, `DeletionRules`) `[index.go:Coverage]`
  - `func OpenIndex(ctx context.Context, source config.ArchiveSource, cacheDir string, progress func(string)) (index *Index, retErr error)` `[index.go:OpenIndex]`
  - `func (i *Index) Close() error` `[index.go:Index.Close]`
  - `func (i *Index) OpenReader(ctx context.Context, path string) (*docbank.BackupReader, error)` `[reader.go:OpenReader]`
  - `func (i *Index) Sources(ctx context.Context, after string, limit int) ([]Source, error)` `[index.go:Index.Sources]`
  - `func (i *Index) Coverage(ctx context.Context) (Coverage, error)` `[index.go:Index.Coverage]`
  - `func (i *Index) Suppressions(ctx context.Context, deviceID string) ([]db.RawArchiveSuppression, error)` `[index.go:Index.Suppressions]`
- Drain Manager (`manager.go`):
  - `type DrainError struct { Err error }` + `Error() string`, `Unwrap() error` `[manager.go:DrainError]`
  - `type Manager struct` `[manager.go:Manager]`
  - `func NewManager(ownerCtx context.Context, cfg config.Config, database *db.DB, engine *syncer.Engine, beforeSource func(context.Context) error) (*Manager, error)` `[manager.go:NewManager]`
  - `func (m *Manager) Close()` `[manager.go:Manager.Close]`
  - `func (m *Manager) Drain(ctx context.Context, progress syncer.ProgressFunc) (syncer.SyncStats, error)` `[manager.go:Manager.Drain]`
  - `func (m *Manager) DrainScheduled(ctx context.Context) (syncer.SyncStats, error)` `[manager.go:Manager.DrainScheduled]`
- Rebuild & Snapshot Materialization (`rebuild.go`, `materialize.go`):
  - `func RebuildContributors(ctx context.Context, cfg config.Config) (syncer.RebuildOptions, error)` `[rebuild.go:RebuildContributors]`
  - `func MaterializeSnapshot(ctx context.Context, sources []config.ArchiveSource, owners []db.ArchiveSessionProvenance, provider string, limit int64) (tree *rawderive.Materialization, primary string, snapshot string, retErr error)` `[materialize.go:MaterializeSnapshot]`

## Invariants
- **Configuration & archive-only guard**: `OpenIndex` validates `source` before acquiring `cacheMu` `[index.go:OpenIndex]`. `NewManager` rejects receiving databases where `IsArchiveOnly` is true when `len(cfg.ArchiveSources) > 0` (`db.ErrArchiveOnly`) `[manager.go:NewManager]`.
- **Compact index identity, schema & pagination**: Compact backup indexes key by `sha256(indexVersion || RepositoryID || SnapshotID)` and directory indexes by `directory-<sha256(archiveID)>-<sha256(index.db)>.db` `[index.go:OpenIndex]`, `[directory.go:publishDirectoryIndex]`. `openCompactIndex` requires `version == indexVersion` (`1`), matching `RepositoryID`/`SnapshotID`, and non-empty `archiveID` `[index.go:openCompactIndex]`. `Index.Sources` rejects `limit <= 0 || limit > 10000` `[index.go:Index.Sources]`.
- **Saved SQLite & recovery validation**: `validateSavedDatabase` verifies exact column types across the 7 archive tables, `PRAGMA user_version` (`archiveOnly == true`), `archive_metadata` (`archive_only == "1"`, non-empty `archive_id`), valid `device_id`s, unique `ParserID` suppressions (`"trashed"`/`"deleted"`), canonical manifest auth/match, and object availability `[schema.go:validateSavedDatabase]`, `[schema.go:checkSavedSchema]`, `[schema.go:validateSources]`. `readRecoveryMetadata` enforces size bounds (`32 MiB` / `1024 B`) and single occurrences of `sessions.db`, `telemetry-install-id`, and `recovery-settings.json` in `application/inventory.json` `[recovery.go:readRecoveryMetadata]`.
- **Directory locking & lock ordering**: `openDirectoryIndex` takes a non-blocking `TryLock` on `application/db.write.lock` (`errDirectoryBusy` if held) and holds the lock + `artifact.Repository` until `Index.Close()` `[directory.go:openDirectoryIndex]`, `[index.go:Index.Close]`. `Manager.openIndex` opens backup indexes outside `engine.RunExclusive` and directory indexes inside `engine.RunExclusive` to prevent lock inversion `[manager.go:Manager.openIndex]`. `OpenReader` rejects repository ID drift (`db.ErrArchiveSourceConflict`) `[reader.go:OpenReader]`.
- **Scratch limits, identity & suppression policy**: Scratch materialization enforces `sourceScratchBytes = 16 << 30`, exact `object.Bytes == ref.Length`, canonical `"archive://<rootID>/<escapedSourceKey>"` paths, rejection of `"~"` in parser native IDs, suppression filtering, and `s.ID == deviceID + "~" + native` (`db.ErrArchiveSourceConflict` on mismatch) `[source.go:sourceScratchBytes]`, `[source.go:syncSource]`. `MaterializeSnapshot` ignores directory sources, verifies ownership/inventory, and requires exactly one covered primary `.jsonl` version `[materialize.go:MaterializeSnapshot]`, `[materialize.go:selectedInventory]`.
- **Single-flight drain & backoff**: `Manager` executes at most one `drainRun`; manual `Drain` awaits any active scheduled run rather than sharing its backoff, and errors wrap in `DrainError` `[manager.go:Manager.start]`. Non-transient source failures enter exponential backoff from `1h` up to `24h` (`sourceRetryInitial`..`sourceRetryMax`) keyed by completion `target`, bypassing immediately if `target` changes `[manager.go:Manager.recordFailure]`, `[targets.go:completionTarget]`. `waitForRepository` retries `archiveBusy` errors infinitely with `250ms..5s` backoff during rebuilds `[rebuild.go:waitForRepository]`.

## Side Effects
- **Filesystem & permissions**: Creates `cacheDir` and `<DataDir>/archive-sources/scratch` (`0o700`), creates `.bootstrap-*` scratch dirs, writes SQLite files (`0o600`, exclusive open), atomically renames/syncs published index files, prunes stale `directory-*.db` catalogs, and materializes/cleans temporary snapshot trees in `os.TempDir()` / scratch `[index.go:prepareCache]`, `[index.go:copyDatabase]`, `[index.go:publishIndex]`, `[directory.go:publishDirectoryIndex]`, `[manager.go:Manager.drainAttachment]`, `[materialize.go:MaterializeSnapshot]`.
- **File locks**: Acquires `flock` on `<cache>.lock`, `<scratch>/.active`, and `<application>/db.write.lock` `[index.go:withCacheLock]`, `[index.go:newBootstrapScratch]`, `[directory.go:openDirectoryIndex]`.
- **SQLite & repository I/O**: Opens read-only/immutable connections to saved and compact SQLite DBs, writes compact index tables via `ATTACH`/`DETACH`, reads Docbank snapshots/extras and `artifact.Repository` objects, and updates receiving `*db.DB` attachment targets, errors (truncated to `64 KiB`), `pg_sync_state` machine labels, and synced sessions via `syncer.Engine` `[schema.go:writeCompactIndex]`, `[registration.go:register]`, `[manager.go:Manager.drainAttachment]`, `[source.go:syncSource]`.
- **Concurrency & logging**: Uses package `cacheMu` mutex, `Manager` background goroutines + mutexes, `syncer.Engine.RunExclusive`, `log.Printf` for unavailable/busy rebuild sources, and optional `progress` / `beforeSource` callbacks `[index.go:OpenIndex]`, `[manager.go:Manager.start]`, `[rebuild.go:RebuildContributors]`.

## Verification
- Run: `go test -tags fts5 ./internal/archivesource`
