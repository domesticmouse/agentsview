# internal/rawsync

## Overview

Package `rawsync` defines the core domain models, cryptographic
canonicalization, device authentication, physical object-store adapter, metadata
custody boundary, and resumable chunked upload protocol for hosted raw session
sync.

## Interface

- `[manifest.go:ErrInvalid]`, `[manifest.go:ErrNotFound]`,
  `[manifest.go:ErrConflict]`, `[manifest.go:ErrMissingObject]`,
  `[manifest.go:ErrCanonicalTooLarge]`, `[device_auth.go:ErrUnauthorized]`:
  Custody, validation, and authentication sentinel errors.
- `[manifest.go:ManifestSchemaVersion]`, `[manifest.go:ManifestSnapshot]`,
  `[manifest.go:ManifestTombstone]`, `[manifest.go:AuthIdentity]`,
  `[manifest.go:ObjectRef]`, `[manifest.go:ManifestKind]`,
  `[manifest.go:Entry]`, `[manifest.go:Manifest]`,
  `[manifest.go:ManifestLimits]`, `[manifest.go:CanonicalManifest]`,
  `[manifest.go:NewAuthIdentity]`, `[manifest.go:NewObjectRef]`,
  `[manifest.go:DefaultManifestLimits]`,
  `[manifest.go:ValidateAndCanonicalize]`,
  `[manifest.go:ParseCanonicalManifest]`,
  `[manifest.go:ValidateManifestForUpload]`,
  `[manifest.go:ValidateCanonicalManifest]`,
  `[manifest.go:ValidateEntryBatch]`: Canonical manifest construction, limit
  checks, and verification.
- `[device_auth.go:DeviceTokenScope]`, `[device_auth.go:ScopeNegotiate]`,
  `[device_auth.go:ScopeUpload]`, `[device_auth.go:ScopeCommit]`,
  `[device_auth.go:ScopeStatus]`, `[device_auth.go:ScopeAll]`,
  `[device_auth.go:DeviceAuthStore]`, `[device_auth.go:DeviceAuthService]`,
  `[device_auth.go:NewDeviceAuthService]`,
  `[device_auth.go:ParseDeviceTokenScopeNames]`,
  `[device_auth.go:DeviceEnrollment]`, `[device_auth.go:IssuedDeviceToken]`:
  Device enrollment, credential verification, and scoped `avdt_` token
  management.
- `[metadata_store.go:CommitResult]`, `[metadata_store.go:HeadConflictError]`,
  `[metadata_store.go:MetadataStore]`,
  `[metadata_store.go:ValidateCommitResult]`: Durable metadata custody store
  interface and head-conflict error.
- `[object_store.go:ObjectInfo]`, `[object_store.go:PutResult]`,
  `[object_store.go:VerifiedObjectReader]`, `[object_store.go:ObjectStore]`,
  `[object_store_artifact.go:ArtifactObjectReader]`,
  `[object_store_artifact.go:NewArtifactObjectReader]`,
  `[object_store_artifact.go:NewArtifactObjectStore]`: Tenant-isolated
  physical custody contract, verified `OpenObject`/`CopyObject` reader over a
  borrowed `artifactOpener`, and `internal/artifact` adapter.
- `[service.go:Service]`, `[service.go:NewService]`,
  `[service.go:Service.FinalizeObject]`,
  `[service.go:Service.MissingObjects]`, `[service.go:Service.CommitManifest]`:
  Coordinated physical+metadata custody boundary.
- `[upload.go:DefaultUploadChunkBytes]`, `[upload.go:DefaultUploadSessionTTL]`,
  `[upload.go:UploadOffsetConflictError]`,
  `[upload.go:UploadChecksumMismatchError]`, `[upload.go:UploadSession]`,
  `[upload.go:UploadService]`, `[upload.go:UploadSessionStore]`,
  `[upload.go:UploadCustody]`, `[upload.go:NewUploadService]`,
  `[upload.go:ValidateUploadSession]`: Resumable chunked upload state machine
  and finalization coordinator.
- `[status.go:Status]`, `[status.go:SourceHeadStatus]`,
  `[status.go:ParseJobCounts]`, `[status.go:DeviceStatus]`,
  `[status.go:UploadStatusSummary]`, `[status.go:OpenUploadStatus]`,
  `[job_health.go:JobHealthQuery]`, `[job_health.go:JobHealthReport]`,
  `[job_health.go:JobHealthQuery.Validate]`: Status and parse-job health
  read-model DTOs.

## Invariants

- `[manifest.go:ValidateAndCanonicalize]`, `[manifest.go:ValidateEntryBatch]`:
  Enforces `ManifestSchemaVersion == 1`, allowlisted `parser.AgentByType`
  providers (`!RemoteSyncExcluded`), sorted unique cross-platform paths
  (`rawpath.PlatformKey`) with no file/directory ancestor collisions, exact
  sum of object lengths, deterministic JSON canonicalization with trailing
  `'\n'`, `ManifestID == sha256(CanonicalJSON)`, and
  `len(CanonicalJSON) <= limits.MaxCanonicalBytes`.
- `[device_auth.go:DeviceAuthService]`: Enforces `0 < tokenTTL <= 24h`, stores
  only SHA-256 `CredentialDigest` / `TokenDigest`, validates `"avdc_"` /
  `"avdt_"` 32-byte RawURL base64 secrets, and requires `AuthenticateToken`
  callers to present a single valid scope bit.
- `[object_store_artifact.go:ArtifactObjectReader]`,
  `[object_store_artifact.go:artifactObjectStore]`: Isolates tenants under
  `"tenant-" + hex(sha256(tenantID))`, validates canonical `ObjectRef` and
  `AuthIdentity`, verifies `entry.Identity` and `reader.Verify()` with exact
  byte counts on `OpenObject`/`CopyObject`, and bounds concurrent
  `MissingObjects` `StatObject` calls to `32`.
- `[service.go:Service]`: Requires physical object persistence (`PutObject`,
  `VerifyObjects`, `PutManifest`) and `ObjectRef` verification before
  recording verified objects or committing manifests in `MetadataStore`.
- `[upload.go:UploadService]`: Enforces `0 < ttl <= 7*24h`, exact sequential
  `Offset` progress up to `DefaultUploadChunkBytes` per append, 64-shard
  per-upload finalization locking, full SHA-256 + length verification before
  `FinalizeObject`, and `store.Reset` on checksum mismatch
  (`UploadChecksumMismatchError`).

## Side Effects

- `[device_auth.go:DeviceAuthService]`: Reads entropy from `crypto/rand` and
  persists/queries enrollment, token, and revocation records via
  `DeviceAuthStore`.
- `[object_store_artifact.go:ArtifactObjectReader]`,
  `[object_store_artifact.go:artifactObjectStore]`, `[service.go:Service]`:
  Read/write raw objects and canonical manifests in `artifact.ArtifactStore`
  (spawning up to 32 concurrent workers in `MissingObjects`) and mutate
  `MetadataStore`.
- `[upload.go:UploadService]`: Reads entropy (`crypto/rand.Reader`),
  creates/appends/resets/completes staged upload sessions in
  `UploadSessionStore`, acquires sharded channel locks during finalization,
  and delegates finalized objects to `UploadCustody.FinalizeObject`.

## Verification

- Run: `go test -tags fts5 ./internal/rawsync`
