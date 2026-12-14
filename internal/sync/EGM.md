# sync

## Overview

`internal/sync` implements the session ingestion, filesystem watching,
reconciliation, incremental parsing, resync rebuild, and derived-signal
maintenance subsystem for AgentsView. It coordinates single-process exclusive
locking over SQLite archive mutations (`Engine`), OS-native and polling file
change detection (`Watcher`, `LiveActivityPoller`), incremental JSONL and Codex
checkpointed/staged parsing, S3 remote source materialization, and read-only
parse-drift auditing (`ParseDiff`).

## Interface

- Engine core, configuration, and lifecycle: `Emitter` (`[engine.go:Emitter]`),
  `EngineConfig` (`[engine.go:EngineConfig]`, including `WorkerRetryHandoff`
  and `OnRebuildDeferred func(WatchBatch) bool`), `SourceConfig`
  (`[engine_sources.go:SourceConfig]`), `Engine` (`[engine.go:Engine]`),
  `NewEngine` (`[engine.go:NewEngine]`), `(*Engine).Close`
  (`[engine.go:Engine.Close]`), `(*Engine).Machine`
  (`[engine.go:Engine.Machine]`), `(*Engine).ReconfigureSources`
  (`[engine_sources.go:Engine.ReconfigureSources]`),
  `(*Engine).SetSoleArchiveWriter`
  (`[engine.go:Engine.SetSoleArchiveWriter]`), `(*Engine).SetCheckpointAudit`
  (`[engine.go:Engine.SetCheckpointAudit]`), `(*Engine).NotifySessionsChanged`
  (`[engine.go:Engine.NotifySessionsChanged]`),
  `(*Engine).InvalidateEventDependentTrust`
  (`[opencode_storage_gate.go:Engine.InvalidateEventDependentTrust]`),
  `changedPathPassSummary`
  (`[changed_path_summary.go:changedPathPassSummary]`),
  `changedPathWithinAnyRoot`
  (`[classify_changed_path.go:changedPathWithinAnyRoot]`),
  `syncOperationDiagnostics`
  (`[operation_diagnostics.go:syncOperationDiagnostics]`), `syncOperation`
  (`[operation_diagnostics.go:syncOperation]`),
  `syncOperationHeartbeatInterval`
  (`[operation_diagnostics.go:syncOperationHeartbeatInterval]`),
  `(*Engine).beginSyncOperation`
  (`[operation_diagnostics.go:Engine.beginSyncOperation]`), `syncLockOwner`
  (`[sync_lock.go:syncLockOwner]`), `engineSyncLock.owner`
  (`[sync_lock.go:engineSyncLock]`).
- Discovery, deduplication, conversion, and validation helpers:
  `discoverProviderSources`
  (`[engine_discovery.go:Engine.discoverProviderSources]`),
  `expandClaudeDuplicateCandidates`
  (`[engine_claude_discovery.go:Engine.expandClaudeDuplicateCandidates]`),
  `dedupeClaudeDiscoveredFiles`
  (`[engine_claude_discovery.go:Engine.dedupeClaudeDiscoveredFiles]`),
  `classifyCodexIndexPath`
  (`[engine_codex_sources.go:Engine.classifyCodexIndexPath]`),
  `expandCodexProviderDuplicates`
  (`[engine_codex_sources.go:Engine.expandCodexProviderDuplicates]`),
  `dedupeDiscoveredFilesPreferNewestCodex`
  (`[engine_codex_sources.go:dedupeDiscoveredFilesPreferNewestCodex]`),
  `[engine_effective_stat.go:roocodeEffectiveStat]`,
  `[engine_effective_stat.go:clineEffectiveStat]`,
  `[engine_effective_stat.go:kiloLegacyEffectiveStat]`,
  `[engine_effective_stat.go:copilotEffectiveMtime]`,
  `[engine_effective_stat.go:reasonixEffectiveInfo]`,
  `[engine_effective_stat.go:vibeEffectiveInfo]`,
  `[engine_effective_stat.go:commandCodeEffectiveInfo]`,
  `isOpenCodeFormatStorageAgent`
  (`[engine_opencode_format.go:isOpenCodeFormatStorageAgent]`),
  `applyRemoteRewrites`
  (`[engine_session_convert.go:Engine.applyRemoteRewrites]`), `toDBSession`
  (`[engine_session_convert.go:toDBSession]`), `validateAndSanitize`
  (`[validate.go:validateAndSanitize]`), `computeSignalsFromMessages`
  (`[signal_compute.go:computeSignalsFromMessages]`).
- Full, scoped, changed-path, and single-session sync: `(*Engine).SyncAll`
  (`[engine.go:Engine.SyncAll]`), `(*Engine).SyncAllForceParse`
  (`[engine.go:Engine.SyncAllForceParse]`),
  `(*Engine).SyncAllForceParseAfterCache`
  (`[engine.go:Engine.SyncAllForceParseAfterCache]`), `(*Engine).SyncAllSince`
  (`[engine.go:Engine.SyncAllSince]`), `(*Engine).SyncRootsSince`
  (`[engine.go:Engine.SyncRootsSince]`), `(*Engine).SyncPaths`
  (`[engine.go:Engine.SyncPaths]`), `(*Engine).SyncPathsContext`
  (`[engine.go:Engine.SyncPathsContext]`), `(*Engine).ReparsePathsContext`
  (`[engine.go:Engine.ReparsePathsContext]`), `(*Engine).SyncCodexRetryLogs`
  (`[codex_retry_log.go:Engine.SyncCodexRetryLogs]`),
  `(*Engine).syncCodexRetryStores`
  (`[codex_retry_log.go:Engine.syncCodexRetryStores]`), `ChangedPathPlan`
  (`[changed_path_plan.go:ChangedPathPlan]`), `ChangedPathPruneScope`
  (`[changed_path_plan.go:ChangedPathPruneScope]`),
  `(*Engine).PlanChangedPathsContext`
  (`[changed_path_plan.go:Engine.PlanChangedPathsContext]`),
  `(*ChangedPathPlan).PruneScope`
  (`[changed_path_plan.go:ChangedPathPlan.PruneScope]`),
  `(*ChangedPathPlan).CountCachedSuppressedInputs`
  (`[changed_path_plan.go:ChangedPathPlan.CountCachedSuppressedInputs]`),
  `ChangedPathSyncResult` (`[changed_path_sync.go:ChangedPathSyncResult]`),
  `ChangedPathSyncOptions` (`[changed_path_sync.go:ChangedPathSyncOptions]`),
  `(*Engine).SyncChangedPathPlanContext`
  (`[changed_path_sync.go:Engine.SyncChangedPathPlanContext]`),
  `(*Engine).SyncChangedPathPlanWithOptionsContext`
  (`[changed_path_sync.go:Engine.SyncChangedPathPlanWithOptionsContext]`),
  `(*Engine).SyncSingleSession` (`[engine.go:Engine.SyncSingleSession]`),
  `(*Engine).SyncSingleSessionContext`
  (`[engine.go:Engine.SyncSingleSessionContext]`),
  `(*Engine).RefreshSessionByIDContext`
  (`[engine.go:Engine.RefreshSessionByIDContext]`), `ErrSourceFileNotFound`
  (`[engine.go:ErrSourceFileNotFound]`), `(*Engine).FindSourceFile`
  (`[engine.go:Engine.FindSourceFile]`), `(*Engine).SourceMtime`
  (`[engine.go:Engine.SourceMtime]`), `ErrSessionRefreshNotStarted`
  (`[session_subagents.go:ErrSessionRefreshNotStarted]`),
  `(*Engine).SyncSessionWithSubagentsContext`
  (`[session_subagents.go:Engine.SyncSessionWithSubagentsContext]`),
  `(*Engine).TrySyncSessionWithSubagentsContext`
  (`[session_subagents.go:Engine.TrySyncSessionWithSubagentsContext]`),
  `(*Engine).RefreshSessionWithSubagentsContext`
  (`[session_subagents.go:Engine.RefreshSessionWithSubagentsContext]`),
  `(*Engine).SyncAttachedSource`
  (`[archive_source.go:Engine.SyncAttachedSource]`),
  `(*Engine).SyncS3SubagentTranscriptsContext`
  (`[s3_source.go:Engine.SyncS3SubagentTranscriptsContext]`),
  `FirstImportPendingKey` (`[first_import.go:FirstImportPendingKey]`),
  `(*Engine).RunFirstImport` (`[first_import.go:Engine.RunFirstImport]`).
