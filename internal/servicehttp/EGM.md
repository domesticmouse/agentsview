# servicehttp

## Overview

Implements `service.SessionService` and `service.SessionAnnotator` over
HTTP/HTTPS (`*httpBackend`) against a running `agentsview` daemon using
`apiclient`, including server capability probing, API-version gating, query/path
parameter validation, SSE stream decoding, and HTTP-to-domain error translation.

## Interface

- Constructors & Capabilities (`http.go`): `HTTPServerCapabilities` (including
  `SessionStatsAvailable`, populated from `/api/v1/version` in
  `probeHTTPServerCapabilities`), `NewHTTPBackend`, `NewHTTPBackendForServer`,
  `ProbeHTTPServerCapabilities` `[http.go:HTTPServerCapabilities]`,
  `[http.go:NewHTTPBackend]`, `[http.go:NewHTTPBackendForServer]`,
  `[http.go:ProbeHTTPServerCapabilities]`,
  `[http.go:probeHTTPServerCapabilities]`.
- Error Helpers (`http.go`): `HTTPErrorDetails`, `IsRequestRejected`
  `[http.go:HTTPErrorDetails]`, `[http.go:IsRequestRejected]`.
- Session, Search, Usage, Recall, Secret & Commit Methods (`http.go`):
  `SupportsFileReferences`, `SupportsRecallQueries`, `MemoryStatus`,
  `MachineLabels`, `Get`, `FindSessionIDsByPartial`,
  `FindSessionIDsByRawSuffix`, `CheckCompactionSummaries`, `List`, `Messages`,
  `ToolCalls`, `ChildSessions`, `RecentEdits`, `Sync`, `Watch`, `Stats`,
  `Search`, `SearchContent`, `UsageSummary`, `SessionUsage`,
  `UsagePairwiseComparison`, `ListRecallEntries`, `GetRecallEntry`,
  `QueryRecallEntries`, `ImportRecallEntries`, `ListSecrets`, `ScanSecrets`,
  `SessionCommits`, `CommitSessions` `[http.go:NewHTTPBackend]`,
  `[http.go:Watch]`, `[http.go:SearchContent]`,
  `[http.go:QueryRecallEntries]`, `[http.go:ScanSecrets]`.
- Analytics, Annotations, Diagnostics, File References & Friction Methods
  (`analytics.go`, `annotations.go`, `diagnostics.go`, `file_references.go`,
  `friction.go`): `ToolAnalytics`, `SignalAnalytics`, `SignalSessions`,
  `ActivityReport`, `TermTrends`, `UpdateSessionLabels`, `SetSessionParent`,
  `AppendDiagnostic`, `FileReferences`, `SupportsFriction`, `FrictionDigest`,
  `FrictionDigests`, `FrictionFindings`, `FrictionPatterns`
  `[analytics.go:ActivityReport]`, `[annotations.go:UpdateSessionLabels]`,
  `[diagnostics.go:AppendDiagnostic]`, `[file_references.go:FileReferences]`,
  `[friction.go:FrictionDigest]`.

## Invariants

- `newHTTPBackend` trims trailing `"/"` from `baseURL`, uses a 30s timeout on
  `b.client` and no timeout on `b.longRunningClient`, disables `browserURL`
  when `requestsign.SignsFromEnvironment(baseURL)` is true, and gates
  `SupportsFileReferences()` on `!b.signed && b.docbankEnabled`
  `[http.go:NewHTTPBackend]`, `[http.go:SupportsFileReferences]`.
- `NewHTTPBackendForServer` enables `SupportsRecallQueries()` only when
  `(!ReadOnly || NonRecordingRecall) && APIVersion >= 4`
  `[http.go:NewHTTPBackendForServer]`, `[http.go:SupportsRecallQueries]`.
- API version requirements fail fast via `requireAPIVersion`:
  `CheckCompactionSummaries` probes
  `APIVersion >= service.CompactionAPIVersion` on every call; raw lookups
  require `service.RawSessionLookupAPIVersion`; `List` gates `f.Model != ""`
  on `service.SessionModelFilterAPIVersion` and
  `f.RequireLabels`/`len(f.Labels) > 0`/`f.PR != ""` on
  `service.SessionAnnotationsAPIVersion`; annotations require
  `service.SessionAnnotationsAPIVersion` (or `service.LauncherStartAPIVersion`
  when sending `X-Launcher-Started-At`); tool search filters require
  `service.ToolSearchFilterAPIVersion`; `UsageSummary` gates
  `req.BranchBreakdowns != nil && *req.BranchBreakdowns` on
  `service.UsageBranchBreakdownsAPIVersion`; recall time bounds require
  `service.RecallTimeBoundsAPIVersion`; commit origin filtering requires
  `service.CommitOriginAPIVersion` `[http.go:CheckCompactionSummaries]`,
  `[http.go:FindSessionIDsByRawSuffix]`, `[http.go:List]`,
  `[http.go:UsageSummary]`, `[http.go:ListRecallEntries]`,
  `[http.go:CommitSessions]`, `[annotations.go:UpdateSessionLabels]`,
  `[annotations.go:SetSessionParent]`. Separately, `[http.go:SessionUsage]`
  does not call `requireAPIVersion`; instead it checks
  `!req.OwnOnly && b.apiVersion > 0 && b.apiVersion < subagentUsageAPIVersion`
  directly (returning a plain `fmt.Errorf` when an older version was probed,
  and skipping the check when `b.apiVersion == 0`, e.g. under
  `NewHTTPBackend`).
