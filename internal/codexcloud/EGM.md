# internal/codexcloud

## Overview

Package `codexcloud` discovers ChatGPT/Codex homes and logins, synchronizes
durable thread history from OpenAI's hosted Codex app-server over
JSON-RPC/WebSocket into append-only zstd mirror files, tracks live running turns
for real-time token-usage capture, groups sub-agent descendants under usage
roots to poll the plan usage HTTP endpoint, and exposes per-account
sync/live/usage status on `StatusBoard`. It builds on `./codexcloudtest` for
loopback test fakes and `./mirror` for zstd-framed mirror storage and record
schemas.

## Interface

- Subpackages:
    - `./codexcloudtest/EGM.md`: Loopback `httptest.Server` fakes (`Host`,
      `Threads`, `UsageHost`) for JSON-RPC/WebSocket threads and plan usage HTTP
      endpoints.
    - `./mirror/EGM.md`: Crash-recoverable append-only zstd-frame mirror storage
      (`Append`, `ReadAll`) and typed `Record` schemas (`live`, `plan`,
      `server`).
- Auth, Homes & Redacted Tokens (`auth.go`, `token.go`):
    - `type AccountKey string`,
      `func AccountKeyFor(accountID, userID string) AccountKey`,
      `type HomeState int` (`HomeOK`, `HomeSignedOut`, `HomeKeyring`,
      `HomeEphemeral`), `type Login struct`, `type LoginReadError struct`
      `[auth.go:AccountKey]`, `[auth.go:AccountKeyFor]`, `[auth.go:HomeState]`,
      `[auth.go:Login]`, `[auth.go:LoginReadError]`
    - `func DiscoverHomes(getenv func(string) string, userHome string, configured []string) []string`,
      `func ReadLogin(home string) (Login, HomeState, error)`,
      `func GroupByKey(logins []Login) (map[AccountKey][]Login, []AccountKey)`
      `[auth.go:DiscoverHomes]`, `[auth.go:ReadLogin]`, `[auth.go:GroupByKey]`
    - `type Token struct`, `func NewToken(value string) Token` (`Reveal`, `Empty`,
      `String`, `GoString`, `Format`, `MarshalJSON`, `MarshalText`),
      `func Redact(err error, tokens ...Token) error`,
      `func RedactString(text string, tokens ...Token) string`
      `[token.go:Token]`, `[token.go:NewToken]`, `[token.go:Redact]`,
      `[token.go:RedactString]`
- WebSocket JSON-RPC Client & Classification (`client.go`, `rpc.go`,
  `classify.go`, `fetch.go`, `listing.go`):
    - `type Mode int` (`ModeFetch`, `ModeMonitor`), `const ClientSubprotocol`,
      `const ServerSubprotocol`, `const DefaultReadLimit = 64 << 20`,
      `const DefaultCallTimeout = 2 * time.Minute` `[rpc.go:Mode]`,
      `[rpc.go:ClientSubprotocol]`, `[rpc.go:ServerSubprotocol]`,
      `[rpc.go:DefaultReadLimit]`, `[rpc.go:DefaultCallTimeout]`
    - `var ErrRefreshRequested`, `var ErrNotAllowed`, `var ErrReplyTooLarge`,
      `var ErrProtocolChange`, `var ErrCallTimeout`, `var ErrClosed`
      `[rpc.go:ErrRefreshRequested]`, `[rpc.go:ErrClosed]`
    - `type ResumeParams struct`, `type GoalGetParams struct`,
      `type Notification struct`, `type RPCError struct`,
      `type HTTPError struct`, `func DecodeCount(v jsontext.Value) (int64, error)`
      `[rpc.go:ResumeParams]`, `[rpc.go:GoalGetParams]`,
      `[rpc.go:Notification]`, `[rpc.go:RPCError]`, `[rpc.go:HTTPError]`,
      `[rpc.go:DecodeCount]`
    - `type DialOptions struct`, `type Conn struct`,
      `func Dial(ctx context.Context, o DialOptions) (*Conn, error)` (`Call`,
      `Notifications`, `Done`, `Err`, `Close`) `[client.go:DialOptions]`,
      `[client.go:Conn]`, `[client.go:Dial]`
    - `type Category int` (`CatThreadError`, `CatAccountUnavailable`,
      `CatProtocolChange`, `CatAnchoredRead`, `CatAccountServiceError`),
      `func Classify(...) Category`, `type Failure int`
      (`FailNone`..`FailThread`),
      `func FailureFor(err error, login Login) Failure`
      `[classify.go:Category]`, `[classify.go:Classify]`,
      `[classify.go:Failure]`, `[classify.go:FailureFor]`
    - `type TurnView string`, `const TurnViewNotLoaded TurnView = "notLoaded"`
      `[fetch.go:TurnView]`, `[fetch.go:TurnViewNotLoaded]`
    - `var Listings`, `type ListedThread struct`, `type ListingResult struct`
      `[listing.go:Listings]`, `[listing.go:ListedThread]`,
      `[listing.go:ListingResult]`
