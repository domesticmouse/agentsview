# internal/db

## Overview

`package db` (`internal/db`) implements AgentsView's durable local SQLite
archive, connection pool and migration lifecycle, read/write store contract
(`Store`), query dialect parity across SQLite/PostgreSQL/ClickHouse
(`QueryDialect`), full-text/trigram/CJK/hybrid vector search, usage and pricing
accounting with an isolated usage-cache SQLite engine, analytics/activity/trends
reporting, recall memory extraction and review, friction/signal/secret tracking,
project identity and worktree reclassification, and cross-machine artifact
export/import replication.

## Interface

- **Subdirectories**:
    - `./git/EGM.md`: Git repository discovery, blame, numstat log aggregation,
      `Agent-Session` commit-trailer scanning, GitHub PR queries, and SQLite
      `git_cache` persistence.
- **Core DB Lifecycle, Store & Query Dialects**:
    - Handle & store contracts: `[db.go:DB]`, `[db.go:Reader]`,
      `[store.go:Store]`, `[store.go:ActivityReportArtifactStore]`,
      `[store.go:ActivityReportProbeStore]`,
      `[store.go:ActivityReportTokenStore]`, `[store.go:ErrReadOnly]`,
      `[db.go:ErrWALCheckpointBusy]`, `[db.go:ErrWriterClosed]`,
      `[db.go:ErrDatabaseReplaced]`
    - Opening, schema/data versioning & options: `[db.go:Open]`,
      `[db.go:OpenWithArchiveContent]`, `[db.go:OpenWithProgress]`,
      `[db.go:OpenDaemonWithProgress]`, `[db.go:OpenIsolated]`,
      `[db.go:OpenIsolatedContext]`, `[db.go:OpenIsolatedWithArchiveContent]`,
      `[db.go:OpenForRepositoryProjectRepair]`,
      `[db.go:OpenFreshIsolatedContext]`, `[db.go:OpenEmptyReadOnly]`,
      `[db.go:OpenReadOnly]`, `[db.go:UpgradeExportSchemaInPlace]`,
      `[db.go:OpenProgress]`, `[db.go:OpenProgressFunc]`, `[db.go:OpenOption]`,
      `[db.go:WithDeferredToolIndex]`,
      `[db.go:WithEagerRepositoryProjectRepair]`, `[db.go:CheckDataVersion]`,
      `[db.go:ArchiveResyncState]`, `[db.go:DecodeUserVersion]`,
      `[db.go:CurrentDataVersion]`, `[db.go:DataVersionTooNewError]`,
      `[db.go:IsDataVersionTooNew]`, `[db.go:SchemaUpgradeRequiredError]`,
      `[db.go:IsSchemaUpgradeRequired]`,
      `[data_version_scope.go:ScopedUpgradePending]`,
      `[data_version_scope.go:ScopedDataVersionProviders]`,
      `[data_version_scope.go:AgentDataVersion]`,
      `[data_version_scope.go:AgentCacheDataVersion]`,
      `[data_version_scope.go:CompleteScopedUpgrade]`
    - Connection management, swap, sync state & maintenance:
      `[db.go:ArchiveSwap]`, `[db.go:DB.WithArchiveSwap]`, `[db.go:DB.Close]`,
      `[db.go:DB.CloseContext]`, `[db.go:DB.CloseConnections]`,
      `[db.go:DB.Reopen]`, `[db.go:DB.CloseWriter]`, `[db.go:DB.ReopenWriter]`,
      `[db.go:DB.WriterClosed]`, `[db.go:DB.Update]`, `[db.go:DB.Reader]`,
      `[db.go:DB.Path]`, `[db.go:DB.ReadOnly]`, `[db.go:DB.Vacuum]`,
      `[db.go:DB.CheckpointWALTruncate]`,
      `[db.go:DB.CheckpointWALTruncateWithRetry]`,
      `[db.go:DB.MaybeCheckpointLargeWAL]`, `[db.go:DB.DropFTS]`,
      `[db.go:DB.RebuildFTS]`, `[db.go:DB.DropBulkImportIndexes]`,
      `[db.go:DB.RebuildBulkImportIndexes]`, `[db.go:DB.HasFTS]`,
      `[db.go:DB.HasCJKFTS]`, `[db.go:DB.GetSyncState]`,
      `[db.go:DB.SetSyncState]`, `[db.go:DB.SetSyncStatesForDatabase]`,
      `[db.go:DB.DeleteSyncState]`, `[db.go:DB.DeleteSyncStateByPrefix]`,
      `[db.go:DB.GetOrCreateSyncState]`, `[db.go:GetSyncStateTx]`,
      `[db.go:SetSyncStateTx]`, `[db.go:DeleteSyncStateTx]`,
      `[db.go:ListSyncStateKeysByPrefixTx]`,
      `[deferred_maintenance.go:DB.DeferredMaintenancePending]`,
      `[deferred_maintenance.go:DB.RunDeferredStartupRepairs]`,
      `[deferred_maintenance.go:DB.RunDeferredMaintenance]`
    - Compaction & recovery: `[compact.go:ArchiveFootprint]`,
      `[compact.go:CompactEstimate]`, `[compact.go:CompactOptions]`,
      `[compact.go:CompactProgress]`, `[compact.go:CompactResult]`,
      `[compact.go:ErrCompactInProgress]`,
      `[compact.go:ErrCompactRecoveryRequired]`,
      `[compact.go:DB.EstimateCompact]`, `[compact.go:DB.Compact]`,
      `[compact.go:CompactRecoveryPending]`,
      `[compact.go:RecoverCompactManifest]`
    - Validation, asset verification & dialects: `[validate.go:MaxModelLen]`,
      `[validate.go:ValidationStats]`, `[validate.go:ValidateAndSanitize]`,
      `[validate.go:ValidateAndSanitizeContext]`,
      `[validate.go:SanitizeMessage]`, `[validate.go:SanitizeToolCall]`,
      `[validate.go:SanitizeUsageEvent]`, `[validate.go:SanitizeSession]`,
      `[validate.go:ClampModel]`, `[validate.go:ClampParsedTokens]`,
      `[validate.go:BlankImplausibleTimestamp]`,
      `[validate.go:BlankImplausibleTimestampPtr]`,
      `[validate.go:ParseStoredTimestamp]`,
      `[verify_assets.go:DB.VerifyAssets]`,
      `[verify_assets.go:MarkdownAssetImages]`,
      `[query_dialect.go:QueryDialect]`, `[query_dialect.go:QueryBuilder]`,
      `[query_dialect.go:SQLiteQueryDialect]`,
      `[query_dialect.go:PostgresQueryDialect]`,
      `[query_dialect.go:ClickHouseQueryDialect]`,
      `[query_dialect.go:NewQueryBuilder]`,
      `[query_dialect.go:NormalizeSessionTimezone]`,
      `[query_dialect.go:BuildSessionFilterSQL]`,
      `[query_dialect.go:BuildSessionBaseFilterSQL]`,
      `[query_dialect.go:StatsRootCountSQL]`,
      `[query_dialect.go:BuildCanonicalRootWhere]`,
      `[query_dialect.go:SessionTreeMemberPredicate]`,
      `[query_dialect.go:BranchPairPredicate]`,
      `[query_dialect.go:TerminationUsesTime]`,
      `[query_dialect.go:IsCanonicalChildRelationship]`,
      `[query_dialect.go:IsSidebarChildRelationship]`,
      `[query_dialect.go:NoBranchFilterToken]`,
      `[query_dialect.go:NoBranchMatchToken]`,
      `[query_dialect.go:EncodeBranchFilterToken]`,
      `[query_dialect.go:ErrBranchWithoutProject]`,
      `[query_dialect.go:BranchFilterToken]`,
      `[query_dialect.go:SplitBranchFilterTokens]`,
      `[query_dialect.go:RewriteQualifiedBranchFilterProjects]`,
      `[query_dialect.go:IntersectBranchFilterTokens]`
    - Orphan copy, checkpoints, freshness, stats, pins, stars & machine metadata:
      `[orphaned.go:DB.CopyOrphanedDataFrom]`,
      `[orphaned.go:DB.CopyOrphanedDataFromExcluding]`,
      `[orphaned.go:DB.CopyTrashedDataFrom]`,
      `[orphaned.go:DB.CopySyncStateFrom]`,
      `[orphaned.go:DB.CopyCommitTrailersFrom]`,
      `[orphaned.go:DB.CopyExcludedSessionsFrom]`,
      `[orphaned.go:DB.CopySessionMetadataFrom]`,
      `[checkpoint.go:ParserCheckpointVersion]`,
      `[checkpoint.go:ParserCheckpoint]`, `[checkpoint.go:ParserCheckpointBlobs]`,
      `[checkpoint.go:SHA256StateOffset]`,
      `[checkpoint.go:DB.GetParserCheckpoint]`,
      `[checkpoint.go:DB.GetParserCheckpointBlobs]`,
      `[checkpoint.go:DB.UpsertParserCheckpoint]`,
      `[checkpoint.go:DB.DeleteParserCheckpoint]`,
      `[checkpoint.go:DB.RecordSourceTouch]`,
      `[freshness.go:DB.GetProviderStatHash]`,
      `[freshness.go:DB.UpsertProviderStatHash]`,
      `[freshness.go:DB.DeleteProviderStatHash]`,
      `[source_freshness_snapshot.go:SourceFreshnessSnapshot]`,
      `[source_freshness_snapshot.go:DB.LoadSourceFreshnessSnapshot]`,
      `[source_path_exists.go:DB.HasActiveSessionSourceBelow]`,
      `[skipped.go:ProviderAgentSkipMarker]`,
      `[skipped.go:DB.LoadSkippedFiles]`, `[skipped.go:DB.ReplaceSkippedFiles]`,
      `[skipped.go:DB.DeleteSkippedFile]`,
      `[skipped.go:DB.DeleteSkippedFileAndPrefix]`,
      `[source_failures.go:SourceFailure]`,
      `[source_failures.go:DB.LoadSourceFailures]`,
      `[source_failures.go:DB.ReplaceSourceFailures]`, `[stats.go:Stats]`,
      `[stats.go:RebuildAgentExclusion]`, `[stats.go:DB.GetStats]`,
      `[stats.go:DB.FileBackedSessionCount]`,
      `[stats.go:DB.FileBackedSessionCountForMachine]`,
      `[stats.go:DB.FileBackedSessionCountForSource]`,
      `[stats.go:DB.FileBackedSessionCountForArchiveSource]`,
      `[stats.go:DB.FileBackedSessionCountForRebuildOwner]`,
      `[pins.go:PinnedMessage]`, `[pins.go:PinCurationEntry]`,
      `[pins.go:PinReferenceStore]`, `[pins.go:DB.PinMessage]`,
      `[pins.go:DB.UnpinMessage]`, `[pins.go:DB.ListPinnedMessages]`,
      `[pins.go:DB.ListPinnedSessionIDsForScope]`,
      `[pins.go:DB.GetPinnedMessageIDs]`, `[starred.go:DB.StarSession]`,
      `[starred.go:DB.UnstarSession]`, `[starred.go:DB.ListStarredSessionIDs]`,
      `[starred.go:DB.ListStarredSessionIDsForScope]`,
      `[starred.go:DB.BulkStarSessions]`,
      `[installation_identity.go:MachineIdentityCandidate]`,
      `[installation_identity.go:WithArchiveOwnership]`,
      `[installation_identity.go:DB.ListMachineIdentityCandidates]`,
      `[installation_identity.go:DB.EnsureInstallationIdentity]`,
      `[installation_identity.go:DB.AdoptMachineIdentity]`,
      `[machine_ids.go:MatchingMachineIDs]`,
      `[machine_ids.go:DB.GetMatchingMachineIDs]`,
      `[machine_labels.go:MachineLabelKeyPrefix]`,
      `[machine_labels.go:MachineAliasKeyPrefix]`,
      `[machine_labels.go:MachineFilterError]`,
      `[machine_labels.go:CanonicalMachineFilter]`,
      `[machine_labels.go:ResolveMachineAliases]`,
      `[machine_labels.go:ResolveMachineFilter]`,
      `[machine_labels.go:ResolveMachineFilterWithMetadata]`,
      `[machine_labels.go:DB.GetMachineLabels]`,
      `[machine_labels.go:DB.GetMachineAliases]`,
      `[machine_origins.go:MachineOriginKeyPrefix]`,
      `[machine_origins.go:DB.RecordRemoteMachineOrigin]`,
      `[host_sources.go:CopiedProjectLabel]`,
      `[host_sources.go:DB.ClearHostSources]`,
      `[hosted_identity.go:SessionIdentityError]`,
      `[hosted_identity.go:SessionWatchStateStore]`,
      `[hosted_identity.go:SessionWatchState]`,
      `[hosted_identity.go:SessionWatchResolved]`,
      `[hosted_identity.go:ProviderResumeIdentityStore]`,
      `[diagnostics.go:DiagnosticEvent]`,
      `[diagnostics.go:ErrDiagnosticConflict]`,
      `[diagnostics.go:ErrInvalidDiagnostic]`,
      `[diagnostics.go:ValidateDiagnostic]`,
      `[diagnostics.go:DB.AppendDiagnostic]`,
      `[diagnostics.go:DB.DiagnosticEventsAfter]`,
      `[diagnostics.go:DB.DiagnosticSignalsForDate]`,
      `[diagnostics.go:DB.FrictionPendingDiagnosticDates]`,
      `[codex_retry_events.go:CodexRetryFilter]`,
      `[codex_retry_events.go:CodexRetryEvent]`,
      `[codex_retry_events.go:CodexRetryGroup]`,
      `[codex_retry_events.go:DB.CodexRetryCursor]`,
      `[codex_retry_events.go:DB.SaveCodexRetryPage]`,
      `[codex_retry_events.go:DB.ListCodexRetryEvents]`,
      `[codex_retry_events.go:DB.SummarizeCodexRetryEvents]`,
      `[raw_archive.go:RawArchiveSource]`,
      `[raw_archive.go:RawArchiveSuppression]`,
      `[raw_archive.go:ErrRawArchiveDeletionConflict]`,
      `[raw_archive.go:DB.RegisterRawArchiveRoot]`,
      `[raw_archive.go:DB.ListRawArchiveRoots]`,
      `[raw_archive.go:DB.RecordRawArchiveFile]`,
      `[raw_archive.go:DB.ListRawArchiveFiles]`,
      `[raw_archive.go:DB.HasConflictingRawArchiveFiles]`,
      `[raw_archive.go:DB.RawArchiveCaptureEvidence]`,
      `[raw_archive.go:DB.AcceptRawArchiveSource]`,
      `[raw_archive.go:DB.RecordRawArchiveParse]`,
      `[raw_archive.go:DB.SnapshotTo]`,
      `[raw_archive.go:DB.RegisterRawArchiveDevice]`,
      `[raw_archive.go:DB.BindRawArchiveSession]`,
      `[raw_archive.go:DB.RecordRawArchiveRootAliases]`,
      `[mirror_helpers.go:SortedCopy]`,
      `[mirror_helpers.go:TranscriptRevisionValue]`,
      `[mirror_helpers.go:MirroredSessionMachine]`,
      `[mirror_helpers.go:FallbackMirrorPricingRows]`
