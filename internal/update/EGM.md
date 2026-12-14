# update

## Overview

Checks GitHub Releases for newer `agentsview` versions with local disk caching,
verifies release archive SHA-256 checksums, extracts binaries safely, and
atomically replaces the running executable.

## Interface

- `[update.go:UpdateInfo]` `type UpdateInfo struct` — Version, download URL,
  asset name, byte size, expected SHA-256 checksum, and `IsDevBuild` flag with
  `NeedsRefetch() bool`.
- `[update.go:CheckForUpdate]`
  `func CheckForUpdate(ctx context.Context, currentVersion string, forceCheck bool, cacheDir string) (*UpdateInfo, error)`
  — Resolves the latest GitHub release, honors cache TTLs unless
  `forceCheck`, verifies asset size via HTTP HEAD, and fetches the expected
  checksum from `SHA256SUMS`.
- `[update.go:PerformUpdate]`
  `func PerformUpdate(ctx context.Context, info *UpdateInfo, progressFn func(downloaded, total int64)) error`
  — Downloads the release archive, verifies its SHA-256 digest, extracts the
  binary, and installs it over the current executable.
- `[update.go:IsDevBuildVersion]` `func IsDevBuildVersion(v string) bool` —
  Reports whether a version string lacks a base semver or has a `git describe`
  suffix.
- `[update.go:IsNewer]` `func IsNewer(v1, v2 string) bool` — Compares base
  semver versions of `v1` and `v2`.
- `[update.go:FormatSize]` `func FormatSize(bytes int64) string` — Formats byte
  counts in binary units (`B`..`EB`).

## Invariants

- `[update.go:CheckForUpdate]` Cache skips network requests only when
  `!forceCheck` and `time.Since(cached.CheckedAt)` is strictly below
  `cacheDuration` (`1h`) or `devCacheDuration` (`15m` for dev builds);
  `[update.go:checkCache]` returns `(*UpdateInfo, bool)`—specifically
  `cacheOnly=true` (`NeedsRefetch() == true`, `done=true`) for cached dev
  builds, `(nil, true)` for non-dev builds when
  `!isNewer(latestVersion, cleanVersion)` (causing `CheckForUpdate` to return
  `(nil, nil)`), and `(nil, false)` when
  `isNewer(latestVersion, cleanVersion)` is true (triggering a network fetch).
- `[update.go:PerformUpdate]` `[update.go:installFromArchiveTo]` Refuses
  installation if `info.Checksum` or expected checksum is empty, or if the
  archive SHA-256 hex digest fails `strings.EqualFold`.
- `[update.go:resolveLatestTag]` Requires an HTTP `3xx` redirect (not followed
  due to `http.ErrUseLastResponse`) whose `Location` path contains
  `"/releases/tag/"` and a non-empty tag.
- `[update.go:sanitizePath]` Rejects absolute paths, `".."` traversal segments,
  and resolved paths escaping `destDir` during `.tar.gz` and `.zip`
  extraction; `[update.go:extractTarGz]` skips `tar.TypeSymlink` and
  `tar.TypeLink` entries.
- `[update.go:installBinaryTo]` Stages the replacement binary at
  `dstPath + ".new"` (`0o755`); on Windows (`[update.go:movePreviousAside]`),
  moves existing `dstPath` to `dstPath + ".old"` before `atomicfile.Replace`
  and attempts rollback on failure.
- `[update.go:IsNewer]` Returns `false` if either version lacks a valid base
  semver via `extractBaseSemver` and strips `gitDescribePattern` before
  `semver.Compare`.

## Side Effects

- `[update.go:resolveLatestTag]` `[update.go:fetchContentLength]`
  `[update.go:fetchChecksumFromFile]` `[update.go:downloadFile]` Perform
  outbound HTTP GET and HEAD requests against GitHub Releases and invoke
  `progressFn`.
- `[update.go:loadCache]` `[update.go:saveCache]` Read and write
  `update_check.json` (`0o600`) inside `cacheDir` (creating `cacheDir` with
  `0o755`).
- `[update.go:PerformUpdate]` `[update.go:installFromArchiveTo]`
  `[update.go:installBinaryTo]` Print status to stdout, create and remove
  `agentsview-update-*` and `agentsview-extract-*` temp directories, resolve
  `os.Executable()`/`filepath.EvalSymlinks`, write `.new`/`.old` staging
  files, and atomically replace the running binary on disk.

## Verification

- Run: `go test -tags fts5 ./internal/update`
