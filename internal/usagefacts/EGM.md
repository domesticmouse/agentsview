# usagefacts

## Overview
Normalizes heterogeneous message-level token JSON and account/session usage events into canonical `Fact` records with plausibility clamping, timestamp parsing, cost status rules, and deduplication keys for SQLite and replica analytics.

## Interface
- `[fact.go:MaxPlausibleTokens]` `const MaxPlausibleTokens = 2_000_000` — Upper clamp bound for per-message token counters.
- `[fact.go:CostStatusRecorded]` `const CostStatusRecorded = "recorded"` — Status marker for provider-recorded costs.
- `[fact.go:RecordedCostKey]` `const RecordedCostKey = "recorded_cost_microdollars"` — JSON key carrying pre-recorded microdollar cost.
- `[fact.go:UnknownModel]` `const UnknownModel = "<unknown>"` — Sentinel model label.
- `[fact.go:CodexCloudRequestSource]` `[fact.go:RequestScopedSourcePrefix]` `[fact.go:RequestScopedSources]` Request-scoped usage source constants and list.
- `[fact.go:ReportedCostIsPrice]` `func ReportedCostIsPrice(status string, reportedMicrodollars int64, catalogPriced bool) bool` — Determines whether reported cost should be billed as price.
- `[fact.go:MessageInput]` `type MessageInput struct` — Input projection from a parsed/stored message row.
- `[fact.go:EventInput]` `type EventInput struct` — Input projection from an ingested usage event row.
- `[fact.go:ParsedTokenUsage]` `type ParsedTokenUsage struct` — Parsed token, cache, web-search, and recorded-cost fields.
- `[fact.go:Fact]` `type Fact struct` — Normalized usage and activity fact consumed by analytics rollups.
- `[fact.go:FromMessage]` `func FromMessage(in MessageInput) (Fact, bool)` — Converts a `MessageInput` into a `Fact`.
- `[fact.go:FromEvent]` `func FromEvent(in EventInput) (Fact, bool)` — Converts an `EventInput` into a `Fact`.
- `[fact.go:EventDedupKey]` `func EventDedupKey(sessionID, source, dedupKey string, eventID int64) string` — Formats stable deduplication keys for usage events.
- `[fact.go:ParseTimestamp]` `func ParseTimestamp(value string) (millis *int64, raw string, usesSessionStart bool)` — Parses RFC3339Nano timestamps to Unix milliseconds.
- `[fact.go:ParseTimestampNanos]` `func ParseTimestampNanos(value string) *int64` — Extracts sub-millisecond nanosecond remainder.
- `[fact.go:ParseTokenUsage]` `func ParseTokenUsage(tokenJSON string) ParsedTokenUsage` — Parses token JSON payloads with truncation tolerance and clamping.
- `[fact.go:ClampPlausibleTokens]` `func ClampPlausibleTokens(value int64) int64` — Clamps a token count to `[0, MaxPlausibleTokens]`.
- `[fact.go:SourceIsRequestScoped]` `func SourceIsRequestScoped(source string) bool` — Reports whether an event source represents request-scoped usage.

## Invariants
- `[fact.go:ReportedCostIsPrice]` Returns `true` for any status other than `CostStatusRecorded`; for `CostStatusRecorded`, returns `true` only when `!catalogPriced && reportedMicrodollars > 0`.
- `[fact.go:FromMessage]` `TokenEligible` requires `TokenUsage != ""`, `Model != ""`, and `Model != "<synthetic>"`; `ActivityEligible` requires `Role == "assistant"` and `Model != "<synthetic>"`; returns `(Fact{}, false)` when both are false; always sets `Source = "message"`, `RequestScoped = true`, and `CostStatus = CostStatusRecorded` when `RecordedCostMicrodollars != nil`.
- `[fact.go:FromEvent]` Returns `(Fact{}, false)` when `Model == ""`; otherwise sets `TokenEligible = true`, `ActivityEligible = true`, and `RequestScoped = MessageOrdinal != nil || SourceIsRequestScoped(Source)`; clamps `InputTokens`, `OutputTokens`, `CacheCreationTokens`, and `CacheReadTokens` via `floorTokens` (`>= 0`, uncapped) when `Source == "session" || AccountBilling`, else via `clampTokens` (`[0, MaxPlausibleTokens]`), while preserving `ReasoningTokens` verbatim.
- `[fact.go:EventDedupKey]` Uses `"<sessionID>:<source>:<dedupKey>"` when `dedupKey != ""` and `"<sessionID>:<source>:id:<eventID>"` otherwise.
- `[fact.go:parseTimestamp]` Empty timestamp returns `(nil, nil, "", true)` (`usesSessionStart = true`); invalid `time.RFC3339Nano` returns `(nil, nil, value, false)`; valid `time.RFC3339Nano` returns `UnixMilli`, sub-millisecond remainder `Nanosecond() % int(time.Millisecond)`, `value`, and `usesSessionStart = false`.
- `[fact.go:ParseTokenUsage]` Scans JSON object fields sequentially so leading complete fields survive truncated payloads; clamps token counters and `cache_creation.ephemeral_1h_input_tokens` to `[0, MaxPlausibleTokens]`; caps `CacheCreation1hTokens` at `CacheCreationTokens`; records `RecordedCostMicrodollars` and `server_tool_use.web_search_requests` only when `>= 0` (without clamping `WebSearchRequests` to `MaxPlausibleTokens`); `[fact.go:parseTokenIntLiteral]` saturates `int64` overflow to `math.MinInt64`/`math.MaxInt64`.
- `[fact.go:SourceIsRequestScoped]` Returns `true` iff `source` is in `RequestScopedSources` or starts with `RequestScopedSourcePrefix` (`"posit-assistant-"`).

## Side Effects
- None

## Verification
- Run: `go test -tags fts5 ./internal/usagefacts`
