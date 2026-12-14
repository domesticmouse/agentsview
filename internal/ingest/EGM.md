# internal/ingest

## Overview

Package `ingest` converts parser outputs (`parser.ParseResult`) into normalized
`db.*` session, message, usage, tool-call, signal, secret-finding, and friction
payloads without requiring a storage handle, and handles provider-specific
archive history reconciliation `[prepare.go:PrepareCandidate]`,
`[prepare.go:Finalize]`, `[history.go:ReconcileProviderHistory]`,
`[convert.go:ConvertSessionContext]`.

## Interface

- Preparation & Finalization:
    - `ContentOptions`, `Candidate`, `PreparedSession`
      `[prepare.go:ContentOptions]`, `[prepare.go:Candidate]`,
      `[prepare.go:PreparedSession]`
    - `PrepareCandidate`, `Finalize`, `FinalizeRows`,
      `ApplySessionMessageDerivedFieldsContext`, `MessageTokenTotalsContext`,
      `ApplySessionTokenTotalsFromMessagesContext`,
      `UsageEventTokenTotalsContext` `[prepare.go:PrepareCandidate]`,
      `[prepare.go:Finalize]`
- Provider History Reconciliation:
    - `HistoryAction` (`HistoryReplace`, `HistoryPreserve`, `HistoryMerge`),
      `PriorSession`, `HistoryResult` `[history.go:HistoryAction]`,
      `[history.go:PriorSession]`
    - `ReconcileProviderHistory(ctx, candidate, prior, options) (HistoryResult, error)`
      `[history.go:ReconcileProviderHistory]`
    - `IsClaudeFormatTranscript`, `RestoresPersistedToolResults`,
      `IsClaudeFormatAgent`, `IsOpenCodeFormatStorageAgent`,
      `OpenCodeFormatDBName`, `IsOpenCodeFormatStoragePath`,
      `IsOpenCodeFormatContainerSource`, `IsOpenCodeFormatSQLiteVirtualPath`,
      `OpenCodeLegacyArchiveLooksIncomplete`,
      `OpenCodeUsageOnlyArchiveLooksIncomplete`
      `[history_opencode.go:IsClaudeFormatTranscript]`
    - `reconcileOpenClawSQLiteArchive`, `openClawSQLiteArchiveLooksIncomplete`,
      `ApplyBlockedResultCategories(messages []db.Message, blocked map[string]bool) ([]db.Message, bool)`,
      `BlockedCategorySet(cats []string) map[string]bool`,
      `BlockedResultFilter(categories []string) func([]db.Message) []db.Message`
      `[history_openclaw.go:reconcileOpenClawSQLiteArchive]`,
      `[history_openclaw.go:openClawSQLiteArchiveLooksIncomplete]`,
      `[history_openclaw.go:ApplyBlockedResultCategories]`,
      `[history_openclaw.go:BlockedCategorySet]`,
      `[history_openclaw.go:BlockedResultFilter]`
    - `ReconcileVisualStudioCopilotArchive`,
      `VisualStudioCopilotMessageLooksIncomplete`,
      `VisualStudioCopilotMessageHasArchiveUpdate`
      `[history_vscopilot.go:ReconcileVisualStudioCopilotArchive]`
    - `CodexCloudPrior`,
      `CodexCloudKeepReason(messages int, prior CodexCloudPrior) string`,
      `CarryCodexCloudUsage(prepared *PreparedSession, prior CodexCloudPrior) bool`
      `[codex_cloud_history.go:CodexCloudKeepReason]`,
      `[codex_cloud_history.go:CarryCodexCloudUsage]`
- Conversion, Tool Results, Signals & Friction:
    - `ConvertSessionContext`, `ConvertMessagesContext`,
      `ConvertUsageEventsContext`, `ConvertSessionTotal`, `ConvertPlanUsage`,
      `ConvertToolCallsContext`, `ConvertToolResultEventsContext`,
      `ConvertToolResultsContext`, `NextParsedOrdinal`, `LastParsedSourceUUID`
      `[convert.go:ConvertSessionContext]`
    - `PairAndFilterContext`, `PairToolResultsContext`,
      `PairToolResultEventSummariesContext`, `SummarizeToolResultEventsContext`
      `[tool_results.go:PairAndFilterContext]`
    - `ToolResultContentUnknown(call db.ToolCall) bool`
      `[tool_sequence_evidence.go:ToolResultContentUnknown]`
    - `SecretScanBytes`, `ComputeSignalsAndSecrets`,
      `ComputeSignalsAndSecretsWithContentFailures`,
      `ComputeSignalsFromMessages`,
      `ComputeSignalsFromMessagesWithContentFailures`,
      `PatchToolCallRowsWithContentFailures`, `ComputeSignalsFromToolRows`,
      `CacheContentFailures`, `ComputeToolObservations`,
      `RefreshSignalRecencyAt`, `ExtractToolCallRows`, `ComputeFinalStreak`,
      `ScanSecretsFromMessages`, `ExtractHeuristicMessages`,
      `ExtractContextTokens`, `ExtractCompactBoundaryOrdinals`,
      `ExtractMostCommonModel`, `ExtractLastMessageRole`
      `[signals.go:ComputeSignalsAndSecrets]`
    - `FrictionOptions`, `ComputeSessionFriction`, `RefreshFriction`,
      `FrictionRawInput`, `FrictionIsSubAgent`
      `[friction.go:ComputeSessionFriction]`, `[friction.go:RefreshFriction]`

