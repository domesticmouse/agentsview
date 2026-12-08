# storage

## Overview
Defines backend-agnostic storage contracts separating the local SQLite Archive (`db.Store`) from read-only/push-target Replicas, including target selection, push options/progress/results, vector export/push, and vector search providers.

## Interface
- `[doc.go:storage]` Package defining storage role contracts (`Archive` vs `Replica`) without importing concrete backend implementations.
- `[push.go:ParseUsagePosition]` `func ParseUsagePosition(stored, databaseID string) (int64, error)` — Parses `<id>:<generation>` cursor positions.
- `[push.go:ValidateProjectFilters]` `func ValidateProjectFilters(projects, excludeProjects []string) error` — Validates mutual exclusion of project include/exclude filters.
- `[push.go:PushPhaseWaiting]` `[push.go:PushPhaseRebuilt]` `[push.go:PushPhaseWaitingForSync]` Push lifecycle phase constants.
- `[push.go:PushNotStartedError]` `type PushNotStartedError struct { Err error }` — Error wrapper for pushes aborted before starting (`Error`, `Unwrap`).
- `[push.go:PushOptions]` `type PushOptions struct` — Options controlling full/incremental/vector push behavior.
- `[push.go:PushProgress]` `type PushProgress struct` — Progress snapshot delivered to push callbacks.
- `[push.go:PushResult]` `type PushResult struct` — Push summary counts, duration (`MarshalJSONTo`, `UnmarshalJSONFrom`), and `VectorPushResult`.
- `[push.go:VectorPushResult]` `type VectorPushResult struct` — Vector push/skip/defer/conflict counters with `DeferSession(sessionID string)`.
- `[replica.go:ReplicaTarget]` `type ReplicaTarget struct` — Target connection, schema, machine name, TLS, and batch configuration.
- `[replica.go:ReplicaTargetRef]` `type ReplicaTargetRef struct { Name string; IsDefault bool }` — Named/default target reference with `Label`, `SyncStateTarget`, and `MigrateLegacySyncState`.
- `[replica.go:ConfiguredReplica]` `type ConfiguredReplica struct` — Resolved target paired with project filters.
- `[replica.go:PusherOptions]` `type PusherOptions struct` — Pusher configuration including project filters, sync state target, and `VectorPushSource`.
- `[replica.go:Pusher]` `type Pusher interface` — Schema setup, push execution, and close lifecycle.
- `[replica.go:ReplicaStore]` `type ReplicaStore interface` — Read-only `db.Store` extension with cursor secret and custom pricing setters plus `Close`.
- `[replica.go:ReplicaStatus]` `[replica.go:StatusRow]` Status rows reported by `Replica.Status`.
- `[replica.go:SyncStateStore]` `type SyncStateStore interface` — Sync-state key/value store interface.
- `[replica.go:Replica]` `type Replica interface` — Backend plugin contract for target discovery, validation, pushers, read stores, and status queries.
- `[replica.go:StoresFriction]` `func StoresFriction(r Replica) bool` — Queries optional friction storage capability via type assertion.
- `[replica.go:SelectTargets]` `func SelectTargets(r Replica, cfg config.Config, name string, all bool) ([]ReplicaTargetRef, error)` — Resolves target selection from CLI flags and config.
- `[replica.go:DefaultTarget]` `func DefaultTarget(r Replica, cfg config.Config) (ConfiguredReplica, error)` — Resolves the default `ConfiguredReplica`.
- `[vector_push.go:VectorGenerationInfo]` `[vector_push.go:VectorPushChunk]` `[vector_push.go:VectorPushDoc]` Shared vector generation and document/chunk transfer types.
- `[vector_push.go:VectorPushSource]` `[vector_push.go:VectorExportPreparer]` `[vector_push.go:VectorExport]` Snapshot-consistent vector export interfaces.
- `[vector_push.go:ErrVectorSourceNotReady]` `var ErrVectorSourceNotReady` — Returned when the local vector index is not fully embedded.
- `[vector_search.go:VectorQueryEncoder]` `type VectorQueryEncoder func(ctx context.Context, text string) ([]float32, error)` — Query embedding callback type.
- `[vector_search.go:VectorSearchStore]` `[vector_search.go:VectorSearchProvider]` Contracts for attaching vector searchers to `ReplicaStore`.

## Invariants
- `[doc.go:storage]` Archive (`*db.DB`) and `Replica` are strictly separate roles; no backend implements both, and every backend implements `db.Store`.
- `[push.go:ParseUsagePosition]` Expects `"<id>:<generation>"`; returns `(0, nil)` when `:` is absent or generation does not match `databaseID`.
- `[push.go:ValidateProjectFilters]` `[replica.go:ConfiguredReplica]` `[replica.go:PusherOptions]` `Projects` and `ExcludeProjects` are mutually exclusive; setting both returns an error.
- `[push.go:PushOptions]` `RewriteUnchanged` has no effect without `Full`; `ScopeVectorsToChangedSessions` is ignored on full pushes or when `FullVectors` is true, and a differing active generation promotes a scoped push to generation-wide reconciliation.
- `[replica.go:ReplicaTarget]` `MachineName` must not be `"local"` (the SQLite sentinel); non-zero `PushBatchSize` is read only by ClickHouse and rejected by PostgreSQL.
- `[replica.go:ReplicaTargetRef.MigrateLegacySyncState]` Returns `true` only when `IsDefault && Name != ""`.
- `[replica.go:Pusher]` `EnsureSchema` must execute before the first push, and callers must finish all pushes before calling `Close`.
- `[replica.go:ReplicaStore]` Opened read-only (`ReadOnly()` reports `true`; local writes return `db.ErrReadOnly`).
- `[replica.go:Replica]` Implementations must be safe as zero values; `[replica.go:SelectTargets]` rejects combining non-empty `name` with `all=true`, rejects zero configured targets, rejects named lookup on an unnamed legacy config (`refs[0].Name == ""`), normalizes `name` with `TrimSpace`/`ToLower`, and defaults to `refs[:1]`.
- `[vector_push.go:VectorPushChunk]` `ChunkIndex` is stable within a `DocKey` so re-pushes overwrite `(doc_key, chunk_index)`; `DocKey` is globally unique across generations; `BeginExport` pins generation metadata, hashes, and document/chunk reads to one SQLite snapshot.
- `[vector_push.go:VectorExportPreparer]` Replicas confirm vector support and register `PlannedGeneration` before calling `PrepareExport` and `BeginExport`.
- `[vector_search.go:VectorSearchProvider]` `VectorGenerations` returns pushed generations oldest-first (empty without error when vector tables were never created); `OpenVectorSearcher` returns a non-empty reason whenever it returns a nil searcher without error.

## Side Effects
- `[push.go:VectorPushResult.DeferSession]` Mutates receiver by incrementing `SessionsDeferred` and appending `sessionID` to `DeferredSessionIDs`.
- `[push.go:PushResult.MarshalJSONTo]` `[push.go:PushResult.UnmarshalJSONFrom]` Reads from or writes to the caller-supplied `*jsontext.Decoder` / `*jsontext.Encoder`.
- `[replica.go:StoresFriction]` `[replica.go:SelectTargets]` `[replica.go:DefaultTarget]` Invoke methods (`Targets`, `ResolveTarget`, optional `StoresFriction`) on the supplied `Replica` implementation.

## Verification
- Run: `go test -tags fts5 ./internal/storage`
