# vector

## Overview

Manages the local SQLite + `sqlite-vec` (`vectors.db`) semantic index, including
mirror synchronization from `db.DB` or unit sources, generation
lifecycle/builds, chunk reuse and repair, KNN search and message-unit hydration,
snapshot exports for replica push, and external embedding API encoding.

## Interface

- `[build.go:CorpusFingerprintParam]`
  `const CorpusFingerprintParam = "corpus_fingerprint"` — Generation parameter
  key storing corpus scope fingerprint.
- `[build.go:BuildOptions]` `[build.go:BuildOptions.EncodeBatchOptions]`
  `[build.go:BuildProgress]` `[build.go:BuildResult]` `[build.go:Index.Build]`
  `[build.go:Index.ActiveFullRebuildPending]` — Orchestrates mirror refresh,
  vector fill, repair queue processing, generation activation/retirement, and
  corpus revision stamping.
- `[encoder.go:EncoderConfig]` `[encoder.go:NewEncoder]` — Configures and builds
  HTTP embedding `kitvec.EncodeFunc` clients with retry/rate-limit backoff.
- `[eta.go:buildETAEstimator]` `[eta.go:buildETAEstimate]`
  `[eta.go:buildETASmoothing]` `[eta.go:buildETAMinPositiveSamples]` —
  Package-internal EWMA build-rate and remaining-time estimator used by
  `Manager`.
- `[export.go:ExportChunk]` `[export.go:ExportDoc]` `[export.go:ActiveExport]`
  `[export.go:ErrExportNotReady]` `[export.go:Export]`
  `[export.go:Export.Generation]` `[export.go:Export.Close]`
  `[export.go:Export.SessionDocHashes]` `[export.go:Export.SessionDocs]`
  `[export.go:Index.BeginExport]` `[export.go:Index.ActiveExport]` —
  Snapshot-consistent vector export for `storage.VectorPushSource`.
- `[index.go:IndexSpec]` `[index.go:IndexSpec.NormalizeIncludeAutomated]`
  `[index.go:MessageIndexSpec]` `[index.go:RecallIndexSpec]`
  `[index.go:ErrMirrorVersionMismatch]` `[index.go:ErrGenerationNotFound]`
  `[index.go:Index]` `[index.go:Index.Close]`
  `[index.go:Index.EnsureGeneration]` `[index.go:Index.RetireByID]`
  `[index.go:Index.ActiveFingerprint]` `[index.go:Index.HasLiveModel]`
  `[index.go:Index.BuildingFingerprint]` `[index.go:Index.Generations]`
  `[index.go:Index.GenerationByID]` `[index.go:Index.MissingEmbeddedDocs]`
  `[index.go:GenerationInfo]` `[index.go:Open]` `[index.go:OpenSpec]`
  `[index.go:StoreExists]` `[index.go:ChunkOverlap]` `[index.go:RunMaxRunes]`
  — Opens/migrates `vectors.db` stores (`messages` and `recall`) and manages
  generations.
- `[manager.go:ErrBuildRunning]` `[manager.go:ErrGenerationRefused]`
  `[manager.go:ErrUnknownServer]` `[manager.go:ErrInvalidBuildRequest]`
  `[manager.go:Manager]` `[manager.go:Manager.StartBuild]`
  `[manager.go:Manager.TryBuild]` `[manager.go:Manager.Status]`
  `[manager.go:Manager.BuildState]` `[manager.go:Manager.Wait]`
  `[manager.go:Manager.Pause]` `[manager.go:Manager.Shutdown]`
  `[manager.go:Manager.Generations]`
  `[manager.go:Manager.GenerationsWithoutEndpoint]`
  `[manager.go:Manager.Activate]` `[manager.go:Manager.Retire]`
  `[manager.go:BuildRequest]` `[manager.go:SetupStatus]`
  `[manager.go:BuildStatus]` `[manager.go:EncodeSettings]`
  `[manager.go:ManagedEncoder]` (`Encode`, `Prepare`, `Settings`)
  `[manager.go:EncoderSet]` `[manager.go:BuildTarget]`
  `[manager.go:SearchReport]` `[manager.go:NewManager]`
  `[manager.go:NewResolvingManager]` — Serializes background/synchronous
  builds, status/ETA reporting, pause/shutdown, and manual
  activation/retirement.
