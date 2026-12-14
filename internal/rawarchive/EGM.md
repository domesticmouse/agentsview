# internal/rawarchive

## Overview

Package `rawarchive` owns the local raw-archive vault (`raw-archive`), portable
capture packaging (`Capture`, `LoadCapture`), capture import and seeding
(`Import`, `LoadImportSpec`, `Seed`), detached archive-only data copying
(`Copy`), content extraction (`Extract`), object/manifest integrity verification
(`Verify`), Docbank-backed archive backup and restore (`Backup`,
`VerifyRecovery`, `Restore`), and atomic scratch-DB reparsing (`Reparse`).

## Interface

- `[archive.go:Directory]`, `[archive.go:ErrArchiveOnlyRequired]`: Vault
  subdirectory name (`"raw-archive"`) and sentinel error requiring
  archive-only `*db.DB`.
- `[archive.go:Archive]`, `[archive.go:Open]`, `[archive.go:Archive.Close]`,
  `[archive.go:Report]`: Archive handle backed by `internal/artifact` and
  `rawsync.ObjectStore` over an archive-only `*db.DB`.
- `[capture.go:CaptureOptions]`, `[capture.go:Capture]`,
  `[capture_manifest.go:CaptureDescriptor]`,
  `[capture_manifest.go:CaptureOmission]`,
  `[capture_manifest.go:CaptureFile]`, `[capture_manifest.go:CapturePreflight]`,
  `[capture_manifest.go:LoadCapture]`,
  `[capture_aliases.go:recordRootAliases]`,
  `[capture_preflight.go:captureCountQueries]`,
  `[capture_preflight.go:capturePreflight]`,
  `[capture_preflight.go:CapturePreflight.importError]`,
  `[capture_preflight.go:CapturePreflight.readDeletions]`: Portable capture
  packaging, SQLite snapshotting, alias discovery, preflight counting/deletion
  attribution, and descriptor/inventory verification.
- `[capture_identity_other.go:directoryIdentityUnavailable]`,
  `[capture_identity_windows.go:directoryIdentityUnavailable]`:
  Platform-specific volume object-ID support probe (`!windows` vs.
  `_windows.go`).
- `[copy.go:CopyOptions]`, `[copy.go:Copy]`: Detached archive-only copy of an
  AgentsView data directory with usage-cache snapshot relabeling.
- `[extract.go:Extract]`, `[verify.go:Verify]`: Archive content or
  portable-capture extraction and full vault/manifest integrity verification.
- `[import.go:ImportSpec]`, `[import.go:RootSpec]`,
  `[import.go:LoadImportSpec]`, `[import.go:Archive.Import]`,
  `[seed.go:Seed]`: Portable capture import into an existing archive and
  standalone archive seeding from a complete capture.
- `[recovery.go:RecoverySettings]`, `[recovery.go:Archive.Backup]`,
  `[recovery.go:VerifyRecovery]`, `[recovery.go:Restore]`: Self-contained
  Docbank backup snapshot creation, immutable snapshot verification, and
  staged archive restore.
- `[reparse.go:ReparseOptions]`, `[reparse.go:Archive.Reparse]`,
  `[reparse.go:MachineOwnedBy]`, `[reparse.go:EquivalentSourcePaths]`:
  Isolated scratch-DB reparsing of accepted snapshot manifests via
  `internal/rawderive` and `internal/sync` with atomic swap, machine-alias
  ownership checks, and root-alias path expansion.

## Invariants

- `[archive.go:Open]`: Rejects `nil` `database` and requires
  `database.IsArchiveOnly(ctx)` (`[archive.go:ErrArchiveOnlyRequired]`).
- `[capture.go:Capture]`, `[capture_files.go:captureTree]`,
  `[capture_manifest.go:LoadCapture]`,
  `[capture_aliases.go:recordRootAliases]`,
  `[capture_preflight.go:capturePreflight]`,
  `[capture_preflight.go:CapturePreflight.importError]`: Rejects overlapping
  `source`/`target`, `source` (`DataDir`) containing `"artifacts"` or
  `"raw-archive"` (`Directory`), and provider roots overlapping `source`,
  `target`, or sibling session dirs of the same provider
  (`rejectPathsOverlap`); restricts providers to `"claude"`, `"codex"`, or
  `"files"`; omits symlinks, credentials, and SQLite `-wal`/`-shm`/`-journal`
  sidecars; `[capture_aliases.go:recordRootAliases]` records only transcript
  root aliases that themselves resolve via `filepath.EvalSymlinks` to the
  canonical root; binds `CaptureID` to `inventory.json` SHA-256; validates
  `CaptureDescriptor`, `CapturePreflight` (rejecting unknown counts,
  artifact-identity evidence `has_origin`/`artifact_imports`/`qualified_ids`,
  deletion-count mismatches, and unowned machine deletion keys when not
  seeding), and all file hashes/sizes before atomic publish.
