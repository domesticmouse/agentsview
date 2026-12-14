# internal/artifact

## Overview

Package `artifact` implements AgentsView's immutable, content-addressed session
artifact format, Docbank vault repository, bidirectional folder-based transport,
bounded SQLite export/import coordinators, and single-session HTTP push wire
codec. It exports owned sessions into immutable NDJSON segments, JSON manifests,
and monotonic sequence checkpoints, exchanges wire-encoded artifacts with peer
folders via an advisory-locked sequence journal, imports and validates peer
session closures back into SQLite, and encodes/decodes self-contained
single-session push envelopes.

## Interface

- Logical Store, Addressing & Errors (`store.go`, `wire.go`, `limits.go`):
    - `type Kind string` (`KindCheckpoints`, `KindManifests`, `KindSegments`,
      `KindMeta`, `KindRaw`) `[wire.go:KindCheckpoints]`, `[store.go:Kind]`
    - `type Ref struct`, `type Identity struct`, `type Entry struct`,
      `type Cursor string`, `type Page struct`, `type CreateResult struct`,
      `type PhysicalWrite struct`, `type LooseBacklog struct`,
      `type PackResult struct`, `type WorkBudget struct`,
      `type MaintenanceResult struct` `[store.go:Ref]`, `[store.go:Identity]`,
      `[store.go:Entry]`, `[store.go:CreateResult]`
    - `type RawSourceRef struct`, `type MetadataPin struct`,
      `func ValidateRawSource(raw *RawSourceRef) error`
      `[wire.go:RawSourceRef]`, `[wire.go:MetadataPin]`,
      `[wire.go:ValidateRawSource]`
    - `var ErrArtifactInvalid`, `var ErrArtifactNotFound`,
      `var ErrArtifactConflict`, `var ErrArtifactCorrupt`,
      `var ErrArtifactUnsupported`, `var ErrArtifactExportRejected`,
      `var ErrArtifactExportUnsettled`, `type ArtifactOpError struct`
      `[wire.go:ErrArtifactInvalid]`, `[store.go:ErrArtifactCorrupt]`,
      `[store.go:ArtifactOpError]`, `[limits.go:ErrArtifactExportRejected]`,
      `[limits.go:ErrArtifactExportUnsettled]`
    - `const MaxManifestSegments = 16` `[limits.go:MaxManifestSegments]`
    - `type VerifiedReader interface`, `type ArtifactStore interface`,
      `type OriginIterator interface`, `type EntryIterator interface`
      `[store.go:VerifiedReader]`, `[store.go:ArtifactStore]`,
      `[store.go:OriginIterator]`, `[store.go:EntryIterator]`
    - `func NewRef(origin string, kind Kind, name string) (Ref, error)`,
      `func NewIdentity(sha256 string, size int64) (Identity, error)`
      `[store.go:NewRef]`, `[store.go:NewIdentity]`
- Repository, Docbank Adapter & Origin Identity (`repository.go`,
  `store_docbank.go`, `origin.go`):
    - `type Repository struct`,
      `func OpenRepository(ctx context.Context, dataDir string) (*Repository, error)`
      `[repository.go:Repository]`, `[repository.go:OpenRepository]`
    - `func OpenExistingRepository(ctx context.Context, root string) (*Repository, error)`
      `[repository.go:OpenExistingRepository]`
    - `Content()`, `CreateBackup(...)`, `Closed()`, `Close()` on `*Repository`
      `[repository.go:Repository]`
    - `type ContentReaderOpener struct` (`Reader *docbank.ContentReader`),
      `(r ContentReaderOpener) Open(ctx context.Context, ref Ref) (Entry, VerifiedReader, error)`
      — adapts a borrowed `*docbank.ContentReader` without transferring
      ownership `[store_docbank.go:ContentReaderOpener]`,
      `[store_docbank.go:ContentReaderOpener.Open]`
    - `func EnsureOrigin(ctx context.Context, database *db.DB) (string, error)`,
      `func AdoptOrigin(ctx context.Context, database *db.DB, origin string) error`,
      `func StoredOrigin(ctx context.Context, database *db.DB) (string, error)`
      `[origin.go:EnsureOrigin]`, `[origin.go:AdoptOrigin]`,
      `[origin.go:StoredOrigin]`
- Wire Codec & Folder Transport (`wire_codec.go`, `transport.go`,
  `transport_folder.go`, `transport_folder_pull.go`,
  `transport_folder_push.go`, `transport_publication_store.go`):
    - `type WireCodec string` (`WireCodecIdentity`, `WireCodecZstd`),
      `type WireRef struct`, `type WireLimits struct`
      `[wire_codec.go:WireCodec]`, `[wire_codec.go:WireRef]`,
      `[wire_codec.go:WireLimits]`
    - `func ToWireRef(ref Ref) (WireRef, error)`,
      `func FromWireRef(origin string, kind Kind, name string) (Ref, error)`
      `[wire_codec.go:ToWireRef]`, `[wire_codec.go:FromWireRef]`
    - `func EncodeWire(ctx context.Context, ref Ref, src io.Reader, dst io.Writer) error`,
      `func DecodeWire(ctx context.Context, wireRef WireRef, src io.Reader, dst io.Writer, limits WireLimits) error`
      `[wire_codec.go:EncodeWire]`, `[wire_codec.go:DecodeWire]`
    - `type Transport interface`, `type ExchangeResult struct`,
      `type FolderTransportOptions struct`,
      `type FolderTransportStateStore interface` `[transport.go:Transport]`,
      `[transport.go:ExchangeResult]`, `[transport.go:FolderTransportOptions]`,
      `[transport.go:FolderTransportStateStore]`
    - `func OpenFolderTransport(target string, opts FolderTransportOptions) (Transport, error)`,
      `func PathsOverlap(left, right string) (bool, error)`
      `[transport_folder.go:OpenFolderTransport]`,
      `[transport_folder.go:PathsOverlap]`
