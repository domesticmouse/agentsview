# internal/backendcontract

## Overview
Package `backendcontract` centralizes compile-time interface satisfaction assertions (`var _ Interface = ...`) across `internal/db`, `internal/postgres`, `internal/clickhouse`, and `internal/storage`. Failing to implement a required backend role method fails `go build` directly in this package rather than silently diverging between SQLite and replica implementations.

## Interface
- None (contains only blank-identifier compile-time assertions) `[contract.go:db.Store]`, `[contract.go:storage.Replica]`, `[contract.go:storage.Pusher]`, `[contract.go:storage.ReplicaStore]`, `[contract.go:storage.VectorSearchProvider]`, `[contract.go:storage.VectorSearchStore]`, `[contract.go:storage.SyncStateStore]`.

## Invariants
- **Compile-time backend contract alignment**:
  - `db.Store` is satisfied by `*db.DB`, `*postgres.Store`, `*postgres.HostedStore`, and `*clickhouse.Store` `[contract.go:db.Store]`.
  - `storage.Replica` and `storage.VectorSearchProvider` are satisfied by `postgres.Backend{}` and `clickhouse.Backend{}` `[contract.go:storage.Replica]`, `[contract.go:storage.VectorSearchProvider]`.
  - `storage.Pusher` is satisfied by `*postgres.Sync` and `*clickhouse.Sync` `[contract.go:storage.Pusher]`.
  - `storage.ReplicaStore` and `storage.VectorSearchStore` are satisfied by `*postgres.Store` and `*clickhouse.Store` `[contract.go:storage.ReplicaStore]`, `[contract.go:storage.VectorSearchStore]`.
  - `storage.SyncStateStore` is satisfied by `*db.DB` `[contract.go:storage.SyncStateStore]`.

## Side Effects
- None (compile-time assertions only) `[contract.go:db.Store]`.

## Verification
- Run: `go test -tags fts5 ./internal/backendcontract`
