# internal/mcp

## Overview

Package `mcp` implements the read-only AgentsView MCP server over stdio and
StreamableHTTP, registering capability-gated session, search, usage, analytics,
friction, docs, and skills tools on top of `service.SessionService`, with
response-budget fitting, secret redaction, archive freshness warnings, argument
hints, and per-call JSONL telemetry `[server.go:ServeStdio]`,
`[server.go:ServeHTTP]`, `[tools.go:toolset]`, `[history.go:toolCalls]`,
`[friction_tools.go:frictionDigest]`, `[reports.go:activityReport]`,
`[session_usage.go:sessionUsage]`, `[calllog.go:SummarizeCalls]`.

## Interface

- Constants & Profile Types:
    - `ToolSearchSessions`, `ToolQueryRecall`, `ToolListRecall`,
      `ToolListSessions`, `ToolGetSessionOverview`, `ToolGetMessages`,
      `ToolSearchContent`, `ToolGetMemoryStatus`, `ToolGetUsageSummary`,
      `ToolGetSessionUsage`, `ToolGetToolCalls`, `ToolGetRecentEdits`,
      `ToolGetChildSessions`, `ToolCompareUsage`, `ToolGetActivityReport`,
      `ToolGetToolUsage`, `ToolGetQualitySignals`, `ToolGetTermTrends`,
      `ToolSearchDocs`, `ToolGetFrictionDigest`, `ToolListFrictionPatterns`,
      `ToolGetSessionFileReferences`, `ToolGetCompactionSummaries`
      `[server.go:ToolSearchSessions]`
    - `ToolSkills = "agentsview_skills"` `[skills.go:ToolSkills]`
    - `Profile` (`ProfileFull = "full"`, `ProfileMemory = "memory"`),
      `ParseProfile(name string) (Profile, error)` `[server.go:Profile]`,
      `[server.go:ParseProfile]`
- Server, Tool Handlers & Call Log API:
    - `ServeOptions` (`CallLogDir`, `DiscoveryDirectory`, `BackendURL`, `Service`,
      `Version`, `Now`, `Profile`, `Token`) `[server.go:ServeOptions]`
    - `ServeStdio(ctx context.Context, opts ServeOptions) error`
      `[server.go:ServeStdio]`
    - `ServeHTTP(ctx context.Context, opts ServeOptions, addr string) error`
      `[server.go:ServeHTTP]`
    - `toolset` handlers across `tools.go`, `history.go`, `friction_tools.go`
      (`frictionDigest`, `listFrictionPatterns`), `reports.go` (`toolUsage`,
      `qualitySignals`, `termTrends`, `activityReport`, `compareUsage`), and
      `session_usage.go` (`sessionUsage`) `[friction_tools.go:frictionDigest]`,
      `[friction_tools.go:listFrictionPatterns]`, `[reports.go:toolUsage]`,
      `[reports.go:qualitySignals]`, `[reports.go:termTrends]`,
      `[reports.go:activityReport]`, `[reports.go:compareUsage]`,
      `[session_usage.go:sessionUsage]`
    - `CallCount`, `CallSummary`,
      `SummarizeCalls(dir, from, to string) ([]CallSummary, error)`
      `[calllog.go:CallSummary]`, `[calllog.go:SummarizeCalls]`

## Invariants

- Profile & capability gating: `ParseProfile` accepts `""`, `"full"`, or
  `"memory"`; `ProfileMemory` registers only `agentsview_skills`,
  `get_compaction_summaries`, `get_messages`, `get_memory_status`, and
  `search_content`; `list_recall`/`query_recall`,
  `get_session_file_references`, and friction tools require
  `service.SupportsRecallQueries`, `service.SupportsFileReferences`, and
  `service.SupportsFriction` respectively `[server.go:ParseProfile]`,
  `[server.go:newServer]`, `[server.go:addFileReferencesTool]`.
- Read-only & transport security: every registered tool carries
  `ReadOnlyHint: true`, `DestructiveHint: false`, `IdempotentHint: true`;
  `newHTTPHandler` preserves SDK localhost DNS-rebinding protection; non-empty
  `opts.Token` enforces `subtle.ConstantTimeCompare` Bearer auth
  (`401 WWW-Authenticate: Bearer`); `ServeHTTP` bounds shutdown to `10s` via
  `context.WithoutCancel(ctx)` `[server.go:newServer]`,
  `[server.go:newHTTPHandler]`, `[server.go:withBearerAuth]`,
  `[server.go:ServeHTTP]`.
- Response budgets, pagination, sorting & formatting: tools fit responses within
  `responseBudget` (`12_000` bytes minus archive warning lengths) via
  `fitPrefix`/`fitText`/`fitToolCall`; `get_messages` body cursors (`v=2`) and
  `get_tool_calls` result cursors (`v=1` with SHA-256 digest) return
  `service.ErrSourceChanged` if the session or message revision mutates
  `[shape.go:responseBudget]`, `[tools.go:fitMessagePage]`,
  `[history.go:toolResultContinuation]`. `get_activity_report` sorts by
  `sessions_sort` (`"agent_minutes"` default or `"cost"`) with
  `sessions_limit` (`defaultActivitySessions = 20`,
  `maxActivitySessions = 100`) and `sessions_cursor`
  `[reports.go:activityReport]`; `get_session_usage` sorts by `breakdown_sort`
  (`"ordinal"` default or `"cost"`) with `breakdown_limit`
  (`defaultUsageBreakdownRows = 20`, `maxUsageBreakdownRows = 200`) and
  `breakdown_cursor` `[session_usage.go:sessionUsage]`; `get_quality_signals`
  caps example sessions at `defaultSignalExamples = 5` /
  `maxSignalExamples = 20`, `compare_usage` sets `IncludeOneShot: true` for
  `"model"`/`"project"` dimensions `[reports.go:qualitySignals]`,
  `[reports.go:compareUsage]`; `get_friction_digest` accepts `"markdown"`
  (default) or `"summary"`, and `list_friction_patterns` normalizes `limit`
  via `clampLimit` to `[1, maxFrictionPatternLimit=100]` (substituting
  `defaultFrictionPatternLimit=20` when `requested <= 0` or `requested > 100`)
  `[friction_tools.go:frictionDigest]`,
  `[friction_tools.go:listFrictionPatterns]`, `[shape.go:clampLimit]`.
