# service

## Overview

Defines the transport-neutral `SessionService` interface, domain DTOs,
API-version gates, sentinel errors, and direct backend (`NewDirectBackend`,
`NewReadOnlyBackend`) powering the HTTP server, CLI, and MCP tools for session
reads, search, analytics, usage/rollup accounting, recall queries, secret
scanning/reveal, compaction summaries, friction reads, and file references.

## Interface

- Core Service, Direct Backend & T3 Code (`service.go`, `direct.go`,
  `t3code.go`, `t3_delegations.go`): `SessionService`,
  `RecallQueryCapability`, `ExportFiles`, `SupportsRecallQueries`,
  `SessionIDsRequireCSVEncoding`, `ValidateUsageRefresh`, `NewDirectBackend`,
  `NewReadOnlyBackend`, `DirectBackendOption`, `WithoutUnindexedSync`,
  `WithModelGroups`, `WithT3Code`, `ReplayT3Delegations`,
  `RedactMessageSecrets`, sentinel errors (`ErrSearchUnavailable`,
  `ErrAroundMutuallyExclusive`, `ErrBeforeAfterRequireAround`,
  `ErrSemanticUnavailable`, `ErrSourceChanged`,
  `ErrRevisionBoundReadUnavailable`, `ErrInvalidUsageRefresh`), API
  version/header constants (`CompactionAPIVersion`,
  `SessionAnnotationsAPIVersion`, `SessionModelFilterAPIVersion`,
  `UsageBranchBreakdownsAPIVersion`, `RecallTimeBoundsAPIVersion`,
  `RawSessionLookupAPIVersion`, `CommitOriginAPIVersion`,
  `LauncherStartAPIVersion`, `ToolSearchFilterAPIVersion`,
  `SemanticSearchIntentHeader`, `SemanticSearchIntentValue`,
  `SessionRefreshNotStartedCode`, `SessionNotFoundCode`), and DTOs
  (`SessionDetail`, `SessionList`, `ListFilter`, `MessageFilter`,
  `MessageList`, `ToolCall`, `ToolCallList`, `RecentEditsFilter`, `SyncInput`,
  `Event`, `SearchRequest`, `SessionSearchResult`, `ContentSearchRequest`,
  `ContentSearchResult`, `RecallFilter`, `RecallList`, `RecallQuery`,
  `RecallQueryResult`, `RecallQuerySummary`, `RecallContextMeta`,
  `SecretScanInput`, `SecretScanProgress`, `SecretScanSummary`,
  `SecretListFilter`, `SecretFindingList`) `[service.go:SessionService]`,
  `[service.go:SessionDetail]`, `[service.go:SessionModelFilterAPIVersion]`,
  `[service.go:UsageBranchBreakdownsAPIVersion]`,
  `[service.go:SessionNotFoundCode]`, `[direct.go:NewDirectBackend]`,
  `[direct.go:NewReadOnlyBackend]`, `[direct.go:WithoutUnindexedSync]`,
  `[direct.go:RedactMessageSecrets]`, `[t3code.go:WithT3Code]`,
  `[t3_delegations.go:ReplayT3Delegations]`.
- Search Concepts & Hints (`search_concepts.go`, `search_hints.go`):
  `NormalizeContentSearchRequest`, `MaxListSessionIDs`,
  `ContentSearchContext`, `ContentSearchFollowupContext`, `ContentSearchHint`,
  `SearchContentHints` `[search_concepts.go:NormalizeContentSearchRequest]`,
  `[search_hints.go:ContentSearchContext]`,
  `[search_hints.go:SearchContentHints]`.