- Resync rebuilds, contributors, startup coordination, and locking:
  `(*Engine).ResyncAll` (`[engine.go:Engine.ResyncAll]`),
  `(*Engine).ResyncAllWithOptions`
  (`[engine.go:Engine.ResyncAllWithOptions]`), `(*Engine).ResyncTempPath`
  (`[engine.go:Engine.ResyncTempPath]`), `(*Engine).ResyncBuild`
  (`[engine.go:Engine.ResyncBuild]`), `(*Engine).SwapResyncDatabase`
  (`[engine.go:Engine.SwapResyncDatabase]`), `(*Engine).ResetCachesAfterSwap`
  (`[engine.go:Engine.ResetCachesAfterSwap]`), `(*Engine).ReloadSkipCache`
  (`[engine.go:Engine.ReloadSkipCache]`), `(*Engine).NotifyRebuildDeferred`
  (`[engine.go:Engine.NotifyRebuildDeferred]`), `(*Engine).QueueWorkerRetries`
  (`[engine.go:Engine.QueueWorkerRetries]`), `RebuildCleanup`
  (`[engine.go:RebuildCleanup]`), `RebuildCommitter`
  (`[engine.go:RebuildCommitter]`), `(*Engine).SyncThenRun`
  (`[engine.go:Engine.SyncThenRun]`), `(*Engine).SyncThenRunWithRebuild`
  (`[engine.go:Engine.SyncThenRunWithRebuild]`), `ErrUnifiedRebuildAborted`
  (`[rebuild_contributor.go:ErrUnifiedRebuildAborted]`), `RebuildContributor`
  (`[rebuild_contributor.go:RebuildContributor]`), `RebuildOptions`
  (`[rebuild_contributor.go:RebuildOptions]`), `RebuildPhaseStats`
  (`[rebuild_contributor.go:RebuildPhaseStats]`), `RebuildContributorError`
  (`[rebuild_contributor.go:RebuildContributorError]`),
  `(*Engine).ReleaseStartupMaintenance`
  (`[engine.go:Engine.ReleaseStartupMaintenance]`),
  `(*Engine).RecordStartupReconciled`
  (`[engine.go:Engine.RecordStartupReconciled]`),
  `(*Engine).RecordStartupReconciledExclusive`
  (`[engine.go:Engine.RecordStartupReconciledExclusive]`),
  `(*Engine).FinishStartupReconciled`
  (`[engine.go:Engine.FinishStartupReconciled]`),
  `(*Engine).StartupReconciled` (`[engine.go:Engine.StartupReconciled]`),
  `(*Engine).RunStartupMaintenance`
  (`[engine.go:Engine.RunStartupMaintenance]`),
  `(*Engine).RunStartupSyncFallback`
  (`[engine.go:Engine.RunStartupSyncFallback]`), `WithStartupReconciliation`
  (`[engine.go:WithStartupReconciliation]`), `ErrSyncInProgress`
  (`[engine.go:ErrSyncInProgress]`), `(*Engine).RunExclusive`
  (`[engine.go:Engine.RunExclusive]`), `(*Engine).RunExclusiveCtx`
  (`[engine.go:Engine.RunExclusiveCtx]`), `(*Engine).HoldExclusiveCtx`
  (`[engine.go:Engine.HoldExclusiveCtx]`), `(*Engine).TryRunExclusive`
  (`[engine.go:Engine.TryRunExclusive]`), `(*Engine).RunExclusiveFlushed`
  (`[engine.go:Engine.RunExclusiveFlushed]`), `(*Engine).SettleForPush`
  (`[engine.go:Engine.SettleForPush]`), `WithWriteTurn`
  (`[write_turn.go:WithWriteTurn]`), `HoldWriteTurn`
  (`[write_turn.go:HoldWriteTurn]`).