- **Sessions, Messages, Conversations, Tools, Images & Secrets**:
    - Sessions, sorting & pagination: `[sessions.go:DefaultSessionLimit]`,
      `[sessions.go:MaxSessionLimit]`,
      `[sessions.go:CurrentQualitySignalVersion]`,
      `[sessions.go:WatchReconcileSourcePageSize]`,
      `[sessions.go:ErrInvalidCursor]`, `[sessions.go:ErrSessionExcluded]`,
      `[sessions.go:ErrSessionTrashed]`, `[sessions.go:QualitySignals]`,
      `[sessions.go:Session]`, `[sessions.go:SessionCursor]`,
      `[sessions.go:SessionCursorKey]`, `[sessions.go:SessionFilter]`,
      `[sessions.go:SessionFilter.GitBranchExact]`, `[sessions.go:SessionPage]`,
      `[sessions.go:SidebarSessionIndex]`, `[sessions.go:ProjectInfo]`,
      `[sessions.go:AgentInfo]`, `[sessions.go:BranchInfo]`,
      `[sessions.go:BranchScope]`, `[sessions.go:BranchScopeRoots]`,
      `[sessions.go:BranchScopeAll]`, `[sessions.go:MaxBranchLimit]`,
      `[sessions.go:BranchQuery]`, `[sessions.go:BranchOption]`,
      `[sessions.go:BranchResult]`, `[sessions.go:NormalizeBranchQuery]`,
      `[sessions.go:ScanBranchResult]`, `[db.go:DB.SetCursorSecret]`,
      `[sessions.go:DB.EncodeCursor]`, `[sessions.go:DB.DecodeCursor]`,
      `[sessions.go:DB.ListSessions]`, `[sessions.go:DB.HasVisibleSession]`,
      `[sessions.go:DB.GetSidebarSessionIndex]`, `[sessions.go:DB.GetSession]`,
      `[sessions.go:DB.GetSessionFull]`,
      `[sessions.go:DB.FindSessionIDsByPartial]`,
      `[sessions.go:DB.FindSessionIDsByRawSuffix]`,
      `[sessions.go:DB.GetSessionVersion]`,
      `[sessions.go:DB.GetSessionTreeMarker]`, `[sessions.go:DB.GetProjects]`,
      `[sessions.go:DB.GetActiveProjectLabels]`, `[sessions.go:DB.GetAgents]`,
      `[sessions.go:DB.GetMachines]`, `[sessions.go:DB.GetBranches]`,
      `[sessions.go:DB.SearchBranchNames]`, `[sessions.go:DB.UpsertSession]`,
      `[sessions.go:DB.UpsertSessionPendingContent]`,
      `[sessions.go:DB.ClearSessionSourceMissing]`,
      `[sessions.go:DB.GetChildSessions]`,
      `[sessions.go:DB.LinkSubagentSessions]`,
      `[sessions.go:DB.LinkSubagentSessionsContext]`,
      `[sessions.go:DB.LinkSubagentSessionsForSessions]`,
      `[sessions.go:DB.QueueSubagentParentRepairs]`,
      `[sessions.go:DB.QueueSubagentParentCleanupRepairs]`,
      `[sessions.go:DB.RepairQueuedSubagentParentsContext]`,
      `[sessions.go:DB.UpdateSessionIncremental]`,
      `[sessions.go:DB.SoftDeleteSession]`,
      `[sessions.go:DB.SoftDeleteSessions]`, `[sessions.go:DB.RestoreSession]`,
      `[sessions.go:DB.DeleteSession]`, `[sessions.go:DB.DeleteSessionIfTrashed]`,
      `[sessions.go:DB.ListTrashedSessions]`, `[sessions.go:DB.EmptyTrash]`,
      `[sessions.go:DB.DeleteSessions]`,
      `[sessions.go:DB.PurgeExcludedSessions]`,
      `[sessions.go:DB.DeleteParserExcludedSessions]`,
      `[sessions.go:DB.RenameSession]`, `[sessions.go:DB.FindPruneCandidates]`,
      `[sessions.go:DB.WaitForWriter]`, `[sessions.go:RetryAcrossHandoff]`,
      `[sessions.go:WithWriterWaitNotice]`, `[sort.go:SessionSort]`,
      `[sort.go:SortKey]`, `[sort.go:ResolvedSort]`, `[sort.go:ParseSortSpec]`,
      `[sort.go:ResolveSort]`, `[sort.go:NextSessionCursor]`,
      `[sort.go:NormalizeSessionLimit]`, `[sort.go:BuildSessionPage]`,
      `[push_order.go:SortSessionsNewestFirst]`,
      `[session_models.go:SyntheticModel]`,
      `[session_models.go:LoadSessionModels]`
    - Session batches, reads, replacements, pushes, deletions & exports:
      `[session_batch.go:SessionBatchWrite]`,
      `[session_batch.go:SessionWouldShortenError]`,
      `[session_batch.go:SessionBatchResult]`,
      `[session_batch.go:DB.WriteSessionBatch]`,
      `[session_batch.go:DB.WriteSessionBatchContext]`,
      `[session_batch.go:DB.WriteSessionBatchAtomic]`,
      `[session_read.go:ErrSessionChanged]`,
      `[session_read.go:ErrSessionRevisionUnavailable]`,
      `[session_read.go:SessionSourceBinder]`,
      `[session_read.go:ReadSessionChecked]`,
      `[session_replace.go:ErrReplaceUnchanged]`,
      `[session_replace.go:DB.ReplaceSessionKeepingTrashedCopy]`,
      `[session_push.go:SessionPushDataVersion]`,
      `[session_push.go:SessionPushReceipt]`,
      `[session_push.go:ErrSessionPushConflict]`,
      `[session_push.go:ErrSessionPushNeedsUpgrade]`,
      `[session_push.go:DB.ApplySessionPush]`,
      `[session_push.go:DB.SessionPushReservations]`,
      `[session_deletions.go:SessionDeletionTombstone]`,
      `[session_deletions.go:DB.SessionDeletionPublicationRevision]`,
      `[session_deletions.go:DB.LoadSessionDeletionDelta]`,
      `[session_deletions.go:DB.LoadSessionDeletionChanges]`,
      `[session_exclusions.go:SessionExclusionCounts]`,
      `[session_exclusions.go:CountSessionExclusions]`,
      `[session_export.go:ErrSessionExportCursorReset]`,
      `[session_export.go:ErrSessionExportCursorConflict]`,
      `[session_export.go:SessionExportOptions]`,
      `[session_export.go:SessionExportResult]`,
      `[session_export.go:SessionSummaryRow]`,
      `[session_export.go:DB.ExportSessionSummaries]`,
      `[session_export.go:DB.ExportAllSessionSummaries]`,
      `[session_export.go:MergeSessionProjectCatalogEntry]`,
      `[session_export_fields.go:EncodeSessionSummaryFields]`,
      `[session_export_fields.go:ParseSessionExportFields]`,
      `[session_export_usage.go:beginSessionExportSnapshot]`,
      `[session_export_usage.go:pinSessionExportUsageCache]`,
      `[session_export_usage.go:openSessionExportUsageCache]`,
      `[session_export_usage.go:attachSessionExportUsageWithCache]`
      (usage-cache-v24 snapshot pinning and loading for session exports),
      `[session_external_parents.go:ExternalRelationshipType]`,
      `[session_external_parents.go:ErrSessionExternalParentInvalid]`,
      `[session_external_parents.go:SessionExternalParent]`,
      `[session_external_parents.go:SessionParentWriter]`,
      `[session_external_parents.go:DB.WithSessionParentWriter]`,
      `[session_external_parents.go:DB.SetSessionExternalParent]`,
      `[session_external_parents.go:DB.ClearSessionExternalParent]`,
      `[session_external_parents.go:SpawnEdgeExistsDialectSQL]`,
      `[session_identity.go:ApplyParsedSessionIdentity]`,
      `[session_labels.go:MaxSessionLabels]`,
      `[session_labels.go:MaxSessionLabelBytes]`,
      `[session_labels.go:ErrSessionLabelsInvalid]`,
      `[session_labels.go:SessionLabels]`,
      `[session_labels.go:NormalizeSessionLabel]`,
      `[session_labels.go:NormalizeSessionLabels]`,
      `[session_labels.go:DB.SetSessionLabels]`,
      `[session_labels.go:DB.UpdateSessionLabels]`,
      `[session_project_assignments.go:ErrSessionProjectAssignmentInvalid]`,
      `[session_project_assignments.go:SessionProjectAssignment]`,
      `[session_project_assignments.go:ClearedSessionProjectAssignment]`,
      `[session_project_assignments.go:DB.AssignSessionProject]`,
      `[session_project_assignments.go:DB.ClearSessionProjectAssignment]`,
      `[session_pr_links.go:PRLink]`, `[session_pr_links.go:PRFilter]`,
      `[session_pr_links.go:ErrInvalidPRFilter]`,
      `[session_pr_links.go:ParsePRFilter]`,
      `[session_pr_links.go:DB.GetSessionPRLinkURLs]`,
      `[session_pr_links.go:DB.GetSessionStructuredPRLinks]`,
      `[session_pr_links.go:DB.BackfillPRLinks]`,
      `[session_tree_marker.go:SessionTreeSnapshot]`,
      `[session_tree_marker.go:NewSessionTreeSnapshot]`,
      `[session_tree_marker.go:SessionTreeMarker]`,
      `[session_usage_totals.go:SessionUsageTotal]`,
      `[session_usage_totals.go:DB.ReplaceSessionUsageTotal]`,
      `[session_usage_totals.go:DB.GetSessionUsageTotal]`,
      `[session_usage_totals.go:DB.SessionUsageTotalFingerprints]`,
      `[change_stream.go:ChangeStreamHead]`,
      `[change_stream.go:ChangeStreamBatch]`,
      `[change_stream.go:ChangeStreamUsageCache]`,
      `[change_stream.go:DB.ReadChangeStreamHead]`,
      `[change_stream.go:DB.ReadChangeStream]`
    - Messages, scope, staged content, dialogue, timing, recent edits, tools &
      automation: `[messages.go:DefaultMessageLimit]`,
      `[messages.go:MaxMessageLimit]`,
      `[messages.go:ErrToolResultMetadataMissing]`, `[messages.go:ToolCall]`,
      `[messages.go:ToolResult]`, `[messages.go:ToolResultEvent]`,
      `[messages.go:Message]`, `[messages.go:MessageSnapshot]`,
      `[messages.go:MessageWindow]`, `[messages.go:EmbeddableUnit]`,
      `[messages.go:MessageRows]`, `[messages.go:ModelCount]`,
      `[messages.go:DB.GetMessages]`, `[messages.go:DB.BeginMessageSnapshot]`,
      `[messages.go:DB.GetMessagesWindow]`, `[messages.go:DB.GetAllMessages]`,
      `[messages.go:DB.GetResumeModelCounts]`,
      `[messages.go:DB.ScanEmbeddableUnits]`,
      `[messages.go:DB.ScanEmbeddableUnitsForSession]`,
      `[messages.go:DB.InsertMessages]`,
      `[messages.go:DB.WriteSessionIncremental]`,
      `[messages.go:DB.ReplaceSessionMessages]`,
      `[messages.go:DB.UpsertSessionWithMessages]`,
      `[messages.go:DB.ReplaceSessionContent]`,
      `[messages.go:DB.ReplaceSessionContentWithCheckpoint]`,
      `[messages.go:SanitizeUTF8]`, `[messages.go:DecodeStoredTokenUsage]`,
      `[messages_diff.go:IsTextExtension]`, `[messagescope.go:ScopeFilter]`,
      `[messagescope.go:ScopeFilter.MatchesDayHour]`,
      `[messagescope.go:MessageInput]`, `[messagescope.go:ScopedMessage]`,
      `[messagescope.go:MessageStats]`, `[messagescope.go:TimingMessage]`,
      `[messagescope.go:ScopeStats]`, `[messagescope.go:ScopeTiming]`,
      `[messagescope_reducer.go:ScopeReducer]`,
      `[messagescope_reducer.go:NewScopeReducer]`,
      `[staged_content.go:StagedToolResults]`,
      `[staged_content.go:StagedToolCallKey]`,
      `[staged_content.go:DB.ReplaceSessionContentStaged]`,
      `[staged_content.go:DB.ReplaceSessionContentStagedWithCheckpoint]`,
      `[staged_content.go:DB.WriteSessionBatchStaged]`,
      `[dialogue.go:DB.BlockingSearchRepairPending]`,
      `[dialogue.go:DB.SearchRepairPending]`,
      `[dialogue.go:DB.RepairMessageFTS]`,
      `[dialogue_fingerprint.go:DialogueFingerprintValues]`,
      `[dialogue_storage.go:StoredDialogue]`, `[timing.go:SessionTiming]`,
      `[timing.go:DB.GetSessionTiming]`, `[timing.go:AssembleTiming]`,
      `[timing_activity.go:ActivityTotals]`,
      `[timing_activity.go:TurnActivity]`, `[recentedits.go:RecentEditsParams]`,
      `[recentedits.go:RecentEditsResult]`, `[recentedits.go:DB.RecentEdits]`,
      `[automated.go:AutomationEvidencePrefixBytes]`,
      `[automated.go:AutomationClassifier]`,
      `[automated.go:SnapshotAutomationClassifier]`,
      `[automated.go:IsAutomatedSession]`,
      `[automated.go:IsAutomatedTranscript]`,
      `[automated.go:SetUserAutomationPrefixes]`,
      `[automated.go:SetUserAutomationSubstrings]`,
      `[automated.go:SetUserAutomationExactMatches]`,
      `[automated_audit.go:ParentlessWorkerSQL]`,
      `[automated_audit.go:AppendAutomationFlagChange]`,
      `[tool_effectiveness.go:ToolEffectivenessCounts]`,
      `[tool_effectiveness.go:ToolEffectivenessSQL]`,
      `[tool_effectiveness.go:BuildToolMetricEvidence]`,
      `[tool_result_dedup.go:SoleToolResultContent]`,
      `[tool_result_dedup.go:DedupToolCallResultSummary]`,
      `[tool_result_dedup.go:RestoreToolCallResultContent]`,
      `[tool_result_images.go:ErrImageTooLarge]`,
      `[tool_result_images.go:ToolImageStats]`,
      `[tool_result_images.go:RetainedImage]`,
      `[tool_result_images.go:DB.SetAssetsDir]`,
      `[tool_result_images.go:DB.AssetsDir]`,
      `[tool_result_images.go:DB.SetToolResultImages]`,
      `[tool_result_images.go:DB.ToolResultImages]`,
      `[tool_result_images.go:DB.ProjectToolResultImages]`,
      `[tool_result_images.go:DB.ProjectToolResultImagesWithPolicy]`,
      `[tool_result_images.go:ReadRetainedImage]`,
      `[strip_images.go:StripImagesFilter]`,
      `[strip_images.go:StripImagesReport]`,
      `[strip_images.go:DB.PreviewStripToolImages]`,
      `[strip_images.go:DB.StripToolImages]`,
      `[migrate_images.go:DB.PreviewMigrateToolImages]`,
      `[migrate_images.go:DB.MigrateToolImages]`,
      `[image_text.go:ImageTextDataVersion]`, `[image_text.go:ImageTextRow]`,
      `[image_text.go:MirrorDataVersion]`,
      `[image_text.go:CurrentMirrorDataVersion]`,
      `[image_text.go:DB.PendingImageText]`, `[image_text.go:DB.SaveImageText]`,
      `[image_text.go:DB.ClearImageText]`,
      `[image_text.go:DB.CopyImageTextFrom]`,
      `[image_text_occurrences.go:DB.BackfillImageTextOccurrences]`,
      `[secret_findings.go:SecretFinding]`,
      `[secret_findings.go:DB.ReplaceSessionSecretFindings]`,
      `[secret_findings.go:DB.SessionSecretFindings]`,
      `[secret_findings.go:DB.SecretFindingSource]`,
      `[secret_findings_list.go:SecretFindingFilter]`,
      `[secret_findings_list.go:SecretFindingPage]`,
      `[secret_findings_list.go:DB.ListSecretFindings]`,
      `[secret_scan_candidates.go:DB.SecretScanCandidates]`
    - Conversations, commit/branch/fork/source links:
      `[conversation_export.go:ErrConversationReconciliationRequired]`,
      `[conversation_export.go:ErrConversationRevisionChanged]`,
      `[conversation_export.go:ErrConversationInitializationRequired]`,
      `[conversation_export.go:ConversationExportOptions]`,
      `[conversation_export.go:ConversationExportResult]`,
      `[conversation_export.go:ConversationMessage]`,
      `[conversation_export.go:DB.ExportConversationChanges]`,
      `[conversation_export.go:DB.GetConversationMessage]`,
      `[conversation_session_export.go:ErrConversationSessionNotFound]`,
      `[conversation_session_export.go:DB.ExportConversationSession]`,
      `[conversation_schema.go:DB.ConversationExportActive]`,
      `[conversation_schema.go:DB.EnsureConversationExportInitialized]`,
      `[conversation_prune.go:ConversationTombstoneRetention]`,
      `[conversation_prune.go:DB.PruneConversationTombstones]`,
      `[conversation_prune.go:DB.PruneExpiredConversationTombstones]`,
      `[conversation_churn_prune.go:DB.PruneChurnedConversationTombstones]`,
      `[conversation_tools.go:ConversationToolSummary]`,
      `[commit_links.go:MaxCommitSHAs]`,
      `[commit_links.go:ErrInvalidCommitSHA]`,
      `[commit_links.go:ErrInvalidCommitOrigin]`,
      `[commit_links.go:ErrCommitLinksUnavailable]`,
      `[commit_links.go:CommitLinkReader]`,
      `[commit_links.go:DB.StoreTrailerCommitLinks]`,
      `[commit_links.go:DB.TrailerRepositories]`,
      `[commit_links.go:DB.SessionCommitLinks]`,
      `[commit_links.go:DB.CommitSessionLinks]`,
      `[commit_links.go:NormalizeCommitSHAs]`,
      `[commit_links.go:MarkCommitAmbiguity]`,
      `[commit_links.go:DB.SessionCommitLinkRows]`,
      `[branch_pushes.go:BranchPushLookup]`,
      `[branch_pushes.go:DB.SessionBranchPushPRLinks]`,
      `[branch_pushes.go:DB.ResolveBranchPushes]`,
      `[claude_sources.go:DB.GetClaudeSubagentSources]`,
      `[codex_fork.go:CodexForkState]`, `[codex_fork.go:DB.GetCodexForkState]`,
      `[codex_fork.go:DB.HasCodexForkSource]`,
      `[codex_fork.go:DB.ListUnresolvedCodexForkSources]`,
      `[codex_fork.go:DB.GetCodexForkMessageMetadata]`,
      `[parsedsession.go:ParsedSessionName]`