- Usage, Model Groups & Subagent Rollups (`usage.go`, `model_groups.go`,
  `session_usage.go`, `session_usage_rollup.go`,
  `session_usage_subagents.go`): `UsageRequest`, `UsageInputError`,
  `UsageSummaryResult`, `UsagePairwiseComparisonRequest`,
  `UsagePairwiseComparisonResponse`, `ResolveUsageProjectKeys`,
  `BuildUsageFilter`, `UnsupportedUsageKindForAgentFilter`,
  `BuildUsagePairwiseComparisonResult`, `ModelGroups`, `NewModelGroups`,
  `SessionUsageRequest`, `SessionUsageReport`, `NewSessionUsageReport`,
  `LoadSessionUsage`, `SessionUsageModel`, `SessionUsageRollup`,
  `GetSessionUsageRollup`, `DelegatedUsageSessions`,
  `SessionUsageWithSubagents`, `SessionUsageWithRequiredSubagents`,
  `SessionUsageTokenTotals` `[usage.go:ResolveUsageProjectKeys]`,
  `[usage.go:BuildUsageFilter]`, `[model_groups.go:ModelGroups]`,
  `[session_usage.go:LoadSessionUsage]`,
  `[session_usage_rollup.go:GetSessionUsageRollup]`,
  `[session_usage_subagents.go:SessionUsageWithSubagents]`,
  `[session_usage_subagents.go:SessionUsageWithRequiredSubagents]`.
- Recall Querying, Chunking & Pagination (`recall.go`,
  `recall_extraction_chunks.go`, `recall_pagination.go`):
  `RecallMissReasonNoResults`, `RecallMissReasonContextEmpty`,
  `NormalizeRecallQuerySurface`, `QueryRecallStore`,
  `NormalizeRecallContextMaxBytes`, `ValidateRecallEntryLimit`,
  `BuildRecallContext`, `BuildRecallQuerySummary`,
  `BuildRecallContextSummary`, `RecallContextResults`,
  `ValidateRecallContextEntries`, `RecallContextMetaFromBlock`,
  `RecallExtractionChunkOptions`, `RecallExtractionChunk`,
  `RecallExtractionChunkMessage`, `BuildRecallExtractionChunks`,
  `RecallListCursorRecency`, `RecallListCursorRanked`, `RecallListCursor`,
  `ErrStaleRecallPagination`, `ValidateRecallListQuery`,
  `RecallQueryRevisionProvider`, `ListRecentRecallEntriesPage`,
  `RecallListFilterHash`, `EncodeRecallListCursor`, `DecodeRecallListCursor`
  `[recall.go:QueryRecallStore]`,
  `[recall_extraction_chunks.go:BuildRecallExtractionChunks]`,
  `[recall_pagination.go:ListRecentRecallEntriesPage]`.
- Analytics, Trends, Annotations, Diagnostics, Friction & Stats (`analytics.go`,
  `term_trends.go`, `annotations.go`, `diagnostics.go`, `friction.go`,
  `friction_direct.go`, `stats_types.go`): `AnalyticsRequest`,
  `SignalSessionsRequest`, `ActivityReportRequest`, `AnalyticsInputError`,
  `BuildAnalyticsFilter`, `BuildActivityReportSelection`, `TermTrendsRequest`,
  `BuildTermTrendsQuery`, `SessionAnnotator`, `WithLauncherStart`,
  `LauncherStart`, `DiagnosticAppender`, `FrictionCapability`,
  `FrictionService`, `SupportsFriction`, `ErrFrictionDigestNotFound`,
  `FrictionDigestView`, `FrictionDigestListItem`, `FrictionFindingFilter`,
  `FrictionFindingView`, `FrictionFindingPage`, `FrictionPatternFilter`,
  `FrictionPatternView`, `FrictionFilingView`, `FrictionIssueView`,
  `FrictionPatternPage`, `StatsFilter`, `SessionStats`
  `[analytics.go:BuildAnalyticsFilter]`,
  `[analytics.go:BuildActivityReportSelection]`,
  `[term_trends.go:BuildTermTrendsQuery]`,
  `[annotations.go:SessionAnnotator]`, `[diagnostics.go:DiagnosticAppender]`,
  `[friction.go:FrictionService]`, `[stats_types.go:StatsFilter]`.