- Root reconciliation, poll scanning, and filesystem watching:
  `ReconciliationResult` (`[engine.go:ReconciliationResult]`),
  `(*Engine).LastReconciliationResult`
  (`[engine.go:Engine.LastReconciliationResult]`), `ReconciliationMetrics`
  (`[reconciliation_spool.go:ReconciliationMetrics]`),
  `(*reconciliationSpool).Count`
  (`[reconciliation_spool.go:reconciliationSpool.Count]`),
  `reconciliationAuthority`
  (`[discovery_reconciliation.go:reconciliationAuthority]`),
  `reconciliationBaselineTracker`
  (`[engine_reconcile_baseline.go:reconciliationBaselineTracker]`),
  `incompleteReconciliationError`
  (`[engine.go:incompleteReconciliationError]`, with
  `ReconciliationRetryDeferOnly`, `ReconciliationRetryFileOnly`,
  `ReconciliationRetryYieldOnly`, `ReconciliationRetryRoots`,
  `ReconciliationRetryPaths`, `ReconciliationRetryOverflow`),
  `ProviderRootsGroup` (`[engine.go:ProviderRootsGroup]`),
  `(*Engine).ReconcileWatchRoots` (`[engine.go:Engine.ReconcileWatchRoots]`),
  `(*Engine).ReconcileStartupWatchRoots`
  (`[engine.go:Engine.ReconcileStartupWatchRoots]`),
  `(*Engine).ReconcileWatchRootsWithStats`
  (`[engine.go:Engine.ReconcileWatchRootsWithStats]`),
  `(*Engine).ReconcileProviderRoots`
  (`[engine.go:Engine.ReconcileProviderRoots]`),
  `(*Engine).ReconcileProviderRootsGrouped`
  (`[engine.go:Engine.ReconcileProviderRootsGrouped]`),
  `(*Engine).ReconcileWatchRootsAfterLostEvents`
  (`[engine.go:Engine.ReconcileWatchRootsAfterLostEvents]`),
  `(*Engine).ReconciliationRootsForAgent`
  (`[engine.go:Engine.ReconciliationRootsForAgent]`),
  `(*Engine).HasActiveSessionSourceBelow`
  (`[engine.go:Engine.HasActiveSessionSourceBelow]`),
  `(*Engine).ForgetPollScans` (`[poll_scan.go:Engine.ForgetPollScans]`),
  `(*Engine).PollProviderRootsGrouped`
  (`[poll_scan.go:Engine.PollProviderRootsGrouped]`), `pollScanFileSignature`
  (`[poll_scan_signature.go:pollScanFileSignature]`,
  `[poll_scan_signature_windows.go:pollScanFileSignature]`), `Watcher`
  (`[watcher.go:Watcher]`), `WatcherOptions` (`[watcher.go:WatcherOptions]`),
  `NewWatcher` (`[watcher.go:NewWatcher]`), `NewWatcherWithInterval`
  (`[watcher.go:NewWatcherWithInterval]`), `NewWatcherWithCallback`
  (`[watcher.go:NewWatcherWithCallback]`), `newWatchBackend`
  (`[watch_backend_factory_other.go:newWatchBackend]`),
  `watchDepthShouldDropEvent` (`[watch_depth.go:watchDepthShouldDropEvent]`),
  `RecursiveWatchResult` (`[watcher.go:RecursiveWatchResult]`),
  `WatchItemType` (`[watcher.go:WatchItemType]`, `[watcher.go:ItemIsUnknown]`,
  `[watcher.go:ItemIsFile]`, `[watcher.go:ItemIsDir]`), `WatchRename`
  (`[watcher.go:WatchRename]`), `WatchSyncReasons`
  (`[watch_sync_reasons.go:WatchSyncReasons]`), `(WatchSyncReasons).String`
  (`[watch_sync_reasons.go:WatchSyncReasons.String]`), `WatchBatch`
  (`[watcher.go:WatchBatch]`, with `Reasons`), `WatchCallback`
  (`[watcher.go:WatchCallback]`), `PollingScope`
  (`[watcher.go:PollingScope]`), `FSNotifyFolderPollingPrefix`
  (`[watcher.go:FSNotifyFolderPollingPrefix]`), `PollingObligation`
  (`[watcher.go:PollingObligation]`), `WatchRetryError`
  (`[watcher.go:WatchRetryError]`), `WatchScope`
  (`[watch_backend.go:WatchScope]`), `WatchRoot`
  (`[watch_backend.go:WatchRoot]`),
  `directBackendEventSink.RetainAuthoritative(backendLifecycleToken, WatchSyncReasons)`
  (`[watch_backend.go:directBackendEventSink]`,
  `[watcher.go:watchEventSink.RetainAuthoritative]`), `MergeExtraDirectories`
  (`[watch_backend.go:MergeExtraDirectories]`), `MergeWatchDepth`
  (`[watch_backend.go:MergeWatchDepth]`), `(*Watcher).RegisterRoots`
  (`[watch_backend.go:Watcher.RegisterRoots]`), `(*Watcher).SetRootAgents`
  (`[watcher.go:Watcher.SetRootAgents]`), `(*Watcher).WatchRecursive`
  (`[watcher.go:Watcher.WatchRecursive]`), `(*Watcher).WatchRecursiveBudgeted`
  (`[watcher.go:Watcher.WatchRecursiveBudgeted]`), `(*Watcher).WatchShallow`
  (`[watcher.go:Watcher.WatchShallow]`), `(*Watcher).Start`
  (`[watcher.go:Watcher.Start]`), `(*Watcher).StartCollecting`
  (`[watcher.go:Watcher.StartCollecting]`), `(*Watcher).QueueRetryBatch`
  (`[watcher.go:Watcher.QueueRetryBatch]`), `(*Watcher).OpenDispatch`
  (`[watcher.go:Watcher.OpenDispatch]`), `(*Watcher).PauseDispatch`
  (`[watcher.go:Watcher.PauseDispatch]`), `(*Watcher).FlushPending`
  (`[watcher.go:Watcher.FlushPending]`), `(*Watcher).FlushPendingAndRetry`
  (`[watcher.go:Watcher.FlushPendingAndRetry]`), `(*Watcher).Stop`
  (`[watcher.go:Watcher.Stop]`), `WatchBatchPromotionReason`
  (`[watch_batch_accumulator.go:WatchBatchPromotionReason]`,
  `[watch_batch_accumulator.go:WatchBatchPromotionEntryLimit]`,
  `[watch_batch_accumulator.go:WatchBatchPromotionByteLimit]`),
  `WatchRecoveryScope` (`[watch_batch_accumulator.go:WatchRecoveryScope]`),
  `WatchBatchAccumulator`
  (`[watch_batch_accumulator.go:WatchBatchAccumulator]`,
  `[watch_batch_accumulator.go:WatchBatchAccumulator.Add]`,
  `[watch_batch_accumulator.go:WatchBatchAccumulator.Take]`,
  `[watch_batch_accumulator.go:WatchBatchAccumulator.Empty]`),
  `NewWatchBatchAccumulator`
  (`[watch_batch_accumulator.go:NewWatchBatchAccumulator]`),
  `WatchBatchSyncer` (`[watch_batch_sync.go:WatchBatchSyncer]`),
  `ValidateWatchBatch` (`[watch_batch_sync.go:ValidateWatchBatch]`),
  `ApplyWatchBatch` (`[watch_batch_sync.go:ApplyWatchBatch]`),
  `(*Engine).SyncWatchBatchThenRun`
  (`[watch_batch_sync.go:Engine.SyncWatchBatchThenRun]`), `LiveInterval`
  (`[interval_override.go:LiveInterval]`), `IntervalOverride`
  (`[interval_override.go:IntervalOverride]`,
  `[interval_override.go:IntervalOverride.Hold]`,
  `[interval_override.go:IntervalOverride.Value]`,
  `[interval_override.go:IntervalOverride.Current]`).
- Live activity polling: `LiveActivityPoller`
  (`[live_activity.go:LiveActivityPoller]`,
  `[live_activity.go:LiveActivityPoller.SetRecentLookup]`,
  `[live_activity.go:LiveActivityPoller.PollOnce]`,
  `[live_activity.go:LiveActivityPoller.SetGap]`,
  `[live_activity.go:LiveActivityPoller.PollNow]`,
  `[live_activity.go:LiveActivityPoller.Run]`), `NewLiveActivityPoller`
  (`[live_activity.go:NewLiveActivityPoller]`), `DBLiveActivityLookup`
  (`[live_activity.go:DBLiveActivityLookup]`), `DBRecentSessionLookup`
  (`[live_activity.go:DBRecentSessionLookup]`), `LiveActivitySource`
  (`[live_activity.go:LiveActivitySource]`), `LiveActivityLookup`
  (`[live_activity.go:LiveActivityLookup]`), `LiveActivitySync`
  (`[live_activity.go:LiveActivitySync]`), `LiveActivityRecentSession`
  (`[live_activity.go:LiveActivityRecentSession]`), `LiveActivityRecentLookup`
  (`[live_activity.go:LiveActivityRecentLookup]`), `LiveActivityTarget`
  (`[live_activity.go:LiveActivityTarget]`), `LiveActivityPollStats`
  (`[live_activity.go:LiveActivityPollStats]`), `readActivityHints`
  (`[activity_hint_reader.go:readActivityHints]`).