- **Analytics, Activity Reports, Session Stats & Trends**:
    - Activity & activity reports: `[activity.go:SessionActivityBucket]`,
      `[activity.go:SessionActivityResponse]`, `[activity.go:SnapInterval]`,
      `[activity.go:DB.GetSessionActivity]`,
      `[activityreport.go:DB.GetActivityReport]`,
      `[activityreport.go:DB.BuildActivityReportArtifacts]`,
      `[activityreport.go:DB.GetSessionUsageRows]`,
      `[activityreport.go:DB.ActivityReportCandidateSource]`,
      `[activityreport_probe.go:DB.ActivityReportSourceProbe]`,
      `[activityreport_token.go:MaxActivityReportTokenLength]`,
      `[activityreport_token.go:ErrInvalidActivityReportToken]`,
      `[activityreport_token.go:ErrActivityReportTokenTooLong]`,
      `[activityreport_token.go:EncodeSignedActivityReportToken]`,
      `[activityreport_token.go:DecodeSignedActivityReportToken]`,
      `[activityreport_token.go:DB.EncodeActivityReportToken]`,
      `[activityreport_token.go:DB.DecodeActivityReportToken]`
    - Analytics & dashboard: `[analytics.go:MaxHeatmapDays]`,
      `[analytics.go:ActiveGapCapSec]`, `[analytics.go:ActiveGapCapMs]`,
      `[analytics.go:ErrUnsupportedAnalyticsSignal]`,
      `[analytics.go:AnalyticsFilter]`, `[analytics.go:AnalyticsSummary]`,
      `[analytics.go:ActivityResponse]`, `[analytics.go:HeatmapResponse]`,
      `[analytics.go:ProjectsAnalyticsResponse]`,
      `[analytics.go:HourOfWeekResponse]`,
      `[analytics.go:SessionShapeResponse]`,
      `[analytics.go:ToolsAnalyticsResponse]`,
      `[analytics.go:SkillsAnalyticsResponse]`,
      `[analytics.go:VelocityResponse]`,
      `[analytics.go:SignalsAnalyticsResponse]`,
      `[analytics.go:SignalSessionsResponse]`,
      `[analytics.go:TopSessionsResponse]`,
      `[analytics.go:DB.GetAnalyticsSummary]`,
      `[analytics.go:DB.GetAnalyticsActivity]`,
      `[analytics.go:DB.GetAnalyticsHeatmap]`,
      `[analytics.go:DB.GetAnalyticsProjects]`,
      `[analytics.go:DB.GetAnalyticsHourOfWeek]`,
      `[analytics.go:DB.GetAnalyticsSessionShape]`,
      `[analytics.go:DB.GetAnalyticsTools]`,
      `[analytics.go:DB.GetAnalyticsSkills]`,
      `[analytics.go:DB.GetAnalyticsVelocity]`,
      `[analytics.go:DB.GetAnalyticsSignals]`,
      `[analytics.go:DB.GetAnalyticsSignalSessions]`,
      `[analytics.go:DB.GetAnalyticsTopSessions]`,
      `[analytics_scope.go:MessageScope]`, `[analytics_kept.go:SavedPanel]`,
      `[analytics_prewarm.go:PrewarmWindowDays]`,
      `[analytics_prewarm.go:DB.NoteAnalyticsTimezone]`,
      `[analytics_prewarm.go:DB.AnalyticsTimezoneWakes]`,
      `[analytics_prewarm.go:DB.PrewarmDayKey]`,
      `[analytics_prewarm.go:DB.PrewarmAnalyticsWindows]`,
      `[analytics_where.go:BuildAnalyticsWhere]`,
      `[dashboard_inputs.go:DashboardUsesMessageScope]`,
      `[governed.go:GovernedEvaluation]`,
      `[governed.go:EvaluateGovernedSessions]`
    - Session stats & trends: `[session_stats.go:StatsFilter]`,
      `[session_stats.go:StatsInputError]`,
      `[session_stats.go:DB.GetSessionStats]`,
      `[session_stats.go:ParseWindowPoint]`,
      `[session_stats_types.go:SessionStats]`, `[trends.go:MaxTrendTerms]`,
      `[trends.go:MaxTrendTermVariants]`, `[trends.go:TrendTermInput]`,
      `[trends.go:TrendsTermsResponse]`, `[trends.go:TrendAccumulator]`,
      `[trends.go:DB.GetTrendsTerms]`, `[trends.go:ParseTrendTerms]`,
      `[trends.go:TrendBucketDate]`, `[trends_parts.go:TrendPartsSource]`,
      `[trends_parts.go:TrendsFromParts]`,
      `[trends_parts_sqlite.go:DB.TrendSessionVersions]`,
      `[trends_parts_sqlite.go:DB.TrendWindowSessions]`,
      `[trends_parts_sqlite.go:DB.VisitTrendMessages]`,
      `[trends_workers.go:TrendWorkers]`