- Compaction, File References, Memory Status, Machine Labels & Launcher
  (`compaction_summaries.go`, `file_references.go`, `memory_status.go`,
  `machine_labels.go`, `pending_launcher.go`):
  `DefaultCompactionSessionLimit`, `MaxCompactionSessionLimit`,
  `CompactionSummariesRequest` (with `IncludeAutomated`, `IncludeOneShot`,
  `IncludeChildren`, `ExcludeLabels`, `LatestOnly`, `MaxBytes`, and
  `Validate`), `CompactionSummary`, `CompactionSummariesResult` (with
  `Truncated`, `OmittedSessions`), `CompactionAmbiguity`,
  `CompactionSummaries`, `ErrSessionNotFound`, `ErrRawLookupUnsupported`,
  `ErrRawLookupAmbiguousEmpty`, `FileReferenceOccurrence`,
  `FileReferencesResult`, `FileReferencesProvider`, `FileReferences`,
  `SupportsFileReferences`, `WithDocbank`, `WithConfiguredDocbank`,
  `MemoryReadinessState` (`MemoryReady`, `MemoryPartial`, `MemoryUnavailable`,
  `MemoryUnknown`), `MemoryStatus`, `MemoryCoverage`, `MemoryStatusProvider`,
  `NormalizeMemoryCoverage`, `GetMemoryStatus`, `UnsupportedMemoryStatus`,
  `MachineLabelCatalog`, `MachineLabelProvider`, `MachineLabels`,
  `PendingLauncherLifetime`, `PendingLauncherDir`, `PendingLauncherPath`,
  `PendingLauncherEditPath`, `PendingLauncherEditedSince`
  `[compaction_summaries.go:CompactionSummaries]`,
  `[compaction_summaries.go:CompactionSummariesRequest]`,
  `[compaction_summaries.go:CompactionSummariesResult]`,
  `[file_references.go:FileReferences]`, `[memory_status.go:GetMemoryStatus]`,
  `[machine_labels.go:MachineLabels]`,
  `[pending_launcher.go:PendingLauncherEditedSince]`.

## Invariants

- Read-only backends (`NewReadOnlyBackend`, `b.local == nil` /
  `b.engine == nil`) reject `Sync`, `Stats`, `ImportRecallEntries`,
  `ScanSecrets`, `UpdateSessionLabels`, `SetSessionParent`, and
  `AppendDiagnostic` with `db.ErrReadOnly` `[direct.go:NewReadOnlyBackend]`,
  `[annotations.go:SessionAnnotator]`, `[diagnostics.go:DiagnosticAppender]`.
- Session/message reads enforce strict bounds and consistency: `List` clamps
  `Limit` to `db.MaxSessionLimit`; `Messages` rejects `Around` with
  `From`/`Direction`/`CompactBoundaryOnly` (`ErrAroundMutuallyExclusive`),
  requires `Around` for `Before`/`After` (`ErrBeforeAfterRequireAround`), caps
  around spans at `db.MaxMessageLimit`, and fails with `ErrSourceChanged` or
  `ErrRevisionBoundReadUnavailable` on revision/evidence-source mismatch;
  `FindSessionIDsByRawSuffix` returns `db.ErrSessionTrashed` for exact trashed
  IDs and falls back to `t3code.NativeSession` when `WithT3Code` is set;
  `Sync` by ID falls back to `syncUnindexed` via `engine.FindSourceFile`
  unless `WithoutUnindexedSync` is set `[direct.go:NewDirectBackend]`,
  `[direct.go:FindSessionIDsByRawSuffix]`, `[direct.go:syncUnindexed]`,
  `[direct.go:WithoutUnindexedSync]`, `[t3code.go:WithT3Code]`,
  `[service.go:ErrAroundMutuallyExclusive]`, `[service.go:ErrSourceChanged]`.
- Search validates dates, timezones, and context windows (`0..10`), requires
  2..5 unique non-blank concepts with `Limit` in `[0, 50]`
  (`maxConceptSearchLimit`) and without `Pattern` or `Cursor != 0` in concept
  mode, rejects `FailedOnly` or `Tool` in concept mode in `SearchContent`,
  falls back from `"hybrid"` to `"hybrid_keyword"` only when
  `KeywordFallback && errors.Is(err, db.ErrSemanticUnavailable)`, redacts
  secrets via `RedactMessageSecrets` unless `Reveal` is set, and restricts
  `SearchContentHints` to empty first pages with cycle-safe parent traversal
  `[direct.go:RedactMessageSecrets]`, `[direct.go:SearchContent]`,
  `[search_concepts.go:NormalizeContentSearchRequest]`,
  `[search_hints.go:SearchContentHints]`.
- Secret reveal (`ListSecrets` with `Reveal: true`) verifies byte offsets
  against `secrets.Verify` on live source text and returns
  `"source changed; cannot reveal"` on mismatch; `FileReferences` caps
  deduplicated digests at 50 with 5s phase timeouts and `<= 4` workers
  `[direct.go:NewDirectBackend]`, `[file_references.go:FileReferences]`.