- Annotations, signals, friction, secrets, titles, origin metadata, and caches:
  `(*Engine).ApplyWorktreeReclassification`
  (`[engine.go:Engine.ApplyWorktreeReclassification]`),
  `(*Engine).ApplyWorktreeProjectMappings`
  (`[engine.go:Engine.ApplyWorktreeProjectMappings]`),
  `(*Engine).AssignSessionProject`
  (`[engine.go:Engine.AssignSessionProject]`),
  `(*Engine).ClearSessionProjectAssignment`
  (`[engine.go:Engine.ClearSessionProjectAssignment]`),
  `(*Engine).SetSessionLabels` (`[engine.go:Engine.SetSessionLabels]`),
  `(*Engine).UpdateSessionLabels` (`[engine.go:Engine.UpdateSessionLabels]`),
  `(*Engine).WriteSessionParent` (`[engine.go:Engine.WriteSessionParent]`),
  `(*Engine).BackfillProjectIdentitySnapshots`
  (`[engine.go:Engine.BackfillProjectIdentitySnapshots]`),
  `(*Engine).FlushSignals` (`[engine.go:Engine.FlushSignals]`),
  `(*Engine).RecomputeSignals` (`[engine.go:Engine.RecomputeSignals]`),
  `(*Engine).BackfillSignalComputer`
  (`[engine.go:Engine.BackfillSignalComputer]`),
  `(*Engine).ReviewFrictionSession`
  (`[friction_compute.go:Engine.ReviewFrictionSession]`),
  `(*Engine).BackfillFriction`
  (`[friction_compute.go:Engine.BackfillFriction]`),
  `(*Engine).DrainStaleFrictionLocked`
  (`[friction_compute.go:Engine.DrainStaleFrictionLocked]`),
  `(*Engine).ReconcileCommitTrailers`
  (`[commit_trailers.go:Engine.ReconcileCommitTrailers]`), `SecretScanBytes`
  (`[secret_scan.go:SecretScanBytes]`), `SecretScanInput`
  (`[secret_scan.go:SecretScanInput]`, with `EndedBefore`, `Projects`,
  `ExcludeProjects`, `ExcludeAutomated`, `Limit`, `ReplaceableVersions`,
  `NewestEndedFirst`), `SecretScanProgress`
  (`[secret_scan.go:SecretScanProgress]`), `SecretScanSummary`
  (`[secret_scan.go:SecretScanSummary]`, with `Listed`),
  `(*Engine).ScanSecrets` (`[secret_scan.go:Engine.ScanSecrets]`),
  `OriginMetadataProvider` (`[origin_metadata.go:OriginMetadataProvider]`),
  `(*Engine).RefreshSourceIdentities`
  (`[source_identities.go:Engine.RefreshSourceIdentities]`),
  `(*Engine).SnapshotAntigravityTitleStates`
  (`[antigravity_titles.go:Engine.SnapshotAntigravityTitleStates]`),
  `(*Engine).InjectAntigravityTitleStates`
  (`[antigravity_titles.go:Engine.InjectAntigravityTitleStates]`),
  `(*Engine).reconcileNativeTitlesLocked`
  (`[native_titles.go:Engine.reconcileNativeTitlesLocked]`),
  `(*Engine).PendingSubagentLinks`
  (`[changed_session_links.go:Engine.PendingSubagentLinks]`),
  `(*Engine).PendingSubagentLinksExclusive`
  (`[changed_session_links.go:Engine.PendingSubagentLinksExclusive]`),
  `(*Engine).RetainSubagentLinkRetry`
  (`[changed_session_links.go:Engine.RetainSubagentLinkRetry]`),
  `(*Engine).RetainSubagentLinkRetryExclusive`
  (`[changed_session_links.go:Engine.RetainSubagentLinkRetryExclusive]`),
  `(*Engine).SetSubagentLinkRetryExclusive`
  (`[changed_session_links.go:Engine.SetSubagentLinkRetryExclusive]`),
  `SplitProviderSkipCachePath`
  (`[engine_skip_cache.go:SplitProviderSkipCachePath]`),
  `(*Engine).InjectSkipCache`
  (`[engine_skip_cache.go:Engine.InjectSkipCache]`),
  `(*Engine).SnapshotSkipCache`
  (`[engine_skip_cache.go:Engine.SnapshotSkipCache]`),
  `(*Engine).SnapshotRetrySafeSkipCache`
  (`[engine_skip_cache.go:Engine.SnapshotRetrySafeSkipCache]`),
  `(*Engine).ResetFailureCache`
  (`[engine_skip_cache.go:Engine.ResetFailureCache]`),
  `(*Engine).ProviderStatHasher` (`[engine.go:Engine.ProviderStatHasher]`),
  `(*Engine).StagedProviderStatHashes`
  (`[engine.go:Engine.StagedProviderStatHashes]`),
  `(*Engine).ResetStagedProviderStatHashes`
  (`[engine.go:Engine.ResetStagedProviderStatHashes]`),
  `IsVisualStudioCopilotSkipPath`
  (`[engine.go:IsVisualStudioCopilotSkipPath]`), `ComputeHash`
  (`[hash.go:ComputeHash]`), `ComputeFileHash` (`[hash.go:ComputeFileHash]`),
  `ComputeFileHashPrefix` (`[hash.go:ComputeFileHashPrefix]`),
  `getFileIdentity` (`[identity.go:getFileIdentity]`,
  `[identity_windows.go:getFileIdentity]`), `fileChangeTime`
  (`[change_time_darwin.go:fileChangeTime]`,
  `[change_time_linux.go:fileChangeTime]`,
  `[change_time_other.go:fileChangeTime]`,
  `[change_time_windows.go:fileChangeTime]`), `stagingDirFreeBytes`
  (`[staging_space_other.go:stagingDirFreeBytes]`,
  `[staging_space_unix.go:stagingDirFreeBytes]`,
  `[staging_space_windows.go:stagingDirFreeBytes]`).
