# internal/kata/katatest

## Overview
Package `katatest` provides an in-process `httptest.Server` fake of the Kata HTTP API surface for tests, recording incoming requests and modeling Kata idempotency rules, fault injection, bearer auth, and loopback TCP or Unix domain socket listeners `[katatest.go:Server]`, `[katatest.go:New]`, `[katatest.go:NewUnix]`.

## Interface
- Constants:
  - `DefaultProjectID int64 = 17` `[katatest.go:DefaultProjectID]`
  - `DefaultProjectName = "agentsview"` `[katatest.go:DefaultProjectName]`
- Types:
  - `Project`, `Issue`, `Request`, `Fault`, `Server` (embeds `*httptest.Server`) `[katatest.go:Server]`
- Constructors & Helpers:
  - `New(tb testing.TB) *Server` `[katatest.go:New]`
  - `NewUnix(tb testing.TB) (*Server, string)` `[katatest.go:NewUnix]`
  - `UnixEndpoint(sock string) string` `[katatest.go:UnixEndpoint]`
- `*Server` Methods:
  - `Endpoint() string`, `SetSchemaVersion(v string)`, `SetInstance(uid, version string)`, `SetToken(token string)`, `SetWebOrigin(origin string)`, `SetProjects(ps ...Project)`, `AddIssue(is Issue) Issue`, `Issue(uid string) (Issue, bool)`, `CloseIssue(uid string, at time.Time)`, `Fail(method, pathSuffix string, f Fault)`, `Requests() []Request`, `RequestsMatching(method, pathSuffix string) []Request`, `ResetRequests()` `[katatest.go:Server.Endpoint]`, `[katatest.go:Server.Fail]`
- HTTP Endpoints (`s.serve`):
  - `GET /api/v1/health`, `GET /api/v1/instance`, `GET /api/v1/projects`, `GET /api/v1/issues`, `GET /api/v1/issues/{ref}`, `GET /api/v1/projects/{pid}/issues`, `POST /api/v1/projects/{pid}/issues`, `GET /api/v1/projects/{pid}/issues/{ref}`, `POST /api/v1/projects/{pid}/issues/{ref}/actions/reopen`, `POST /api/v1/projects/{pid}/issues/{ref}/comments`, `POST /api/v1/projects/{pid}/issues/{ref}/labels` `[katatest.go:Server.serve]`

## Invariants
- State defaults & isolation: initializes `schema: "0.22.0"`, `version: "0.18.0"`, and one active `DefaultProjectID`/`DefaultProjectName` project; all mutable state is guarded by `s.mu`, and `SetProjects`, `AddIssue`, `Issue`, `Fail`, and `Requests` deep-clone slices/maps `[katatest.go:newState]`, `[katatest.go:Server]`, `[katatest.go:cloneIssue]`.
- Auth & fault injection: when `token != ""`, all routes except `/api/v1/health` require `Bearer <token>` (`401 auth_required` / `403 auth_invalid`); requests are recorded before fault popping or auth checks, and queued `Fault`s pop FIFO per `method + " " + pathSuffix` `[katatest.go:Server.serve]`, `[katatest.go:Server.popFaultLocked]`.
- Strict validation & idempotency: mutations unmarshal with `json.RejectUnknownMembers(true)`; create idempotency keys are scoped by `(pid, Idempotency-Key)` with SHA-256 request fingerprints (`409 idempotency_deleted` / `409 idempotency_mismatch` / `200 reused`); comment keys are scoped by `(is.UID, Idempotency-Key)`; label and reopen actions report `"changed"` idempotently `[katatest.go:Server.serve]`, `[katatest.go:Server.createLocked]`.

## Side Effects
- Listeners & temp dirs: `New` binds a loopback `httptest.Server`; `NewUnix` creates a temp dir (`os.MkdirTemp`), listens on a Unix domain socket (`net.ListenConfig.Listen` with `tb.Context()`), and registers `tb.Cleanup` hooks to close and delete the temp dir (failing the test via `require.NoError` on setup errors) `[katatest.go:New]`, `[katatest.go:NewUnix]`.
- In-memory state mutation: `serve` and setter/mutator methods append to `s.requests`, pop from `s.faults`, and mutate `s.issues`, `s.createIdem`, `s.commentIdem`, and `s.nextShort` under `s.mu` `[katatest.go:Server.serve]`.

## Verification
- Run: `go test -tags fts5 ./internal/kata/katatest`