- Export, Import & Sync Orchestration (`export.go`, `import.go`, `sync.go`):
    - `type ExportOptions struct`, `type ExportResult struct`,
      `func ExportToStore(ctx context.Context, database artifactExportStore, store ArtifactStore, opts ExportOptions) (ExportResult, error)`
      `[export.go:ExportOptions]`, `[export.go:ExportResult]`,
      `[export.go:ExportToStore]`
    - `type ImportResult struct`, `type StoreImportCoordinator struct`,
      `func NewStoreImportCoordinator(database *db.DB, store ArtifactStore, localOrigin string) *StoreImportCoordinator`
      `[import.go:ImportResult]`, `[import.go:StoreImportCoordinator]`,
      `[import.go:NewStoreImportCoordinator]`
    - `RecordChanged(...)`, `Finalize(...)` on `*StoreImportCoordinator`
      `[import.go:StoreImportCoordinator]`
    - `type SyncOptions struct`, `type SyncResult struct`,
      `func Sync(ctx context.Context, database *db.DB, opts SyncOptions) (SyncResult, error)`
      `[sync.go:SyncOptions]`, `[sync.go:SyncResult]`, `[sync.go:Sync]`
    - `func SyncWithRepository(ctx context.Context, database *db.DB, repository *Repository, opts SyncOptions) (SyncResult, error)`
      `[sync.go:SyncWithRepository]`
- Single-Session Push Wire (`session_push.go`):
    - `const MaxSessionPushBytes int64 = 64 << 20`,
      `var ErrSessionPushFutureDataVersion`, `type SessionPushEnvelope struct`
      `[session_push.go:MaxSessionPushBytes]`,
      `[session_push.go:ErrSessionPushFutureDataVersion]`,
      `[session_push.go:SessionPushEnvelope]`
    - `func SessionPushTimeout(size int64) time.Duration`,
      `func EncodeSessionPush(ctx context.Context, database *db.DB, id, expectedAgent string) ([]byte, string, error)`
      `[session_push.go:SessionPushTimeout]`,
      `[session_push.go:EncodeSessionPush]`
    - `func DecodeSessionPush(data []byte) (db.SessionPushReceipt, db.SessionBatchWrite, error)`
      `[session_push.go:DecodeSessionPush]`

## Invariants

- **Canonical addressing & content binding**: `NewRef` and `NewIdentity` enforce
  valid `origin`, traversal-free artifact names, lowercase 64-hex SHA-256
  hashes, kind-specific naming (`cp-%010d.json`, `<hash>.json`,
  `<hash>.ndjson`, `<base>-<hash>.json`, `<hash>`), and exact embedded-hash
  match (`validateRefIdentity`) `[store.go:NewRef]`, `[store.go:NewIdentity]`,
  `[store.go:validateRefIdentity]`, `[wire.go:validateArtifactName]`.
- **Wire codec & limits**: `KindManifests` and `KindSegments` use `.zst` +
  `WireCodecZstd` (single-threaded 8 MiB window + CRC), while
  checkpoints/meta/raw use `WireCodecIdentity`; `DecodeWire` enforces
  `MaxEncodedBytes`/`MaxDecodedBytes`, probes trailing bytes past EOF, and
  distinguishes source/destination I/O errors from `ErrArtifactCorrupt`
  `[wire_codec.go:ToWireRef]`, `[wire_codec.go:DecodeWire]`. Preflight checks
  enforce production limits (`MaxManifestSegments = 16`, `32,768` usage
  events/messages per session, `256 MiB` session decoded bytes, `64 MiB`
  checkpoint limit) and monotonically increasing tool-call indexes
  `[limits.go:productionArtifactLimits]`,
  `[wire_decode.go:preflightSegmentData]`,
  `[wire_decode.go:validateSegmentToolCallIndexes]`.
- **Repository layout & identity pinning**:
  `OpenRepository`/`OpenExistingRepository` reject legacy non-empty loose
  directories lacking `docbank.db`/`vault.lock`, canonicalize symlinks, pin
  root directory identity via `os.OpenRoot` + `os.SameFile`, and serialize
  backup/close under `Repository.mu`
  `[repository.go:rejectLegacyRepositoryLayout]`,
  `[repository.go:repositoryFromVault]`,
  `[repository.go:Repository.CreateBackup]`.