- Progress, stats, and parse-diff auditing: `Phase` (`[progress.go:Phase]`,
  `[progress.go:PhaseIdle]`, `[progress.go:PhaseOpeningDatabase]`,
  `[progress.go:PhaseDiscovering]`, `[progress.go:PhasePreparingResync]`,
  `[progress.go:PhaseSyncing]`, `[progress.go:PhaseFinalizing]`,
  `[progress.go:PhaseCopyingMetadata]`, `[progress.go:PhaseCopyingOrphans]`,
  `[progress.go:PhaseReclassifying]`, `[progress.go:PhaseRebuildingSearch]`,
  `[progress.go:PhaseSwappingDatabase]`, `[progress.go:PhaseDone]`),
  `Progress` (`[progress.go:Progress]`, `[progress.go:Progress.Percent]`),
  `ProgressFunc` (`[progress.go:ProgressFunc]`), `SyncResult`
  (`[progress.go:SyncResult]`), `SyncStats` (`[progress.go:SyncStats]`,
  `[engine.go:SyncStats.AuthoritativeDiscoveryComplete]`,
  `[engine.go:SyncStats.ProcessingComplete]`,
  `[engine.go:SyncStats.ProcessingCompleteOrRetrying]`,
  `[progress.go:SyncStats.ChangedArchive]`,
  `[progress.go:SyncStats.PlaceholdersDeleted]`,
  `[progress.go:SyncStats.SetPlaceholdersDeleted]`,
  `[progress.go:SyncStats.OnlyFileFailures]`,
  `[progress.go:SyncStats.AbortCause]`,
  `[progress.go:SyncStats.IncompleteCause]`,
  `[progress.go:SyncStats.DeferredRetryBatch]`,
  `[progress.go:SyncStats.SetDeferredRetryBatch]`,
  `[progress.go:SyncStats.FileRetryBatch]`,
  `[progress.go:SyncStats.SetFileRetryBatch]`,
  `[progress.go:SyncStats.RecordSkip]`,
  `[progress.go:SyncStats.RecordSynced]`,
  `[progress.go:SyncStats.RecordCwdUpdated]`,
  `[progress.go:SyncStats.RecordLinksUpdated]`,
  `[progress.go:SyncStats.RecordFailed]`,
  `[rebuild_contributor.go:SyncStats.Merge]`), `AnomalyStats`
  (`[progress.go:AnomalyStats]`, `[progress.go:AnomalyStats.IsZero]`,
  `[progress.go:AnomalyStats.RecordUnsupportedSourceLayouts]`,
  `[progress.go:AnomalyStats.RecordMalformedLines]`,
  `[progress.go:AnomalyStats.RecordUnknownSchemaSessions]`,
  `[progress.go:AnomalyStats.RecordGenMetadataWithoutUsage]`), `SanitizeStats`
  (`[progress.go:SanitizeStats]`, `[progress.go:SanitizeStats.Total]`,
  `[progress.go:SanitizeStats.IsZero]`), `PhaseStats`
  (`[profile.go:PhaseStats]`, `[profile.go:PhaseStats.Reset]`,
  `[profile.go:PhaseStats.Log]`), `(*Engine).LastSync`
  (`[engine.go:Engine.LastSync]`), `(*Engine).LastSyncStats`
  (`[engine.go:Engine.LastSyncStats]`), `(*Engine).LastSyncStartedAt`
  (`[engine.go:Engine.LastSyncStartedAt]`), `(*Engine).LastSyncFinishedAt`
  (`[engine.go:Engine.LastSyncFinishedAt]`), `(*Engine).CurrentProgress`
  (`[engine.go:Engine.CurrentProgress]`), `(*Engine).UpdateProgress`
  (`[engine.go:Engine.UpdateProgress]`), `(*Engine).FinishProgress`
  (`[engine.go:Engine.FinishProgress]`), `(*Engine).PhaseStats`
  (`[engine.go:Engine.PhaseStats]`), `ParseDiffOptions`
  (`[parsediff.go:ParseDiffOptions]`), `NewDiffEngine`
  (`[parsediff.go:NewDiffEngine]`), `(*Engine).ParseDiff`
  (`[parsediff.go:Engine.ParseDiff]`), `DiffClass`
  (`[parsediff_report.go:DiffClass]`, `[parsediff_report.go:DiffIdentical]`,
  `[parsediff_report.go:DiffChanged]`,
  `[parsediff_report.go:DiffPendingResync]`,
  `[parsediff_report.go:DiffNewOnDisk]`,
  `[parsediff_report.go:DiffParseError]`, `[parsediff_report.go:DiffExcluded]`,
  `[parsediff_report.go:DiffNeedsRetry]`, `[parsediff_report.go:DiffSkipped]`,
  `[parsediff_report.go:DiffRaced]`,
  `[parsediff_report.go:DiffIncrementalSkew]`), `FieldDiff`
  (`[parsediff_report.go:FieldDiff]`,
  `[parsediff_report.go:FieldMessageCount]`,
  `[parsediff_report.go:FieldUserMessageCount]`,
  `[parsediff_report.go:FieldFirstMessage]`,
  `[parsediff_report.go:FieldSessionName]`,
  `[parsediff_report.go:FieldStartedAt]`, `[parsediff_report.go:FieldEndedAt]`,
  `[parsediff_report.go:FieldModels]`,
  `[parsediff_report.go:FieldTotalOutputTokens]`,
  `[parsediff_report.go:FieldPeakContextTokens]`,
  `[parsediff_report.go:FieldMessageTokens]`,
  `[parsediff_report.go:FieldMessageContent]`,
  `[parsediff_report.go:FieldMessageMetadata]`,
  `[parsediff_report.go:FieldToolCalls]`,
  `[parsediff_report.go:FieldUsageEventCount]`,
  `[parsediff_report.go:FieldUsageEventTotals]`,
  `[parsediff_report.go:FieldTerminationStatus]`,
  `[parsediff_report.go:FieldAgentLabel]`,
  `[parsediff_report.go:FieldEntrypoint]`,
  `[parsediff_report.go:FieldSessionKind]`, `[parsediff_report.go:FieldCwd]`,
  `[parsediff_report.go:FieldGitBranch]`,
  `[parsediff_report.go:FieldPRLinks]`,
  `[parsediff_report.go:FieldParentSessionID]`,
  `[parsediff_report.go:FieldRelationshipType]`,
  `[parsediff_report.go:FieldSourceSessionID]`,
  `[parsediff_report.go:FieldForkedFromSessionID]`,
  `[parsediff_report.go:FieldSourceVersion]`,
  `[parsediff_report.go:FieldTranscriptFidelity]`,
  `[parsediff_report.go:FieldGroupKey]`,
  `[parsediff_report.go:FieldParserMalformedLines]`,
  `[parsediff_report.go:FieldIsTruncated]`,
  `[parsediff_report.go:FieldPresence]`,
  `[parsediff_compare.go:compareSessionFields]`), `SessionDiff`
  (`[parsediff_report.go:SessionDiff]`), `ParseDiffTotals`
  (`[parsediff_report.go:ParseDiffTotals]`), `ParseDiffReport`
  (`[parsediff_report.go:ParseDiffReport]`,
  `[parsediff_report.go:ParseDiffReport.HasFailures]`,
  `[parsediff_report.go:ParseDiffReport.VacuousResync]`),
  `compareStoredSession` (`[parsediff_compare.go:Engine.compareStoredSession]`),
  `classifyParseDiffSession`
  (`[parsediff_compare.go:classifyParseDiffSession]`).
- Subdirectories:
    - `./failurecache/EGM.md`: Concurrency-safe in-memory and SQLite-persisted
      cache of non-transient source parse failures.

## Invariants

