# internal/integrations/docbank

## Overview
Package `docbank` implements an HTTP client with a bounded, mutex-guarded in-memory TTL cache for looking up SHA-256 content references against a configured Docbank integration service `[client.go:Client]`, `[client.go:Client.Lookup]`.

## Interface
- `Client` (unexported fields) `[client.go:Client]`
- `New(cfg config.DocbankIntegration) *Client` `[client.go:New]`
- `Match` (`State string`, `Name string`, `Path string`, `OpenURL string`) `[client.go:Match]`
- `Result` (`Matches []Match`, `Total int`) `[client.go:Result]`
- `(c *Client) Lookup(ctx context.Context, digest string) (Result, error)` `[client.go:Client.Lookup]`

## Invariants
- Cache & response bounds: `maxPageBytes = 1 << 20`, `cacheTTL = time.Minute`, `maxCacheEntries = 4096`; `New` configures `Timeout: 2 * time.Second` and blocks HTTP redirects (`http.ErrUseLastResponse`) `[client.go:maxPageBytes]`, `[client.go:New]`.
- Caching policy: only `err == nil` results are cached for `cacheTTL`; when `len(c.cache) >= maxCacheEntries`, expired entries are pruned first and `clear(c.cache)` runs if the map remains full `[client.go:Client.Lookup]`, `[client.go:Client.store]`.
- Request & validation rules: requires non-empty `c.cfg.APIKey()`, queries `GET <URL>/api/v1/content-references?sha256=<digest>&limit=10&offset=0` with header `X-Api-Key`, requires `200 OK`, body `<= 1 MiB`, non-nil `Items`/`Total`, `*Total >= len(*Items)`, and `len(*Items) <= 10`; all failures return `errors.New("docbank unavailable")` `[client.go:Client.fetch]`, `[client.go:lookupUnavailable]`.
- Match state mapping: defaults `State` to `"prior"`, sets `"current"` when `item.Current`, overrides to `"trash"` with `Path: ""` when `item.Node.Trashed != ""`, and populates `OpenURL` only when `c.cfg.WebURL != ""` `[client.go:Client.fetch]`.

## Side Effects
- Mutex locking & in-memory state: acquires `c.mu` and mutates `c.cache` `[client.go:Client.cached]`, `[client.go:Client.store]`.
- Network & config reads: performs outbound HTTP requests via `c.http.Do` and reads `c.cfg.APIKey()` `[client.go:Client.fetch]`.
- Logging & clock: logs missing API keys, unreachable hosts, and non-200 HTTP statuses via `log.Printf`, and reads `time.Now()` `[client.go:lookupUnavailable]`, `[client.go:lookupStatusUnavailable]`.

## Verification
- Run: `go test -tags fts5 ./internal/integrations/docbank`