- State Store, Usage Roots, Selection, Syncer, Live Monitor, Gates, Waits &
  Status (`state.go`, `roots.go`, `selection.go`, `pass.go`, `monitor.go`,
  `discovery.go`, `gates.go`, `waits.go`, `status.go`, `usage_client.go`):
    - `type ListingID string` (`ListDefaultActive`, `ListDefaultArchived`,
      `ListSubAgentActive`, `ListSubAgentArchived`), `type TurnState struct`,
      `type ThreadState struct`, `type WaitState struct`,
      `type UsagePauseState struct`, `type PendingEntry struct`,
      `type RefreshEntry struct`, `type RetryEntry struct`,
      `type UnfinishedEntry struct`, `type AccountState struct`
      `[state.go:ListingID]`, `[state.go:ThreadState]`,
      `[state.go:AccountState]`
    - `type Store struct`, `func NewStore(root string) *Store` (`Lock`,
      `MirrorPath`, `LoadThread`, `SaveThread`, `LoadAccount`, `SaveAccount`,
      `LoadDescendants`, `SaveDescendants`, `LoadWaiting`, `SaveWaiting`,
      `RootOf`, `LinkParent`, `UsageGroupFor`) `[state.go:Store]`,
      `[state.go:NewStore]`, `[roots.go:RootOf]`, `[roots.go:LinkParent]`,
      `[roots.go:UsageGroupFor]`
    - `func buildSelection(now time.Time, acct *AccountState, changed []ListedThread, active []string) []string`
      `[selection.go:buildSelection]`
    - `type Syncer struct`, `func (s *Syncer) Run(ctx context.Context) error`
      `[pass.go:Syncer]`, `[pass.go:Syncer.Run]`
    - `type Monitor struct`, `func (m *Monitor) Join(...) error`,
      `func (m *Monitor) Discover(ctx context.Context) error`,
      `func (m *Monitor) Joined(key AccountKey) []string`,
      `func (m *Monitor) CloseAll()` `[monitor.go:Monitor]`,
      `[monitor.go:Monitor.Join]`, `[discovery.go:Monitor.Discover]`,
      `[monitor.go:Monitor.Joined]`, `[monitor.go:Monitor.CloseAll]`
    - `type Gates struct` (`Configured`, `Fetching`),
      `type GateSource func() Gates`, `func NewGateSource(...) GateSource`,
      `const SourceRowKey = "codex-cloud"` `[gates.go:Gates]`,
      `[gates.go:Gates.Configured]`, `[gates.go:Gates.Fetching]`,
      `[gates.go:GateSource]`, `[gates.go:NewGateSource]`,
      `[gates.go:SourceRowKey]`
    - `type Waits struct`, `func NewWaits(now func() time.Time) *Waits`
      (`RecordAccount`, `AccountReady`, `ResetAccount`, `RecordHome`,
      `HomeReady`, `HomeWait`, `RecordUsageHome`, `UsageHomeReady`)
      `[waits.go:Waits]`, `[waits.go:NewWaits]`
    - `type State string` (`StateOffDisabledAgents`..`StateError`),
      `type HomeStatus struct`, `type StatusBoard struct` (`SetLive`,
      `SetPlanUsage`, `Set`, `Row`, `Snapshot`, `Delete`, `Keep`),
      `func NewStatusBoard() *StatusBoard`,
      `func Message(f Failure, retryAt time.Time) string`,
      `func StatusLines(row HomeStatus) []string` `[status.go:State]`,
      `[status.go:HomeStatus]`, `[status.go:StatusBoard]`,
      `[status.go:StatusBoard.SetLive]`, `[status.go:StatusBoard.SetPlanUsage]`,
      `[status.go:StatusBoard.Set]`, `[status.go:StatusBoard.Row]`,
      `[status.go:StatusBoard.Snapshot]`, `[status.go:StatusBoard.Delete]`,
      `[status.go:StatusBoard.Keep]`, `[status.go:NewStatusBoard]`,
      `[status.go:Message]`, `[status.go:StatusLines]`
    - `type UsageGroup struct`, `type UsageResponse struct`,
      `func QueryUsage(ctx context.Context, hc *http.Client, endpoint *url.URL, login Login, version string, groups []UsageGroup) (UsageResponse, error)`
      `[usage_client.go:UsageGroup]`, `[usage_client.go:UsageResponse]`,
      `[usage_client.go:QueryUsage]`

## Invariants

- **Token redaction & redirect safety**: `Token` formats/serializes exclusively
  as `"[redacted]"`, `Redact` strips error wrapping, `LoginReadError.Message`
  never quotes auth/config file contents, and both `Dial` and `QueryUsage`
  reject HTTP redirects (`http.ErrUseLastResponse`) so bearer tokens never
  leak `[token.go:Token]`, `[token.go:Redact]`, `[auth.go:LoginReadError]`,
  `[client.go:Dial]`, `[usage_client.go:QueryUsage]`.
