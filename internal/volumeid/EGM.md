# volumeid

## Overview
Provides a cross-platform stable filesystem volume identifier derived from `stat.Dev` (`st_dev`), mapping Darwin mount points and volume UUIDs to stable 64-bit hashes across remounts while returning `dev` verbatim on non-Darwin platforms.

## Interface
- `[volumeid.go:DeviceNumber]` `type DeviceNumber interface { ~int32 | ~uint32 | ~int64 | ~uint64 }` — Type constraint for platform `st_dev` integer types.
- `[volumeid.go:Stable]` `func Stable[D DeviceNumber](dev D) uint64` — Returns a stable 64-bit volume identifier for `dev`.

## Invariants
- `[volumeid_other.go:stable]` On `!darwin` builds, `Stable` returns `uint64(dev)` unchanged.
- `[cache.go:volumeCache.stable]` Cache keys normalize `dev` via `uint64(uint32(dev))` so sign-extended 32-bit Darwin `dev_t` values share one cache entry.
- `[cache.go:refreshAfter]` Cached volume entries refresh after `30 * time.Second`; `volumeCache.mu` guards only map lookups/inserts while per-entry `cachedVolume.mu` serializes queries per device.
- `[cache.go:volumeCache.stable]` On `uuidFailed`, preserves prior `entry.value` if `entry.mount == mount` and `entry.value != 0`, otherwise hashes `mount.path`; falls back to raw `dev` if `entry.value == 0`.
- `[cache.go:hashValue]` FNV-1a 64-bit hashes (`"uuid:"` or `"path:"` prefixed) clear bit 63 (`&^ (1 << 63)`) to fit signed 64-bit integers and map `0` to `1` so the zero sentinel is never returned.
- `[volumeid_darwin.go:findMount]` Matches mounts by `uint64(uint32(fs.Fsid.Val[0])) == dev`, requires non-empty path, uses `unix.MNT_NOWAIT`, and enables `queryUUID` only when `MNT_LOCAL != 0 && MNT_AUTOMOUNTED == 0`.
- `[uuid_darwin_cgo.go:mountedVolumeUUID]` Uses `getattrlist(2)` with `FSOPT_NOFOLLOW` and `ATTR_VOL_INFO | ATTR_VOL_UUID`, distinguishing syscall failure (`uuidFailed`) from unsupported/all-zero UUID (`uuidNone`) and non-zero UUID (`uuidFound`); `[uuid_darwin_nocgo.go:mountedVolumeUUID]` always returns `uuidNone` when `!cgo`.

## Side Effects
- `[volumeid_darwin.go:volumes]` Mutates package-global `volumeCache` (lazy map initialization and per-entry `mount`/`value`/`expires` updates under mutexes on Darwin).
- `[volumeid_darwin.go:findMount]` Invokes `unix.Getfsstat` with `unix.MNT_NOWAIT` on Darwin.
- `[uuid_darwin_cgo.go:mountedVolumeUUID]` On `darwin && cgo` for eligible local mounts, allocates/frees a C string (`C.CString`/`C.free`) and invokes `getattrlist(2)`.

## Verification
- Run: `go test -tags fts5 ./internal/volumeid`