- **Single-writer engine serialization, live-handoff fairness, and operation
  diagnostics**: `Engine.syncMu` (`engineSyncLock`) serializes all
  archive-mutating sync, resync, reconciliation, and trailer passes with
  priority FIFO (`LockLive` ahead of maintenance waiters), while `passGate`,
  `handoffLive`, and `drainLivePaths` coordinate concurrent worker reads,
  state suspension, and flat in-pass watcher path draining
  (`[engine.go:Engine]`, `[sync_lock.go:engineSyncLock]`,
  `[pass_gate.go:passGate]`, `[pass_handoff.go:Engine.handoffLive]`,
  `[live_inbox.go:Engine.drainLivePaths]`). After a live handoff,
  `handoffPassState.startTurn` / `turnLeft` and `Engine.passTurnAfter` owe the
  resumed pass running time during which `passGate.admit` and
  `collectAndBatchWithOptions` do not yield to new live arrivals, while
  `syncLockWaiter.suspended` in `engineSyncLock.yieldLive` queues post-yield
  live arrivals behind the suspended pass so sustained live bursts cannot
  starve it (`[pass_handoff.go:handoffPassState.startTurn]`,
  `[pass_handoff.go:handoffPassState.turnLeft]`,
  `[pass_handoff.go:Engine.passTurnAfter]`, `[pass_gate.go:passGate.admit]`,
  `[sync_lock.go:syncLockWaiter]`, `[sync_lock.go:engineSyncLock.yieldLive]`).
  When secondary live callbacks saturate (`liveBusy >= maxLivePathHandoffs`),
  `Watcher.loop` gates pending independent paths through
  `watchEventSink.releaseLive` / `revokeLive` so `drainLivePaths` drains them
  in place via `takeReleasedPaths`, while `FlushPending` /
  `FlushPendingAndRetry` (`Watcher.flush`) split non-overlapping independent
  paths via `splitFlushPaths` and hand them off through
  `watchEventSink.offerFlushLive` (consumed first by `drainLivePaths` via
  `takeFlushLive`, or reclaimed by `Watcher.loop` via `takeFlushLive` when the
  primary callback finishes before draining) (`[watcher.go:Watcher.loop]`,
  `[watcher.go:Watcher.flush]`, `[watcher.go:splitFlushPaths]`,
  `[watcher.go:watchEventSink.releaseLive]`,
  `[watcher.go:watchEventSink.revokeLive]`,
  `[watcher.go:watchEventSink.takeReleasedPaths]`,
  `[watcher.go:watchEventSink.offerFlushLive]`,
  `[watcher.go:watchEventSink.takeFlushLive]`,
  `[live_inbox.go:Engine.drainLivePaths]`). Across yields and in-place live
  drains, `syncOperation` transfers diagnostic lock ownership via
  `beforeYield` / `afterYield` and isolates nested work via `detach` /
  `attach`, while `finish` stops the `syncOperation.run` observer before
  releasing `syncMu` (`[operation_diagnostics.go:syncOperation.beforeYield]`,
  `[operation_diagnostics.go:syncOperation.afterYield]`,
  `[operation_diagnostics.go:syncOperation.detach]`,
  `[operation_diagnostics.go:syncOperation.attach]`,
  `[operation_diagnostics.go:syncOperation.finish]`). `Emitter.Emit` and
  `FlushSignals` callers must never hold `syncMu` (all public sync methods
  release `syncMu` before `emit` via LIFO defers, and `FlushSignals` acquires
  `syncMu` inside `signalScheduler`) (`[engine.go:Engine.FlushSignals]`,
  `[engine.go:Engine.ResyncAll]`, `[signal_schedule.go:signalScheduler]`).
  `Engine.skipMu` orders strictly inside `persistSkipCacheInto` without
  holding `skipMu` across `ReplaceSkippedFiles`, and `e.failures` is updated
  before taking `skipMu`
  (`[engine_skip_cache.go:Engine.persistSkipCacheInto]`,
  `[engine_skip_cache.go:Engine.clearSkipInMemory]`).
- **Watcher lock hierarchy and non-blocking callbacks**: On `Watcher`,
  `lifecycleMu` precedes `rootAgentsMu.RLock` and is released before invoking
  `onPollingRequired`/`onCoverageDegraded` (`[watcher.go:Watcher.start]`). On
  `fsnotifyBackend`, lock order is `pollingMu -> watchMu -> rootsMu/depthMu`
  with polling callbacks outside locks
  (`[watch_backend_fsnotify.go:fsnotifyBackend]`). On macOS FSEvents/shallow
  watchers, callbacks (`consumeFSEvents`, `darwinShallowWatcher.consume`) and
  `watchDepthShouldDropEvent` must perform zero filesystem I/O and
  `stream.Close()` must be called outside `w.mu`
  (`[watch_backend_factory_darwin.go:darwinWatchBackend.consumeFSEvents]`,
  `[watch_backend_shallow_darwin.go:darwinShallowWatcher.consume]`,
  `[watch_depth.go:watchDepthShouldDropEvent]`).
- **Source-sync enforcement and force-parse read-only guard**: When
  `RequireSourceSync` fails with an error other than `ErrArchiveOnly` under
  `ArchiveReparse`, `NewEngine` disables all provider factories and clears
  configured roots; `syncPathsWithLockContext`, `SyncThenRun`,
  `reconcileScopedWatchRootsLocked`, and
  `SyncChangedPathPlanWithOptionsContext` return `e.sourceSyncErr`
  (`[engine.go:NewEngine]`). When `e.forceParse` is set (such as via
  `NewDiffEngine`), all write/resync/recompute/scan operations abort via
  `refuseWriteInForceParse`, `preparePiebaldFailure` leaves failure caches
  untouched, and `compareStoredSession` mirrors write-path normalization and
  Tier-1 fingerprint twins (`[engine.go:Engine.refuseWriteInForceParse]`,
  `[parsediff.go:NewDiffEngine]`,
  `[piebald_failure_cache.go:Engine.preparePiebaldFailure]`,
  `[parsediff_compare.go:Engine.compareStoredSession]`).
- **Atomic resync build, swap safety, and rollback**: `resyncBuildLocked`
  constructs a complete replacement SQLite database at
  `origPath + resyncTempSuffix` under a write barrier without closing
  `origDB`; `resyncSwapAbortReason` forbids swapping if `stats.Aborted`,
  non-container discovery drops to zero while old file sessions existed,
  `Synced == 0` with unpreserved/unhandled sessions, or `Failed > filesOK`
  (`[engine.go:resyncSwapAbortReason]`,
  `[engine_resync_build.go:Engine.resyncBuildLocked]`).
  `resyncAllWithOptionsLocked` snapshots
  `skipCache`/`skipHashKeys`/`subagentLinkPending` before the build and
  restores them (and clears `Tombstoned`/`LinksUpdated`) when `!installed`,
  while `swapResyncDatabaseLocked` removes temp artifacts and reopens `origDB`
  on failure (`[engine.go:Engine.resyncAllWithOptionsLocked]`,
  `[engine.go:Engine.swapResyncDatabaseLocked]`). Successful swaps must be
  followed by `ResetCachesAfterSwap`
  (`[engine.go:Engine.ResetCachesAfterSwap]`).