- **Credential store & home isolation**: `ReadLogin` reads `auth.json` only for
  `"file"`/`"auto"` (`"auto"` maps missing/empty token or 401 to
  `HomeKeyring`/`FailKeyring`); `Waits` isolates plan-usage 401 cooldowns
  (`usageHomes`) from thread-sync home cooldowns (`homes`)
  `[auth.go:ReadLogin]`, `[classify.go:FailureFor]`, `[waits.go:Waits]`.
- **RPC allowlist & protocol strictness**: `Conn.Call` enforces
  `allowed(mode, method, params)`; `Monitor` only joins `"warm"`
  `thread/resume` replies within `joinWindow` (`5m`) when no `"active"` goal
  exists (`thread/goal/get`), stripping `"updatedAt"`/`"recencyAt"` from
  `KindThreadResume` records `[rpc.go:allowed]`, `[monitor.go:Monitor.Join]`,
  `[monitor.go:activeGoal]`, `[monitor.go:Monitor.writeResumeMetadata]`.
  `listChanged` requires monotonically non-increasing `updatedAt` and
  `plainName` IDs `[listing.go:listChanged]`.
- **Crash-safe persistence & lock ordering**: `Store.Lock(key)` must wrap
  `LoadAccount`, `LinkParent`, and `commitBesideHistory`, and `Monitor.flush`
  acquires `Store.Lock(key)` before `Monitor.mu` `[state.go:LoadAccount]`,
  `[roots.go:LinkParent]`, `[fetch.go:commitBesideHistory]`,
  `[monitor.go:Monitor.flush]`. `CheckAgain[id]` is persisted before
  `commitThread` updates `ThreadState`, `commitThread` recovers/appends the
  mirror before saving `ThreadState`, `noteMarked` runs after `SaveAccount`,
  and `Syncer.Run` never returns per-account errors `[pass.go:pass.thread]`,
  `[fetch.go:commitThread]`, `[usage_step.go:noteMarked]`,
  `[pass.go:Syncer.Run]`.
- **Resume lag, selection ordering, mirror loss & plan-usage packing**:
  `buildSelection` deduplicates threads in priority order (`changed` -> active
  -> sorted `Unfinished` -> sorted `CheckAgain` -> sorted `Retry`), skips
  `Unfinished[id].Stalled` (for active, `Unfinished`, and `CheckAgain`),
  `Retired` active threads, and `Retry` entries with
  `now.Before(retry.NextAttempt)`, and stably sorts due retries last
  `[selection.go:buildSelection]`; `advanceResume` enforces `saveLag` (`10m`)
  \+ `clockAllowance` (`2m`) before advancing past turns/items
  `[resume.go:advanceResume]`; missing/shrunk mirrors reset resume history via
  `forgetHistory` `[pass.go:mirrorLost]`, `[fetch.go:commitBesideHistory]`;
  `planUsage` caps at `5` requests/pass, `100` groups, `1000` IDs, and settles
  after `7d` (`settleLeftOut`, `OutcomeCouldNotCheck`)
  `[usage_step.go:planUsage]`, `[usage_step.go:settleLeftOut]`.

## Side Effects

- **Disk I/O & permissions**: Reads `<home>/config.toml` and `<home>/auth.json`;
  creates `{root}/<key>/` (`0o700`), atomically writes/replaces
  `account.json`, `<thread>.state.json`, `<root>.descendants.json`,
  `<parent>.waiting.json`, and `.corrupt` files, removes empty lists, and
  appends/stats `<thread>.jsonl.zstd` via `mirror.Append`/`mirror.ReadAll`
  `[auth.go:ReadLogin]`, `[state.go:save]`, `[state.go:loadFound]`,
  `[fetch.go:commitThread]`.
- **Network / WebSocket & HTTP**: Opens bearer-authenticated WebSockets
  (`Dial`), runs JSON-RPC calls/notifications (`Conn`), and issues `POST` JSON
  plan-usage requests (`QueryUsage`) `[client.go:Dial]`,
  `[client.go:Conn.readLoop]`, `[usage_client.go:QueryUsage]`.
- **Concurrency, locks, timers & environment**: Spawns `Conn.readLoop` and
  per-join `Monitor.run` goroutines, uses per-account `Store.locks`,
  `Monitor.mu`, `StatusBoard.mu`, `Waits.mu`, `GateSource` mutex,
  `Syncer.usageMu`, `crypto/rand.Read`, `time.NewTicker`/`NewTimer`, and reads
  `CODEX_HOME` `[client.go:Dial]`, `[monitor.go:Monitor]`, `[state.go:Lock]`,
  `[auth.go:DiscoverHomes]`.

## Verification

- Run: `go test -tags fts5 ./internal/codexcloud/...`
