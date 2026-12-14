# internal/rawpath

## Overview

Package `rawpath` validates logical relative file paths transported by hosted
raw sync and computes deterministic cross-platform case-folded comparison keys.

## Interface

- `[path.go:DefaultMaxBytes]`: Maximum allowed byte length (`4096`) for
  validated logical paths.
- `[path.go:ErrInvalid]`: Sentinel error returned (wrapped) when logical path
  validation fails.
- `[path.go:PlatformKey]`: Returns a deterministic, locale-independent lowercase
  comparison key for `value` (`strings.ToLower`).
- `[path.go:ClaimEntry]`: Records a logical file entry path into `filePaths` and
  `directoryPaths` (keyed by `PlatformKey`), rejecting duplicates, case-only
  collisions, and file-vs-parent-directory collisions.
- `[path.go:Validate]`: Validates that `value` is a non-empty, canonical,
  platform-safe relative UTF-8 slash path within `maxBytes`.

## Invariants

- `[path.go:PlatformKey]`: Depends solely on its input string
  (`strings.ToLower`), never on host OS, locale, or Unicode normalization.
- `[path.go:ClaimEntry]`: Checks `filePaths`, `directoryPaths`, and every
  ancestor directory against `PlatformKey` before mutating either map, so
  rejected claims leave `filePaths` and `directoryPaths` unchanged (atomic
  check-then-insert).
- `[path.go:Validate]`, `[path.go:platformUnsafe]`: Rejects empty strings,
  lengths `> maxBytes`, invalid UTF-8, `path.IsAbs(value)`, non-canonical
  paths (`path.Clean(value) != value`), `"."`, `".."`, `"../"` prefixes,
  backslashes, Unicode control characters, colons, trailing `.` or space on
  any path segment, and Windows reserved device names (`CON`, `PRN`, `AUX`,
  `NUL`, `CLOCK$`, `CONIN$`, `CONOUT$`, `COM1`..`COM9`, `LPT1`..`LPT9`,
  case-insensitive before `.`).

## Side Effects

- None.

## Verification

- Run: `go test -tags fts5 ./internal/rawpath`
