# internal/parser

## Overview

`internal/parser` is the session discovery, fingerprinting, parsing, and
provider-abstraction layer for AgentsView. Across 272 non-test Go source files,
it defines the canonical normalized transcript data model (`ParsedSession`,
`ParsedMessage`, `ParsedToolCall`, `ParsedToolResult`, `ParsedToolResultEvent`,
`ParsedUsageEvent`, `ParsedSessionTotal`, `ParsedPlanUsage`, `ParseResult`), the
84-entry `Registry` of `AgentDef` definitions (`AgentClaude` through
`AgentMuse`, with `AgentFreebuff` aliasing `AgentCodebuff`), the `Provider` and
`ProviderFactory` facades, reusable source-set abstractions (`JSONLSourceSet`,
`DirectoryJSONLSourceSet`, `singleFileSourceSet`,
`multiSessionContainerSourceSet`, `dbBackedProvider`, `DefaultS3Provider`), and
per-agent parsers spanning local JSONL/JSON/Markdown transcripts, SQLite stores,
encrypted/protobuf IDE databases, S3 raw archives, and account-hosted web
exports.

## Interface

Subdirectories: None.

### Core Types, Normalization, and Usage Accounting

- `[types.go:Registry]` / `[types.go:AgentDef]` / `[types.go:UsageCapabilities]`
  / `[types.go:AgentType]`: Ordered 84-agent definition registry
  (`AgentClaude` at index 0 through `AgentMuse` at index 83, with
  `AgentFreebuffDesktop` at index 81 followed by `AgentCrush` and `AgentMuse`,
  plus the `AgentFreebuff` constant aliasing `AgentCodebuff` outside
  `Registry` across 85 declared `AgentType` constants) and lookups
  `[types.go:AgentByType]`, `[types.go:AgentByPrefix]`,
  `[types.go:AgentType.HasConversationContext]`,
  `[types.go:SessionIDCandidates]`, `[types.go:CheckScanRootKind]`,
  `[types.go:RemoteSyncExcludedAgent]`,
  `[types.go:AgentDef.RemoteHostSyncBlocked]`,
  `[types.go:AgentHasPostAnswerToolWork]`,
  `[types.go:AgentNameLacksPerMessageTokenData]`,
  `[types.go:AgentNameUsesAICredits]`,
  `[types.go:AgentFilterLacksPerMessageTokenData]`,
  `[types.go:AgentIsCopilot]`, `[types.go:AgentNameIsCopilot]`,
  `[types.go:AgentFilterIsCopilot]`, `[types.go:StripHostPrefix]`,
  `[types.go:ProviderStoredAgents]`, `[types.go:AltSessionID]`,
  `[types.go:BaseSessionID]`.
- `[types.go:ParseResult]` / `[types.go:ParsedSession]` /
  `[types.go:ParsedMessage]` / `[types.go:FileInfo]`: Normalized transcript
  output types (`ParsedSession.SourceRootPath`,
  `ParsedSession.SourceRepositoryPath`, `ParsedSession.ForkedFromSessionID`,
  `ParsedMessage.PriorContent`, `ParseResult.ChatGPTOmittedReplies`),
  role/relationship/fidelity/kind enums (`RoleUser`, `RoleAssistant`,
  `RoleSystem`, `RoleTool`, `SourceSubtypeToolResult`,
  `SourceSubtypeAcceptedPlan`, `RelationshipType` (`RelNone`,
  `RelContinuation`, `RelSubagent`, `RelFork`), `TranscriptFidelityFull`,
  `TranscriptFidelitySummary`, `SessionKindNonInteractive`,
  `SessionKindRoborev`, `SessionKindMuseBackground`, `SubagentScopeUnknown`,
  `SubagentScopeIncluded`, `SubagentScopeExcluded`), harness-delivery
  classifier (`[harness_message.go:SourceSubtypeHarnessMessage]`,
  `[harness_message.go:isHarnessMessage]`), tool structures (`ParsedToolCall`,
  `ParsedToolCallPosition`, `ParsedToolCallUpdate`, `ParsedToolResult`,
  `ParsedToolResultEvent`, `DecodedToolResultContent`), Codex replay types
  (`CodexForkInfo`, `CodexMessageOrigin`), and usage/token helpers
  (`ParsedMessageTokenUsageUpdate`, `ParsedCaptureCoverage`,
  `ParsedSessionTotal`, `ParsedSessionTotalModel`, `ParsedPlanUsage`,
  `ParsedPlanUsageGroup`, `ParsedUsageEvent`, `UsageEventTokenAggregate`,
  `UsageEventTokenAggregateContext`, `InferTokenPresence`,
  `ParsedMessage.TokenPresence`, `ParsedSession.AggregateTokenPresence`,
  `ParsedSession.TokenCoverage`, `ParsedSession.TokenCoverageContext`,
  `TokenPresenceKnown`, `RestoreTokenPresenceKnown`,
  `AggregateTokenPresenceKnown`, `RestoreAggregateTokenPresenceKnown`,
  `PromoteParentlessWorker`, `InferRelationshipTypes`).
- `[recorded_cost.go:ParsedMessage.SetRecordedCost]` /
  `[recorded_cost.go:ParsedMessage.RecordedCost]`: Encodes and decodes
  non-negative `money.Money` microdollar costs inside `TokenUsage`.
- `[content.go:ExtractTextContent]` / `[content.go:DecodeContent]` /
  `[content.go:ResolveFilePathFromJSON]` / `[content.go:ToolUseRendering]` /
  `[content.go:RedactedToolUseRendering]` /
  `[content.go:ToolUseRenderingPair]` /
  `[content.go:ToolUseRenderingCandidates]` /
  `[content.go:RedactToolUseRendering]`: Block-array content flattening, image
  data-URL extraction, and redacted/full tool-use rendering.
- `[generated_image.go:generatedImageCallName]` /
  `[generated_image.go:generatedImageResult]` /
  `[generated_image.go:jsonWithoutField]`: Strict base64 decoding, MIME
  sniffing, and deterministic `input_image` data-URL serialization for
  `image_generation` results.
- `[jsonraw.go:forEachObjectMember]` / `[jsonraw.go:objectMemberRaw]` /
  `[jsonraw.go:decodeJSONString]`: Low-allocation JSON object scanning and
  `gjson`-compatible string/surrogate decoding.
- `[timestamp.go:timestampLayouts]` / `[timestamp.go:parseTimestamp]` /
  `[timestamp.go:logParseError]`: Multi-layout UTC timestamp parser and
  truncated error logging.
- `[content_read_meter.go:ContentReadMeter]` /
  `[content_read_meter.go:WithContentReadMeter]`: Thread-safe atomic
  read-count and byte-count meter propagated through `context.Context`.
- `[taxonomy.go:NormalizeToolCategory]`: Maps agent-specific tool names into
  canonical categories (`Read`, `Edit`, `Write`, `Bash`, `Grep`, `Glob`,
  `Task`, `Tool`, `Other`).
- `[termination.go:TerminationStatus]` / `[termination.go:Classify]` /
  `[termination.go:TerminationComplete]`: Classifies session endings
  (`TerminationAwaitingUser`, `TerminationClean`,
  `TerminationToolCallPending`, `TerminationTruncated`).
- `[tools.go:_]`: `//go:build tools` blank import retaining
  `github.com/dmarkham/enumer` for enum generation.

### Provider Facade, Capabilities, and Source Sets

- `[provider.go:Provider]` / `[provider.go:ProviderFactory]` /
  `[provider.go:ProviderConfig]` / `[provider.go:ProviderBase]`: Core provider
  contracts (`ProviderConfig.StoredPathResolver`,
  `ParseRequest.StoredPathResolver`,
  `ParseOutcome.EmptyPlaceholderSessionIDs`), factory registry dispatch
  (`ProviderFactories`, `ProviderFactoryByType`, `NewProvider`,
  `SharesSessionIDs`, `OwnsAppStore`), capability-gated resolvers
  (`WatchRootPlanner`, `ResolveWatchRoots`, `ActivityHintProvider`,
  `ResolveActivityHintProvider`, `ChangedPathRelevanceProvider`,
  `ResolveChangedPathRelevance`, `StoredMemberFreshnessContainerResolver`,
  `ResolveStoredMemberFreshnessContainer`, `StoredFingerprintProvider`,
  `StoredFingerprintLookup`, `ParseSourceSizer`,
  `ReconciliationSourceResolver`, `ReconciliationSourceStateResolver`,
  `ReconciliationSourceStateProvider`, `ReconciliationSourceRanker`,
  `ReconciliationMemberIdentityResolver`,
  `ReconciliationAggregateMemberResolver`, `PersistentArchiveSourceResolver`,
  `StoredSourceHintScopeProvider`, `MultiFileStatHasher`),
  source/parse/incremental contracts (`SourceRef`, `SourceFingerprint`,
  `SourceCwdState`, `SourceCwdResolution`, `WatchPlan`, `WatchRoot`,
  `ActivityHintSource`, `ActivityHint`, `ChangedPathRelevance`,
  `ChangedPathRequest`, `StoredMemberFreshness`, `StoredMemberFreshnessPager`,
  `FindSourceRequest`, `ParseRequest`, `ParseOutcome`, `ParseResultOutcome`,
  `SourceError`, `DataVersionState`, `SkipReason`, `IncrementalRequest`,
  `IncrementalOutcome`, `IncrementalStatus`), reconciliation planning
  (`ReconciliationScopeRequest`, `ReconciliationScope`,
  `ReconciliationScopePlan`, `ReconciliationSourceRank`,
  `ReconciliationSourceState`, `StoredSourceHintScope`,
  `ValidateReconciliationScopeRoots`), and error helpers
  (`ErrUnsupportedProviderFeature`, `UnsupportedProviderFeatureError`,
  `ErrUseDefaultParseSourceSize`, `ErrIncrementalNeedsFullParse`,
  `ErrIncrementalPrefixNotReserved`, `FullParseReason`,
  `IncrementalFullParse`, `ProviderFeature*`).
- `[capabilities.go:Capabilities]` / `[capabilities.go:SourceCapabilities]` /
  `[capabilities.go:ContentCapabilities]` /
  `[capabilities.go:ProviderSyncSemantics]` /
  `[capabilities.go:CapabilitySupport]` /
  `[capabilities.go:UnchangedResultPolicy]` /
  `[capabilitysupport_enumer.go:CapabilitySupportString]` /
  `[provider_capabilities.go:jsonlFileProviderSourceCapabilities]` /
  `[provider_capabilities.go:withWatchRootPlanningCapability]` /
  `[provider_capabilities.go:withPollMetadataScan]`: Declarative capability
  matrix (`ProviderSyncSemantics.SkipCacheFreshWithoutStoredRow`), shared
  JSONL source capability presets, and enumer JSON/text marshaling
  (`CapabilitySupportValues`, `CapabilitySupportStrings`,
  `CapabilitySupport.String`, `CapabilitySupport.IsACapabilitySupport`).