- **Authoritative publication & export ordering**: Export creates segments
  before manifests, applies publication changes, and creates/reuses monotonic
  checkpoints last `[export.go:exportToStoreWithLimits]`,
  `[export.go:exportLoadedSessionToStore]`. `authoritativePublicationStore`
  restricts outbound `Entries` and `folderTransportPage` exclusively to the
  committed checkpoint head and publication ledger revision
  (`ErrArtifactConflict` on drift)
  `[transport_publication_store.go:newAuthoritativePublicationStore]`,
  `[transport_publication_store.go:validateArtifactPublicationPage]`.
- **Folder transport safety, locking & journaling**: `OpenFolderTransport`
  rejects overlap with `ForbiddenRoots` (`PathsOverlap`) and non-empty
  directories without a valid `.agentsview-artifacts.json` (version 3) marker
  `[transport_folder.go:OpenFolderTransport]`,
  `[transport_folder.go:PathsOverlap]`, `[transport_folder.go:prepareMarker]`.
  `Exchange` verifies root identity, holds cross-process advisory lock
  `.agentsview-artifacts.lock`, validates regular files across
  `Lstat`/open/`Stat` against TOCTOU races, skips self-origin journal events,
  quarantines invalid wire files (`.corrupt-<16-hex>` + `.rejected` marker),
  and enforces `maxArtifactSyncDrainRounds = 32` in `SyncWithRepository`
  `[transport_folder.go:Exchange]`,
  `[transport_folder_lock.go:acquireExchangeLockLocked]`,
  `[transport_folder_pull.go:verifyFolderFileUnchanged]`,
  `[transport_folder_pull.go:QuarantineTransportArtifact]`,
  `[sync.go:SyncWithRepository]`.
- **Resumable import, quarantine & future-version gates**:
  `StoreImportCoordinator` skips `localOrigin`, suppresses stale checkpoints
  via `GetArtifactPeerCheckpointHead`, streams checkpoints by byte offset
  within a `128`-session `Finalize` budget, defers
  missing/trashed/future-version closures without losing progress, quarantines
  invalid dependencies, and rewrites imported IDs with `<origin>~` prefixes
  and downgraded image placeholders `[import.go:StoreImportCoordinator]`,
  `[import_checkpoint.go:decodeImportCheckpointSessionPage]`,
  `[import_session.go:loadImportedSession]`,
  `[import_session.go:rewriteManifestForImport]`.
- **Single-session push receipt & limits**: `EncodeSessionPush` and
  `DecodeSessionPush` enforce `MaxSessionPushBytes = 64 MiB`, strict `v=1`
  JSON decoding (`json.RejectUnknownMembers`),
  `DataVersion <= db.CurrentDataVersion()`, and deterministic v1 `PayloadHash`
  receipts without unresolved asset references
  `[session_push.go:EncodeSessionPush]`,
  `[session_push.go:DecodeSessionPush]`.

## Side Effects

- **Docbank vault & filesystem I/O**: Opens/initializes `docbank.db` and
  `vault.lock`, writes backups, reads local assets, creates `0o600` temp
  spools (`agentsview-artifact-segment-*`, `agentsview-artifact-map-*`,
  `agentsview-artifact-checkpoint-*`, `agentsview-artifact-wire-*`),
  creates/syncs/links/renames/deletes files and directories inside the folder
  transport target and `.agentsview-journal/`, and removes abandoned temp
  files `[repository.go:OpenRepository]`,
  `[store_docbank.go:docbankStore.Create]`,
  `[export.go:exportMessageSegmentsToStore]`,
  `[transport_folder.go:OpenFolderTransport]`,
  `[transport_folder_journal.go:appendFolderJournalLocked]`,
  `[transport_folder_pull.go:spoolFolderWire]`,
  `[transport_folder_push.go:publishFolderEntryLocked]`.
- **Database I/O (`*db.DB`)**: Reads/writes `artifact_origin_id`,
  `"artifact_transport_" + namespaceID` sync state, export
  claims/publications/checkpoint heads/floors, peer checkpoint heads, staged
  checkpoint sessions, imported session batches, and session push payloads
  `[origin.go:EnsureOrigin]`, `[sync.go:databaseFolderTransportState]`,
  `[export.go:exportToStoreWithLimits]`,
  `[import.go:StoreImportCoordinator.Finalize]`,
  `[session_push.go:EncodeSessionPush]`.
- **File & process locking, pooling & randomness**: Uses `unix.Flock` /
  `windows.LockFileEx` on `.agentsview-artifacts.lock` with 100ms backoff
  polling, `sync.Mutex` on `Repository`, `docbankStore` quarantine/iterators,
  `folderTransport`, `publication*Iterator`, and `StoreImportCoordinator`,
  `sync.Pool` for 32 KiB copy buffers, `os.Hostname()`, and `crypto/rand.Read`
  for origin/namespace/quarantine/temp IDs
  `[transport_folder_lock.go:acquireExchangeLockLocked]`,
  `[origin.go:newOriginID]`, `[wire_codec.go:wireCopyBufferPool]`.

## Verification

- Run: `go test -tags fts5 ./internal/artifact`
