# internal/codexcloud/mirror

## Overview
Package `mirror` implements durable append-only storage, crash-recovery inspection, and typed JSON record schemas for Codex cloud thread mirror files. Each mirror file stores newline-delimited JSON `Record` entries compressed into concatenated zstd frames, writing at most one zstd frame per `Append` and truncating or ignoring torn final frames on recovery.

## Interface
- Append-Only Zstd-Frame Store (`mirror.go`):
  - `type Kind string` with `KindThread`, `KindTurn`, `KindItem`, `KindPlanUsageRow`, `KindPlanUsageOutcome`, `KindTokenUsage`, `KindTurnCompleted` `[mirror.go:Kind]`, `[mirror.go:KindThread]`, `[mirror.go:KindTurnCompleted]`
  - `type Record struct` (`Kind`, `FetchedAt`, `Data jsontext.Value`) `[mirror.go:Record]`
  - `type AppendResult struct` (`Offset`, `Recovered`, `Truncated`) `[mirror.go:AppendResult]`
  - `func Append(path string, storedOffset int64, records []Record) (AppendResult, error)` `[mirror.go:Append]`
  - `func ReadAll(ctx context.Context, path string) ([]Record, error)` `[mirror.go:ReadAll]`
- Live Token Monitor Records (`live.go`):
  - `type TokenCounts struct` (`Input`, `CachedInput`, `CacheWriteInput`, `Output`, `ReasoningOutput`, `Total`) + `(c TokenCounts) AtLeast(prev TokenCounts) bool` `[live.go:TokenCounts]`, `[live.go:TokenCounts.AtLeast]`
  - `type TokenUsageData struct` (`JoinID`, `TurnID`, `Total`, `Last`, `ModelContextWindow`, `Model`, `ObservedAt`) `[live.go:TokenUsageData]`
  - `type TurnCompletedData struct` (`JoinID`, `TurnID`, `ObservedAt`) `[live.go:TurnCompletedData]`
- Plan Usage Records (`plan.go`):
  - `const UsageAvailable = "available"` `[plan.go:UsageAvailable]`
  - `const OutcomeLeftOut`, `OutcomeSettledNoRow`, `OutcomeAccountUnavailable`, `OutcomeCountedUnder`, `OutcomeTooManyDescendants`, `OutcomeCouldNotCheck` `[plan.go:OutcomeLeftOut]`, `[plan.go:OutcomeCouldNotCheck]`
  - `type UsageRow struct`, `type UsageRowGroup struct`, `type PlanUsageRowData struct`, `type PlanUsageOutcomeData struct` `[plan.go:UsageRow]`, `[plan.go:UsageRowGroup]`, `[plan.go:PlanUsageRowData]`, `[plan.go:PlanUsageOutcomeData]`
- Hosted App-Server Decode Views (`server.go`):
  - `const KindThreadResume Kind = "thread_resume"` `[server.go:KindThreadResume]`
  - `type Thread struct`, `type Environment struct`, `type Turn struct`, `type ItemRecord struct`, `type ItemHeader struct` `[server.go:Thread]`, `[server.go:Environment]`, `[server.go:Turn]`, `[server.go:ItemRecord]`, `[server.go:ItemHeader]`
  - `func Seconds(v *float64) time.Time`, `func Millis(v *float64) time.Time` `[server.go:Seconds]`, `[server.go:Millis]`

## Invariants
- **Single-writer serialization**: Callers must serialize `Append` per mirror file; `Append` takes no internal lock `[mirror.go:Append]`.
- **Single-frame append & durability sync**: Non-empty `Append` compresses all `records` into one zstd frame at `end` and syncs the file before returning; even when `len(records) == 0`, `Append` syncs if a torn tail was truncated or unrecorded frames were recovered `[mirror.go:Append]`.
- **Offset validation & full-scan fallback**: If `storedOffset <= 0`, `> size`, non-frame-aligned, or fails inspection, `inspect` walks from offset `0`; otherwise it trusts `storedOffset` without re-scanning earlier bytes `[mirror.go:inspect]`.
- **Torn-tail vs. corruption detection**: Trailing bytes count as a truncatable torn tail only if they begin with `0x00` or the zstd magic (`0x28, 0xb5, 0x2f, 0xfd`) with no complete frame later in the tail; otherwise `walk` returns `*zstdframe.FormatError` `[mirror.go:walk]`, `[mirror.go:interruptedTail]`. During decode, only a final frame failing zstd decompression/checksum is dropped as torn (`Torn = true`); JSON decode errors or earlier-frame errors fail `[mirror.go:decodeFrames]`, `[mirror.go:decompresses]`.
- **Monotonic token counters & provenance**: `TokenCounts.AtLeast` checks all 6 counters are `>=` previous counts to detect resets `[live.go:TokenCounts.AtLeast]`. Readers take timestamps and `cwd` only from `KindThread`, not `KindThreadResume` `[server.go:KindThreadResume]`. Only `DataStatus == UsageAvailable` rows are complete `[plan.go:UsageAvailable]`.
- **Context cancellation**: `ReadAll` checks `ctx.Err()` before each record decode `[mirror.go:ReadAll]`, `[mirror.go:decodeRange]`.

## Side Effects
- **Disk I/O & permissions**: `Append` creates parent directories (`0o700`), opens/creates mirror files (`0o600`), reads/inspects frames, truncates torn tails (`f.Truncate`), writes frames (`f.WriteAt`), and fsyncs both the file (`f.Sync()`) and parent directory on creation (`syncDir`, ignoring Windows dir sync errors) `[mirror.go:Append]`, `[mirror.go:syncFile]`, `[mirror.go:syncDir]`. `ReadAll` opens and reads mirror files read-only `[mirror.go:ReadAll]`.

## Verification
- Run: `go test -tags fts5 ./internal/codexcloud/mirror`