- Usage & subagent rollups validate project keys
  (`UsageErrorCodeUnknownProjectKey`), dates, and pairwise dimensions
  (`"model"`/`"project"`), keep per-session/ratio fields `nil` on zero
  denominators, walk delegated descendants via cycle-safe BFS (excluding
  root-level forks), and require full token/cost coverage when
  `SessionUsageWithRequiredSubagents` is used
  `[usage.go:ResolveUsageProjectKeys]`,
  `[usage.go:BuildUsagePairwiseComparisonResult]`,
  `[session_usage_rollup.go:DelegatedUsageSessions]`,
  `[session_usage_subagents.go:SessionUsageWithRequiredSubagents]`.
- Recall queries/pagination validate surfaces (`query`, `brief`, `calibration`),
  non-negative limits, `ContextMaxBytes` (default `4000`), strict cursor JSON
  with `FilterHash` match, and revision stability (`ErrStaleRecallPagination`)
  for time-bounded recency lists `[recall.go:QueryRecallStore]`,
  `[recall_pagination.go:ListRecentRecallEntriesPage]`,
  `[recall_pagination.go:DecodeRecallListCursor]`.
- Compaction summaries require `SessionID` XOR `ActiveSince`, reject
  `Cursor`/`IncludeAutomated`/`IncludeOneShot`/`IncludeChildren`/`ExcludeLabels`/`LatestOnly`/`MaxBytes`
  when `SessionID` is set (`CompactionSummariesRequest.Validate`), exclude
  `AgentRooCode`/`AgentKiloLegacy` and `ExcludeLabels` matches, invoke
  optional `CheckCompactionSummaries` capability checks, and enforce
  `MaxBytes` byte-budget truncation while retaining at least the first session
  with summaries; `SetSessionParent` refuses to overwrite newer launcher
  `.edit` timestamps; `FrictionDigest` and `FrictionDigests` validate
  `YYYY-MM-DD` dates (with `FrictionDigests` rejecting `from > to`), while
  `FrictionFindings` and `FrictionPatterns` validate dates, supported friction
  kinds, and limits in `[0, db.MaxFrictionListLimit]` via
  `validateFrictionFilter` `[compaction_summaries.go:CompactionSummaries]`,
  `[compaction_summaries.go:CompactionSummariesRequest]`,
  `[pending_launcher.go:PendingLauncherEditedSince]`,
  `[friction.go:FrictionService]`,
  `[friction_direct.go:validateFrictionFilter]`.

## Side Effects

- Executes read-only and read/write `db.Store`/`*db.DB` queries, raw SQLite
  queries (`resolveSessionIDByPath`), `GetMessagesWindow` enrichment, recall
  query-event logging (`RecordRecallQueryEvent`), recall JSONL imports,
  session label/parent mutations, and diagnostic appends
  `[direct.go:NewDirectBackend]`, `[recall.go:QueryRecallStore]`,
  `[annotations.go:SessionAnnotator]`, `[diagnostics.go:DiagnosticAppender]`.
- Invokes `*sync.Engine` (`Sync`, `ScanSecrets`, `WriteSessionParent`), reads
  machine-local Cursor attribution DBs in `Stats`, and reads T3 state
  (`t3code.NativeSession`, `parser.ReadT3Delegations`) and writes launched-run
  parent links via `SaveLaunchedRuns` in `ReplayT3Delegations`
  `[direct.go:NewDirectBackend]`, `[direct.go:FindSessionIDsByRawSuffix]`,
  `[annotations.go:SessionAnnotator]`,
  `[t3_delegations.go:ReplayT3Delegations]`.
- Performs external Docbank lookups (`b.docbank.Lookup`), reads/writes `.edit`
  timestamp files under `pending-launcher-links/`, acquires `memoryStatusMu`,
  reads `crypto/rand.Text()` and `time.Now()`, and spawns bounded `errgroup` /
  `WaitGroup` goroutines and `time.NewTicker` watch streams
  `[file_references.go:FileReferences]`,
  `[pending_launcher.go:PendingLauncherEditedSince]`,
  `[direct.go:NewDirectBackend]`,
  `[session_usage_rollup.go:GetSessionUsageRollup]`.

## Verification

- Run: `go test -tags fts5 ./internal/service`