- `[mirror.go:UnitSource]` `[mirror.go:RefreshStats]` `[mirror.go:DocKey]`
  `[mirror.go:DocKeySessionPrefixes]` `[mirror.go:Index.Refresh]`
  `[mirror.go:Index.Clear]` `[mirror.go:UnitKindIncluded]` — Reconciles
  mirrored documents and deletes stale vectors in full or journal-incremental
  mode.
- `[repair.go:RepairStats]` — Reports invalid-vector scan and repair queue fill
  progress.
- `[search.go:MaxKNNCandidates]` `[search.go:Hit]`
  `[search.go:ErrNoActiveGeneration]` `[search.go:BuildingError]`
  `[search.go:QueryEncodeError]` `[search.go:Index.Search]`
  `[search.go:Index.SearchPage]` `[search.go:Index.PrepareSearch]`
  `[search.go:Index.MaxSearchCandidates]` `[search.go:DocAnchor]`
  `[search.go:Index.ResolveMessageUnits]`
  `[search.go:Index.ReplacementProgress]` `[search.go:Index.StaleActive]`
  `[search.go:Index.StaleActiveWithin]` — Encodes queries, pages KNN
  candidates with `data_version`/opt-in prefix caching, hydrates
  snippets/anchors, reports in-progress replacement builds, and checks active
  generation staleness.
- `[unit_documents.go:UnitDocuments]` `[unit_documents.go:VectorSpool]`
  `[unit_documents.go:NewVectorSpool]`
  `[unit_documents.go:VectorSpool.Chunks]`
  `[unit_documents.go:VectorSpool.Close]`
  `[unit_documents.go:DocumentExceedsChunkLimit]`
  `[unit_documents.go:FillUnitDocuments]` — Spools and encodes standalone
  `db.EmbeddableUnit` batches to temporary disk storage for replica push.

## Invariants

- `[driver_cgo.go:!windows && cgo]` `[driver_modernc.go:windows || !cgo]` Select
  `sqlite3` (CGO) vs `sqlite` (`modernc.org/sqlite`) via build tags;
  `[index.go:registerVecOnce]` registers `sqlite-vec` at most once per
  process.
- `[index.go:OpenSpec]` Read-only opens require `vectors.db` to exist
  (`os.Stat`) and never create directories, drop tables, or migrate schemas;
  `[index.go:mirrorVersionMismatch]` treats empty DBs as valid and fails
  closed (`ErrMirrorVersionMismatch`) on version mismatch in read-only queries
  (`Generations`, `MissingEmbeddedDocs`, `ActiveExport`, `PrepareSearch`,
  `ResolveMessageUnits`, `StaleActiveWithin`).
- `[index.go:IndexSpec]` Table names (`DocsTable`, `MetaTable`) and
  `VectorsPrefix` must remain disjoint across specs (`messages` vs `recall`)
  because discovery matches exact names and `VectorsPrefix` prefixes.
- `[build.go:Index.Build]` Requires writable index; `RepairInvalid` is mutually
  exclusive with `FullRebuild` and `Backstop`; forces full mirror
  reconciliation on `FullRebuild`, `Backstop`, missing watermark, scope
  change, corpus fingerprint change, or `RunMaxRunes` change;
  `[build.go:Index.resetGenerationForFullRebuild]` clears
  `completed_corpus_revision:<fp>` before wiping generation tables so
  `StaleActive` fails closed on interruption.
- `[build.go:isPermanentEncodeError]` Skips only `kitvec.ErrEmptyEmbeddingInput`
  and `*embedclient.APIError` with `InputRejected() == true`;
  `[chunk_reuse.go:Index.reuseEncoder]` reuses stored embeddings only after
  `validatedStoredEmbeddingBlob` dimension/alignment/finite/non-zero-norm
  checks pass.
- `[manager.go:Manager.opMu]` Serializes `begin`, `Pause`, `Activate`, and
  `Retire` without holding `opMu` across active builds; at most one build runs
  at a time (`ErrBuildRunning`); `[manager.go:recoveringEncoder]` converts
  encoder panics into errors; `[manager.go:Manager.runBuild]` invokes
  `ManagedEncoder.Prepare` (when non-nil) before `resolveTarget` so missing
  encoder setup fails before scanning the corpus.