- **Usage, Pricing & Isolated Usage Cache**:
    - Usage queries & events: `[usage.go:CopilotReportedCostSource]`,
      `[usage.go:TopSessionsSortCost]`, `[usage.go:TopSessionsSortTokens]`,
      `[usage.go:UsageFilter]`, `[usage.go:UsageFilter.BranchBreakdowns]`,
      `[usage.go:DailyUsageEntry]`,
      `[usage.go:DailyUsageEntry.BranchBreakdowns]`,
      `[usage.go:DailyUsageResult]`,
      `[usage_memo_bytes.go:DailyUsageResult.Bytes]`,
      `[usage.go:TopSessionEntry]`, `[usage_memo_bytes.go:TopSessionBytes]`,
      `[usage.go:BranchBreakdown]`, `[usage.go:SortBranchBreakdowns]`,
      `[usage_kept.go:DailyUsage]`, `[usage_kept.go:PlanUsageCounts]`,
      `[usage.go:SessionUsage]`, `[usage.go:UsageSessionCounts]`,
      `[usage.go:UsagePairwiseValues]`, `[usage.go:UsagePairwiseSides]`,
      `[usage.go:ReportedCostForPricing]`, `[usage.go:AICreditsFromCost]`,
      `[usage.go:CostUSDFromCost]`,
      `[usage.go:SanitizeDailyUsageProjectLabelsWithCatalog]`,
      `[usage_events.go:UsageEvent]`,
      `[usage_events.go:DB.ReplaceSessionUsageEvents]`,
      `[usage_events.go:DB.GetUsageEvents]`,
      `[usage_events.go:DB.UsageEventFingerprints]`,
      `[usage_changes.go:DB.UsageChangeRevision]`,
      `[usage_changes.go:DB.LoadUsageChanges]`,
      `[usage_filter_sql.go:BuildUsageSourceFilter]`,
      `[usage_filter_sql.go:BuildUsageSessionFilter]`,
      `[usage_slot.go:UsageSlot]`, `[usage_token_types.go:UsageTokenTypes]`,
      `[usage_token_types.go:ParseUsageTokenTypes]`,
      `[token_clamp.go:MaxPlausibleTokens]`,
      `[token_clamp.go:ClampPlausibleTokens]`,
      `[token_coverage.go:ComputeSessionCoverageUpdates]`,
      `[cursor_usage_events.go:CursorAttributionPendingPrefix]`,
      `[cursor_usage_events.go:CursorUsageEvent]`,
      `[cursor_usage_events.go:CursorAccountHour]`,
      `[cursor_usage_events.go:DB.InsertCursorUsageEvents]`,
      `[cursor_usage_events.go:DB.RecordCursorAccountPoll]`,
      `[cursor_usage_events.go:DB.GetCursorUsageEvents]`,
      `[plan_usage.go:SessionPlanUsage]`,
      `[plan_usage.go:DB.ReplaceSessionPlanUsage]`,
      `[plan_usage.go:DB.GetSessionPlanUsage]`,
      `[plan_usage_counts.go:PlanUsageSessionCounts]`,
      `[plan_usage_counts.go:PlanUsageCountSummary]`,
      `[plan_usage_counts.go:DB.GetPlanUsageSessionCounts]`
    - Pricing catalogs: `[pricing.go:ModelPricing]`, `[pricing.go:PricingBand]`,
      `[pricing.go:PricingMeta]`, `[pricing.go:DB.UpsertModelPricingContext]`,
      `[pricing.go:DB.ReconcileModelPricingContext]`,
      `[pricing.go:DB.DeleteModelPricingContext]`,
      `[pricing.go:DB.CopyModelPricingFrom]`, `[pricing.go:DB.GetModelPricing]`,
      `[pricing_list.go:DB.ListModelPricing]`,
      `[pricing_list.go:DB.ListModelPricingWithOpenRouter]`,
      `[pricing_sync.go:PricingSyncPlan]`,
      `[pricing_sync.go:PlanModelPricingSync]`,
      `[genai_pricing.go:GenAIPricingDocument]`,
      `[genai_pricing.go:GenAIPricingState]`,
      `[genai_pricing.go:DB.GetGenAIPricing]`,
      `[genai_pricing.go:DB.UpsertGenAIPricing]`,
      `[genai_pricing.go:EmbeddedGenAIPricingDocument]`,
      `[db.go:DB.SetCustomPricing]`, `[db.go:DB.SetEffectivePricing]`,
      `[db.go:DB.SetEmptyCatalogPricing]`
    - Usage cache & rollups: `[usage_cache_consumers.go:ErrUsageCacheWarming]`,
      `[usage_cache_consumers.go:WithUsageWindowMemo]`,
      `[usage_cache_consumers.go:DB.GetTopSessionsByCost]`,
      `[usage_cache_consumers.go:DB.GetUsageSessionCounts]`,
      `[usage_cache_consumers.go:DB.GetUsageMatchingSessionCount]`,
      `[usage_cache_consumers.go:DB.GetSessionUsage]`,
      `[usage_cache_daily.go:DB.GetDailyUsage]`,
      `[usage_cache_background.go:DB.StartUsageCacheBackfill]`,
      `[usage_cache_background.go:DB.WaitUsageCacheBackfill]`,
      `[usage_cache_background.go:DB.RewarmUsageCache]`,
      `[usage_cache_background.go:DB.StopUsageCacheBackfill]`,
      `[usage_cache_background.go:DB.UsagePricingDigest]`,
      `[usage_cache_schema.go:UsageCacheFiles]`,
      `[usage_cache_schema.go:UsableCopiedUsageCache]`,
      `[usage_cache_schema.go:UnusableCopiedUsageCacheError]`,
      `[usage_cache_schema.go:RelabelCopiedUsageRollups]`,
      `[usage_cache_source.go:ErrUsageSourceUnavailable]`,
      `[usage_cache_source.go:UsageCacheSource]`,
      `[usage_cache_source.go:UsageCacheReader]`,
      `[usage_cache_source.go:NewUsageCacheReader]`,
      `[usage_cache_source.go:UsageChangeSummarizer]`,
      `[usage_cache_source_pgtest.go:UsageCacheReader.SetWarmRetryDelayForTest]`
      (`//go:build pgtest`)
- **Search & Vector Interfaces**:
    - Lexical, content, words & FTS: `[search.go:DefaultSearchLimit]`,
      `[search.go:MaxSearchLimit]`, `[search.go:SystemMsgPrefixes]`,
      `[search.go:SearchFilter]`, `[search.go:SearchPage]`,
      `[search.go:DB.Search]`, `[search.go:DB.SearchSession]`,
      `[search.go:PrepareFTSQuery]`, `[search.go:SystemPrefixSQL]`,
      `[search.go:PostgresSystemPrefixSQL]`,
      `[search_clickhouse.go:ClickHouseSystemPrefixSQL]`,
      `[system_prefix_version.go:SystemPrefixRulesVersion]`,
      `[fts_expression.go:FTSExpr]`, `[fts_expression.go:ParseFTSExpression]`,
      `[search_content.go:DefaultContentSearchLimit]`,
      `[search_content.go:MaxContentSearchLimit]`,
      `[search_content.go:ContentScanDeadlineHeader]`,
      `[search_content.go:ContentSearchFilter]`,
      `[search_content.go:ContentSearchPage]`,
      `[search_content.go:SearchInputError]`,
      `[search_content.go:DB.SearchContent]`,
      `[search_content.go:WithContentScanBudget]`,
      `[search_content.go:WithContentScanDeadline]`,
      `[search_content.go:RRFMerge]`,
      `[search_content_terms.go:ParseContentSearchTerms]`,
      `[search_content_terms.go:BuildTermsSearchSQL]`,
      `[search_content_words.go:ContentWords]`,
      `[search_content_words.go:RouteContentWords]`,
      `[search_content_words_sql.go:WordCandidateSQL]`,
      `[search_content_words_sql.go:WordRegexSQL]`,
      `[search_content_words_sql.go:WordCountSQL]`,
      `[search_content_words_sql.go:WordFilterSQL]`,
      `[search_content_words_sql.go:WordRankedSQL]`,
      `[unit_range.go:UnitOrdinalMax]`, `[unit_range.go:UnitBoundsQuerier]`,
      `[unit_range.go:DeriveUnitRanges]`,
      `[unit_range.go:DB.NearestUserBoundaries]`,
      `[unit_range.go:DB.RunExtents]`,
      `[session_name_index.go:sessionNameIndexDDL]`,
      `[session_name_index.go:prepareSessionNameIndexTx]`,
      `[session_name_index.go:buildSessionNameBatchTx]`,
      `[session_name_index.go:sessionNameCandidates]`
    - Semantic vector hooks & fingerprints: `[vector.go:ErrSemanticUnavailable]`,
      `[vector.go:ErrSemanticTransient]`, `[vector.go:ErrDataPreparing]`,
      `[vector.go:SemanticUnavailableError]`, `[vector.go:VectorSearcher]`,
      `[vector.go:ProjectConceptSearcher]`,
      `[vector.go:SemanticReadinessProvider]`, `[vector.go:MemoryBackendNamer]`,
      `[vector.go:DB.MemoryBackendName]`, `[vector.go:RecallVectorSearcher]`,
      `[vector.go:DB.SetVectorSearcher]`,
      `[vector.go:DB.SetVectorUnavailableError]`,
      `[vector.go:DB.SetRecallVectorSearcher]`, `[vector.go:DB.HasSemantic]`,
      `[vector.go:DB.SemanticReadiness]`, `[classifier_hash.go:ClassifierHash]`,
      `[fingerprints_batch.go:DB.MessageContentFingerprints]`,
      `[fingerprints_batch.go:DB.ToolCallFingerprints]`