- Session overview status & tool input invariants: `get_session_overview`
  populates `last_message_at`, `status` (`"ended"`, `"waiting_on_user"`,
  `"possibly_working"`, or `"unknown"`), and `status_guess` via
  `sessionOverview`, `replyState`, and `sessionStatus`
  `[tools.go:sessionOverview]`, `[tools.go:replyState]`,
  `[tools.go:sessionStatus]`. `compactionSummaries` inspects raw JSON
  arguments via `toolArguments` and rejects `include_automated`,
  `include_one_shot`, `include_children`, `exclude_labels`, `latest_only`, and
  `max_bytes` whenever `session_id` is present
  `[tools.go:compactionSummaries]`, `[argument_hints.go:toolArguments]`.
  `searchContent` accepts `query` as a `pattern` alias via `searchPattern`,
  rejecting differing `pattern`/`query` values or pairing either with
  `concepts` `[tools.go:searchContent]`, `[tools.go:searchPattern]`.
  `listSessions` and `usageSummary` enforce that `git_branch` requires a
  single `project` via `mcpBranchToken` (with `usageSummary` explicitly
  rejecting comma-separated `project` lists), and all 10 `agent`-filtered
  tools accept exact or comma-separated `agent` values (including
  `antigravity,antigravity-cli`, without aliasing) `[tools.go:listSessions]`,
  `[tools.go:usageSummary]`, `[tools.go:mcpBranchToken]`.
- Redaction, bounds & active exclusion: `get_tool_calls` redacts JSON string
  tokens via `secrets.Redact` up to `utf8.UTFMax*maxChars + 8192` bytes;
  `search_sessions` skips active-session exclusion when `SessionID` is set or
  `IncludeActive` is true, whereas `search_content` sets
  `IncludeActive = true` only in message-listing mode (`SessionID != ""` with
  empty `Pattern` and `Concepts`), continuing to apply `activeExclusionWindow`
  (`10m`) when `SessionID` is paired with `Pattern` or `Concepts` unless
  `IncludeActive` or `CurrentSessionID` is set; `search_docs` caps query
  length at `256` runes and splits embedded docs outside code fences
  `[history.go:redactToolInput]`, `[tools.go:searchSessions]`,
  `[tools.go:searchContent]`, `[shape.go:isActiveSince]`,
  `[docs.go:findDocs]`.
- Call logs: `recordToolCall` appends framing-newline records to
  `<dir>/<YYYY-MM-DD>.jsonl` (`0o600`), and `SummarizeCalls` skips unreadable
  lines and caps `Rejected` to the top 3 keys `[calllog.go:recordToolCall]`,
  `[calllog.go:SummarizeCalls]`.

## Side Effects

- Embedded assets & init panics: `icon.go` embeds `assets/icon.png` into
  `serverIconSource`, `skills.go` initializes `fullSkills`/`memorySkills`
  (`mustBundledSkills`), and `docs.go` loads `productdocs.Public`
  (`mustLoadDocSections`), panicking on init error `[icon.go:serverIconPNG]`,
  `[skills.go:mustBundledSkills]`, `[docs.go:mustLoadDocSections]`.
- Network, stdio & discovery: `ServeStdio` reads/writes stdio; `ServeHTTP` binds
  a TCP listener, spawns `http.Server.Serve`, prints serving address to
  `os.Stderr`, and publishes/cleans up `mcpdiscovery.Publish` records
  `[server.go:ServeStdio]`, `[server.go:ServeHTTP]`.
- Disk telemetry & stderr warning: `recordToolCall` ensures private dir
  `opts.CallLogDir` and appends daily JSONL files; `warnCallLogFailure` logs
  to `os.Stderr` once per process via `sync.Once`
  `[calllog.go:recordToolCall]`, `[calllog.go:warnCallLogFailure]`.
- Service reads, on-demand syncs & middleware mutations: tool handlers invoke
  read methods on `service.SessionService`, and `resolveSession` falls back to
  `t.svc.Sync(ctx, service.SyncInput{ID: syncID})` (via `lookupSyncID`) to
  index unindexed transcripts on demand across session lookups
  (`search_sessions`, `get_session_overview`, `get_messages`,
  `get_tool_calls`, `get_child_sessions`, `get_session_usage`,
  `get_session_file_references`, `get_compaction_summaries`, and via
  `resolveOptionalSessionID` in `list_recall` and `search_content`); `newServer`
  middleware calls `apiclient.TrackArchiveFreshness` and appends archive
  warning/argument-hint `TextContent` items to `tools/call` outputs
  `[tools.go:resolveSession]`, `[tools.go:lookupSyncID]`,
  `[tools.go:resolveOptionalSessionID]`, `[server.go:newServer]`,
  `[argument_hints.go:argumentHints]`.

## Verification

- Run: `go test -tags fts5 ./internal/mcp`
