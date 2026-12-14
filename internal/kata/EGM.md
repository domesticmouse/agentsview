# internal/kata

## Overview

Package `kata` implements AgentsView's optional spoke HTTP client for a Kata
issue tracker, providing daemon discovery, readiness/schema/project
compatibility probing, cached connection lifecycle (`Conn`), transport
validation, and strict response-shape verification against Kata's generated API
types `[client.go:Client]`, `[probe.go:Probe]`, `[conn.go:Conn]`,
`[issues.go:Client.CreateIssue]`.

## Interface

- Subdirectories:
    - `./katatest/EGM.md` — In-process `httptest.Server` fake of the Kata HTTP API
      surface for tests with idempotency, fault injection, bearer auth, and
      Unix/TCP listeners.
- Constants, States & Sentinel Errors:
    - `DefaultTimeout` (`10 * time.Second`), `DefaultMaxResponseBytes`
      (`1 << 20`), `MinAPISchemaVersion` (`"0.21.0"`)
      `[client.go:DefaultTimeout]`, `[probe.go:MinAPISchemaVersion]`
    - `State` (`StateDisabled`, `StateNotHub`, `StateUnavailable`,
      `StateIncompatible`, `StateUnauthenticated`, `StateWrongProject`,
      `StateReady`) `[probe.go:State]`
    - `ErrUnavailable`, `ErrIncompatible`, `ErrWrongProject`, `ErrRedirect`,
      `ErrResponseTooLarge`, `ErrInvalidResponse`, `ErrIdempotencyKeyRequired`,
      `ErrNotReady`, `ErrInvalidIssueRef`, `ErrIssueInOtherProject`
      `[client.go:ErrUnavailable]`
- Types & Methods:
    - `Config`, `ConfigFrom(c config.KataConfig, hub bool) Config`,
      `ProbeBudget(perRequest, allowance time.Duration) time.Duration`
      `[client.go:Config]`, `[config.go:ConfigFrom]`, `[budget.go:ProbeBudget]`
    - `APIError` (`Status`, `Code`, `Message`, `Hint`, `Data`, `Error() string`),
      `IsCode(err error, code string) bool`, `StatusOf(err error) int`
      `[client.go:APIError]`, `[client.go:IsCode]`, `[client.go:StatusOf]`
    - `Status`, `Issue`, `CreateIssue`, `CreateResult`,
      `Probe(ctx context.Context, cfg Config) (Status, *Client)`
      `[probe.go:Status]`, `[issues.go:Issue]`, `[probe.go:Probe]`
    - `Client` (`InstanceUID`, `ProjectUID`, `FindByMetadata`, `CreateIssue`,
      `GetIssue`, `Reopen`, `Comment`, `AddLabel`) `[client.go:Client]`,
      `[issues.go:Client.CreateIssue]`
    - `Conn` (`NewConn`, `Config`, `Status`, `LastReady`, `Ready`, `Client`, plus
      `InstanceUID`, `ProjectUID`, `FindByMetadata`, `CreateIssue`, `GetIssue`,
      `Reopen`, `Comment`, `AddLabel`) `[conn.go:Conn]`, `[conn.go:NewConn]`

## Invariants

- Config & transport security: `newClient` permits only `unix`, `https`, or
  `http` schemes without userinfo/query/fragment, rejects non-loopback
  plaintext `http://` unless `AllowInsecure` is true, blocks HTTP redirects
  (`http.ErrUseLastResponse`), and caps response bodies at
  `DefaultMaxResponseBytes` (`1 MiB`) `[client.go:newClient]`,
  `[client.go:buildHTTPClient]`, `[client.go:Client.do]`.
- Discovery & probing: `resolveEndpoint` falls back to
  `kata daemon locate --json` (`5s` timeout) when `Endpoint` is empty; `Probe`
  returns a non-nil `*Client` only in `StateReady` after verifying
  `/api/v1/health` (`api_schema_version >= "0.21.0"`), `/api/v1/instance`
  (strict ULID), and `/api/v1/projects` matching `c.project`
  (`ErrWrongProject` if absent; never creates projects)
  `[discover.go:resolveEndpoint]`, `[probe.go:Probe]`,
  `[probe.go:Client.detect]`, `[probe.go:Client.resolveProject]`.
- Error redaction & response validation: `APIError.Error()` omits server text,
  `opaqueError` hides URL-bearing HTTP errors, and `failed` redacts bearer
  tokens and truncates to 300 runes; issue operations validate ULID/short-ID
  format, matching `ProjectID`/`ProjectUID` (`ErrIssueInOtherProject`),
  `QualifiedID`, and `Metadata[key] == value` `[client.go:APIError.Error]`,
  `[probe.go:failed]`, `[issues.go:Client.validateIssueProject]`,
  `[issues.go:Client.FindByMetadata]`.
- Connection caching: `Conn.Status(ctx, false)` caches `StateReady` for `30s`
  (`connTTL`), coalesces concurrent `fresh` probes, never updates `lastReady`
  on context cancellation, clears `checked`, `client`, and `lastReady` in
  `Conn.observe` on `ErrUnavailable`, `ErrNotReady`, HTTP `401`/`403`, or
  `>= 500`, and clears the cached discovered endpoint `located` only in
  `Conn.statusLocked` when `Probe` returns `StateUnavailable`
  `[conn.go:Conn.Status]`, `[conn.go:Conn.statusLocked]`,
  `[conn.go:Conn.storeStatus]`, `[conn.go:Conn.observe]`.

## Side Effects

- Subprocess spawning: `resolveEndpoint` executes `kata daemon locate --json`
  via `consolewindow.CommandContext` when no endpoint is configured
  `[discover.go:resolveEndpoint]`.
- Network & socket I/O: `Client.do` sends HTTP GET/POST requests over TCP or
  Unix domain sockets to Kata endpoints,
  creating/reopening/commenting/labeling issues remotely
  `[client.go:Client.do]`, `[issues.go:Client.CreateIssue]`.
- Filesystem, env & synchronization: `ConfigFrom` reads token files via
  `c.FileToken()`; `Client.do` and `Config.currentToken` call
  `os.Getenv(tokenEnv)`; `Client.mu` (`sync.RWMutex`), `Conn.mu`
  (`sync.Mutex`), and atomics guard cached probe/client state while
  `storeStatus` logs state transitions via `log.Printf`
  `[config.go:ConfigFrom]`, `[client.go:Client.do]`,
  `[conn.go:Conn.storeStatus]`.

## Verification

- Run: `go test -tags fts5 ./internal/kata/...`