- **Recall, Insights, Signals & Friction**:
    - Recall store, extraction & review: `[recall.go:DefaultRecallEntryLimit]`,
      `[recall.go:MaxRecallEntryLimit]`, `[recall.go:ErrInvalidRecallQuery]`,
      `[recall.go:RecallEntry]`, `[recall.go:RecallEvidence]`,
      `[recall.go:RecallQuery]`, `[recall.go:RecallPage]`,
      `[recall.go:DB.InsertRecallEntry]`, `[recall.go:DB.SupersedeRecallEntry]`,
      `[recall.go:DB.GetRecallEntry]`, `[recall.go:DB.ListRecallEntries]`,
      `[recall.go:DB.QueryRecallEntries]`,
      `[recall.go:DB.CopyRecallEntriesFrom]`,
      `[recall_eval_ingest.go:EvalTrajectoryIngest]`,
      `[recall_eval_ingest.go:EvalTrajectoryIngestResult]`,
      `[recall_eval_ingest.go:DB.IngestEvalTrajectory]`,
      `[recall_evidence_window.go:RecallEvidenceWindow]`,
      `[recall_evidence_window.go:DB.BuildRecallEvidenceWindow]`,
      `[recall_extract.go:ErrStaleExtractProgress]`,
      `[recall_extract.go:ErrExtractSessionDrifted]`,
      `[recall_extract.go:ErrExtractActivationBlocked]`,
      `[recall_extract.go:ErrExtractGenerationNotFound]`,
      `[recall_extract.go:ErrExtractGenerationActive]`,
      `[recall_extract.go:ExtractGeneration]`,
      `[recall_extract.go:ExtractProgress]`,
      `[recall_extract.go:DB.EnsureExtractGeneration]`,
      `[recall_extract.go:DB.ActivateExtractGeneration]`,
      `[recall_extract.go:DB.RetireExtractGeneration]`,
      `[recall_extract.go:DB.UpsertExtractProgress]`,
      `[recall_extract.go:DB.AdvanceExtractCursor]`,
      `[recall_extract.go:DB.CommitExtractedUnit]`,
      `[recall_extract.go:DB.ReconcileIneligibleExtractSessions]`,
      `[recall_import.go:RecallImportOptions]`,
      `[recall_import.go:RecallImportResult]`,
      `[recall_import.go:DB.ImportAcceptedRecallEntriesJSONL]`,
      `[recall_import.go:DB.ImportAcceptedRecallEntriesJSONLWithOptions]`,
      `[recall_query_events.go:RecallQueryEvent]`,
      `[recall_query_events.go:DB.RecordRecallQueryEvent]`,
      `[recall_query_revision.go:DB.RecallQueryRevision]`,
      `[recall_review.go:ErrInvalidRecallReviewAction]`,
      `[recall_review.go:ErrRecallEntryNotFound]`,
      `[recall_review.go:ErrRecallReviewConflict]`,
      `[recall_review.go:ErrRecallReviewProvenance]`,
      `[recall_review.go:RecallReviewAction]`,
      `[recall_review.go:DB.ReviewRecallEntry]`,
      `[recall_vector.go:RecallCorpusRevisionLag]`,
      `[recall_vector.go:DB.RecallCorpusRevision]`,
      `[recall_vector.go:DB.ScanRecallEmbeddingUnits]`
    - Insights, signals & friction: `[insights.go:Insight]`,
      `[insights.go:InsightFilter]`, `[insights.go:DB.InsertInsight]`,
      `[insights.go:DB.GetInsight]`, `[insights.go:DB.GetCachedInsight]`,
      `[insights.go:DB.ListInsights]`, `[insights.go:DB.DeleteInsight]`,
      `[signals.go:SessionSignalUpdate]`, `[signals.go:ToolObservation]`,
      `[signals.go:DB.UpdateSessionSignals]`, `[signals.go:DB.BackfillSignals]`,
      `[signals.go:RecomputeSignalsForAutomationChange]`,
      `[signals.go:ApplyToolObservations]`,
      `[signal_maintenance.go:SignalMaintainer]`,
      `[signal_maintenance.go:SignalQuery]`,
      `[signal_maintenance.go:DB.ReplaceSessionSignalsIfInputsMatch]`,
      `[signal_maintenance.go:DB.ReplaceSessionSignalsIfRevision]`,
      `[signals_memo.go:FrustrationMarkerMemo]`,
      `[friction.go:FrictionFinding]`, `[friction.go:FrictionHash]`,
      `[friction.go:DB.ReplaceSessionFrictionAtRevision]`,
      `[friction_digest.go:ErrFrictionDigestConflict]`,
      `[friction_digest.go:ErrFrictionMembershipConflict]`,
      `[friction_digest.go:ErrFrictionSubjectsChanged]`,
      `[friction_digest.go:FrictionDigest]`,
      `[friction_digest.go:DB.SaveFrictionDigest]`,
      `[friction_groups.go:ErrFrictionGroupsUnavailable]`,
      `[friction_groups.go:FrictionErrorGroupReader]`,
      `[friction_groups.go:FrictionErrorGroup]`,
      `[friction_groups.go:DB.FrictionErrorGroups]`,
      `[friction_groups.go:ReadFrictionErrorGroups]`,
      `[friction_issue.go:FrictionIssueLink]`,
      `[friction_issue.go:FrictionFilingState]`,
      `[friction_issue.go:FrictionIssueLinkWriter]`,
      `[friction_issue.go:DB.SaveFrictionIssueLink]`,
      `[friction_issue.go:DB.AddFrictionIssueLinkUnlessPaused]`,
      `[friction_list.go:FrictionReader]`,
      `[friction_list.go:DB.ListFrictionFindings]`,
      `[friction_list.go:DB.ListFrictionDigests]`,
      `[friction_list.go:DB.ListFrictionPatterns]`,
      `[friction_messages.go:FrictionInputFits]`,
      `[friction_messages.go:DB.GetFrictionMessages]`,
      `[friction_retry.go:FrictionRetrySQL]`,
      `[friction_retry.go:FrictionRetryPosition]`,
      `[friction_usage.go:FrictionUsageSource]`,
      `[friction_usage.go:DB.FrictionUsageForSessions]`,
      `[friction_usage.go:DB.FrictionArchiveSpend]`
- **Archive Policy, Artifacts, Remote Sync, Reporting & Projects/Worktrees**:
    - Archive policy, provenance & artifacts: `[archive_only.go:ErrArchiveOnly]`,
      `[archive_only.go:DB.EnableArchiveOnly]`,
      `[archive_only.go:DB.IsArchiveOnly]`,
      `[archive_only.go:DB.HostPathsDetached]`,
      `[archive_only.go:DB.RequireSourceSync]`,
      `[archive_only.go:ArchiveOnlyAt]`,
      `[archive_content.go:ErrArchiveContentExcluded]`,
      `[archive_content.go:DB.SetArchiveContent]`,
      `[archive_content.go:DB.ArchiveContent]`,
      `[archive_content.go:DB.ProjectSessionForStorage]`,
      `[archive_content.go:ProjectSessionForStoragePolicy]`,
      `[archive_attachments.go:ErrArchiveSourceConflict]`,
      `[archive_attachments.go:DB.RegisterArchiveAttachment]`,
      `[archive_attachments.go:DB.SetArchiveAttachmentTargets]`,
      `[archive_attachments.go:DB.CompleteArchiveSourceFrom]`,
      `[archive_provenance.go:DB.CheckArchiveSessionProvenance]`,
      `[archive_source_rebuild.go:DB.CopyAttachedArchiveStateFrom]`,
      `[artifact_export_load.go:ErrArtifactExportLimit]`,
      `[artifact_export_load.go:DB.LoadArtifactExportData]`,
      `[artifact_export_load.go:DB.LoadSessionPushData]`,
      `[artifact_publication.go:ErrArtifactExportClaimStale]`,
      `[artifact_publication.go:ErrArtifactOriginMismatch]`,
      `[artifact_publication.go:DB.ApplyArtifactPublicationChanges]`,
      `[artifact_publication.go:DB.RecordArtifactCheckpointHeadOutcomes]`,
      `[artifact_publication.go:DB.ReserveArtifactCheckpointSequence]`,
      `[artifact_publication.go:DB.ConfigureArtifactLocalMachine]`,
      `[artifact_import.go:ErrArtifactImportConflict]`,
      `[artifact_import.go:ParseArtifactCheckpointSequence]`,
      `[artifact_import.go:DB.EnqueueArtifactImport]`,
      `[artifact_import.go:DB.RecordArtifactPeerCheckpointHead]`,
      `[artifact_import_session.go:DB.ApplyArtifactImportedSession]`,
      `[artifact_import_session.go:DB.ApplyStagedArtifactImportedSession]`,
      `[artifact_import_stage.go:DB.BeginArtifactCheckpointStage]`,
      `[artifact_import_stage.go:DB.StageArtifactCheckpointSessionPage]`,
      `[artifact_import_stage.go:DB.RecordArtifactCheckpointLandingFromStage]`,
      `[artifact_import_stage.go:DB.PruneArtifactCheckpointStages]`
    - Remote & reporting: `[remote_import_state.go:DB.RemoteImportDataVersion]`,
      `[remote_import_state.go:DB.SetRemoteImportDataVersion]`,
      `[remote_origin_metadata.go:DB.LoadLocalOriginMetadata]`,
      `[remote_origin_metadata.go:DB.ApplyRemoteOriginMetadata]`,
      `[remote_skipped.go:DB.LoadRemoteSkippedFiles]`,
      `[remote_skipped.go:DB.ApplyRemoteSkippedFileChanges]`,
      `[remote_sync_status.go:DB.RecordRemoteSyncOutcome]`,
      `[reporting_export.go:DB.ExportReportingDay]`,
      `[reporting_export.go:DB.ExportReportingDigest]`,
      `[reporting_range.go:DB.ExportReportingRange]`
    - Project identity, repository projects & worktree mappings:
      `[project_identity.go:ErrDatabaseIDMissing]`,
      `[project_identity.go:ErrArchiveIDMissing]`,
      `[project_identity.go:ErrArchiveSaltMissing]`,
      `[project_identity.go:ErrArchiveSaltInvalid]`,
      `[project_identity.go:DB.GetOrCreateDatabaseID]`,
      `[project_identity.go:DB.GetOrCreateArchiveID]`,
      `[project_identity.go:DB.GetOrCreateArchiveSalt]`,
      `[project_identity.go:DB.CopyArchiveIdentityFrom]`,
      `[project_identity.go:DB.UpsertProjectIdentityObservation]`,
      `[project_identity.go:DB.UpsertSessionWithProjectIdentity]`,
      `[project_identity.go:DB.RestoreSessionProjectsFromIdentitySnapshots]`,
      `[project_identity.go:DB.ListProjectIdentityObservations]`,
      `[project_identity.go:DB.BuildProjectIdentityMap]`,
      `[project_identity.go:DB.LoadProjectIdentityPublicationDelta]`,
      `[project_identity_backfill.go:ProjectIdentityBackfillName]`,
      `[project_identity_backfill.go:DB.EnsureProjectIdentityBackfillQueued]`,
      `[project_identity_file.go:ProjectIdentityFileVersion]`,
      `[project_identity_file.go:ParseProjectIdentityFile]`,
      `[project_identity_sync.go:PlanProjectIdentityObservationSync]`,
      `[project_inventory.go:ProjectDateFilter]`,
      `[project_inventory.go:ProjectInventory]`,
      `[project_inventory.go:DB.GetProjectInventory]`,
      `[project_rules.go:ProjectRules]`,
      `[project_rules.go:DB.ListProjectRules]`,
      `[repository_projects.go:DB.PreviewRepositoryProjects]`,
      `[repository_projects.go:DB.RepairRepositoryProjects]`,
      `[repository_touches.go:DB.RepositoryTouchScope]`,
      `[repository_touches.go:MergeRepositoryTouchEvidence]`,
      `[configured_worktree_mappings.go:WithConfiguredWorktreeMappings]`,
      `[configured_worktree_mappings.go:DB.BindConfiguredWorktreeMappings]`,
      `[worktree_mappings.go:ErrWorktreeMappingDuplicate]`,
      `[worktree_mappings.go:ErrWorktreeMappingInvalid]`,
      `[worktree_mappings.go:WorktreeMappingLayoutExplicit]`,
      `[worktree_mappings.go:WorktreeMappingLayoutRepoDotWorktrees]`,
      `[worktree_mappings.go:WorktreeMappingLayoutPattern]`,
      `[worktree_mappings.go:DB.CreateWorktreeProjectMapping]`,
      `[worktree_mappings.go:DB.ApplyWorktreeProjectMappings]`,
      `[worktree_mappings.go:ResolveWorktreeProjectFromSortedMappings]`,
      `[worktree_candidates.go:ArchiveWorktreeCandidateRequest]`,
      `[worktree_candidates.go:WorktreeReclassificationCandidate]`,
      `[worktree_candidates.go:DB.ListArchiveWorktreeCandidates]`,
      `[worktree_candidates.go:BuildWorktreeCandidates]`,
      `[worktree_mapping_publication.go:DB.LoadWorktreeMappingPublicationDelta]`,
      `[worktree_reclassification.go:ErrWorktreeMappingSetChanged]`,
      `[worktree_reclassification.go:DB.PreviewWorktreeReclassification]`,
      `[worktree_reclassification.go:DB.ApplyWorktreeReclassification]`