- `[provider_lookup.go:ProviderFindRequestWithRawSessionID]` /
  `[provider_lookup.go:ProviderNormalizeRawSessionID]` /
  `[provider_lookup.go:ProviderRawSessionIDFromFull]` /
  `[provider_paths.go:ResolveProviderRoot]` /
  `[provider_paths.go:ConfigureProviderFactory]` /
  `[provider_migration.go:ProviderMigrationMode]`: ID prefix/host-prefix
  lookup normalization, root/metadata-dir binding, and migration parity
  validation (`ProviderMigrationProviderAuthoritative`,
  `ProviderMigrationImportOnly`, `ProviderMigrationModes`,
  `ValidateProviderMigrationModes`, `IsAccountHostedAgent`).
- `[raw_capture.go:RawCaptureProvider]` /
  `[raw_capture.go:ResolveRawCapturePlan]`: Physical archive capture contracts
  (`RawCaptureSourceProvider`, `RawSnapshotSessionProvider`,
  `StreamingRawCaptureSourceProvider`, `RawCaptureCapabilities`,
  `RawCapturePlan`, `RawCaptureEntry`, `RawCaptureDiscovery`,
  `RawCaptureShape*`, `RawCaptureAppend*`, `RawCaptureSnapshot*`,
  `RawCaptureMaxEntries`, `ErrInvalidRawCapturePlan`,
  `ProviderFeatureRawCapture`, `ProviderFeatureRawSnapshotSessions`,
  `ResolveRawSnapshotSessions`, `WithRawCaptureDiscoveryProgress`,
  `ReportRawCaptureDiscoveryProgress`, `StreamRawCaptureSources`,
  `DiscoverRawCaptureSources`, `OnlyRawCaptureOmissions`,
  `RawCaptureSourcesForChangedPath`, `RawCapturePathWithin`).
- `[source_set.go:SourceSet]` / `[source_set.go:SourceSetProvider]` /
  `[source_set.go:SourceSetFactory]` / `[source_set.go:NewSourceSetFactory]` /
  `[source_set.go:MaterializedFileSource]` / `[source_set.go:ParseEach]`:
  Generic `SourceSet`-to-`Provider` adapter and capability downgrading
  factory.
- `[jsonl_source_set.go:JSONLSourceSet]` /
  `[jsonl_source_set_options.go:JSONLOption]` /
  `[jsonl_scoped_discovery.go:JSONLSourceSet.DiscoverScopesEach]` /
  `[directory_jsonl_source_set.go:DirectoryJSONLSourceSet]`: Functional-option
  source sets (`JSONLSource`, `JSONLSourceSetOptions`,
  `JSONLDiscoveryPreparation`, `NewJSONLSourceSet`, `With*` options,
  `NewDirectoryJSONLSourceSet`, `IsDirectoryJSONLPath`,
  `DirectoryJSONLProjectFromPath`).
- `[single_file_source_set.go:NewSingleFileSourceSet]` /
  `[single_file_source_set.go:NewSingleFileProviderFactory]` /
  `[multi_session_container.go:NewMultiSessionContainerSourceSet]` /
  `[multi_session_container.go:NewMultiSessionProviderFactory]` /
  `[sibling_metadata_source_set.go:siblingMetadataFileInfo]` /
  `[sibling_metadata_source_set.go:siblingMetadataFileInfoStrict]` /
  `[sibling_metadata_source_set.go:addSiblingMetadataFingerprintPart]` /
  `[sibling_metadata_source_set.go:addSiblingMetadataDirectoryFingerprintPart]`:
  Single-file, multi-session virtual container, and sibling-metadata
  fingerprinting helpers (`SingleFileOption`, `WithFile*`,
  `WithAlwaysCompleteResultSet`, `MultiSessionOption`, `With*`,
  `SQLiteContainerPathForEvent`).
- `[instance_container.go:InstanceContainerSpec]`: Multi-instance root expansion
  (`ExpandRoot`, `IsContainer`, `InstanceRootForPath`).

### Discovery, Streaming, Reconciliation, Platform Identity, SQLite, and S3 Infrastructure

- `[discovery.go:DiscoveredFile]` / `[discovery.go:IsValidSessionID]` /
  `[discovery.go:IsValidQoderSessionID]` / `[discovery.go:IsDigits]` /
  `[discovery.go:IsRegularFile]` / `[discovery.go:IsPiSessionFile]` /
  `[discovery.go:IsAmpThreadFileName]` /
  `[discovery.go:IsCursorTranscriptExt]` /
  `[discovery.go:ProjectJSONLSessionCandidates]` /
  `[discovery.go:ClaudeSubagentTranscriptPaths]`: Layout-specific discovery,
  ID validation, and OpenCode-family/Claude/Codex/Gemini helpers.
- `[discovery_scope.go:DiscoveryScope]` /
  `[discovery_scope.go:IncompleteDiscoveryScopes]` /
  `[discovery_scope.go:SplitDiscoveryPermissionErrors]` /
  `[streaming_discovery.go:StreamingDiscoverer]` /
  `[streaming_discovery.go:ScopedStreamingDiscoverer]` /
  `[streaming_discovery.go:DiscoveryIncompleteError]`: Bounded discovery error
  tracking, permission-error partitioning, and context observers
  (`WithStreamingDiscoveryBufferObserver`,
  `WithStreamingRetainedBytesObserver`,
  `WithReconciliationRetainedMemberObserver`,
  `WithSharedContainerScanObserver`).
- `[discovery_disk_map.go:WithDiscoveryDiskMapQueryError]` /
  `[discovery_disk_map.go:WithDiscoveryDiskMapCleanupError]` /
  `[reconciliation_cache.go:WithReconciliationCache]` /
  `[reconciliation_cache.go:ResetReconciliationCache]`: Temporary
  SQLite-backed discovery and reconciliation caches.
- `[stat_digest.go:fileStatTupleDigest]` /
  `[stat_digest.go:fileStatTupleDigestWithChangeTime]` /
  `[file_identity_path_unix.go:sourceFileIdentityForFile]` /
  `[file_identity_path_unix.go:sourceFileIdentityForPath]` /
  `[file_identity_unix.go:sourceFileHandleIdentity]` /
  `[file_identity_windows.go:sourceFileIdentity]` /
  `[file_identity_windows.go:sourceFileHandleIdentity]` /
  `[open_nofollow_windows.go:openNoFollow]`: FNV-1a stat tuple digests,
  OS-specific file/handle identity extractors, and Windows symlink-open
  fallback.
- `[sqlite_dsn.go:OpenSQLiteReadOnly]` / `[sqlite_dsn.go:IsPermissionError]` /
  `[sqlite_container_state.go:StatSQLiteContainerState]` /
  `[sqlite_container_state.go:SQLiteContainerState]` /
  `[sqlite_container_state.go:SQLiteWALInfoHasFrames]` /
  `[sqlite_container_state.go:SQLiteContainerDigestVerifyInterval]` /
  `[sqlite_title_store.go:InvalidateSQLiteTitles]`: Read-only SQLite
  URI/permission helpers, header/WAL state inspection, and cached SQLite title
  store loading.
- `[virtual_source_path.go:VirtualSourcePath]` /
  `[virtual_source_path.go:ParseVirtualSourcePath]` /
  `[virtual_source_path.go:ParseVirtualSourcePathForBase]` /
  `[visualstudio_copilot.go:ResolveSourceFilePath]`: `<container>#<member>`
  virtual path encoding/decoding and physical path resolution.
- `[s3_provider.go:S3Provider]` / `[s3_provider.go:DefaultS3Provider]` /
  `[s3_provider.go:S3ProviderFor]` /
  `[s3_provider.go:AgentSupportsS3Discovery]` / `[s3source.go:S3Object]` /
  `[s3source.go:S3DiscoveredSource]` / `[s3source.go:S3SessionScanner]` /
  `[s3source.go:ListS3ObjectsContext]` / `[s3source.go:FetchS3Object]` /
  `[s3source.go:FetchS3ObjectContext]` / `[s3source.go:StatS3Object]` /
  `[s3source.go:S3MachineFromRoot]` /
  `[icodemate_s3.go:icodemateProvider.S3Scanner]` /
  `[icodemate_s3.go:icodemateProvider.S3SessionID]` /
  `[icodemate_s3.go:icodemateProvider.S3TempRelPath]` /
  `[icodemate_s3.go:icodemateProvider.S3StatSession]` /
  `[icodemate_s3.go:icodemateProvider.S3PostFetchHydrate]`: S3 object-store
  discovery, statting, and streaming fetch abstractions (including CLI
  Claude-layout `S3Provider` for `AgentIcodemate`).

### Project, PR Link, and Shell Launch Attribution

- `[project.go:ExtractProjectFromCwd]` /
  `[project.go:ExtractProjectFromCwdWithBranch]` /
  `[project.go:ExtractProjectFromCwdWithBranchContext]` /
  `[project.go:GetProjectName]` / `[project.go:NormalizeName]` /
  `[project.go:NeedsProjectReparse]` /
  `[project.go:WithoutFilesystemProjectDiscovery]` /
  `[project.go:SetAllowProtectedPathProbes]` /
  `[project_pass_memo.go:WithProjectRootMemo]`: Git worktree/root project
  resolution with macOS TCC/autofs probe guards and per-context memoization.
- `[pr_links.go:PRLink]` / `[pr_links.go:NewPRLink]` /
  `[pr_links.go:CombinePRLinks]` / `[pr_links.go:PromptPRLinksContext]` /
  `[pr_command_links.go:MayContainPRCommand]` /
  `[pr_command_links.go:AnalyzePRCommand]` / `[push_targets.go:PushTarget]` /
  `[push_targets.go:PushTargets]`: Provider-neutral PR/MR link extraction and
  `gh pr` / `git push` shell AST analysis.
- `[launched_run.go:OneShotRunArgs]` / `[launched_run.go:LaunchedRunID]` /
  `[launched_run.go:CodeModeToolCallRE]` /
  `[launched_run.go:CodeModeCommandRE]` / `[launched_run.go:LiteralCommands]`
  / `[launched_run.go:ShellInputCommands]`: Subprocess one-shot
  `codex`/`claude` run detection.
