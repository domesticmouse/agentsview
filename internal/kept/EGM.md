# internal/kept

## Overview

Package `kept` provides single-flight deduplication (`Flights`), bounded
in-memory slot caching (`Memo`), combined read-through memoization (`Reads`),
length-prefixed gob row encoding (`EncodeRows`/`DecodeRows`), partitioned
per-source caching (`Part`), binary-identity-scoped disk caching (`Disk`), and
specialized disk-backed caching with background sweeping for activity reports
(`Reports`) `[flights.go:Flights]`, `[memo.go:Memo]`, `[reads.go:Reads]`,
`[codec.go:EncodeRows]`, `[parts.go:LoadParts]`, `[disk.go:Disk]`,
`[reports.go:Reports]`.

## Interface

- Single-Flight & In-Memory Memoization:
    - `NoHold(ctx context.Context) context.Context`, `Flights[T any]` (optional
      `Hold func() (release func(), ok bool)`),
      `(group *Flights[T]) Do(ctx context.Context, key string, build func(context.Context) (T, error)) (T, error)`,
      `(group *Flights[T]) CancelHeld()` `[flights.go:NoHold]`,
      `[flights.go:Flights]`, `[flights.go:Flights.Do]`,
      `[flights.go:Flights.CancelHeld]`
    - `DefaultMaxBytes = 64 << 20`, `Memo[T any]` (optional `Limit int`,
      `Size func(T) int64`, `MaxBytes int64`,
      `Shrink func(rows []T, size int64) ([]T, int64)`), `MemoSnapshot[T any]`,
      `Get`, `Put`, `DeleteSlots`, `Snapshot` `[memo.go:DefaultMaxBytes]`,
      `[memo.go:Memo]`
    - `Reads[T any]` (optional `Size func(T) int64`,
      `Hold func() (release func(), ok bool)`), `Get`, `Put`, `Do`, `DoChecked`,
      `DoSaved`, `CancelHeld()`, `Clear`, `JSONBytes(value any) int64`
      `[reads.go:Reads]`, `[reads.go:Reads.CancelHeld]`, `[reads.go:JSONBytes]`
- Gob Codec & Partitioned Parts:
    - `EncodeRows[T any](rows []T, limit int64, size func(T) int64) ([]byte, error)`,
      `DecodeRows[T any](data []byte) ([]T, bool)` `[codec.go:EncodeRows]`,
      `[codec.go:DecodeRows]`
    - `Part[T any]`, `LoadParts[T any]`, `StaleParts[T any]`, `SaveParts[T any]`
      `[parts.go:Part]`, `[parts.go:StaleParts]`
- Disk & Report Caches:
    - `Disk`, `Open(subdir, id string, maxFile, maxBytes int64) error`,
      `Enabled() bool`, `Sweep(now time.Time)`,
      `Get(selection, version string) ([]byte, bool)`, `Keep`, `Put`,
      `LoadJSON[T any]` `[disk.go:Disk]`, `[disk.go:LoadJSON]`
    - `Report`, `Reports`, `Get`, `Put`, `Clear`, `Path`, `Sweep`, `StartSweep`,
      `Close`, `OpenDisk`, `DayPreset`, `Selection` `[reports.go:Reports]`,
      `[reports.go:DayPreset]`

## Invariants

- Flight isolation: `Flights.Do` derives its shared build context from
  `context.Background()`; `Flights.release` holds a flight running via
  `Flights.Hold` on `context.DeadlineExceeded` unless the waiter context
  carries `NoHold` (keeping it joinable until `build` completes or
  `CancelHeld()` cancels and unregisters every held flight), and otherwise
  cancels the shared build context when `flight.waiters == 0`
  `[flights.go:Flights.Do]`, `[flights.go:Flights.release]`,
  `[flights.go:NoHold]`, `[flights.go:Flights.CancelHeld]`.
- Memo & Reads bounds: `Memo` ignores `slot == ""` and caps slots at
  `cmp.Or(Limit, 64)`; only when `Memo.Size != nil` does `Memo.Put` cap bytes
  at `cmp.Or(MaxBytes, DefaultMaxBytes)`, first shrinking oversized incoming
  `rows` via `Shrink` (if non-nil) and dropping them if still over the cap,
  then shrinking retained entries oldest-written first via `Shrink` before
  evicting oldest-written entries; `Reads.init` treats `Reads.Size` as an
  optional override (set before the first call) and defaults to checking
  `interface{ Bytes() int64 }` before falling back to `JSONBytes`, which
  returns `DefaultMaxBytes + 1` on marshal error `[memo.go:Memo.Put]`,
  `[reads.go:Reads.init]`, `[reads.go:JSONBytes]`.
- Gob codec bounds: `EncodeRows` rejects payloads whose cumulative
  `size(row) > limit`; `DecodeRows` rejects negative counts, truncated
  streams, and trailing unread bytes `[codec.go:EncodeRows]`,
  `[codec.go:DecodeRows]`.
- Disk & Report persistence: cache directories resolve from `CACHE_DIRECTORY` or
  `os.UserCacheDir()/agentsview` (`0o700`), verify a header binding binary
  identity (`sha256(<exe>|<size>|<modTimeNano>)`) and key, enforce `maxFile`
  and `maxBytes` caps on `Disk`, expire `.write-*` temp files after `1h` and
  untouched cache files after `30 * 24h`, and sweep every `24h`
  `[reports.go:Reports.OpenDisk]`, `[disk.go:Disk.Open]`,
  `[reports.go:activityReportDisk.sweep]`, `[reports.go:Reports.StartSweep]`.

## Side Effects

- Concurrency & goroutines: `Flights`, `Memo`, `Reads`, and `Disk` acquire
  `sync.Mutex`/`sync.Once`; `Flights.Do` spawns a goroutine per active key;
  `Reports.StartSweep` spawns a background ticker goroutine joined by
  `Reports.Close()` `[flights.go:Flights.Do]`, `[disk.go:Disk]`,
  `[reports.go:Reports.StartSweep]`, `[reports.go:Reports.Close]`.
- Filesystem & process inspection: `OpenDisk` / `Disk.Open` reads
  `CACHE_DIRECTORY`, `os.UserCacheDir()`, `os.Executable()`, and `os.Stat`;
  `Disk` and `Reports` create directories (`0o700`), read/write `.write-*`
  temp files (`os.CreateTemp` + `atomicfile.Replace`), update mtimes
  (`os.Chtimes`), scan directories (`os.ReadDir`), and remove files
  (`os.Remove`) `[reports.go:Reports.OpenDisk]`, `[disk.go:Disk]`,
  `[reports.go:writeFileAtomic]`.
- Logging: `Reports` logs sweep and cache I/O/decode errors via `log.Printf`
  `[reports.go:Reports.StartSweep]`,
  `[reports.go:Reports.loadActivityReport]`.

## Verification

- Run: `go test -tags fts5 ./internal/kept`