## Invariants

- Context cancellation: `*Context` functions, `ReconcileProviderHistory`,
  `PrepareCandidate`, `Finalize`, `FinalizeRows`, and `tool_results.go` loops
  abort immediately on `ctx.Err()` `[prepare.go:PrepareCandidate]`,
  `[history.go:ReconcileProviderHistory]`,
  `[tool_results.go:PairAndFilterContext]`.
- Prior isolation & restoration: `ReconcileProviderHistory` copies `*prior`
  before calling `LoadMessages` and enforces 1-to-1
  `(toolUseID, source, timestamp)` identity uniqueness when restoring
  persisted tool results `[history.go:ReconcileProviderHistory]`,
  `[history.go:reconcileClaudePersistedToolResults]`. When
  `HasOpenClawStrippedNavigation` is set, `reconcileOpenClawSQLiteArchive`
  projects `prior.Messages` under active `BlockedResultCategories`,
  `ToolResultImages`, and `ArchiveContent` policies via
  `openClawSQLiteArchiveLooksIncomplete`, returning `HistoryPreserve` when an
  incomplete parsed run needs no projection change or `HistoryMerge`
  (recomputing derived fields and token totals) when blocked categories or
  tool-result images changed
  `[history_openclaw.go:reconcileOpenClawSQLiteArchive]`,
  `[history_openclaw.go:openClawSQLiteArchiveLooksIncomplete]`.
- Finalize vs FinalizeRows: `Finalize` derives signals/secrets (clearing
  `ToolObservations` when `ArchiveContent.OmitsToolContent()`) and repairs
  post-sanitization token totals; `FinalizeRows` skips signal/secret
  derivation `[prepare.go:Finalize]`, `[prepare.go:FinalizeRows]`.
- Tool result pairing: `PairAndFilterContext` pairs results, builds canonical
  multi-agent summaries, clears content for `blocked` categories, and drops
  empty user tool-result carrier messages without renumbering ordinals
  `[tool_results.go:PairAndFilterContext]`.
- Friction & secrets: `ComputeSessionFriction` recovers panics, truncates
  `KindError` text, and skips sessions failing `db.FrictionInputFits`;
  `ScanSecretsFromMessages` counts only `secrets.ConfidenceDefinite` toward
  `definiteCount` `[friction.go:ComputeSessionFriction]`,
  `[signals.go:ScanSecretsFromMessages]`.
- Parallel execution threshold: `forEachLarge` spawns
  `min(runtime.GOMAXPROCS(0), n)` workers only when total bytes `>= 1 << 20`
  (`parallelMinBytes`) `[parallel.go:forEachLarge]`.

## Side Effects

- No database, disk, network, process, or CGo side effects exist in this package
  `[prepare.go:Finalize]`.
- Caller loader & struct mutations: `ReconcileProviderHistory` invokes
  `prior.LoadMessages(ctx)` and updates `candidate` fields; `Finalize`,
  `Convert*`, `Pair*`, `PatchToolCallRowsWithContentFailures`,
  `CacheContentFailures`, `CarryCodexCloudUsage`, and `RefreshFriction` mutate
  passed structs/slices `[history.go:loadMessages]`,
  `[codex_cloud_history.go:CarryCodexCloudUsage]`,
  `[friction.go:RefreshFriction]`.
- Concurrency, globals & clock: `forEachLarge` and `withSecretScan` spawn
  goroutines (`sync.WaitGroup.Go`); `ScanSecretsFromMessages` atomically
  increments `secretScanBytes` (`atomic.Int64`); `ComputeSignalsFromToolRows`
  reads `time.Now()`; `RefreshFriction` calls `log.Printf` on error
  `[parallel.go:forEachLarge]`, `[signals.go:ScanSecretsFromMessages]`,
  `[signals.go:ComputeSignalsFromToolRows]`, `[friction.go:RefreshFriction]`.

## Verification

- Run: `go test -tags fts5 ./internal/ingest`
