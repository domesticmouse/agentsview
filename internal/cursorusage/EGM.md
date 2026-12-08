# internal/cursorusage

## Overview
Package `cursorusage` implements the HTTP client for the Cursor Admin API (`/teams/filtered-usage-events` and `/teams/daily-usage-data`). It handles Basic Auth, request-interval pacing, `Retry-After` and exponential-backoff retries on `429` and `5xx` responses, multi-page pagination, and normalization of timestamps, token counts, and monetary charges into `money.Money`.

## Interface
- `type Client struct` (`BaseURL`, `APIKey`, `HTTPClient`, `RequestInterval`, `DailyRequestInterval`, `OnRetry`) `[client.go:Client]`
- `type TokenUsage struct` (`InputTokens`, `OutputTokens`, `CacheWriteTokens`, `CacheReadTokens`) `[client.go:TokenUsage]`
- `type UsageEvent struct` (`ConversationID`, `Timestamp`, `Model`, `Kind`, `TokenUsage`, `Charged`, `CursorTokenFee`, `UserID`, `UserEmail`, `IsHeadless`) `[client.go:UsageEvent]`
- `type Query struct` (`StartDate`, `EndDate`, `Page`, `PageSize`, `Email`, `UserID`) `[client.go:Query]`
- `type Page struct` (`TotalCount`, `Events`) `[client.go:Page]`
- `func NewClient(apiKey string) *Client` `[client.go:NewClient]` — Initializes a client targeting `https://api.cursor.com` with 30s timeout, `RequestInterval: 1s`, `DailyRequestInterval: 3s`.
- `func NewClientWithBaseURL(baseURL, apiKey string) *Client` `[client.go:NewClientWithBaseURL]`
- `func (c *Client) ListUsageEvents(ctx context.Context, q Query) (Page, error)` `[client.go:Client.ListUsageEvents]` — Fetches one page from `POST /teams/filtered-usage-events`.
- `func (c *Client) ListDailyUsageUsers(ctx context.Context, start, end time.Time) ([]string, error)` `[client.go:Client.ListDailyUsageUsers]` — Paginates `POST /teams/daily-usage-data` (`pageSize: 1000`) and returns positive numeric user IDs.
- `func (c *Client) FetchAllUsageEvents(ctx context.Context, q Query) ([]UsageEvent, error)` `[client.go:Client.FetchAllUsageEvents]` — Iterates pages starting at `q.Page` with pacing and retry logic.

## Invariants
- **Input validation & defaults**: `ListUsageEvents` rejects nil `Client`, blank `APIKey`, and non-int64 `q.UserID`, clamps `Page <= 0` to `1` and `PageSize <= 0` to `100`, and authenticates via Basic Auth (`APIKey`, empty password) `[client.go:Client.ListUsageEvents]`.
- **Retry & backoff policy**: `retryCursorRequest` retries only HTTP `429` and `>= 500` up to `maxPageAttempts = 5`, honoring `Retry-After` capped at `60s` or randomized exponential backoff (`2s`..`60s`), prioritizes `ctx.Err()`, and fires `OnRetry` only when `page > 0` (`FetchAllUsageEvents`) `[client.go:retryCursorRequest]`, `[client.go:statusError.retryable]`, `[client.go:ListDailyUsageUsers]`.
- **Pacing & single-caller state**: `FetchAllUsageEvents` and `ListDailyUsageUsers` enforce `RequestInterval` / `DailyRequestInterval` across requests without internal mutexes on `lastUsageRequest` / `lastDailyRequest` `[client.go:Client]`, `[client.go:FetchAllUsageEvents]`, `[client.go:waitForRequestSlot]`.
- **Pagination & response normalization**: `FetchAllUsageEvents` stops when `len(Events) == 0`, `TotalCount > 0 && page*pageSize >= TotalCount`, or `len(Events) < pageSize` `[client.go:Client.FetchAllUsageEvents]`. `usageEventsEnvelope` prefers `usageEvents` over `usageEventsDisplay`; timestamps normalize Unix ms / RFC3339 to UTC; negative cents fail with `money.ErrNegative` `[client.go:usageEventsEnvelope.usageEvents]`, `[client.go:parseCursorTimestamp]`, `[client.go:parseOptionalCents]`.

## Side Effects
- **HTTP network I/O**: Sends `POST` requests with Basic Auth to `/teams/filtered-usage-events` and `/teams/daily-usage-data` `[client.go:Client.ListUsageEvents]`, `[client.go:Client.ListDailyUsageUsers]`.
- **Timers, state mutation & callbacks**: Sleeps via `time.NewTimer` and `backoff.Retry` for pacing/backoff, mutates `c.lastUsageRequest` and `c.lastDailyRequest`, and calls `c.OnRetry` on usage-event page retries `[client.go:waitForRequestSlot]`, `[client.go:retryCursorRequest]`.

## Verification
- Run: `go test -tags fts5 ./internal/cursorusage`