- `[t3_delegations.go:T3Delegation]` / `[t3_delegations.go:ReadT3Delegations]` /
  `[t3_state.go:T3SessionID]`: T3 Code delegated-subagent session attribution
  and driver/native-ID mapping.

### Agent Parsers and Provider Factories

- **Aider** (`aider.go`, `aider_provider.go`): `AiderHistoryFileName`,
  `WriteAiderRunMarkdown`, `AiderVirtualPath`, `ParseAiderVirtualPath`,
  `AiderRawIDAt`, `AiderVirtualPathForRawID`.
- **Amp** (`amp.go`, `amp_provider.go`): `AmpThreadID`.
- **Antigravity / Antigravity CLI** (`antigravity.go`,
  `antigravity_brain_transcript.go`, `antigravity_cli.go`,
  `antigravity_cli_provider.go`, `antigravity_crypto.go`,
  `antigravity_proto.go`, `antigravity_provider.go`,
  `antigravity_summaries.go`, `antigravity_titles.go`,
  `antigravity_version.go`): `AntigravityFileInfo`,
  `AntigravityCLIParseStatus`, `AntigravityCLIFileInfo`,
  `IsAntigravityCLIImplicitID`, `ExpandAntigravityCLIRoot`,
  `HasAntigravityKey`, `FileURIPath`, `AntigravityHashCoversSummary`,
  `AntigravityCLISummaryID`, `InvalidateAntigravitySummaries`,
  `AntigravitySummaryDigests`, `AntigravitySummariesDBName`,
  `AntigravityAnnotationsState`, `AntigravityTitleState`,
  `StatAntigravityAnnotationsState`, `AntigravityStoreTitles`,
  `AntigravityResolvedTitles`, `AntigravityResolvedTitlesFor`,
  `AntigravitySessionRoot`, `AntigravityCLISessionRoot`,
  `AntigravityCLITitleStoreOwner`, `AntigravityAnnotationTitleStore`,
  `AntigravityAnnotationIsTitleOnly`, `PreservesStoredSessionName`,
  `DecodeConfidenceHigh`, `DecodeConfidenceLow`, `DecodeConfidence`.
- **Claude Code / OpenClaude / Cowork / Claude.ai** (`claude.go`,
  `claude_ai.go`, `claude_cost_state.go`, `claude_hook.go`,
  `claude_lineage.go`, `claude_provider.go`, `claude_s3.go`,
  `claude_split_scan.go`, `claude_subagent_continuation.go`,
  `claude_websearch.go`, `openclaude.go`, `cowork.go`, `cowork_paths.go`,
  `cowork_provider.go`): `ErrDAGDetected`, `ErrClaudeIncrementalNeedsFullParse`,
  `ClaudeSubagentLink`, `ClaudePersistedToolResultSizes`,
  `ExtractClaudeProjectHints`, `ExtractCwdFromSession`,
  `IsSkippablePreviewCommand`, `claudeStopReason`, `claudeAppendOutcome`,
  `claudeResolveMarkedForkLineage`, `claudeDerivedFromLauncher`,
  `ClaudeAIExportParser`, `ParseClaudeAIDetail`, `assembleClaudeAIContent`,
  `claudeAIToolCall`, `attachClaudeAIToolResult`, `ClaudeCostStateSource`,
  `IsClaudeHookSubtype`, `ClaudeHookSubtypes`, `ClaudeMultiFileStatHash`,
  `ClaudeUploadParser`, `ClaudeS3SubagentMetaURI`, `StatClaudeS3Session`,
  `ClaudeSplitScanWindow`, `ClaudeSplitVerdict` (`ClaudeSplitUnknown`,
  `ClaudeSplitNone`, `ClaudeSplitFound`), `ClaudeSplitRunStart`,
  `ClaudeSubagentIndex`, `NewLazyClaudeSubagentIndex`,
  `WithClaudeSubagentIndex`, `ResetClaudeSubagentIndex`,
  `ClaudeSubagentMetaPath`, `ClaudeSubagentMetaPaths`,
  `ClaudeSubagentMetaStatHash`, `ClaudeSubagentMetaDescriptions`,
  `ClaudeSubagentMetaContentHash`, `ReadClaudeSubagentMetaDescription`,
  `CoworkSessionMtime`.
- **ChatGPT / Gemini Apps / Grok Web** (`chatgpt.go`, `chatgpt_markup.go`,
  `chatgpt_markup_code.go`, `gemini_apps_takeout.go`, `gemini_apps_web.go`,
  `grok_web.go`, `import_only_provider.go`): `AssetResolver`,
  `ImageUnavailable`, `ChatGPTExportParser`, `ParseChatGPTConversation`,
  `cleanChatGPTMarkup`, `chatGPTMarkdown`, `dropEmptyChatGPTReplies`,
  `GeminiAppsParseSummary`, `GeminiAppsExportParser`,
  `GeminiAppsWebConversation`, `ErrGeminiAppsWebFormat`,
  `ValidGeminiAppsChatID`, `GeminiAppsTime`, `ParseGeminiAppsWebConversation`,
  `GeminiAppsWebPending`, `GrokWebConversation`, `ErrGrokWebFormat`,
  `ValidGrokWebID`, `GrokWebTime`, `ParseGrokWebConversation`,
  `GrokWebPending`.
- **CodeBuddy / Codebuff / Freebuff / Freebuff Desktop** (`codebuddy.go`,
  `codebuddy_cbc.go`, `codebuddy_provider.go`, `codebuff.go`,
  `codebuff_decode.go`, `codebuff_provider.go`, `codebuff_resolve.go`,
  `freebuff_desktop.go`, `freebuff_desktop_provider.go`):
  `CodeBuddyCBCProjectSessionFiles`, `IsCodebuffTimestamp`,
  `CodebuffCompanionFilenames`, `CodebuffCompanionMtime`, `CodebuffFamilyRoots`,
  `CodebuffFamilyMatch`, `FindCodebuffFreebuffMatches`,
  `FreebuffDesktopDBName`, `FreebuffDesktopSourceVersion`.
- **Codex / TraeX / Augure Code / Open Interpreter / Codex Cloud** (`codex.go`,
  `codex_compaction.go`, `codex_retry_log.go`, `codex_provider.go`,
  `codex_cursor.go`, `codex_metadata.go`, `codex_collecting_sink.go`,
  `codex_seed_sink.go`, `codex_sink.go`, `codex_s3.go`, `codex_hash_tee.go`,
  `codex_rollout_open.go`, `codex_index_change_time_linux.go`,
  `codex_index_change_time_other.go`, `codex_thread_files.go`,
  `codex_thread_watch_other.go`, `codex_cloud.go`,
  `codex_cloud_delegation.go`, `codex_cloud_items.go`,
  `codex_cloud_plan_usage.go`, `codex_cloud_provider.go`,
  `codex_cloud_usage.go`, `traex.go`, `augure.go`, `openinterpreter.go`):
  `CodexFormatAgents`, `IsCodexFormatAgent`, `ParseCodexSessionStreaming`,
  `ExtractPatchedFiles`, `CodexEndsWithCompaction`, `CodexRetryLogFilename`,
  `CodexRetryLogCursor`, `CodexRetryLogEvent`, `CodexMetadata.RetryLogFiles`,
  `ReadCodexRetryLog`, `CodexParentRolloutChecker`, `CodexSourceKey`,
  `CodexLabeledSource`, `CodexSourceRank`, `PreferLabeledCodexSource`,
  `CodexPreviewText`, `IsCodexExecSessionFile`, `CodexReplayParentID`,
  `CodexSessionIndexFilename`, `CodexSessionIndexTitles`,
  `EvictCodexSessionIndex`, `EvictAllCodexSessionIndexes`,
  `EvictCodexSessionIndexForSession`, `LookupCodexThreadName`,
  `LookupCodexThreadNameEntry`, `ReadCodexThreadNameEntry`,
  `VerifyCodexSessionIndex`, `CodexEffectiveMtime`, `CodexSessionIndexPath`,
  `ParseCodexSessionIndexTitles`, `CodexTranscriptConsumedSize`,
  `IsIncrementalFullParseFallback`, `IsCodexCursor`, `CodexMetadata`,
  `CodexMetadataProvider`, `CodexSupplementaryInputPaths`,
  `CodexRunMetadataFilename`, `CodexRecordedLabel`, `CodexCollectingSink`,
  `NewCodexCollectingSink`, `newCodexSeedSink`, `CodexSessionSink`,
  `StatCodexS3Session`, `FindCodexS3ParentSessionObjects`,
  `CodexS3SessionIndexURI`, `CodexParentInventorySource`,
  `WithCodexParentInventoryBatch`, `ValidateCodexParentInventoryBatch`,
  `codexCheckpointAnchorSize`, `newCodexHashAnchorTee`, `openCodexRollout`,
  `openCodexRolloutLines`, `isCompressedCodexRolloutPath`,
  `codexIndexChangeTimeForFile`, `codexThreadWatchCache`,
  `CodexSessionUUIDFromFilename`, `CodexSessionUUIDFromPath`,
  `CodexThreadIDFromSessionKey`, `CodexLayout` (`CodexLayoutUnknown`,
  `CodexLayoutArchivedFlat`, `CodexLayoutDated`), `CodexSessionPathInfo`,
  `CodexSourceLabel`, `CodexSourceLabelForRoots`, `CodexSourceLabelRoot`,
  `CodexLabeledIndexSessions`, `ResolveCodexShallowWatchRoots`,
  `ParseCodexCloudFile`, `CodexCloudDelegatedParent`, `CodexCloudSpawnParent`,
  `CodexCloudAccountFromPath`, `IsCodexCloudAccountKey`,
  `codexCloudItemMessages`, `codexCloudThread.planUsage`,
  `codexCloudUsageEvents`, `codexCloudCoverage`.
