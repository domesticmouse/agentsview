# internal/codexcloud/codexcloudtest

## Overview
Package `codexcloudtest` provides loopback `httptest.Server`-backed in-memory test fakes for OpenAI's hosted Codex services so tests never communicate with real endpoints. It implements a JSON-RPC 2.0 over WebSocket fake durable thread host (`Host`), a mutable scripted thread/turn/item store (`Threads`) backing `thread/*` handlers, and a fake HTTP plan usage endpoint (`UsageHost`).

## Interface
- WebSocket JSON-RPC Fake Host (`host.go`):
  - `type Error struct` (`Code`, `Message`, `Data`), `type Handler func(params jsontext.Value) (result any, rpcErr *Error)`, `type Request struct`, `type Handshake struct`, `type Host struct` `[host.go:Error]`, `[host.go:Handler]`, `[host.go:Request]`, `[host.go:Handshake]`, `[host.go:Host]`
  - `func NewHost(t *testing.T) *Host` `[host.go:NewHost]`
  - `func (h *Host) Context() context.Context`, `URL() *url.URL`, `Handle(method string, fn Handler)`, `Hold(method string)` `[host.go:Context]`, `[host.go:URL]`, `[host.go:Handle]`, `[host.go:Hold]`
  - `func (h *Host) SelectSubprotocol(p string)`, `RefuseHandshake(status int, header http.Header, body string)`, `AcceptHandshakes()`, `RefuseBearer(token string, status int)`, `Redirect(target string)`, `EchoSubprotocols()` `[host.go:SelectSubprotocol]`, `[host.go:RefuseHandshake]`, `[host.go:AcceptHandshakes]`, `[host.go:RefuseBearer]`, `[host.go:Redirect]`, `[host.go:EchoSubprotocols]`
  - `func (h *Host) Requests() []Request`, `Methods() []string`, `Handshakes() []Handshake` `[host.go:Requests]`, `[host.go:Methods]`, `[host.go:Handshakes]`
  - `func (h *Host) ServerRequest(ctx context.Context, method string, params any) error`, `Notify(ctx context.Context, method string, params any) error`, `NotifyThread(ctx context.Context, threadID, method string, params any) error`, `ServerRequestThread(ctx context.Context, threadID, method string, params any) error` `[host.go:ServerRequest]`, `[host.go:Notify]`, `[host.go:NotifyThread]`, `[host.go:ServerRequestThread]`
  - `func (h *Host) OpenConnections() int`, `Joined(threadID string) int`, `DropThread(threadID string)` `[host.go:OpenConnections]`, `[host.go:Joined]`, `[host.go:DropThread]`
- Scripted Thread Store & Handlers (`threads.go`):
  - `type Item struct`, `type Turn struct`, `type Thread struct`, `type Threads struct` `[threads.go:Item]`, `[threads.go:Turn]`, `[threads.go:Thread]`, `[threads.go:Threads]`
  - `func NewThreads() *Threads`, `Set(thread Thread)`, `Update(id string, change func(*Thread))`, `RejectAnchor()` `[threads.go:NewThreads]`, `[threads.go:Set]`, `[threads.go:Update]`, `[threads.go:RejectAnchor]`
  - `func (h *Host) ServeThreads(s *Threads)` `[threads.go:ServeThreads]`
  - `func (s *Threads) ThreadList(params jsontext.Value) (any, *Error)`, `Resume(params jsontext.Value) (any, *Error)`, `GoalGet(params jsontext.Value) (any, *Error)`, `TurnsList(params jsontext.Value) (any, *Error)`, `ItemsList(params jsontext.Value) (any, *Error)` `[threads.go:ThreadList]`, `[threads.go:Resume]`, `[threads.go:GoalGet]`, `[threads.go:TurnsList]`, `[threads.go:ItemsList]`
- Fake Plan Usage Endpoint (`usage.go`):
  - `type UsageRequestGroup struct`, `type UsageRequest struct`, `type UsageHost struct` `[usage.go:UsageRequestGroup]`, `[usage.go:UsageRequest]`, `[usage.go:UsageHost]`
  - `func NewUsageHost(t *testing.T, dataAsOf time.Time) *UsageHost`, `URL() *url.URL`, `SetRow(threadID string, row any)`, `SetDataAsOf(t time.Time)`, `Refuse(status int, header http.Header, body string)`, `RefuseBearer(token string, status int)`, `Accept()`, `Requests() []UsageRequest`, `func Row(threadID, status string, weekly *float64, credits *string) map[string]any` `[usage.go:NewUsageHost]`, `[usage.go:URL]`, `[usage.go:SetRow]`, `[usage.go:SetDataAsOf]`, `[usage.go:Refuse]`, `[usage.go:RefuseBearer]`, `[usage.go:Accept]`, `[usage.go:Requests]`, `[usage.go:Row]`

## Invariants
- **Handshake & upgrade precedence**: In `Host.serve`, `echo` takes precedence over `refuse` and bearer refusal; otherwise `"openai-bearer." + token` rejections override `h.refuse` `[host.go:serve]`, `[host.go:RefuseBearer]`. Accepted connections enforce a `1 << 30` byte read limit `[host.go:serve]`.
- **RPC recording, holds & errors**: Notifications (`len(ID) == 0`), client replies (`Method == ""`), and `Hold` methods are recorded without sending a reply; unknown methods return `-32601`; `thread/resume` updates per-connection `resumed` thread ID tracking `[host.go:serve]`, `[host.go:Hold]`.
- **Thread store & RPC pagination**: `Threads` clones slices under `s.mu` so handlers run unlocked `[threads.go:Set]`, `[threads.go:lookup]`. `Limit <= 0` defaults to `50` `[threads.go:ThreadList]`, `[threads.go:lookup]`. `ThreadList` rejects `modelProviders` with `-32602` and sorts by `UpdatedAt` descending then `ID` ascending `[threads.go:ThreadList]`. `Resume` shifts `updatedAt`/`recencyAt` by `+3600` (`-32600` if missing) `[threads.go:Resume]`. `TurnsList` reverses turns (newest first), while `ItemsList` scans oldest-first and validates `item` anchor cursors (`-32602` when rejected, empty `TurnID`, or unknown `ItemID`) `[threads.go:TurnsList]`, `[threads.go:ItemsList]`.
- **Usage endpoint validation**: `UsageHost.serve` requires `POST` and valid `{threads}` JSON (`400` otherwise without recording), prioritizes bearer refusals over generic refusals, and returns rows in request order omitting missing roots `[usage.go:serve]`.
- **Concurrency**: `Host.mu`, `Threads.mu`, and `UsageHost.mu` guard state without holding locks across WebSocket I/O or handler execution `[host.go:Host]`, `[threads.go:Threads]`, `[usage.go:UsageHost]`.

## Side Effects
- **Loopback HTTP/WebSocket servers**: `NewHost` and `NewUsageHost` start `httptest.Server` instances (cleaned up via `t.Cleanup`), accept/hijack HTTP upgrades, read/write WebSocket frames, force-close connections (`DropThread`/`close`), and serve HTTP JSON responses `[host.go:NewHost]`, `[host.go:serve]`, `[host.go:broadcast]`, `[host.go:DropThread]`, `[usage.go:NewUsageHost]`, `[usage.go:serve]`.
- **Mutexes**: Acquires `Host.mu`, `Threads.mu`, and `UsageHost.mu` `[host.go:Host]`, `[threads.go:Threads]`, `[usage.go:UsageHost]`.

## Verification
- Run: `go test -tags fts5 ./internal/codexcloud/codexcloudtest`