- **Scoping, permission-denied discovery, vanished-source / file-failure
  reconciliation, and spool sealing**: `reconcileScopedWatchRootsLocked`
  restricts authority to `ProviderMigrationProviderAuthoritative` providers
  over local roots, clusters scopes by `TraversalRoots`, and only tombstones
  missing sources when `!yielded`, `ctx.Err() == nil`, and
  `stats.ProcessingComplete()` — or via `canTombstoneCompletedScopes` when
  `!yielded && retErr == nil && len(stats.vanishedSources) == 0 && (stats.Failed == 0 || stats.OnlyFileFailures())`
  (during partial `failures > 0`, `stats.Deferred > 0`, or
  `stats.OnlyFileFailures()` passes) — after ruling out non-authoritative
  scopes (`reconciliationAuthority`), localised discovery failures
  (`localisedReconciliationFailures`, capped at 256 retry roots), missing
  Claude subagent files (`missingClaudeSubagentSource`), relocated virtual
  members, and same-identity replacements
  (`[engine.go:Engine.reconcileWatchRootsStreamedLocked]`,
  `[engine.go:Engine.reconcileScopedWatchRootsLocked]`,
  `[engine_reconcile_tombstone.go:Engine.tombstoneMissingWatchSourceScopesLocked]`,
  `[discovery_reconciliation.go:reconciliationAuthority]`,
  `[discovery_reconciliation.go:localisedReconciliationFailures]`,
  `[claude_sources.go:Engine.missingClaudeSubagentSource]`). During discovery,
  `parser.SplitDiscoveryPermissionErrors` and `warnPermissionDeniedOnce`
  record warnings without incrementing `providerFailures` while poisoning
  `sqliteContainerPass` (`[opencode_container_gate.go:sqliteContainerPass]`,
  `[opencode_container_gate.go:Engine.poisonSQLiteContainerPass]`),
  withholding `finishVerifiedSourcePass`, and excluding affected or unscoped
  physical scopes from `completedScopes`
  (`[engine_discovery.go:Engine.discoverProviderSources]`,
  `[engine.go:Engine.streamReconciliationCandidates]`,
  `[engine.go:Engine.warnPermissionDeniedOnce]`,
  `[engine.go:Engine.syncAllLocked]`). During streamed reconciliation pages,
  `vanishedReconciliationSourceError` is caught unconditionally to record
  `stats.vanishedSources` and break the page loop,
  `baselineTracker.failedPaths` are excluded from baseline promotion, and
  `reconcileScopedWatchRootsLocked` aborts when `vanishedSources` co-occur
  with `Failed > 0` (`[engine.go:Engine.reconcileWatchRootsStreamedLocked]`,
  `[engine.go:Engine.reconcileScopedWatchRootsLocked]`,
  `[engine.go:vanishedReconciliationSourceError]`,
  `[engine_reconcile_baseline.go:reconciliationBaselineTracker]`).
  `reconciliationSpool` seals its `BEGIN IMMEDIATE` transaction on the first
  read (`Page`, `Count`, `Candidate`, `ContainsSource`,
  `ContainsSourceIdentity`, `HasNonAuthoritativeScopes`,
  `ContainsNonAuthoritativeScope`) or `AddNonAuthoritativeScopes`, rejecting
  later `Add` calls, and `revokeRejectedReconciliationBaselines` revokes
  rejected source/ownership baselines under `context.WithoutCancel`
  (`[reconciliation_spool.go:reconciliationSpool]`,
  `[engine_reconcile_baseline.go:Engine.revokeRejectedReconciliationBaselines]`).
- **Freshness gates, shared SQLite trust, and checkpoints**:
  `captureSQLiteContainerStates` must execute before provider discovery so
  captured container states cannot be newer than discovered sessions
  (`[engine.go:Engine.syncAllLocked]`,
  `[opencode_container_gate.go:Engine.captureSQLiteContainerStates]`).
  `prepareSQLiteContainerVerification` strips persisted `State` before
  processing so interrupted passes never keep stale container trust
  (`[opencode_container_gate.go:Engine.prepareSQLiteContainerVerification]`).
  `preParseStatHash`, `storageTrustSnapshotFor`,
  `verifiedProviderSourceState`, and `withSourceFreshnessSnapshot` capture
  state prior to fingerprinting/statting so concurrent mutations cannot
  promote stale digests or bypass `verifiedSourceCapture` invalidation
  generations (`[engine_process_file.go:Engine.processProviderFile]`,
  `[opencode_storage_gate.go:Engine.openCodeStorageSessionGateState]`,
  `[verified_source_gate.go:Engine.verifiedProviderSourceState]`,
  `[source_freshness_snapshot.go:Engine.withSourceFreshnessSnapshot]`).
  `codexCheckpointFingerprint` requires exact DB row, inode/device,
  tail-anchor, and resumable SHA-256 prefix verification before incremental
  append, never advances `hashState` past committed bytes, and enforces
  `fileChangeTime` checks for unchanged size matches
  (`[checkpoint.go:Engine.codexCheckpointFingerprint]`,
  `[engine_incremental.go:Engine.tryIncrementalJSONL]`).
- **Provider validation, collisions, multi-session membership, and native
  titles**: `validateProviderOutcome` and `providerResultAdmission` enforce
  agent/prefix/source-key ownership (allowing `AgentCodebuff` ->
  `AgentFreebuff` emissions) before admitting results
  (`[provider_effects.go:validateProviderOutcome]`,
  `[provider_effects.go:providerResultAdmission]`). `sourceCollisionID`
  assigns `parser.AltSessionID` continuations for `SharedSessionIDs` providers
  unless the stored source is gone (`storedSourceGone`) and `claimSessionID`
  succeeds (`[source_collision.go:Engine.sourceCollisionID]`). Multi-session
  missing-member detection (`completeMultiSessionSourceMissingMembers`),
  Codebuff/Freebuff counterpart reclassification
  (`applyCodebuffClassificationPolicies`), and CWD-preserved stale Claude fork
  checks (`claudeSourceFreshWithoutPrimary`) keep source membership consistent
  across full parses
  (`[engine_source_members.go:Engine.completeMultiSessionSourceMissingMembers]`,
  `[engine_source_members.go:Engine.applyCodebuffClassificationPolicies]`,
  `[engine_source_members.go:Engine.claudeSourceFreshWithoutPrimary]`).
  `reconcileNativeTitlesLocked` applies Antigravity/Qoder titles after parsing
  while keeping `UsageOnly` archives unmodified
  (`[native_titles.go:Engine.reconcileNativeTitlesLocked]`).
- **Subagent linking, Codex forks/retry logs, empty placeholders, and retention
  leases**: Before overwriting or deleting sessions,
  `processAndWriteSessionFile` captures existing child IDs and queues durable
  parent cleanup/repair rows before/after writes; atomic Claude-format
  multi-result sources stage active IDs to `CurrentDataVersion()-1` until
  every member and link succeeds
  (`[engine.go:Engine.processAndWriteSessionFile]`).
  `deleteEmptyPlaceholderSessions` removes verified empty uncurated
  placeholders in-place (`db.DeleteEmptyPlaceholderSessions`) or evaluates
  them read-only via `emptyPlaceholderReader` during rebuilds to exclude them
  from orphan copy, mirrored by `ParseDiff` when classifying `DiffExcluded`
  vs. preserved `DiffSkipped` placeholders
  (`[engine.go:Engine.deleteEmptyPlaceholderSessions]`,
  `[engine.go:emptyPlaceholderReader]`,
  `[parsediff.go:Engine.parseDiffCollectFile]`). `SyncCodexRetryLogs` and
  in-pass `syncCodexRetryStores` inside `syncAllLocked` read local Codex
  `logs_2.sqlite` via `parser.ReadCodexRetryLog` under `syncMu` and per-page
  `HoldWriteTurn`, skip when `ArchiveContent().OmitsToolContent()`, apply
  `cwdFilter`, and hold the cursor at unresolved thread pages while persisting
  admitted pages via `db.CodexRetryCursor` / `db.SaveCodexRetryPage`
  (`[codex_retry_log.go:Engine.SyncCodexRetryLogs]`,
  `[codex_retry_log.go:Engine.syncCodexRetryStores]`,
  `[engine.go:Engine.syncAllLocked]`). `reconcileCodexFork`,
  `prepareCodexForkContexts`, `unresolvedCodexForkTracker`, and
  `finishCodexParentInventoryBatch` withhold provisional token usage for
  unresolved forks, preserve prior archived context prefixes, settle/wake
  waiting forks when parents arrive, and demote data versions on parent
  inventory changes (`[codex_fork.go:Engine.reconcileCodexFork]`,
  `[codex_fork_context.go:prepareCodexForkContexts]`,
  `[codex_unresolved_forks.go:unresolvedCodexForkTracker]`,
  `[codex_parent_inventory.go:Engine.finishCodexParentInventoryBatch]`). Every
  acquired `parseRetentionLease` and `codexStagingSink` is released once on
  completion, fallback, or abort, and `reserveClaudeSplitScan` uses
  non-blocking `tryAcquire` to avoid deadlock
  (`[parse_retention.go:parseRetentionLease.Release]`,
  `[codex_staging.go:codexStagingSink]`,
  `[engine_incremental.go:Engine.reserveClaudeSplitScan]`).