- **Copilot / VS Code Copilot / Visual Studio Copilot / Positron / Posit
  Assistant / Windsurf / Trae** (`copilot.go`, `copilot_provider.go`,
  `copilot_store_freshness.go`, `vscode_copilot.go`,
  `vscode_copilot_provider.go`, `visualstudio_copilot.go`,
  `visualstudio_copilot_provider.go`, `positron_provider.go`,
  `posit_assistant_provider.go`, `windsurf_provider.go`, `trae_layout.go`,
  `trae_provider.go`): `CopilotCompositeFileStat`, `CopilotTranscriptBytesRead`,
  `ReadVSCodeWorkspaceManifest`, `VisualStudioCopilotVirtualPath`,
  `SplitVisualStudioCopilotVirtualPath`, `IsVisualStudioCopilotTraceFile`,
  `IsVisualStudioCopilotVS2026SessionPath`,
  `VisualStudioCopilotFileConversationIDs`,
  `ForEachVisualStudioCopilotFileConversationID`,
  `WriteVisualStudioCopilotConversationJSONL`,
  `VisualStudioCopilotTraceFingerprint`,
  `VisualStudioCopilotTraceFingerprintStrict`,
  `newPositAssistantProviderFactory`, `parsePositAssistantConversation`,
  `positAssistantFoldsCacheWriteIntoInput`, `WindsurfStateDBName`,
  `SplitWindsurfVirtualPath`, `WriteWindsurfSessionJSON`,
  `WriteSanitizedWindsurfStateDB`, `TraeEncryptedLayoutDetected`,
  `SplitTraeVirtualPath`, `WriteTraeSessionJSON`.
- **Cortex / Cline / CommandCode / Crush / DeepSeek TUI / Devin / Evener /
  Factory / Forge / Fx / Gemini / Goose / Gptme / Grok / iFlow / Junie**
  (`cortex.go`, `cortex_provider.go`, `cline.go`, `cline_provider.go`,
  `commandcode.go`, `commandcode_provider.go`, `crush.go`, `crush_paths.go`,
  `crush_provider.go`, `deepseek_tui.go`, `deepseek_tui_provider.go`,
  `devin.go`, `evener.go`, `evener_provider.go`, `factory.go`,
  `factory_provider.go`, `forge.go`, `fx.go`, `fx_provider.go`, `gemini.go`,
  `gemini_provider.go`, `goose.go`, `goose_paths.go`, `goose_provider.go`,
  `gptme.go`, `gptme_provider.go`, `grok.go`, `grok_compaction.go`,
  `grok_provider.go`, `grok_subagent.go`, `iflow.go`, `iflow_provider.go`,
  `junie.go`): `IsCortexBackupFile`, `IsCortexSessionFile`,
  `CortexToolUseRendering`, `CortexRedactedToolUseRendering`,
  `newCortexProviderFactory`, `ValidClineSessionID`,
  `IsClineTeammateMessagesFile`, `ClineResolveSessionsDir`,
  `newCommandCodeProviderFactory`, `commandCodeEffectiveFileInfo`,
  `CrushDBName`, `CrushProjectsFileName`, `crushDefaultDirs`,
  `RawCaptureProjectPath`, `newDeepSeekTUIProviderFactory`,
  `parseDeepSeekTUISession`, `isDeepSeekTUISessionFile`, `DevinSessionMeta`,
  `ListDevinSessionMeta`, `ForEachDevinSessionMeta`,
  `EvenerEmptyCompactionSourceType`, `EvenerLiteralCompactionSourceType`,
  `newEvenerProviderFactory`, `parseFactorySession`,
  `newFactoryProviderFactory`, `ForgeDBFilename`, `ForgeSessionMeta`,
  `ListForgeSessionMeta`, `ForEachForgeSessionMeta`, `parseFxSession`,
  `newFxProviderFactory`, `fxSessionIDValid`,
  `FXCompleteFileResultSourcePrefix`, `GeminiSessionID`,
  `BuildGeminiProjectMap`, `ResolveGeminiProject`,
  `IsGeminiProjectMetadataFile`, `GooseDBName`, `gooseDefaultDirs`,
  `ResolveGoosePathRoot`, `GooseSQLiteVirtualPath`, `newGptmeProviderFactory`,
  `gptmeExactCostEvent`, `ParseGrokSummary`, `parseGrokCompactedSegments`,
  `newGrokProviderFactory`, `grokSubagentParentFromDisk`,
  `ExtractIflowProjectHints`, `newIflowProviderFactory`,
  `parseJunieSessionWithSummary`, `parseJunieSessionSummary`.
- **Cursor / Cursor IDE** (`cursor.go`, `cursor_attribution.go`,
  `cursor_ide.go`, `cursor_ide_provider.go`, `cursor_paths.go`,
  `cursor_s3.go`, `cursor_shortpath_nonwindows.go`,
  `cursor_shortpath_windows.go`): `DefaultCursorMaxTranscriptMB`,
  `SetCursorMaxTranscriptMB`, `CursorMaxTranscriptBytes`, `CursorSessionID`,
  `DecodeCursorProjectDir`, `CursorAttribution`, `CursorAttributionStatus`
  (`CursorAttributionAvailable`, `CursorAttributionEmpty`,
  `CursorAttributionUnavailable`), `CursorConversationCount`,
  `LoadCursorAttribution`, `CursorIDEDBRelPath`, `CursorIDEComposerParses`,
  `CursorIDEComposerDigests`, `CursorIDEComposerExists`,
  `IsCursorIDEContainerSource`, `CursorResolveMode`
  (`CursorResolvePassiveDiscovery`, `CursorResolveExplicitResume`),
  `ResolveCursorWorkspaceDir`, `ResolveCursorWorkspaceDirIn`,
  `ResolveCursorWorkspaceDirResolution`, `ResolveCursorWorkspaceDirPassive`,
  `ResolveCursorWorkspaceDirExplicit`, `ResolveCursorWorkspaceDirHint`,
  `ResolveCursorWorkspaceDirMatchesIn`, `ParseCursorTranscriptRelPath`,
  `cursorComponentTokenAliases`, `cursorShortPath`, `CursorS3SourceRoots`,
  `CursorS3SourceKey`.
- **Hermes / Augure Desktop** (`hermes.go`, `hermes_provider.go`,
  `hermes_member_tokens.go`, `hermes_raw_capture.go`, `hermes_usage.go`,
  `augure_desktop.go`): `HermesTranscriptParses`,
  `HermesRootResolvesToStateDB`, `HermesStoredPathIsAggregateArchive`,
  `HermesSessionID`, `HermesCronJobName`, `WriteHermesSessionJSONL`,
  `HermesRawSelector`, `HermesRawContainerCollides`,
  `IsHermesProfilesContainerPath`, `ResolveHermesWatchRoots`,
  `ResolveHermesShallowWatchRoots`, `readHermesModelUsage`,
  `hermesUsageEvents`.
- **OpenCode / Kilo / Kilo Legacy / MiMoCode / Icodemate / OpenCodeReview**
  (`opencode.go`, `opencode_provider.go`, `opencode_storage_state.go`,
  `kilo.go`, `kilo_legacy.go`, `kilo_legacy_provider.go`, `mimocode.go`,
  `icodemate.go`, `icodemate_cli.go`, `icodemate_provider.go`,
  `icodemate_s3.go`, `opencodereview.go`, `opencodereview_provider.go`):
  `OpenCodeSessionMeta`, `OpenCodeSourceMode` (`OpenCodeSourceNone`,
  `OpenCodeSourceStorage`, `OpenCodeSourceSQLite`), `OpenCodeSource`,
  `ResolveOpenCodeSource`, `ResolveOpenCodeWatchRoots`,
  `OpenCodeSQLiteVirtualPath`, `ParseOpenCodeSQLiteVirtualPath`,
  `OpenCodeSQLiteSessionExists`, `ListOpenCodeSessionMeta`,
  `OpenCodeContainerChildScans`, `OpenCodeSessionChildLookups`,
  `ListOpenCodeSessionWatermarkMeta`, `ForEachOpenCodeSessionWatermarkMeta`,
  `ForEachOpenCodeSessionMeta`, `OpenCodeChildDigestMetadataWatermarkNS`,
  `OpenCodeSourceMtime`, `OpenCodeStorageFingerprintMissing`,
  `HasOpenCodeStorageFingerprint`, `SourceWatermarkOnlyMTimeNS`,
  `SourceUsesOpenCodeCompositeMTime`, `OpenCodeCompositeFingerprint`,
  `StoredMemberFreshnessCursor`, `NewStoredMemberFreshnessCursor`,
  `StatOpenCodeStorageSessionState`, `ResolveKiloSource`,
  `ResolveKiloWatchRoots`, `KiloSQLiteVirtualPath`, `ListKiloSessionMeta`,
  `KiloSourceMtime`, `newKiloLegacyProviderFactory`, `JSONFloatInt`,
  `ResolveMiMoCodeSource`, `ResolveMiMoCodeWatchRoots`,
  `MiMoCodeSQLiteVirtualPath`, `ListMiMoCodeSessionMeta`,
  `MiMoCodeSourceMtime`, `ResolveIcodemateSource`,
  `ResolveIcodemateWatchRoots`, `IcodemateSQLiteVirtualPath`,
  `ParseIcodemateSQLiteVirtualPath`, `IcodemateCLIProjectSessionFiles`,
  `ListIcodemateSessionMeta`, `IcodemateSourceMtime`,
  `newIcodemateProviderFactory`, `icodemateProvider`,
  `ClaudeLayoutCompositeFileInfo`, `ClaudeLayoutCompositeMtime`,
  `parseOpenCodeReviewFile`, `newOpenCodeReviewProviderFactory`.
- **Kimi / Kimi Work / Kiro / Kiro IDE / OpenClaw / QClaw** (`kimi.go`,
  `kimi_provider.go`, `kimi_work_provider.go`, `kiro.go`, `kiro_provider.go`,
  `kiro_sqlite.go`, `kiro_ide.go`, `kiro_ide_provider.go`, `openclaw.go`,
  `qclaw.go`, `claw_provider.go`): `DecodeKimiProjectDir`,
  `newKimiProviderFactory`, `kimiSessionTitle`, `newKimiWorkProviderFactory`,
  `KiroSessionIDFromPath`, `IsKiroSQLiteSource`, `KiroSQLiteSourcePresent`,
  `KiroSQLiteSessionMeta`, `KiroSQLiteStore`, `OpenKiroSQLiteStore`,
  `KiroSQLiteVirtualPath`, `KiroSQLiteSessionExists`,
  `KiroSQLiteSessionExistsWithError`, `KiroSQLiteSessionMetaForID`,
  `ListKiroSQLiteSessionMeta`, `KiroSQLiteSourceMtime`, `kiroIDEDefaultDirs`,
  `parseKiroIDESession`, `newKiroIDEProviderFactory`, `IsOpenClawSessionFile`,
  `OpenClawSessionID`, `IsQClawSessionFile`, `QClawSessionID`,
  `newOpenClawProviderFactory`, `newQClawProviderFactory`.