## Invariants

- **Schema & DDL Grounding (`schema.sql` and Go dynamic DDL)**:
    - `schema.sql` defines 102 `CREATE TABLE IF NOT EXISTS` tables: `sessions`,
      `session_push_receipts`, `provider_freshness`, `messages`,
      `artifact_export_queue`, `artifact_publications`,
      `artifact_publication_revisions`, `artifact_checkpoint_heads`,
      `artifact_checkpoint_floors`, `stats`, `usage_events`,
      `session_plan_usage`, `session_usage_totals`, `cursor_usage_events`,
      `cursor_account_polls`, `tool_calls`, `tool_result_events`, `insights`,
      `recall_entries`, `recall_corpus_state`, `recall_query_state`,
      `recall_embedding_changes`, `recall_embedding_deletions`,
      `recall_evidence`, `recall_query_events`, `recall_query_exposures`,
      `recall_extract_generations`, `recall_extract_progress`,
      `pinned_messages`, `starred_sessions`, `session_labels`,
      `session_pr_links`, `session_external_parents`, `excluded_sessions`,
      `codex_retry_events`, `codex_retry_cursors`, `skipped_files`,
      `source_failures`, `local_session_source_baselines`,
      `claude_subagent_sources`, `remote_skipped_files`,
      `worktree_project_mappings`, `session_project_assignments`,
      `archive_metadata`, `project_identity_observations`,
      `repository_project_names`, `session_project_identity_snapshots`,
      `background_migrations`, `project_identity_observation_changes`,
      `session_project_identity_snapshot_changes`, `usage_session_changes`,
      `session_deletion_changes`, `worktree_project_mapping_changes`,
      `pg_sync_state`, `subagent_parent_repair_queue`,
      `subagent_parent_cleanup_queue`, `model_pricing`, `model_pricing_bands`,
      `genai_pricing`, `pricing_meta`, `git_cache`, `secret_findings`,
      `friction_findings`, `diagnostic_events`, `friction_digests`,
      `friction_digest_sessions`, `friction_patterns`, `friction_issue_links`,
      `friction_filing_state`, `artifact_import_queue`,
      `artifact_import_attempt_generations`, `artifact_peer_checkpoint_heads`,
      `artifact_checkpoint_landings`, `artifact_checkpoint_landing_sessions`,
      `artifact_checkpoint_stages`, `artifact_checkpoint_stage_sessions`,
      `artifact_imported_sessions`, `tool_call_occurrence_agent_state`,
      `parser_checkpoints`, `parser_checkpoint_blobs`, `session_signal_state`,
      `session_frustration_markers`, `conversation_messages`,
      `conversation_session_changes`, `conversation_tool_changes`,
      `raw_archive_roots`, `raw_archive_files`, `raw_archive_sources`,
      `raw_archive_devices`, `raw_archive_root_aliases`, `raw_archive_sessions`,
      `archive_attachments`, `archive_source_bindings`,
      `archive_attachment_sources`, `archive_session_provenance`,
      `commit_links`, `commit_trailers`, `codex_fork_state`,
      `codex_cloud_accounts`, `image_text_cache`, `image_text_occurrences`, and
      `branch_pushes` (`[schema.sql:L2-L1969]`).
    - Dynamic virtual/runtime tables in the archive DB: `messages_fts`,
      `messages_cjk_fts`, `recall_entries_fts`, `recall_evidence_fts`
      (`[dialogue.go:rebuildMessageFTS]`, `[db.go:schemaFTS]`,
      `[db.go:schemaCJKFTS]`, `[db.go:schemaCJKFTSTriggers]`,
      `[db.go:recallEntriesFTS]`, `[db.go:recallEvidenceFTS]`),
      `messages_cjk_fts_pending_sessions`
      (`[cjk_fts_runtime.go:schemaCJKFTSPendingSessions]`),
      `message_trigram_fts`, `thinking_trigram_fts`, `tool_input_trigram_fts`,
      `tool_result_trigram_fts`, `tool_event_trigram_fts`
      (`[substring_index.go:schemaSubstringIndex]`,
      `[substring_index.go:toolSubstringDDL]`), and `session_name_trigram_fts`
      (contentless FTS5 trigram table over
      `COALESCE(display_name, session_name)` and `first_message`, maintained by
      triggers `session_name_trigram_fts_ai`, `session_name_trigram_fts_ad`, and
      `session_name_trigram_fts_au` and tracked via
      `stats['session_name_index_ready']`;
      `[session_name_index.go:sessionNameIndexDDL]`,
      `[session_name_index.go:prepareSessionNameIndexTx]`,
      `[session_name_index.go:buildSessionNameBatchTx]`).
    - Separate isolated usage-cache DB tables (`usage_cache_schema.go`):
      `usage_cache_metadata`, `usage_cached_sessions`, `usage_facts`,
      `cursor_usage_facts`, `usage_rollup_timezones`, `usage_rollup_days`,
      `usage_rollup_installs`, `usage_rollup_invalidations`,
      `usage_daily_rollups`, `usage_activity_rollups`,
      `usage_rollup_exceptions`, `usage_rollup_account_totals`,
      `usage_day_totals` (`[usage_cache_schema.go:usageCacheSchemaSQL]`,
      `[usage_cache_schema.go:usageDayTotalsSchemaSQL]`), plus temporary spool
      tables `facts`, `sessions`, and `accounts`
      (`[usage_cache_fill.go:newUsageFactSpool]`,
      `[usage_cache_source.go:usageFillCoordinator.replaceExternalAccounts]`).
    - `schema.sql` runs unconditionally on every `Open()` before
      `applySchemaColumnMigrations` adds columns to legacy DBs, so `schema.sql`
      must never reference newly migrated columns such as `sessions.sync_marker`
      (installed separately by `installSyncMarkerSchemaLocked`) or
      `usage_events.occurred_at_us` (`[schema.sql:L316-L318]`,
      `[schema.sql:L1251-L1256]`, `[db.go:installSyncMarkerSchemaLocked]`).
    - Foreign-key-free survival invariants: `session_push_receipts`,
      `artifact_export_queue`, `recall_query_events`, `recall_query_exposures`,
      `session_labels`, `session_pr_links`, `codex_retry_events` (cleared via
      trigger `codex_retry_session_excluded` on `excluded_sessions` insert),
      `commit_links`, `commit_trailers`, `raw_archive_*`, `friction_digests`,
      `friction_digest_sessions`, `friction_patterns`, `friction_issue_links`,
      and `friction_filing_state` intentionally omit FKs to `sessions` so
      evidence, reservations, and tombstones survive session deletion and resync
      (`[schema.sql:L118-L201]`, `[schema.sql:L718-L843]`,
      `[schema.sql:L873-L895]`, `[schema.sql:L1532-L1910]`).
- **Connection Pools, Write Serialization & Maintenance Barriers**:
    - `DB.mu` serializes all archive writes; `DB.compactMu` serializes compaction;
      `DB.writer` and `DB.reader` are `atomic.Pointer[sql.DB]` pools (`writer`
      pinned at `MaxOpenConns(1)`; `reader` capped at `readerMaxOpenConns = 11`
      with separate 3-slot `bulkReads`, `ftsSearches`, and `contentScans` lanes)
      (`[db.go:DB]`, `[sqlite_driver.go:openArchiveWriterDSN]`,
      `[db.go:configureReaderPool]`, `[db.go:readerLane]`).
    - `readRegistry` tracks active reader queries, unclosed `*sqlite3.SQLiteRows`,
      and open `driver.Tx`s with `runtime.Callers` stacks under `mu sync.Mutex`,
      and `diagnosticReaderConn.QueryContext` invokes `readerQueryUnlockKey`
      before `SQLiteConn.QueryContext` to release pool-swap locks prior to
      SQLite blocking; `walMaintenanceTick` runs
      `PRAGMA wal_checkpoint(PASSIVE)` (`checkpointWALPassive`), tracks `-wal`
      header salt (`header[16:24]`), logs stalls and `logOpenReads()` once
      `attempts >= 3` (`walStallLogAttempts`, dumping goroutines on attempt 3),
      and logs reader pool/lane waits `>= 1s` (`readerPoolWaitLogThreshold`)
      (`[read_diagnostics.go:readRegistry]`,
      `[read_diagnostics.go:diagnosticReaderConn]`,
      `[wal_diagnostics.go:DB.walMaintenanceTick]`,
      `[wal_diagnostics.go:DB.checkpointWALPassive]`).
    - `writerHandle.current` rejects `readOnly` (`ErrReadOnly`) and `writerClosed`
      (`ErrWriterClosed`), and
      `CloseContext`/`CloseWriter`/`closeConnectionsLocked` drain
      `undrainedPools` before returning (`[db.go:writerHandle.current]`,
      `[db.go:CloseContext]`, `[db.go:CloseWriter]`).
    - `WithArchiveSwap` holds `db.mu` across `pauseReadsLocked` -> close -> swap
      -> reopen so no `db.mu`-holding caller deadlocks on paused reads
      (`[db.go:WithArchiveSwap]`).
    - Read-only opens (`OpenReadOnly`) never run migrations and return
      `*SchemaUpgradeRequiredError` if tables/columns/indexes are missing; DBs
      with `user_version > dataVersion` (`228`) fail with
      `*DataVersionTooNewError` (`[db.go:OpenReadOnly]`,
      `[db.go:probeDatabaseConn]`, `[db.go:dataVersion]`).
    - `ScopedDataVersionProviders(from, to)` returns `nil` (full rebuild) if any
      version in `(from, to]` is absent from `dataVersionScopes`
      (`[data_version_scope.go:ScopedDataVersionProviders]`).
    - `Compact` enforces same-filesystem staging (`sameFilesystem`), disk-space
      safety margins, 0-byte candidate `-wal` after checkpoint, schema/row-count
      verification (`compactCoreTables`), durable `compact-recovery.json`
      (`prepared` -> `committed`) under `writerClosed` barrier, and
      non-destructive `RecoverCompactManifest`; platform space/sync helpers use
      `unix.Statfs`/`unix.Stat`/`(*os.File).Sync` on Unix (`!windows`) and
      `GetDiskFreeSpaceEx`/`GetVolumeNameForVolumeMountPoint` with a no-op
      `syncDirectory` on `windows` (`[compact.go:Compact]`,
      `[compact.go:buildCompactCandidate]`,
      `[compact.go:RecoverCompactManifest]`,
      `[compact_space_unix.go:filesystemFreeBytes]`,
      `[compact_space_unix.go:sameFilesystem]`,
      `[compact_space_unix.go:syncDirectory]`,
      `[compact_space_windows.go:filesystemFreeBytes]`,
      `[compact_space_windows.go:sameFilesystem]`,
      `[compact_space_windows.go:syncDirectory]`).
    - Targeted schema/data migrations preserve archive integrity in place:
      `scopeLegacyDevinSourceUUIDsLocked` (`devinSourceUUIDScopeVersion = 111`)
      idempotently scopes bare Devin UUIDs and bumps `transcript_revision`;
      `addMessageUsageCounters`/`fillMessageUsageCounters` add
      `usage_output_tokens`/`usage_web_search_requests` aligned with
      `agentsview_usage_*` SQL functions and backfill in
      `usageCounterFillBatchSize` (`5000`) batches via
      `stats['usage_counter_fill_cursor']`;
      `migrateRecallReviewStateConstraintLocked`/`migrateRecallSearchIndexesTx`
      drop legacy `CHECK (review_state IN ...)` constraints via
      `recall_entries_review_state_v2` (asserting exact row counts and
      `pragma_foreign_key_check == 0`) and upgrade legacy `fts4` recall tables
      to `fts5`; `ensureConversationUsageSchema` and
      `ensureConversationVisibleSchema` install conversation
      usage-key/visibility columns (`visible_digest`, `visible_text_bytes`,
      `visible_gap`) and triggers (`*SchemaUpgradeRequiredError` when
      `"visible"` columns are absent, redacting `DisplayName` and suppressing
      digest/bytes on `archive_content_excluded`)
      (`[devin_source_uuid_migration.go:scopeLegacyDevinSourceUUIDsLocked]`,
      `[message_usage_counters.go:addMessageUsageCounters]`,
      `[message_usage_counters.go:fillMessageUsageCounters]`,
      `[recall_review_migration.go:migrateRecallReviewStateConstraintLocked]`,
      `[recall_review_migration.go:migrateRecallSearchIndexesTx]`,
      `[conversation_usage.go:ensureConversationUsageSchema]`,
      `[conversation_usage.go:backfillUsageSessionChangesTx]`,
      `[conversation_visible.go:ensureConversationVisibleSchema]`,
      `[conversation_visible.go:requireConversationTextSchema]`,
      `[conversation_visible.go:attachConversationSessions]`).