- **CWD filtering, project identity, privacy, and signal/secret consistency**:
  Active `cwdPrefixFilter` vetoes disallowed sessions on write, incremental
  append, commit trailers, native title updates, and parser-exclusion cleanup
  (`[cwd_filter.go:cwdPrefixFilter]`,
  `[engine_write_incremental.go:Engine.writeIncremental]`).
  `mayDiscoverLocalProject` and `mayProbeLocalPath` block local filesystem/git
  probes for remote/automount paths; `projectIdentityObservationForFullParse`
  and `withSourceRecordedRoot` compute `PathExact`, verify Grok linked
  worktrees against disk (`evalSymlinks`), and
  `invalidateWrittenIdentityForCheckout` / `recordCheckoutRemoteLocked`
  invalidate cached and written entries whenever a checkout's remote changes
  (`[engine_project_identity.go:Engine.mayDiscoverLocalProject]`,
  `[engine_project_identity.go:Engine.projectIdentityObservationForFullParse]`,
  `[engine_project_identity.go:Engine.withSourceRecordedRoot]`,
  `[engine_project_identity.go:Engine.invalidateWrittenIdentityForCheckout]`,
  `[engine_project_identity.go:Engine.recordCheckoutRemoteLocked]`).
  `observeRepositoryTouchesWithObserver` resolves Claude/Codex/Antigravity
  Desktop/Antigravity CLI tool-call checkouts before content stripping,
  including `codexCodeModeTouchTargets` parsing Codex code-mode `exec` JS ASTs
  for `tools.<name>(...)` targets without inspecting shell command strings
  (`[engine_repository_touches.go:Engine.observeRepositoryTouchesWithObserver]`,
  `[engine_repository_touches.go:codexCodeModeTouchTargets]`).
  `recomputeSignalsFromDBWithHook`, `recomputeFrictionFromDatabase`, and
  `scanOneSession` enforce optimistic concurrency via snapshot/revision
  matching (`ReplaceSessionSecretFindingsAtRevision` under per-session
  `syncMu`) (`[engine.go:recomputeSignalsFromDBWithHook]`,
  `[friction_compute.go:recomputeFrictionFromDatabase]`,
  `[secret_scan.go:Engine.scanOneSession]`).
  `incrementalSignalMaintainer.MaintainTx` declines to inline-update whenever
  pre-write transcript/signal/secret versions diverge
  (`[signal_maintain.go:incrementalSignalMaintainer.MaintainTx]`).

## Side Effects

- **SQLite database mutations and swaps**: Reads/writes sessions, messages, tool
  calls, tool result events, usage events, signals, secret findings, friction,
  commit trailers, project identity observations, Codex retry-log
  cursors/events (`CodexRetryCursor` / `SaveCodexRetryPage`), skip caches
  (`skipped_files`), failure caches (`piebaldFailureMemo`), sync state,
  container verifications, native titles (`RefreshNativeSessionName`), and
  source ownership baselines (`RemoveSessionSourceBaselines`); creates,
  indexes, WAL-checkpoints, swaps (`atomicfile.Replace`), and deletes temp
  rebuild and reconciliation spool SQLite files
  (`[engine.go:Engine.swapResyncDatabaseLocked]`,
  `[engine_resync_build.go:Engine.resyncBuildLocked]`,
  `[reconciliation_spool.go:reconciliationSpool]`,
  `[codex_staging.go:codexStagingSink]`,
  `[codex_retry_log.go:Engine.syncCodexRetryStore]`,
  `[native_titles.go:Engine.applyNativeStoreTitles]`,
  `[engine_reconcile_baseline.go:Engine.revokeRejectedReconciliationBaselines]`,
  `[piebald_failure_cache.go:Engine.rememberPiebaldParseFailure]`).
- **Filesystem and OS watchers**: Stats, reads, and walks agent transcript
  directories, git `.git` metadata (`HEAD`, `commondir`, `config`), Codex
  `logs_2.sqlite` stores (`parser.ReadCodexRetryLog`), and activity hint logs
  (`readActivityHints`); checks staging filesystem free space
  (`stagingDirFreeBytes`); runs `gitlog.ScanCommitTrailers`; creates/removes
  FSEvents streams, kqueue `vnodeObserver` file descriptors, and `fsnotify`
  watches; writes temp scratch/S3 materialization files and offloaded
  tool-result image assets
  (`[watch_backend_factory_darwin.go:darwinWatchBackend]`,
  `[watch_backend_fsnotify.go:fsnotifyBackend]`,
  `[vnode_observer_darwin.go:vnodeObserver]`,
  `[activity_hint_reader.go:readActivityHints]`,
  `[codex_retry_log.go:Engine.syncCodexRetryStore]`,
  `[engine_project_identity.go:discoverLocalGitIdentity]`,
  `[staging_space_unix.go:stagingDirFreeBytes]`,
  `[codex_staging.go:codexStagingSink]`, `[s3.go:Engine.processS3Session]`,
  `[commit_trailers.go:reconcileRepositoryTrailers]`).
- **Network / S3 I/O**: Stats and downloads S3 session objects, Codex parent
  rollouts, Codex `session_index.jsonl`, and Claude tool-result/subagent
  sidecars into local temp directories and `s3CodexParentCache`
  (`[s3.go:Engine.processS3Session]`,
  `[s3_parent_cache.go:s3CodexParentCache]`,
  `[s3_sidecars.go:hydrateS3ClaudeToolResults]`,
  `[s3_source.go:Engine.SyncS3SubagentTranscriptsContext]`).
- **Goroutines, timers, memory/GC, and callbacks**: Spawns worker pools, watcher
  event/lifecycle loops, `LiveActivityPoller.Run`, first-import refresh
  emitter, `signalScheduler` debounce timers, and a 30s-ticker
  (`syncOperationHeartbeatInterval`) observer goroutine (`syncOperation.run`)
  per instrumented operation that logs `heartbeat` and slow `finished` records
  (including `syncLockOwner` from `engineSyncLock.owner`) via `log.Print`;
  mutates `debug.SetGCPercent` and calls `debug.FreeOSMemory` during staged
  cold Codex parses and memory-bounded backfills; invokes `Emitter.Emit`,
  `ProgressFunc`, `onStartupReconciled`, and `onRebuildDeferred` callbacks and
  writes diagnostics via `log.Printf` (`[engine.go:Engine.startWorkers]`,
  `[watcher.go:Watcher.start]`, `[live_activity.go:LiveActivityPoller.Run]`,
  `[signal_schedule.go:signalScheduler]`,
  `[operation_diagnostics.go:syncOperation.run]`,
  `[operation_diagnostics.go:syncOperation.writeLog]`,
  `[sync_lock.go:engineSyncLock]`, `[codex_staging.go:beginStagedColdSync]`,
  `[recompute_memory.go:recomputeHeapReleaser.Account]`).

## Verification

- Run: `go test -tags fts5 ./internal/sync/...`