- **Muse / Muse Personal / Omnigent / OpenHands / Pi-Family / Piebald / Poolside
  / Qoder / Qwen / QwenPaw / Reasonix / RooCode / Shelley / Tau / Vibe / Warp
  / WorkBuddy / ZCode / Zed / Zencoder** (`muse.go`, `muse_provider.go`,
  `muse_personal.go`, `muse_personal_provider.go`, `omnigent.go`,
  `omnigent_provider.go`, `openhands.go`, `openhands_provider.go`, `pi.go`,
  `pi_provider.go`, `pi_raw_capture.go`, `piebald.go`, `poolside.go`,
  `poolside_provider.go`, `qoder.go`, `qoder_paths.go`, `qoder_provider.go`,
  `qoder_titles.go`, `qwen.go`, `qwen_provider.go`, `qwenpaw.go`,
  `qwenpaw_provider.go`, `reasonix.go`, `reasonix_provider.go`, `roocode.go`,
  `roocode_provider.go`, `shelley.go`, `tau.go`, `tau_provider.go`, `vibe.go`,
  `vibe_provider.go`, `vibe_unified.go`, `warp.go`, `warp_paths.go`,
  `workbuddy.go`, `workbuddy_provider.go`, `zcode.go`, `zed.go`,
  `zed_helpers.go`, `zed_paths.go`, `zencoder.go`, `zencoder_provider.go`):
  `parseMuseSession`, `newMuseProviderFactory`, `parseMusePersonalSession`,
  `musePersonalReadHeader`, `MusePersonalSessionFileShape`,
  `newMusePersonalProviderFactory`, `OmnigentUnsupportedSchemaError`,
  `ParseOmnigentDB`, `RestoreOmnigentCachedSourceState`,
  `IsOmnigentContainerSource`, `OmnigentMemberSessionID`, `OpenHandsSnapshot`,
  `newOpenHandsProviderFactory`, `parsePiLikeSession`, `newPiProviderFactory`,
  `IsPiRawCaptureAgent`, `(*piProvider).DiscoverRawCaptureSourcesEach`,
  `(*piProvider).RawCaptureSourcesForChangedPath`,
  `(*piProvider).PlanRawCapture`, `warnPiRawSkip`, `PiebaldDBFilename`,
  `PiebaldSessionMeta`, `ListPiebaldSessionMeta`, `ForEachPiebaldSessionMeta`,
  `parsePoolsideSession`, `newPoolsideProviderFactory`,
  `DiscoverQoderSessions`, `FindQoderSourceFile`, `ParseQoderSession`,
  `ParseQoderSessionWithExclusions`, `DecodeQoderProjectDir`,
  `qoderDefaultDirs`, `newQoderProviderFactory`, `QoderTitleDBName`,
  `QoderStoreTitles`, `QoderSessionRoot`, `QoderTitleDatabase`,
  `parseQwenSession`, `newQwenProviderFactory`, `IsValidQwenPawIDPart`,
  `newQwenPawProviderFactory`, `parseReasonixSession`,
  `newReasonixProviderFactory`, `IsThinkingOnlyContent`,
  `newRooCodeProviderFactory`, `ShelleyVirtualPath`,
  `ShelleyConversationExists`, `ShelleyConversationMeta`,
  `ListShelleyConversationMetas`, `ForEachShelleyConversationMeta`,
  `ShelleyConversationMetaByID`, `ShelleySourceMtime`, `OpenShelleyDB`,
  `parseTauSession`, `newTauProviderFactory`, `VibeMessage`, `VibeToolCall`,
  `VibeToolCallFunction`, `VibeSessionMetadata`, `VibeStats`,
  `VibeUnifiedSessionID`, `VibeUnifiedJournalPath`, `newVibeProviderFactory`,
  `WarpDBFilename`, `WarpSessionMeta`, `ListWarpSessionMeta`,
  `ForEachWarpSessionMeta`, `warpDefaultDirs`, `parseWorkBuddySession`,
  `newWorkBuddyProviderFactory`, `ZCodeDBName`, `ZCodeSQLiteVirtualPath`,
  `ZedThreadsDBRelPath`, `ZedSQLiteSessionExists`,
  `ZedSQLiteSourceMtimeContext`, `ZedThreadMeta`, `ListZedThreadMetas`,
  `ForEachZedThreadMeta`, `OpenZedDB`, `ZedSQLiteVirtualPath`,
  `zedDefaultDirs`, `IsZencoderSessionFileName`, `newZencoderProviderFactory`.

## Invariants

### Registry, Facade, and Sync Contracts

- **1:1 Provider Parity**: Every `AgentDef.Type` in `[types.go:Registry]` (84
  entries from `AgentClaude` through `AgentMuse`; the `AgentFreebuff` constant
  intentionally shares `AgentCodebuff` roots outside `Registry`) must have a
  factory branch in `[provider.go:providerFactoryForDef]` and an entry in
  `[provider_migration.go:providerMigrationModes]`, verified by
  `[provider_migration.go:ValidateProviderMigrationModes]` (requiring
  `DiscoverSources` and `FindSource` for authoritative providers,
  `StreamingDiscoverer` for `StreamingDiscovery`,
  `ReconciliationSourceResolver` for `SharedContainerSource`, `S3Provider` for
  `S3Discovery`, and restricting `ProviderMigrationImportOnly` to
  `AgentClaudeAI`, `AgentChatGPT`, `AgentGeminiApps`, and `AgentGrokWeb`).
- **Capability Checking Order**: `[capabilities.go:Capabilities]` defaults
  `CapabilitySupport` zero values to `CapabilityUnsupported`;
  `MultiFileStatHash` must be checked before `providerStatHashers` so `0==0`
  digests do not short-circuit `SourceSet` wrappers.
  `[provider_capabilities.go:jsonlFileProviderSourceCapabilities]` leaves
  `MultiSessionSource`, `PerSessionErrors`, `ExcludedSessions`, and
  `ForceReplaceOnParse` as `CapabilityNotApplicable` unless overridden;
  `[stat_digest.go:fileStatTupleDigest]` omits the OS device ID to survive
  remounts and returns `0` whenever change-time verification fails or
  `inode == 0`.