- **Session Identity, Exclusion, Batch Writes & Content Policies**:
    - `UpsertSession` / `insertSessionIfAbsent` check both `excluded_sessions`
      (`ErrSessionExcluded`) and `deleted_at` / `sessionTrashedQuery`
      (`ErrSessionTrashed`) under `db.mu`; `upsertSessionExec` never advances
      `data_version` until message writes succeed
      (`[sessions.go:upsertSessionExec]`).
    - `WriteSessionBatchContext` isolates each session in a `SAVEPOINT` while
      `WriteSessionBatchAtomic` rolls back the batch on any error; all batch
      writes pass through idempotent `ValidateAndSanitizeContext`
      (`MaxModelLen = 128`, clamped tokens, `SanitizeUTF8`, blanking timestamps
      outside UTC `2000..2100`, clearing self-parenting)
      (`[session_batch.go:DB.WriteSessionBatchContext]`,
      `[validate.go:ValidateAndSanitizeContext]`).
    - `ApplySessionPush` and `checkSessionPushReservationTx` isolate pushed
      sessions in `session_push_receipts` from ordinary local writes and
      subagent linking (`[session_push.go:DB.ApplySessionPush]`,
      `[session_push.go:checkSessionPushReservationTx]`,
      `[sessions.go:activeSubagentSpawnerSQL]`).
    - `EnableArchiveOnly` permanently marks
      `archive_metadata('archive_only', '1')` and `user_version`;
      `RequireSourceSync` and attachment receivers reject writes with
      `ErrArchiveOnly` (`[archive_only.go:EnableArchiveOnly]`,
      `[archive_attachments.go:archiveReceiverTx]`).
    - `SetArchiveContent` only tightens (`full` < `transcripts` < `usage`)
      monotonically; `ArchiveContentUsage` rejects derived-text operations with
      `ErrArchiveContentExcluded` (`[archive_content.go:SetArchiveContent]`,
      `[archive_content.go:requireDerivedTextStorage]`).
    - `VerifyAssets` requires offline writer lock and verifies SHA-256
      content-addressed assets inside `os.OpenRoot`
      (`[verify_assets.go:DB.VerifyAssets]`,
      `[tool_result_images.go:readImageAsset]`).
- **Search, Usage Rollups, Analytics, Recall & Governance**:
    - `PrepareFTSQuery` and `ParseFTSExpression` quote unquoted tokens safely and
      validate boolean FTS expressions; `prepareMessageFTSQuery` routes
      `containsCJK` queries to `messages_cjk_fts` when `HasCJKFTS` holds
      (calling `jieba_query` under `simpleFTSJiebaMu` for Han-only queries,
      skipping `jieba_query` for quoted or Hiragana/Katakana/Hangul terms, and
      returning `errFTSUnavailable` when repair is pending);
      `cjk_fts_runtime.go` validates library + 5 jieba dictionary fingerprints;
      `trigram_pack.go` packs rows >= 8 KiB only on >25% shrinkage;
      `walkSearchRanks` bounds FTS5 rank walks (`need <= 4096` sessions,
      `64 * need` row cap); `walkContentSessions` batches matching sessions in
      exponentially doubling message budgets starting at
      `substringWalkFirstBatch` (`16384`), `buildTermsAnchorSQL` anchors
      multi-term searches on the first indexed `message_trigram_fts` term within
      same-sidechain user-turn spans,
      `WordCandidateSQL`/`WordRegexSQL`/`WordRankedSQL` generate dialect-aware
      word-boundary SQL,
      `deriveLexicalUnits`/`lookupAnchorMeta`/`classifyUnitlessHybridHits`
      enrich post-truncation units and unitless hybrid hits, `RRFMerge` ranks
      with `k = 60` and `subordinatePenalty = 5`,
      `BuildSnippet`/`SemanticSnippet` redact secrets on full un-truncated
      bodies, and `scanStoredSecretFindingsTx` scans all 4 `UNION ALL`
      message/tool sources via `secrets.Scan` (`[search.go:PrepareFTSQuery]`,
      `[fts_expression.go:ParseFTSExpression]`,
      `[cjk_fts_search.go:prepareMessageFTSQuery]`,
      `[cjk_fts_runtime.go:ensureCJKFTS]`,
      `[trigram_pack.go:trigramPacker.pack]`,
      `[search_rank_walk.go:walkSearchRanks]`,
      `[search_content_walk.go:walkContentSessions]`,
      `[search_content_terms_anchor.go:buildTermsAnchorSQL]`,
      `[search_content_words_sql.go:WordRankedSQL]`,
      `[search_content_units.go:DB.lookupAnchorMeta]`,
      `[search_content_units.go:DB.classifyUnitlessHybridHits]`,
      `[search_content.go:RRFMerge]`,
      `[search_content.go:ContentSearchFilter.BuildSnippet]`,
      `[secret_scan.go:scanStoredSecretFindingsTx]`).
    - `QueryDialect` preserves SQL filter/sort/tree parity across SQLite,
      PostgreSQL, and ClickHouse, and `SystemPrefixRulesVersion` hashes
      `SystemMsgPrefixes` and `sqlSystemPrefixed` probe verdicts so ClickHouse
      can key cached system-prefix verdicts (`[query_dialect.go:QueryDialect]`,
      `[query_dialect.go:BuildSessionFilterSQL]`,
      `[system_prefix_version.go:SystemPrefixRulesVersion]`).
    - Usage and pricing persist 64-bit signed microdollars (`money.Money`), check
      overflow (`Inexact`/`money.ErrOverflow`), exclude
      `CopilotReportedCostSource` session-cost overrides when `HasModelFilter()`
      is set, allocate costs deterministically via
      `sortedUsageCostAllocationKeys`/`allocateUsageCostByKey`, and never
      double-count `session_usage_totals` or `session_plan_usage`
      (`[money_migration.go:migrateMoneyColumnsLocked]`,
      `[usage.go:getDailyUsageLegacy]`,
      `[usage_cost_allocation.go:allocateUsageCostByKey]`,
      `[session_usage_totals.go:SessionUsageTotal]`, `[schema.sql:L327-L361]`).
    - Usage cache generations (`usageCacheFormatVersion = 24`) use `.lease`
      `flock` files, `reset_epoch` rewind detection, CAS zone claims
      (`claimUsageZone`), `BEGIN IMMEDIATE` write serialization, detached worker
      contexts, `VACUUM INTO`-backed descending version upgrades
      (`seedUpgradedUsageCache`), per-transaction prepared statement caching
      (`usageStatementCache`), read-only candidate snapshots with `+-14h` date
      padding and `900`-row chunked loads (`captureUsageSnapshot`,
      `loadUsageQuerySessionRecords`), `usage_day_totals` /
      `usage_rollup_exceptions` folding (`readUsageDayTotals`,
      `readUsageTopSessions`, `usageRollupQuery`, `rankUsageRollupSnapshots`,
      `aggregateUsageRollupExceptions`), and
      `usage_rollup_build.go`/`usage_rollup_pricing.go` band-threshold pricing
      and SHA-256 pricing identities
      (`[usage_cache_schema.go:usageCacheManager.Generation]`,
      `[usage_cache_journal.go:usageCache.claimUsageZone]`,
      `[usage_cache_upgrade.go:seedUpgradedUsageCache]`,
      `[usage_cache_statements.go:usageStatementCache]`,
      `[usage_cache_candidates.go:DB.captureUsageSnapshot]`,
      `[usage_day_totals.go:readUsageDayTotals]`,
      `[usage_top_sessions.go:readUsageTopSessions]`,
      `[usage_rollup_query.go:usageCache.usageRollupQuery]`,
      `[usage_rollup_build.go:priceUsageFact]`,
      `[usage_rollup_pricing.go:usagePricingIdentities]`,
      `[usage_rollup_classify.go:classifyUsageRollupFacts]`).
    - Bounded in-memory/disk caches enforce byte budgets and invalidation:
      `boundedLRU` tracks byte totals under caller locks; `newActivityKeptMemo`
      (`128 MiB`), `activityCandidateMemo` (`128 MiB`), `sessionStatsFactsMemo`
      (`128 MiB`, immutable published facts keyed by
      `usage_session_changes.revision`), `keptAnalyticsWithIdentity`
      (`SavedPanel` + `trendsPartsDisk`), `keptDailyUsage` (skipping
      `Progress`/`Partial`/`CatchingUp` writes, sized via
      `DailyUsageResult.Bytes`/`TopSessionBytes`), and
      `activityReportCachedUsage` (loading `usage_facts` in `8192`-row blocks
      across `errgroup` readers) invalidate on version/project/reader-swap
      boundaries; `session_stats_buckets.go` pins schema-v1 `[lo, hi)` histogram
      edges (`[bounded_lru.go:boundedLRU]`,
      `[activityreport_kept.go:newActivityKeptMemo]`,
      `[activityreport_memo.go:activityCandidateMemo]`,
      `[activityreport_usage_cache.go:activityReportCachedUsage]`,
      `[analytics_kept.go:keptAnalyticsWithIdentity]`,
      `[usage_kept.go:DB.keptDailyUsage]`,
      `[usage_memo_bytes.go:DailyUsageResult.Bytes]`,
      `[session_stats_facts.go:sessionStatsFactsMemo]`,
      `[session_stats_buckets.go:assignBucket]`).
    - Reporting exports (`reporting_source.go`, `reporting_identity.go`,
      `reporting_joint.go`, `reporting_machines.go`, `reporting_replies.go`,
      `reporting_cursor_ledger.go`) pad usage scans by `+-14h`, reload full
      history for `CopilotReportedCostSource` multi-day allocation, resolve
      machine origins/aliases and deduplicate repeated Codex cloud sessions onto
      `activityCopy`, require a joint reporting schema
      (`export.IsJointReportingSchema`: `5`, `6`, `7`
      \[`ReportingCursorSchemaVersion`\], or `8`
      \[`ReportingTouchSchemaVersion`\]; `reporting_export.go` and
      `reporting_source.go` handle schema `7` Cursor ledgers/Codex cloud
      accounts and schema `8` reply-touch attribution) and a recorded local
      installation ID, isolate 1:1 local reply-touch attribution
      (`tool_calls.repository_touches` last-touch wins) and deduplicate
      `scopedReplyFirstSeen` across hours, and read UTC `cursor_account_polls`
      (`[reporting_export.go:reportingHoursFromMachineSource]`,
      `[reporting_source.go:DB.loadReportingExportSource]`,
      `[reporting_identity.go:partitionReportingProjects]`,
      `[reporting_joint.go:jointReportingHour]`,
      `[reporting_machines.go:loadReportingMachineIdentity]`,
      `[reporting_replies.go:loadReportingReplies]`,
      `[reporting_cursor_ledger.go:loadReportingCursorPolls]`).
    - Session summary exports (`session_export_usage.go`) pin `usage-cache-v24`
      read-only before opening the archive read transaction
      (`beginSessionExportSnapshot`), reject caches ahead of archive
      mutation/deletion revisions or exceeding
      `sessionExportMaxDirtyPropagation` (`4096`), and fall back to bounded raw
      batches (`sessionExportRawFallbackBatch = 250`); `SaveCodexRetryPage`
      skips writes when `ArchiveContent().OmitsToolContent()` and holds back the
      cursor (`awaitsRollout = true`) while a Codex session's root `cwd` is
      missing; `DB.FrictionErrorGroups` verifies `error_group_key` on
      `friction_findings` via `pragma_table_info`, returning
      `ErrFrictionGroupsUnavailable` on older schemas
      (`[session_export_usage.go:beginSessionExportSnapshot]`,
      `[session_export_usage.go:openSessionExportUsageCache]`,
      `[codex_retry_events.go:DB.SaveCodexRetryPage]`,
      `[friction_groups.go:DB.FrictionErrorGroups]`).
    - `recall_extract.go` enforces the privacy boundary (`is_automated = 0`,
      `secret_leak_count = 0`, `secrets_rules_version IN (...)`, no
      disqualifying `secret_findings`, `ended_at <= QuietCutoff`),
      `buildRecallEntryWhere` filters `RecallQuery.Agent` via `CSVFilterValues`
      (exact single match or `IN (...)`, no implicit aliasing), and
      `ReviewRecallEntry` requires `provenance_ok != 0` before approving
      `unreviewed_auto` entries (`[recall_extract.go:extractEligibleSessionSQL]`,
      `[recall.go:buildRecallEntryWhere]`,
      `[recall_review.go:DB.ReviewRecallEntry]`).
    - `EvaluateGovernedSessions`, `worktree_mappings.go`, and
      `ApplyWorktreeReclassification` protect manual
      `session_project_assignments`, isolate local
      `configured_worktree_mappings` to the local installation ID, and enforce
      optimistic locking (`ErrWorktreeMappingSetChanged`) on reclassification
      (`[configured_worktree_mappings.go:BindConfiguredWorktreeMappings]`,
      `[worktree_reclassification.go:DB.ApplyWorktreeReclassification]`).
    - `ApplyArtifactPublicationChanges`, `RecordArtifactCheckpointHeadOutcomes`,
      and `artifact_import_stage.go` enforce monotonic checkpoint
      floors/sequences, exact publication revisions/claims, and bounded
      queue/stage pages
      (`[artifact_publication.go:DB.ApplyArtifactPublicationChanges]`,
      `[artifact_import_stage.go:DB.RecordArtifactCheckpointLandingFromStage]`).

