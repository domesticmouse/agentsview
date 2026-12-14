# internal/assets

## Overview

Package `assets` provides a content-addressed local image asset store using
SHA-256 digests and `asset://<sha256><ext>` references. It restricts stored
files to passive raster image formats so user-supplied or agent-captured
attachments cannot introduce stored XSS via active content types (such as SVG,
HTML, or JavaScript), and publishes objects atomically.

## Interface

- `func ExtForMediaType(mediaType string) (string, bool)`
  `[assets.go:ExtForMediaType]` — Maps allowed image media types (`image/png`,
  `image/jpeg`, `image/webp`, `image/gif`) to canonical extensions.
- `func MediaTypeForExt(ext string) (string, bool)`
  `[assets.go:MediaTypeForExt]` — Maps `.png`, `.jpg`, `.jpeg`, `.webp`,
  `.gif` to canonical media types independently of host OS MIME configuration.
- `func Reference(mediaType string, body []byte) (string, error)`
  `[assets.go:Reference]` — Computes `"asset://" + sha256(body) + ext` for
  supported media types.
- `func Put(assetsDir, mediaType string, body []byte) (ref string, created bool, err error)`
  `[assets.go:Put]` — Stores `body` under its content hash; reports
  `created = false` if a verified complete object already exists, or
  `created = true` when newly written or repaired.
- `func IsCompleteObject(root *os.Root, name string, size int64, expectedHash string) bool`
  `[assets.go:IsCompleteObject]` — Verifies within `root` that `name` is a
  single-component regular file with an allowed extension, matching optional
  `size`, and matching SHA-256 hex digest.
- `func CopyAsset(srcPath, assetsDir string) (string, error)`
  `[assets.go:CopyAsset]` — Streams a local image file into `assetsDir` under
  its SHA-256 digest and returns its `asset://` reference.

## Invariants

- **Passive-image allowlist, content sniffing & extension normalization**: Only
  `image/png` (`.png`), `image/jpeg` (`.jpg` / `.jpeg` normalized to `.jpg`),
  `image/webp` (`.webp`), and `image/gif` (`.gif`) are accepted; `CopyAsset`
  lowercases and checks the source extension, falling back to `sniffImageExt`
  to inspect up to the first 512 bytes via `http.DetectContentType` when
  `!allowedImageExts[ext]` (accepting files without an allowed extension, such
  as `.dat` uploads, if their leading bytes sniff as an allowed passive image
  type and storing them under the sniffed canonical extension) before
  normalizing `.jpeg` to `.jpg` `[assets.go:ExtForMediaType]`,
  `[assets.go:MediaTypeForExt]`, `[assets.go:CopyAsset]`,
  `[assets.go:sniffImageExt]`.
- **Traversal & symlink protection**: `IsCompleteObject` rejects
  `filepath.Base(name) != name` and uses `os.Root.Lstat` +
  `info.Mode().IsRegular()` so symlinks and parent traversals are never
  accepted `[assets.go:IsCompleteObject]`, `[assets.go:isCompleteObject]`.
- **Idempotent storage & corruption repair**: Both `Put` and `CopyAsset` verify
  existing targets with `isCompleteObject` and overwrite corrupt or truncated
  objects `[assets.go:Put]`, `[assets.go:CopyAsset]`.
- **Crash-safe atomic replacement**: `writeObject` writes to a temp file in
  `assetsDir`, syncs, sets `0o644`, and replaces the target atomically via
  `atomicfile.Replace` `[assets.go:writeObject]`.

## Side Effects

- **Disk I/O & permissions**: `writeObject` creates `assetsDir` (`0o755`),
  creates/writes/syncs/chmods (`0o644`) temp files, and renames atomically via
  `atomicfile.Replace` `[assets.go:writeObject]`. `IsCompleteObject` /
  `isCompleteObject` open `os.OpenRoot` and read/hash files; `CopyAsset` opens
  and reads `srcPath` `[assets.go:IsCompleteObject]`, `[assets.go:CopyAsset]`.

## Verification

- Run: `go test -tags fts5 ./internal/assets`