- Write and non-read-only operations (`Sync`, `ImportRecallEntries`,
  `ScanSecrets`, `UpdateSessionLabels`, `SetSessionParent`,
  `AppendDiagnostic`) reject locally with `db.ErrReadOnly` when `b.readOnly`
  is true; HTTP `501` maps to `db.ErrReadOnly` on `Sync` (which also maps
  `403` to `db.ErrReadOnly`), `Stats`, `UsageSummary`,
  `UsagePairwiseComparison`, `ListRecallEntries`, `GetRecallEntry`, non-semantic
  `QueryRecallEntries` (and vector/hybrid when error message is
  `"not available in remote mode"`), `ImportRecallEntries`, `ScanSecrets`,
  `UpdateSessionLabels`, `SetSessionParent`, and `Friction*`
  (`frictionError`), whereas `Search` maps `501` to
  `service.ErrSearchUnavailable`, `Messages` maps `501` to
  `service.ErrRevisionBoundReadUnavailable`, `SearchContent` and semantic
  `QueryRecallEntries` map `501` to `service.ErrSemanticUnavailable` (via
  `wrapSemanticUnavailable`), `QueryRecallEntries` maps HTTP `503` in
  vector/hybrid mode to `db.ErrSemanticTransient` (via
  `wrapSemanticTransient`), and `MemoryStatus` maps both `404` and `501` to
  `service.UnsupportedMemoryStatus`; on HTTP `409`, `Sync` maps
  `code == service.SessionRefreshNotStartedCode` to
  `sessionRefreshNotStartedError` (`sync.ErrSessionRefreshNotStarted`) and
  `code == service.SessionNotFoundCode` to `service.ErrSessionNotFound`,
  `Messages` maps bodies containing `"source_changed"` to
  `service.ErrSourceChanged`, and `ListRecallEntries` maps `409` to
  `service.ErrStaleRecallPagination`; on HTTP `404` (`errHTTPNotFound`),
  `Get`, `SessionUsage`, and `GetRecallEntry` return `(nil, nil)`,
  `FindSessionIDsByRawSuffix` maps `404` (and `*apiVersionError`) to
  `service.ErrRawLookupUnsupported`, `FileReferences` maps `404` to
  `service.ErrSessionNotFound`, `Friction*` (`frictionError`) maps `404` to
  `service.ErrFrictionDigestNotFound`, and `AppendDiagnostic` wraps `404` with
  `"diagnostic writes are unavailable: %w"`; `Watch` bypasses
  `serviceResponseError` and maps `*runtime.ClientAPIError` `404` to
  `"watch: session not found: <id>"` and non-`404` statuses to
  `"watch: HTTP <status>"`; and remaining methods propagate
  `serviceResponseError` directly `[http.go:Get]`,
  `[http.go:FindSessionIDsByRawSuffix]`, `[http.go:Messages]`,
  `[http.go:Sync]`, `[http.go:Watch]`, `[http.go:MemoryStatus]`,
  `[http.go:SearchContent]`, `[http.go:SessionUsage]`,
  `[http.go:ListRecallEntries]`, `[http.go:GetRecallEntry]`,
  `[http.go:QueryRecallEntries]`, `[http.go:wrapSemanticTransient]`,
  `[file_references.go:FileReferences]`,
  `[annotations.go:UpdateSessionLabels]`, `[diagnostics.go:AppendDiagnostic]`,
  `[friction.go:FrictionDigest]`.
- Path parameters are `url.PathEscape`d, `encodeSessionIDs` rejects session IDs
  containing the two-byte `"\r\n"` CRLF sequence and switches to CSV encoding
  when required, date/timestamp inputs validate against
  `time.DateOnly`/`time.RFC3339`, `List` short-circuits empty non-nil `IDs`,
  `ActivityReport` caps refresh restarts at 3, `FrictionDigest` verifies
  Markdown SHA-256 against `MarkdownSHA256` across up to 3 attempts, and
  `parseScanStream` refuses to return a summary if the SSE stream ends without
  a `"summary"` event `[http.go:encodeSessionIDs]`, `[http.go:List]`,
  `[http.go:ScanSecrets]`, `[analytics.go:ActivityReport]`,
  `[friction.go:FrictionDigest]`.
- `HTTPErrorDetails` returns only HTTP status and JSON `"error"` message without
  exposing raw response bodies or request paths `[http.go:HTTPErrorDetails]`.

## Side Effects

- Reads signing environment state via `requestsign.SignsFromEnvironment` and
  reads `time.Now()` for memory-status fallback and analytics query validation
  `[http.go:NewHTTPBackend]`, `[http.go:MemoryStatus]`,
  `[analytics.go:ActivityReport]`.
- Executes outbound HTTP and SSE requests to `/api/v1/*` endpoints via
  `apiclient`, including mutating `POST`/`PUT`/`PATCH` requests and streaming
  request/response bodies `[http.go:Sync]`, `[http.go:Watch]`,
  `[http.go:ImportRecallEntries]`, `[http.go:ScanSecrets]`,
  `[annotations.go:SetSessionParent]`, `[diagnostics.go:AppendDiagnostic]`.
- `Watch` spawns a background goroutine relaying SSE events on and closing
  `chan service.Event`; `ScanSecrets` invokes the caller's `progress`
  callback; `SearchContent` attaches parsed `db.ContentScanDeadlineHeader`
  deadlines to `ctx` `[http.go:Watch]`, `[http.go:ScanSecrets]`,
  `[http.go:SearchContent]`.

## Verification

- Run: `go test -tags fts5 ./internal/servicehttp`