## Side Effects

- **Process-Global Initialization & State**:
    - `sqlite_memstatus.go` disables SQLite global memstatus via CGo
      `sqlite3_config(SQLITE_CONFIG_MEMSTATUS, 0)`; `sqlite_driver.go` registers
      `agentsview_sqlite3` / `agentsview_archive_sqlite3` and custom SQLite
      functions (`agentsview_*`, `jieba_dict`, `jieba_query`)
      (`[sqlite_memstatus.go:init]`, `[sqlite_driver.go:init]`).
    - `cjk_fts_runtime.go` discovers and hashes `libsimple` + 5 dictionary files
      on package init (`[cjk_fts_runtime.go:discoverSimpleFTSRuntime]`);
      `search_content_words_sql.go` builds `postgresWordCharacters` over
      `0..unicode.MaxRune`, `cjk_fts_search.go` initializes `cjkScripts`, and
      `conversation_usage.go` prebuilds `conversationUsageSchema` /
      `conversationUsageUpdateMarkSQL` at package init
      (`[search_content_words_sql.go:postgresWordCharacters]`,
      `[cjk_fts_search.go:cjkScripts]`,
      `[conversation_usage.go:conversationUsageSchema]`).
    - Package-level mutable caches/registries/hooks: `userPatternsMu`
      (`[automated.go:userPatternsMu]`), `usageLocationCache`
      (`[usage.go:usageLocationCache]`), `usageTimezoneIdentityCache`
      (`[usage_rollup.go:usageTimezoneIdentityCache]`), DB-scoped kept/LRU memos
      (`db.activityKept`, `db.activityMemo`, `db.analyticsKept`, `db.usageKept`,
      `db.usageFlights`, `db.sessionStatsFacts`, `db.usagePricing`,
      `usagePricingIdentities`) (`[activityreport_kept.go:keptActivityReport]`,
      `[activityreport_memo.go:activityCandidateMemo]`,
      `[analytics_kept.go:keptAnalyticsWithIdentity]`,
      `[usage_kept.go:DB.keptDailyUsage]`,
      `[session_stats_facts.go:DB.readSessionStatsFacts]`,
      `[usage_cache_candidates.go:DB.snapshotPricing]`,
      `[usage_rollup_pricing.go:usagePricingIdentities]`), and test hooks/vars
      (`[analytics_tools_parts.go:toolsPartsReadObserver]`,
      `[dashboard_parts.go:dashboardPartsReadObserver]`,
      `[trends_parts.go:SetTrendPartsReadObserver]`,
      `[substring_index.go:SetToolSubstringBatchRowsForTest]`,
      `[search_rank_walk.go:searchTierMatches]`,
      `[message_usage_counters.go:usageCounterFillBatchSize]`,
      `[usage_cache_source_pgtest.go:UsageCacheReader.SetWarmRetryDelayForTest]`).
- **SQLite Mutations, DDL, PRAGMAs & `ATTACH DATABASE`**:
    - Archive writes mutate all 102 schema tables, FTS5/trigram virtual tables
      (including `session_name_trigram_fts` and its triggers), triggers,
      `PRAGMA user_version`, `PRAGMA foreign_keys`, `PRAGMA journal_size_limit`,
      `PRAGMA wal_checkpoint(PASSIVE|TRUNCATE)`, `PRAGMA optimize`, `ANALYZE`,
      `VACUUM`, `VACUUM INTO`, and temporary tables
      (`usage_rollup_build_sessions`) (`[db.go:open]`, `[db.go:Vacuum]`,
      `[db.go:CheckpointWALTruncate]`,
      `[analytics_index.go:ensureAnalyticsIndexLocked]`, `[compact.go:Compact]`,
      `[recall_review_migration.go:migrateRecallReviewStateConstraintLocked]`,
      `[message_usage_counters.go:fillMessageUsageCounters]`,
      `[conversation_usage.go:ensureConversationUsageSchema]`,
      `[conversation_visible.go:ensureConversationVisibleSchema]`,
      `[usage_rollup_build.go:loadUsageRollupFacts]`).
    - Cross-archive and upgrade operations (`orphaned.go`, `staged_content.go`,
      `image_text.go`, `pricing.go`, `insights.go`, `recall.go`,
      `friction_digest.go`, `project_identity.go`, `worktree_mappings.go`,
      `sessions.go`, `usage_cache_source.go`, `usage_cache_upgrade.go`) execute
      `ATTACH DATABASE` / `DETACH DATABASE` on pinned connections.
    - Diagnostic/export helpers mutate in-memory slices/maps in place
      (`[reporting_identity.go:partitionReportingProjects]`,
      `[usage_rollup_query.go:rankUsageRollupSnapshots]`) and emit `log.Printf`
      / `pprof.Lookup("goroutine")` stack traces on WAL stalls or long reader
      waits (`[read_diagnostics.go:readRegistry.logOpenReads]`,
      `[wal_diagnostics.go:DB.walMaintenanceTick]`).
- **Separate Filesystem Storage, Cache DBs, Spools & Locks**:
    - `open` creates archive parent dirs; `Compact`, `RecoverCompactManifest`, and
      `walMaintenanceTick` inspect filesystem free space/device IDs/volume GUIDs
      (`[compact_space_unix.go:filesystemFreeBytes]`,
      `[compact_space_windows.go:filesystemFreeBytes]`), read `-wal` headers
      (`[wal_diagnostics.go:readWALGeneration]`), create staging dirs, write
      `compact-recovery.json`, hardlink/copy backups, chmod `0600`, fsync
      files/dirs, and atomically swap database files while deleting
      `-wal`/`-shm` sidecars (`[db.go:open]`, `[compact.go:Compact]`,
      `[compact_dir_unix.go:replaceInstalledFile]`,
      `[compact_dir_windows.go:replaceInstalledFile]`).
    - Usage-cache manager creates/opens persistent `usage-cache-v*.db` + `.lease`
      `flock` files (or temp `agentsview-usage-cache-*.db`), upgrades prior
      cache files via `VACUUM INTO`
      (`[usage_cache_upgrade.go:seedUsageCacheFrom]`), creates temp spool DBs
      (`agentsview-usage-facts-spool-*.db`), and deletes retired cache generations
      (`[usage_cache_schema.go:usageCacheManager.Generation]`,
      `[usage_cache_schema.go:retireUsageCacheGeneration]`,
      `[usage_cache_fill.go:newUsageFactSpool]`).
    - `kept.Disk` (`db.trendsDisk`) reads/writes/sweeps serialized
      analytics/trends/search part files on disk
      (`[trends_parts_sqlite.go:trendsPartsDisk]`, `[search.go:DB.Search]`,
      `[dashboard_parts.go:dashboardParts]`).
    - `tool_result_images.go` and `migrate_images.go` read/write content-addressed
      image assets under `AssetsDir()`
      (`[tool_result_images.go:projectToolResultImages]`,
      `[verify_assets.go:DB.VerifyAssets]`).
- **Background Goroutines, Channels & Locks**:
    - Spawns goroutines for WAL maintenance (`[db.go:startWALCheckpointLoop]`),
      compaction progress (`[compact.go:watchCompactProgress]`), usage-cache
      backfill/notifications/coverage/warm/rollups/retirement
      (`[usage_cache_background.go:DB.StartUsageCacheBackfill]`,
      `[usage_cache_fill.go:newUsageFillCoordinator]`,
      `[usage_cache_schema.go:usageCache.startDetachedWork]`,
      `[usage_cache_source.go:UsageCacheReader.startWarmLocked]`,
      `[usage_rollup.go:usageRollupCoordinator.ensureBatches]`),
      activity/trends/trigram workers
      (`[activityreport_usage_cache.go:loadActivityUsageFacts]`,
      `[trends_workers.go:NewTrendWorkers]`,
      `[activityreport.go:readActivityCandidates]`,
      `[trigram_pack.go:toolSubstringBuilder.packRows]`), and machine filter
      resolution (`[machine_labels.go:ResolveMachineFilter]`), and acquires
      `simpleFTSJiebaMu` during Han FTS queries
      (`[cjk_fts_search.go:prepareMessageFTSQueryWithCJK]`).
- **External Subprocesses & Network**:
    - `GetSessionStats` invokes `git.DiscoverRepos`, `git.AuthorEmail`,
      `git.AggregateLogCached` (`git` CLI + `git_cache`), and
      `git.AggregatePRsCached` (`gh` CLI GitHub API network call when
      `GHToken != ""`) (`[session_stats.go:computeOutcomeStats]`).

## Verification

- Run: `go test -tags fts5 ./internal/db/...`