- **Session ID & Path Safety**: `[discovery.go:IsValidSessionID]` permits only
  ASCII `[a-zA-Z0-9_-]` (`[discovery.go:IsValidQoderSessionID]` and
  `[tau_provider.go:isValidTauSessionID]` add `.`;
  `[fx_provider.go:fxSessionIDValid]` bounds length `<= 255` and rejects
  `.`/`..`/`v2`; `[qwenpaw.go:IsValidQwenPawIDPart]` rejects `.`, `..`,
  `/\:~?#%`, NUL; `[cline_provider.go:ValidClineSessionID]` rejects leading
  `_`/`.`, `/`, `\`, `:`, NUL; `[evener_provider.go:evenerSafeID]` rejects
  `\`, `:`, NUL). `[provider_lookup.go:ProviderRawSessionIDFromFull]` strips
  host prefixes (`~`) via `[types.go:StripHostPrefix]` before checking
  `IDPrefix`. `[types.go:AgentByPrefix]` aliases `freebuff:` to
  `AgentCodebuff` and defaults unprefixed IDs without `:` to `AgentClaude`.
- **Reconciliation & Incomplete Discovery Bounds**:
  `[provider.go:ValidateReconciliationScopeRoots]` rejects local roots
  cleaning to `.`. `[discovery_scope.go:IncompleteDiscoveryScopes]` bounds
  extracted scopes at 256 and returns `(nil, false)` if any leaf error lacks
  `incompleteScope()`. `[discovery_scope.go:SplitDiscoveryPermissionErrors]`
  partitions permission-denied leaves (via
  `[sqlite_dsn.go:IsPermissionError]`) into `permScopes`/`permErr` vs
  `otherErr` so callers withhold absence authority on permission-denied roots
  without hiding other failures.
  `[streaming_discovery.go:streamingDirCandidateOrIncomplete]` converts
  symlink-resolution failures into
  `[streaming_discovery.go:DiscoveryIncompleteError]` so reconciliation never
  tombstones subtrees behind broken/unreadable symlinks.
- **SQLite Read-Only & -shm Exclusion**: `[sqlite_dsn.go:openSQLiteReadOnly]`
  (exported via `[sqlite_dsn.go:OpenSQLiteReadOnly]`) opens `file:` URIs with
  `mode=ro` (percent-escaping `%`, `?`, `#`), appending `immutable=1` only
  when `stableSnapshot` is true.
  `[sqlite_container_state.go:StatSQLiteContainerState]` requires the 100-byte
  SQLite header and ignores missing or `<=32`-byte `-wal` files;
  `[sqlite_container_state.go:sqliteDBCompositeMtime]` and container classifiers
  (`[multi_session_container.go:SQLiteContainerPathForEvent]`,
  `[antigravity_provider.go:antigravityProvider.ChangedPathRelevance]`,
  `[antigravity_cli_provider.go:antigravityCLIProvider.ChangedPathRelevance]`,
  `[opencode_provider.go:sqliteChangeRelevance]`,
  `[db_backed_provider.go:dbBackedSourceSet.dbPathForEvent]`,
  `[devin_provider.go:devinSourceSet.dbPathForEvent]`,
  `[omnigent_provider.go:omnigentClassifyPath]`,
  `[shelley_provider.go:shelleyClassifyPath]`,
  `[zed_provider.go:zedClassifyPath]`) ignore `-shm` and frameless `-wal`
  events so read-only queries never trigger self-reparse loops.
- **Archive Preservation on Missing Containers**: Shared multi-session SQLite
  providers (`[multi_session_container.go:skipOutcome]`,
  `[db_backed_provider.go:dbBackedProvider.Parse]`,
  `[kiro_provider.go:kiroProvider.parseSQLiteDB]`,
  `[openclaw_sqlite.go:openClawSQLiteMemberPresent]`,
  `[trae_provider.go:traeMemberPresent]`,
  `[zed_provider.go:zedFingerprintSource]`,
  `[shelley_provider.go:shelleyFingerprintSource]`) fail open on transient
  read errors and omit `ForceReplace` when the backing container file is
  absent on disk so archived sessions are retained.
- **Raw Capture & S3 Security**: `[raw_capture.go:validateRawCapturePlan]`
  enforces shape/append/snapshot pairing, symlink-resolved directory
  containment (`[raw_capture.go:RawCapturePathWithin]`), regular non-symlink
  entries, and per-shape entry bounds (`RawCaptureMaxEntries`).
  `[s3source.go:s3EndpointConfig]` rejects non-`http`/`https` schemes and
  non-loopback `http://` unless `AGENTSVIEW_ALLOW_INSECURE_S3_ENDPOINT` is
  enabled; `[s3_provider.go:sanitizeS3TempRelParts]` rejects `.`, `..`, `/`,
  `\`, and empty path segments.
- **Protected Path & Remote Discovery Guards**:
  `[project.go:WithoutFilesystemProjectDiscovery]` disables local Git-root
  walks and `[skill_inference.go:skillNameFromPath]` frontmatter reads for
  remote/snapshot parses (also forced by
  `[junie.go:parseJunieSessionWithSummary]`).
  `[project.go:defaultProbeMetadataPath]` always blocks
  `LocalPathProbeAutomountNamespace` and gates
  `LocalPathProbeProtectedUserData` on `[project.go:allowProtectedPathProbes]`
  (default `false`).
- **Token Usage, JSON & Cost Integrity**:
  `[types.go:accumulateMessageTokenUsageContext]` and
  `[types.go:ParsedMessage.TokenPresence]` preserve explicit `HasOutputTokens`
  / `HasContextTokens` flags when `tokenPresenceKnown` is set rather than
  collapsing zero-token events. `[content.go:toolResultBlockImageURL]` accepts
  only base64 `image/*` blocks; `[generated_image.go:generatedImageResult]`
  requires strict base64 plus `http.DetectContentType` /
  `assets.ExtForMediaType` validation.
  `[persisted_tool_result.go:readPersistedToolResultBytes]` caps sidecar reads
  at `maxPersistedToolResultSize` (16 MiB). `[jsonraw.go:jsonValueEnd]`
  rejects container parentheses and malformed JSON so callers fall back to
  `gjson`.

### Key Parser & Provider Invariants

- **Claude / OpenClaude / Cowork / Qoder / Claude.ai**
  (`[claude.go:claudeParseFile]`, `[claude.go:parseDAG]`,
  `[claude.go:claudeParseSessionFrom]`, `[claude.go:claudeStopReason]`,
  `[claude_provider.go:claudeProvider.ParseIncremental]`,
  `[claude_provider.go:claudeAppendOutcome]`,
  `[claude_split_scan.go:ClaudeSplitRunStart]`,
  `[claude_lineage.go:claudeResolveMarkedForkLineage]`,
  `[claude_lineage.go:claudeResolveSiblingLineage]`,
  `[claude_lineage.go:claudeDerivedFromLauncher]`,
  `[claude_subagent_continuation.go:joinClaudeSubagentContinuations]`,
  `[claude_ai.go:assembleClaudeAIContent]`,
  `[qoder_provider.go:isQoderSourcePath]`): Uses DAG parsing only when all
  entries carry UUIDs and a single root exists, splitting forks exceeding
  `forkThreshold` (3 turns) into `RelFork`;
  `[claude_lineage.go:claudeResolveMarkedForkLineage]` trims leading
  `forkedFrom`-marked prefixes before falling back to sibling lineage, while
  `[claude_lineage.go:claudeDerivedFromLauncher]` sets `RelSubagent` and moves
  any fork parent into `ParsedSession.ForkedFromSessionID`;
  `[claude.go:claudeStopReason]` maps `<synthetic>` `stop_sequence` endings to
  `"end_turn"`; `[claude.go:claudeParseFile]` tags first-line harness
  deliveries (`[harness_message.go:isHarnessMessage]`) with
  `SourceSubtypeHarnessMessage`; incremental parsing escalates to
  `ErrDAGDetected` / `ErrClaudeIncrementalNeedsFullParse` on forks, late
  hooks, websearch counts, launched runs, or out-of-order attachments, and
  `[claude_provider.go:claudeAppendOutcome]` updates `TerminationStatus` on
  non-system appends; sidecar persisted tool results are restricted to the
  session's `tool-results/` directory and 16 MiB;
  `[claude_ai.go:assembleClaudeAIContent]` parses `tool_use`
  (`claudeAIToolCall`) and `tool_result` (`attachClaudeAIToolResult`) blocks;
  Qoder accepts flat, project-scoped, and `subagents/agent-*.jsonl` layouts
  with `<stem>-session.json` companions.
- **Codex / TraeX / Augure Code / Open Interpreter / Codex Cloud**
  (`[codex.go:codexForkGate]`, `[codex.go:ExtractPatchedFiles]`,
  `[codex_compaction.go:CodexEndsWithCompaction]`,
  `[codex_retry_log.go:ReadCodexRetryLog]`,
  `[codex_cursor.go:codexCursorState]`,
  `[codex_provider.go:codexProvider.ParseIncremental]`,
  `[codex_rollout_open.go:openCodexRollout]`,
  `[codex_hash_tee.go:codexHashAnchorTee]`,
  `[codex_seed_sink.go:codexSeedSink]`, `[codex_cloud.go:ParseCodexCloudFile]`,
  `[codex_cloud_items.go:codexCloudItemMessages]`,
  `[codex_cloud_plan_usage.go:codexCloudThread.planUsage]`,
  `[codex_cloud_usage.go:codexCloudUsageEvents]`): Fork/subagent replay gate
  drops parent turns until the first unseen `turn_id`; `codex.go` tags
  first-line harness deliveries (`[harness_message.go:isHarnessMessage]`) with
  `SourceSubtypeHarnessMessage` and `[codex.go:ExtractPatchedFiles]` extracts
  distinct `apply_patch` file paths in patch order;
  `[codex_compaction.go:CodexEndsWithCompaction]` scans backwards past turn
  bookkeeping to detect trailing compactions;
  `[codex_retry_log.go:ReadCodexRetryLog]` pages `logs_2.sqlite` WARN
  `codex_core::responses_retry` entries anchored by `(id, ts, ts_nanos)`
  (`CodexRetryLogCursor`); incremental checkpoints require uncompressed
  rollouts, `codexCursorCheckpointVersion` (11), `<= 8` pending calls,
  `128 KiB` trailing SHA-256 anchors (`codexCheckpointAnchorSize`), and
  newline-terminated offsets; `[codex_seed_sink.go:codexSeedSink]` tracks
  ordinals and reasoning-only assistants without retaining messages;
  `[codex_rollout_open.go:openCodexRollout]` single-pass tees `.jsonl.zst`
  streams to SHA-256; `[codex_provider.go:preferCodexSource]` ranks labeled
  run homes (`CodexSourceRank`) ahead of dated and archived layouts;
  `[codex_provider.go:codexProvider.ParseSourceSize]` returns `-1` for `.zst`
  rollouts without bounded `FrameContentSize`; Codex Cloud deduplicates
  monotonic token baselines, grades plan outcomes by file order
  (`planOutcomeAt >= planRowAt`), and expands multi-file `fileChange` items
  into `apply_patch` calls.
- **OpenCode / Kilo / Kilo Legacy / MiMoCode / Icodemate / OpenCodeReview**
  (`[opencode.go:buildOpenCodeSessionContext]`,
  `[opencode_v2.go:openCodeSessionTablesCached]`,
  `[opencode_provider.go:openCodeFormatSourceSet]`,
  `[discovery.go:resolveOpenCodeFormatSource]`,
  `[kilo_legacy_provider.go:kiloLegacyClassifyPath]`,
  `[icodemate_provider.go:splitIcodemateRoots]`,
  `[icodemate_s3.go:icodemateProvider.S3Scanner]`,
  `[opencodereview.go:parseOpenCodeReviewFile]`,
  `[opencodereview_provider.go:isOpenCodeReviewSourcePath]`): File-backed
  `storage/<sessionSubdir>` takes precedence over SQLite; v2
  `session_v2`/`session_message`/`session_part` merges with v1 rows and folds
  `time_idle`; `[opencode_provider.go:StoredMemberFreshnessCursor]` requires
  ascending virtual paths and verifies composite watermarks
  (`opencode-child:v1:...`). `icodemateProvider` splits OpenCode-layout roots
  (`storage/` or `icodemate.db`) from CLI Claude-layout roots via
  `splitIcodemateRoots` and implements `S3Provider` in `icodemate_s3.go`
  (`S3Discovery: CapabilitySupported`) exclusively for CLI transcripts.
  `kilo_legacy_provider.go` anchors
  `<root>/tasks/<taskId>/task_metadata.json`; `opencodereview.go` ignores
  pre-`session_start` lines, deduplicates stream request histories via SHA-256
  tail digests, and resets streams on `"task_done"`.
- **Antigravity IDE & CLI**
  (`[antigravity.go:antigravityProvider.parseSession]`,
  `[antigravity_cli.go:antigravityCLIProvider.parseSessionWithStatus]`,
  `[antigravity_cli.go:assignAntigravityUsageMessageOrdinals]`,
  `[antigravity_cli.go:demoteUnauthoredAntigravityCLINudges]`,
  `[antigravity_cli_provider.go:antigravityCLIProvider.Parse]`,
  `[antigravity_cli_provider.go:antigravityCLIProviderCapabilities]`,
  `[antigravity_crypto.go:HasAntigravityKey]`,
  `[antigravity_crypto.go:decryptAntigravity]`,
  `[antigravity_proto.go:agProtoParse]`,
  `[antigravity_summaries.go:antigravitySummaries.fingerprintDigest]`,
  `[antigravity_summaries.go:FileURIPath]`,
  `[antigravity_titles.go:AntigravityResolvedTitles]`): Transcript precedence
  is SQLite DB > covering `.trajectory.json` > covering `brain/` transcript
  (streaming sibling `transcript_full.jsonl` under the 64 MiB cap with silent
  `ENOENT`/over-cap fallback to canonical `transcript.jsonl`, tracked in
  companions, watch globs, and changed-path routing) > partial fallback
  (`NeedsRetry=true`); `USER_EXPLICIT` / CLI prompts strip
  `<USER_REQUEST>`/`<ADDITIONAL_METADATA>`/`<USER_SETTINGS_CHANGE>` envelopes
  while preserving non-empty leading inline-review prose
  (`[antigravity_cli.go:extractAntigravityUserRequest]`);
  `[content.go:ResolveFilePathFromJSON]` recognizes Antigravity PascalCase
  path keys (`Path`, `TargetFile`, `AbsolutePath`, `AbsolutePathURI`,
  `ScriptPath`) after existing keys; single-child `invoke_subagent` results
  starting with `"Created the following subagent"` populate
  `SubagentSessionID` across Desktop, CLI, and brain-transcript paths while
  guarding self-links and leaving multi-child spawns unlinked
  (`[antigravity_cli.go:linkAntigravitySubagentToolCalls]`); `gen_metadata`
  usage takes precedence over sidecars and
  `[antigravity_cli.go:assignAntigravityUsageMessageOrdinals]` maps usage
  events onto sorted message ordinals;
  `[antigravity_cli.go:demoteUnauthoredAntigravityCLINudges]` resolves
  deferred unauthored runner nudges closest-pair first within the same
  workspace; empty `implicit/*.pb` files with no recoverable data emit
  `ParseOutcome.EmptyPlaceholderSessionIDs` and are skip-cached
  (`SkipCacheFreshWithoutStoredRow: true`); legacy `.pb` decryption requires
  `ANTIGRAVITY_KEY` (`HasAntigravityKey`) and generic protobuf walking
  enforces a `1<<20` field budget and depth `32`.
- **Cursor / Cursor IDE** (`[cursor.go:parseSession]`,
  `[cursor_ide.go:parseCursorIDEComposer]`,
  `[cursor_paths.go:resolveCursorWorkspaceDirResolutionUncached]`,
  `[cursor_provider.go:cursorAddSeen]`,
  `[cursor_store.go:applyCursorStoreTurns]`,
  `[cursor_shortpath_windows.go:cursorShortPath]`,
  `[cursor_shortpath_nonwindows.go:cursorComponentTokenAliases]`): Enforces
  `[cursor.go:CursorMaxTranscriptBytes]` (default 10 MiB); top-level `.jsonl`
  shadows `.txt` and subagents; Cursor IDE uses single read transactions
  across `composerData`, `composerConvHeaders`, and `bubbleId` with `cide1:`
  digest tokens; `cursor_paths.go` skips passive TTL caching during
  `testing.Testing()` and restricts Windows 8.3 `GetShortPathName` alias
  matching to `~` names.
- **Hermes / Augure Desktop** (`[hermes.go:chooseHermesStateSessionSource]`,
  `[hermes_member_tokens.go:hermesStoreTracksRewrites]`,
  `[hermes_provider.go:hermesSourceSet.reconciliationScopePlan]`,
  `[hermes_raw_capture.go:hermesRawCapturePlan]`,
  `[hermes_usage.go:readHermesModelUsage]`): Prefers `state.db` when
  authoritative (archived rows, `display_order`, or inflight compaction);
  rewrite tracking verifies `schema_version` `[1, 33]`, required indexes, and
  `AFTER UPDATE` triggers on all 9 unhashed message columns (`hst1:` tokens);
  `hermes_usage.go` inspects `session_model_usage` schema and subtracts only
  empty/`voice_chat` task rows from summary remainders; profiles containers
  expand non-symlink subdirectories.
- **DeepSeek Harness / TUI**
  (`[deepseek_harness.go:deepSeekHarnessLifecycle.validate]`,
  `[deepseek_harness_format.go:scanDeepSeekHarnessLog]`,
  `[deepseek_harness_provider.go:isPreferredDeepSeekHarnessSourcePath]`,
  `[deepseek_tui.go:parseDeepSeekTUISession]`,
  `[deepseek_tui_provider.go:newDeepSeekTUISourceSet]`): Harness enforces
  strict sequential `seq`, version `[0,4]` header/path identity matching,
  turn/step state machine, and single-line first-frame zstd headers; selects
  highest format generation with `.zstd` shadowing `.jsonl` and errors on
  mixed encodings. DeepSeek TUI excludes `latest.json` and
  `offline_queue.json`, wraps thinking blocks, and validates `metadata.id`
  with `IsValidSessionID`.
- **OpenClaw / QClaw** (`[claw_provider.go:openClawSourceSet]`,
  `[claw_provider.go:clawReconciliationSourceRank]`): OpenClaw prefers SQLite
  (`Class: 3`) over active `.jsonl` (`Class: 2`) and rotated archive files
  (`Class: 1`, `*.jsonl.<tag>.<timestamp>`), setting `ForceReplace = true`;
  legacy/QClaw layouts require `<root>/<agentID>/sessions/<file>` with
  `IsValidSessionID` on both components.
- **Pi-Family / Tau** (`[pi.go:parsePiLikeSession]`,
  `[pi_provider.go:newPiSourceSet]`,
  `[pi_provider.go:piProviderCapabilities]`,
  `[pi_provider.go:piProvider.Parse]`,
  `[pi_raw_capture.go:IsPiRawCaptureAgent]`,
  `[pi_raw_capture.go:piProvider.PlanRawCapture]`,
  `[tau.go:selectTauEntries]`,
  `[tau_provider.go:tauSessionIDFromPathWithRewriter]`): Pi-family serves
  `AgentPi`, `AgentOMP`, `AgentPrimeAgent`, `AgentOMO`, `AgentStepCode`, and
  `AgentDirectAPI`, skipping leading OMP `title` slots before
  `type == "session"`, walking `visibleAncestorByID`, marking
  `subagent-artifacts` as `ChangedPathNonData`, and setting
  `ForceReplaceOnParse` for `AgentPrimeAgent`;
  `[pi_provider.go:piProviderCapabilities]` enables `RawCapture`
  (`RawCaptureShapeFiles`, `RawCaptureAppendMany`) for `IsPiRawCaptureAgent`
  with `filepath.EvalSymlinks`/`os.OpenRoot` confinement in
  `[pi_raw_capture.go:piProvider.PlanRawCapture]`,
  `[pi_raw_capture.go:piProvider.DiscoverRawCaptureSourcesEach]`, and
  `[pi_raw_capture.go:piProvider.RawCaptureSourcesForChangedPath]`;
  `[pi_provider.go:piProvider.Parse]` skips `[pi.go:errNotPiSession]` when
  `StableSourceSnapshots` and `PathRewriter` are both set. Tau excludes
  `index.jsonl`, walks `parent_id` from the last `leaf` entry with
  cycle/duplicate guards, and hashes normalized roots for `"default.jsonl"`.
- **Muse / Muse Personal** (`[muse.go:parseMuseSession]`,
  `[muse_provider.go:isMuseDirChain]`,
  `[muse_personal.go:musePersonalReadHeader]`,
  `[muse_personal.go:parseMusePersonalSession]`,
  `[muse_personal.go:musePersonalVerifyIndex]`,
  `[muse_personal_provider.go:MusePersonalSessionFileShape]`,
  `[muse_personal_provider.go:musePersonalSourceSet.ComputeMultiFileStatHash]`):
  Muse enforces `<YYYY>/<MM>/<DD>/<id>(/subagent/<child>)* /session.jsonl`
  and filters records by `streamKind == "session" && streamID == rawID`. Muse
  Personal enforces 16 KiB `session_header` v1 matching the filename UUID,
  `(seq, sha256)` deduplication, 8 MiB `sessions.json` TOCTOU verification
  (`fileStatTupleDigest(0xD6, ...)`), FNV-1a stat hashing (`0xD5`), and
  `StreamingRawCaptureSourceProvider`.
- **ChatGPT / Evener / Fx / Factory / Grok / Junie / Poolside / Posit Assistant
  / Reasonix / Vibe / Other JSONL & Container Providers**
  (`[chatgpt.go:convertChatGPTConversation]`,
  `[chatgpt.go:assembleTextParts]`, `[chatgpt.go:dropEmptyChatGPTReplies]`,
  `[chatgpt_markup.go:cleanChatGPTMarkup]`,
  `[chatgpt_markup_code.go:chatGPTMarkdown]`,
  `[evener_provider.go:evenerSourceSet]`, `[factory.go:readFactorySettings]`,
  `[fx.go:parseFxSession]`, `[fx.go:fxFullToolOutput]`,
  `[fx.go:FXCompleteFileResultSourcePrefix]`,
  `[gptme.go:gptmeExactCostEvent]`,
  `[grok_compaction.go:grokAssembleTranscript]`,
  `[grok_subagent.go:grokSubagentParentFromDisk]`,
  `[junie.go:openJunieEventStream]`, `[kimi_provider.go:kimiSessionTitle]`,
  `[kimi_work_provider.go:isKimiWorkSessionDir]`,
  `[kiro_ide.go:parseKiroIDESession]`,
  `[openhands_provider.go:openHandsSessionDirForPath]`,
  `[poolside.go:parsePoolsideSession]`,
  `[posit_assistant_provider.go:parsePositAssistantConversation]`,
  `[qwen.go:qwenAssistantBuffer]`, `[qwenpaw_provider.go:qwenPawDescendPath]`,
  `[reasonix.go:loadReasonixMetadata]`,
  `[roocode_provider.go:rooCodeClassifyPath]`,
  `[vibe_provider.go:vibeSourceSet.ChangedPathRelevance]`,
  `[workbuddy.go:workBuddyIDs]`,
  `[zencoder_provider.go:isZencoderSourcePath]`):
    - `chatgpt.go` strips PUA markers (`\ue200`..`\ue202`) and JSX-like
      Intelligent UI tags via `[chatgpt_markup.go:cleanChatGPTMarkup]` and
      Goldmark (`[chatgpt_markup_code.go:chatGPTMarkdown]`), populates
      `ParsedMessage.PriorContent` when assistant content changes, and moves
      dropped empty assistant replies into `ParseResult.ChatGPTOmittedReplies`.
    - `evener_provider.go` implements `StreamingRawCaptureSourceProvider`,
      `MultiFileStatHash` (`0xE7`), symlink rejection
      (`os.Lstat`/`EvalSymlinks`), and omits `ForceReplace` on truncated
      sessions.
    - `fx.go` enforces `session.json` `schema_version == 4`, `frame.Version`
      `[1,3]`, `usage-v2.json` `[0,1]`/`[0,3]`,
      `FXCompleteFileResultSourcePrefix`-tagged local file results
      (`read_file`/`edit_file`), and `openNoFollow` + `os.SameFile` for 16 MiB
      `tool-results/*.txt`; `factory.go` reads root usage only from
      `os.SameFile`-verified `.settings.json` (`<= 16 MiB`).
    - `grok_compaction.go` bounds checkpoint reads at `64 MiB`
      (`grokMaxCheckpointFileSize`) with `filepath.IsLocal`; `junie.go` pins
      dirs with `os.OpenRoot` + `os.SameFile` and validates non-negative
      `gjson.Number` costs; `posit_assistant_provider.go` walks `node.IsActive`
      and folds cache writes into `input_tokens` only for `glm-`, `gemma-`, and
      `kimi-` models; `qwenpaw_provider.go` caps depth at 3 without symlinks;
      `vibe_provider.go` classifies `active/*` and `unified/*/.+` as
      `ChangedPathNonData`.
    - Every multi-session or composite-hashed provider enforces deterministic path
      layout validation, symlink containment/rejection (`openNoFollow` on Unix,
      discovery containment on Windows), composite size/mtime/SHA-256 or FNV-1a
      fingerprinting, and exact session-ID prefixing (`<agent>:<id>`). See
      `[types.go:Registry]` and `[provider_migration.go:providerMigrationModes]`
      for the authoritative 84-agent matrix.

## Side Effects

- **Database Drivers & SQLite Reads (`database/sql`,
  `github.com/mattn/go-sqlite3`)**:
    - Blank-imports `github.com/mattn/go-sqlite3` (`[antigravity.go:_]`,
      `[cursor_attribution.go:_]`, `[cursor_ide.go:_]`, `[hermes.go:_]`,
      `[omnigent.go:_]`, `[openclaw_sqlite.go:_]`, `[shelley.go:_]`,
      `[windsurf_provider.go:_]`, `[zed.go:_]`).
    - Opens read-only SQLite connections via `[sqlite_dsn.go:openSQLiteReadOnly]`
      across Antigravity, CodeBuddy CBC (`codebuddy.db`), Codex retry logs
      (`logs_2.sqlite` via `[codex_retry_log.go:ReadCodexRetryLog]`), Copilot
      (`session-store.db`), Crush (`crush.db`), Cursor (`store.db`), Cursor
      Attribution (`ai-code-tracking.db`), Cursor IDE (`state.vscdb`), Devin
      (`sessions.db`), Forge (`.forge.db`), Freebuff Desktop (`desktop-v2.db`),
      Goose (`sessions.db`), Hermes (`state.db`, including
      `[hermes_usage.go:readHermesModelUsage]` querying `session_model_usage`),
      Kiro (`data.sqlite3`), Omnigent (`chat.db`), OpenClaw
      (`openclaw-agent.sqlite`), OpenCode/Kilo/MiMoCode/Icodemate
      (`opencode.db`, etc.), Piebald (`app.db`), Qoder (`main.sqlite`), Shelley
      (`shelley.db`), T3 Code (`[t3_delegations.go:ReadT3Delegations]` querying
      `orchestration_v2_projection_subagents`,
      `orchestration_v2_projection_runs`, and
      `orchestration_v2_projection_provider_threads`), Trae/Windsurf
      (`state.vscdb`), Warp (`warp.sqlite`), ZCode (`db.sqlite`), Zed
      (`threads.db`), `[sqlite_change_tracker.go:sqliteChangeTracker]`, and
      `[sqlite_title_store.go:sqliteStoreTitles]`.
    - `[discovery_disk_map.go:newDiscoveryDiskMap]` and
      `[reconciliation_cache.go:WithReconciliationCache]` create, write, and
      delete temporary SQLite files (`agentsview-discovery-map-*.db` plus
      `-wal`/`-shm`) in the OS temp dir;
      `[windsurf_provider.go:WriteSanitizedWindsurfStateDB]` creates and writes
      sanitized `DELETE`-journal SQLite files to caller-specified destination
      paths.
- **Filesystem Traversal, Syscall File Identity, and OS Directory Watches**:
    - Performs `os.Stat`, `os.Lstat`, `os.Open`, `os.ReadDir`, `os.ReadFile`,
      `os.OpenRoot` (`[junie.go:openJunieRoot]`), `filepath.WalkDir`,
      `filepath.EvalSymlinks`, `[open_nofollow_unix.go:openNoFollow]`
      (`O_NOFOLLOW` on Unix), and `[open_nofollow_windows.go:openNoFollow]`
      (`os.Open` fallback on Windows) across configured agent roots
      (`[crush_paths.go:crushDefaultDirs]`, `[goose_paths.go:gooseDefaultDirs]`,
      `[qoder_paths.go:qoderDefaultDirs]`, `[warp_paths.go:warpDefaultDirs]`,
      `[zed_paths.go:zedDefaultDirs]`, etc.), session files, companion metadata,
      and `.git` repo/worktree ancestor scans (`[project.go:findGitRepoRootCtx]`).
    - Platform syscalls: `[codex_thread_watch_linux.go:codexThreadWatchCache]`
      allocates Linux `inotify` FDs (`InotifyInit1`, `InotifyAddWatch`,
      `TIOCINQ`, `runtime.AddCleanup`);
      `[codex_thread_watch_windows.go:codexThreadWatches]` manages a Windows I/O
      completion port (`CreateIoCompletionPort`, `ReadDirectoryChanges`,
      `GetQueuedCompletionStatus`);
      `[codex_thread_watch_other.go:codexThreadWatchCache]` provides no-op stubs
      elsewhere; `[file_identity_path_windows.go:sourceFileIdentityForFile]` /
      `[file_identity_windows.go:sourceFileHandleIdentity]` /
      `[codex_index_change_time_windows.go:codexIndexChangeTimeForFile]` /
      `[cursor_shortpath_windows.go:cursorShortPath]` call Win32 handle and 8.3
      short-path APIs; `[file_identity_path_unix.go:sourceFileIdentityForFile]`
      / `[file_identity_unix.go:sourceFileHandleIdentity]` /
      `[file_identity_stat_linux.go:sourceFileIdentity]` /
      `[file_identity_stat_unix.go:sourceFileIdentity]` /
      `[codex_index_change_time_darwin.go:codexIndexChangeTimeForFile]` /
      `[codex_index_change_time_linux.go:codexIndexChangeTimeForFile]` inspect
      `syscall.Stat_t` (with
      `[codex_index_change_time_other.go:codexIndexChangeTimeForFile]` and
      `[cursor_shortpath_nonwindows.go:cursorComponentTokenAliases]` as
      non-Linux/non-Windows stubs).
- **Subprocesses & Environment Variables**:
    - `[project.go:autofsPrefixes]` executes `/sbin/mount` on `darwin` at package
      `init()` via `consolewindow.CommandContext(context.Background(), ...)` and
      calls `export.RegisterAutomountPrefixes`.
    - Reads environment variables: `ANTIGRAVITY_KEY`
      (`[antigravity_crypto.go:loadAntigravityKey]`),
      `AGENTSVIEW_CURSOR_ATTRIBUTION_DB`
      (`[cursor_attribution.go:cursorAttributionDBPath]`), `AWS_S3_ENDPOINT`,
      `AWS_REGION`, `AGENTSVIEW_ALLOW_INSECURE_S3_ENDPOINT`,
      `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`
      (`[s3source.go:s3Client]`), plus agent root/config vars declared in
      `[types.go:Registry]`, `os.UserHomeDir()`, `os.UserConfigDir()`, and
      `time.Local`
      (`[gemini_apps_takeout.go:geminiAppsImportOnlyProvider.ParseGeminiAppsExport]`,
      `[hermes.go:parseHermesTimestamp]`,
      `[codebuff.go:parseCodebuffSessionDate]`,
      `[qwenpaw.go:parseQwenPawTimestamp]`).
- **Network / Object Storage**:
    - `[s3source.go:s3Client]` / `[s3source.go:ListS3ObjectsContext]` /
      `[s3source.go:FetchS3ObjectContext]` / `[s3source.go:statS3ObjectDefault]`
      (and `[icodemate_s3.go:icodemateProvider.S3StatSession]` via
      `StatClaudeS3Session`) issue S3 `GetBucketLocation`, `ListObjectsV2`,
      `GetObject`, and `HeadObject` HTTP/HTTPS requests.
- **Package-Level State, Locks, Atomics, Regexps, Pools, and Logging**:
    - Mutex-guarded caches and state:
      `[antigravity_summaries.go:antigravitySummariesCache]`,
      `[claude_lineage.go:claudeSniffCache]`,
      `[codex.go:codexSessionIndexCache]`, `[codex_cursor.go:codexCursorCache]`,
      `[codex_parent_turn_cache.go:codexParentTurnCache]`,
      `[codex_thread_files.go:codexThreadFileCache]`,
      `[copilot_store_freshness.go:copilotSourceCache]`,
      `[crush_provider.go:crushChildRelationshipsCache]`,
      `[cursor_paths.go:cursorPassiveResolutions]`,
      `[cursor_store.go:cursorStoreIndex]`,
      `[junie_provider.go:junieIndexCache]`,
      `[kiro_provider.go:kiroChangedPlanCache]`,
      `[opencode.go:openCodeProjectsCache]`,
      `[opencode.go:openCodeSessionSchemaCache]`,
      `[opencode.go:openCodeSessionSchemaCacheMu]`,
      `[opencode_provider.go:openCodeFormatSourceIndex]`,
      `[project.go:autofsProbes]`, `[s3_provider.go:s3ProviderCache]`,
      `[skill_inference.go:skillNameByPath]`,
      `[sqlite_change_tracker.go:sqliteChangeTracker]`,
      `[sqlite_title_store.go:sqliteTitleCache]`.
    - Atomic counters & flags: `[project.go:allowProtectedPathProbes]`,
      `[content_read_meter.go:ContentReadMeter]`,
      `[copilot_store_freshness.go:copilotTranscriptBytesRead]`,
      `[cursor.go:cursorMaxTranscriptBytes]`,
      `[cursor_ide.go:cursorIDEComposerParses]`,
      `[cursor_ide.go:cursorIDEComposerDigests]`,
      `[hermes.go:hermesTranscriptParses]`,
      `[opencode.go:openCodeContainerChildScans]`,
      `[opencode.go:openCodeSessionChildLookups]`.
    - Shared singletons/pools/regexps/crypto/logging:
      `[linereader.go:lineReaderPool]`, `[zstd_decoder.go:zstdBlobDecoder]`,
      `[omnigent.go:omnigentZstdReader]`,
      `[antigravity_titles.go:antigravityAnnotationDescriptor]` (panics on
      invalid descriptor), `[chatgpt_markup_code.go:chatGPTMarkdown]` /
      `[chatgpt_markup_code.go:chatGPTFenceParser]` (Goldmark parsers),
      `[chatgpt.go:unicodeReplacer]`, `[chatgpt_markup.go:chatGPTRefPattern]`,
      `[codex_retry_log.go:codexRetryFields]`,
      `[codex_retry_log.go:codexRetryTurn]`,
      `[harness_message.go:harnessOpening]`, `[pi.go:piSkillExpansionRE]`,
      `[posit_assistant_provider.go:positAssistantSummaryTagRe]`,
      `[vibe_provider.go:vibeNonDataPath]`, `[timestamp.go:timestampLayouts]`,
      `[claude.go:newClaudeSavedOutputs]` (`crypto/rand.Text()`), and diagnostic
      warnings logged via `log.Printf` (`[timestamp.go:logParseError]`,
      `[fx.go:parseFxSession]`, `[fx.go:fxUsageEvents]`,
      `[factory.go:readFactorySettings]`,
      `[hermes_usage.go:readHermesModelUsage]`,
      `[pi_raw_capture.go:warnPiRawSkip]`, etc.).

## Verification

- Run: `go test -tags fts5 ./internal/parser`