- `[eta.go:buildETAEstimator.sample]` `[eta.go:buildETAEstimator.estimate]`
  Computes EWMA progress rate (`buildETASmoothing = 0.3`) and reports
  `Ready: true` only after `buildETAMinPositiveSamples = 2` positive-progress
  samples with finite, non-overflowing estimates; resets on uninitialized
  state, phase change, `total` change, or `done < lastDone`; zero-delta or
  non-positive-elapsed observations do not advance
  `lastDone`/`lastObservedAt`.
- `[mirror.go:escapeDocKeyComponent]` Percent-encodes `%`, `:`, and `#` in
  `DocKey`; `[mirror.go:Index.upsertMirrorRow]`
  `[mirror.go:Index.parkingFloor]` parks conflicting `(session_id, ordinal)`
  occupants at negative ordinals below `MIN(ordinal)` before
  `finalizeEvictions` and `reconcileDeletions` so preserved `embed_gen`
  survives same-scan reinsertion; `[mirror.go:chunkKeys]` chunks `IN (...)`
  clauses to `maxSQLVars` (`500`).
- `[export.go:Index.BeginExport]` Rejects snapshots with `ErrExportNotReady` if
  `activeFullRebuildKey == gen.Fingerprint` or `missingEmbeddedDocs > 0`;
  `[export.go:Export.SessionDocHashes]` / `sessionDocRows` exclude parked rows
  (`ordinal < 0`).
- `[repair.go:scanInvalidRepairDocuments]` `[repair.go:fillRepairPage]` Scans
  and queues invalid/missing chunk vectors in 128-doc keyset batches;
  `[repair.go:repairStore.SaveVectors]` refuses clearing a repair target with
  empty vectors if its `DocsTable` row splits into `> 0` chunks.
- `[search.go:Index.PrepareSearch]` Pins one active generation, encodes the
  query once, and requires sequential calls to the returned page closure;
  accepting `keepWindow bool` enables prefix caching on the first call
  (`keepWindow || !first`) and bypasses `PRAGMA data_version` invalidation
  when true; `[search.go:prefixWindow.prefix]` calls
  `QueryGenerationPrefixWindow` with `MaxKNNCandidates-1` (`4095`), caching
  results invalidated by `PRAGMA data_version` only when `keepWindow` is
  false; `[search.go:resolveRunAnchor]` anchors run snippets to the matching
  member span truncated to `200` runes.
- `[unit_documents.go:maxChunksPerDocument]` Caps per-document and per-page
  chunk counts at `4096`; `[unit_documents.go:FillUnitDocuments]` preserves
  input slice order while skipping oversized and permanently rejected
  documents.

## Side Effects

- `[index.go:OpenSpec]` `[build.go:Index.Build]` `[mirror.go:Index.refresh]`
  `[repair.go:invalidateRepairDocuments]` Create directories (`0o755`),
  open/close SQLite connections to `vectors.db`, run `PRAGMA data_version`,
  create/drop/migrate mirror/vec0/chunks/stamps/repair-queue/chunk-text/reuse
  tables, and mutate `MetaTable` keys.
- `[encoder.go:NewEncoder]` `[build.go:Index.Build]`
  `[repair.go:fillRepairPage]` `[search.go:Index.PrepareSearch]` Perform
  outbound HTTP embedding requests with retries/backoff and spawn bounded
  `WaitGroup` worker goroutines.
- `[manager.go:Manager.StartBuild]` `[manager.go:Manager.Shutdown]`
  Allocates/cancels a detached `context.Background()` child context, spawns a
  background build goroutine, runs `ManagedEncoder.Prepare` (when set) before
  `resolveTarget`, updates ETA/progress state under `m.mu`, and invokes
  `o.Progress` / `SearchReport.Endpoint`.
- `[export.go:Index.BeginExport]` `[export.go:Export.Close]` Open and close
  `sqlitevec.Snapshot` read transactions on `ix.readStore`.
- `[unit_documents.go:NewVectorSpool]` `[unit_documents.go:VectorSpool.Chunks]`
  `[unit_documents.go:VectorSpool.Close]`
  `[unit_documents.go:unitFillStore.SaveVectors]` Create, seek/write/read
  gob-encoded chunks in, and remove `agentsview-vectors-*` temp files, and log
  oversized document rejections via `log.Printf`.

## Verification

- Run: `go test -tags fts5 ./internal/vector`