- `[copy.go:Copy]`, `[seed.go:Seed]`, `[recovery.go:Archive.Backup]`,
  `[recovery.go:Restore]`: Enforce `RecoverySettings.validate()` and
  non-overlapping paths (`rejectPathsOverlap`), while 32-hex installation ID
  validation (`validateRecoveryIdentity`) is enforced by
  `[capture.go:Capture]`, `[capture_manifest.go:LoadCapture]` (used by
  `[seed.go:Seed]`), `[recovery.go:Archive.Backup]`, and
  `[recovery.go:loadRecovery]` (used by `[recovery.go:Restore]`), not
  `[copy.go:Copy]`. `[copy.go:Copy]`, `[seed.go:Seed]`, and
  `[recovery.go:Restore]` require non-existent destinations (`os.Lstat`
  returning `os.ErrNotExist` and publishing via `atomicfile.RenameNoReplace`),
  whereas `[recovery.go:Archive.Backup]` uses `os.Lstat(destination)` to
  initialize a new repository (`docbank.InitBackupRepository`) on
  `os.ErrNotExist` or open an existing backup repository
  (`docbank.OpenBackupRepository`) when present and refuses sources containing
  `artifacts`. `[seed.go:Seed]` and `[recovery.go:loadRecovery]` enforce 32
  MiB JSON size limits with `json.RejectUnknownMembers(true)`, and
  `[seed.go:Seed]` requires `OrdinaryVault == "absent"` and zero import gaps.
- `[extract.go:Extract]`: Refuses global extraction when
  `HasConflictingRawArchiveFiles` is true, creates files with
  `O_CREATE|O_EXCL`, rejects case-insensitive path collisions, and verifies
  `captureID` against `inventory.json` SHA-256 when extracting a capture.
- `[import.go:Import]`, `[verify.go:Verify]`: Enforce canonical `AuthIdentity`
  and `ManifestLimits`, preserve file `Size`/`ModTime` across `PutObject`,
  keep conflicting existing accepted sources immutable, and verify every
  deduplicated `ObjectRef` and `CanonicalJSON` byte-for-byte.
- `[reparse.go:Reparse]`, `[reparse.go:MachineOwnedBy]`,
  `[reparse.go:EquivalentSourcePaths]`: Requires mutually exclusive `All` vs.
  non-empty `ManifestIDs` and `ScratchBytes > 0`; runs exclusively against a
  scratch SQLite snapshot; forbids `"~"` in native IDs, active-session
  regressions, and owner/exclusion conflicts; matches owner sessions across
  `[reparse.go:MachineOwnedBy]` aliases and
  `[reparse.go:EquivalentSourcePaths]` root-alias spellings (preserving the
  source machine's `/` or `\` separator); swaps the live DB only after
  metadata copy, `ctx.Err() == nil`, and `CheckpointWALTruncate`.

## Side Effects

- `[archive.go:Open]`, `[archive.go:Archive.Close]`,
  `[capture_evidence.go:Archive.retainCaptureEvidence]`,
  `[import.go:Archive.Import]`: Create/open the `raw-archive` artifact
  repository, write objects and manifests to `rawsync.ObjectStore`, and record
  archive roots, aliases, files, device metadata, and accepted sources in
  `*db.DB`.
- `[capture.go:Capture]`, `[capture_aliases.go:recordRootAliases]`,
  `[capture_preflight.go:capturePreflight]`, `[copy.go:Copy]`,
  `[seed.go:Seed]`, `[recovery.go:Archive.Backup]`, `[recovery.go:Restore]`,
  `[reparse.go:Reparse]`: Create/remove staging directories (`0o700`/`0o600`),
  snapshot SQLite databases via `rawcapture.SnapshotSQLite`, query captured
  `sessions.db` in `?mode=ro&immutable=1` mode and resolve symlinks
  (`filepath.EvalSymlinks`), write/verify Docbank backups
  (`docbank.BackupRepository`), generate `cursor_secret`/`auth_token` in
  restored configs, invoke `internal/rawderive` and `internal/sync`, and
  publish via `atomicfile.RenameNoReplace` or `SwapResyncDatabase`.
- `[extract.go:Extract]`: Creates `target` trees and streams retained files from
  `a.objects.CopyObject`, removing `target` on failure.

## Verification

- Run: `go test -tags fts5 ./internal/rawarchive`
