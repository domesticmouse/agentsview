# internal/postgres

## Overview

`internal/postgres` implements the PostgreSQL and CockroachDB replica, serving,
raw-sync custody, and multi-tenant hosted storage layer for AgentsView. It
covers connection pooling and TLS/tenant session hardening (`connect.go`,
`backend.go`), schema DDL, column migrations, schema-state caching, and online
maintenance (`schema.go`, `schema_columns.go`, `schema_cache.go`,
`serve_maintenance.go`, `automated_audit.go`, `message_usage_counters.go`),
push-only SQLite-to-PostgreSQL replication (`sync.go`, `push.go`, `push_*.go`,
`friction.go`, `session_aliases.go`, `codex_scope.go`), read-only mirror serving
across sessions, messages, search (lexical, FTS/ILIKE, semantic, hybrid, and
incremental key-refresh), analytics, usage, standby snapshot caching, pricing,
activity reports, and friction (`store.go`, `sessions.go`, `messages.go`,
`search_*.go`, `fts_expression.go`, `analytics*.go`, `catalog.go`, `usage*.go`,
`activityreport*.go`, `friction_*.go`, `curation_retry.go`), pgvector embedding
replication and KNN search (`vector_*.go`), and multi-tenant hosted raw
ingestion, projection, parity verification, unit scanning, and
identity-translating serving (`raw_*.go`, `hosted_*.go`, `unit_scan.go`).

No subdirectories exist under `internal/postgres`.

## Interface

- **Replica Adapter & Connection Helpers**:
    - `Backend` (`var _ storage.Replica = Backend{}`), `ReplicaTarget`
      `[backend.go:Backend]`, `[backend.go:ReplicaTarget]`; methods `Name`,
      `DisplayName`, `StoresFriction`, `Targets`, `ResolveTarget`,
      `ValidateTarget`, `NewPusher`, `OpenStore`, `OpenServeStore`, `Status`,
      `LastPushAt`, `VectorGenerations`, `OpenVectorSearcher`
      `[backend.go:Backend]`.
    - `Open`, `OpenContext`, `OpenHosted`, `CheckSSL`, `WarnInsecureSSL`,
      `RedactDSN` `[connect.go:Open]`, `[connect.go:OpenContext]`,
      `[connect.go:OpenHosted]`, `[connect.go:CheckSSL]`,
      `[connect.go:WarnInsecureSSL]`, `[connect.go:RedactDSN]`.
- **Schema, Maintenance, Backfills & Time**:
    - `EnsureSchema`, `BuildToolSearchIndexes`, `CheckSchemaCompat`,
      `CheckDataVersionCompat`, `IsReadOnlyError` `[schema.go:EnsureSchema]`,
      `[schema.go:BuildToolSearchIndexes]`, `[schema.go:CheckSchemaCompat]`,
      `[schema.go:CheckDataVersionCompat]`, `[schema.go:IsReadOnlyError]`.
    - `schemaColumnMigrations` (shared legacy/hosted `columnMigration` list),
      `pgSchemaStateSQL` / `ensuredSchemas` (target schema fingerprint cache)
      `[schema_columns.go:schemaColumnMigrations]`,
      `[schema_cache.go:ensuredSchemas]`,
      `[schema_cache.go:Sync.schemaUnchangedSinceEnsuredLocked]`.
    - `EnsureServeBaseSchema`, `RunServeMaintenance`, `(*Store).StartBackground`
      `[serve_maintenance.go:EnsureServeBaseSchema]`,
      `[serve_maintenance.go:RunServeMaintenance]`,
      `[serve_maintenance.go:Store.StartBackground]`.
    - `backfillIsAutomatedPGWithProgress`, `backfillHostedAutomationPG`,
      `reconcileRawSpawnLinks` (automation audit, signal refresh, and
      parentless-worker reconciliation), `fillMessageUsageCountersPG` /
      `backfillMessageUsageCountersPG` (message token counter backfill)
      `[automated_audit.go:backfillIsAutomatedPGWithProgress]`,
      `[automated_audit.go:backfillHostedAutomationPG]`,
      `[automated_audit.go:reconcileRawSpawnLinks]`,
      `[message_usage_counters.go:fillMessageUsageCountersPG]`,
      `[message_usage_counters.go:backfillMessageUsageCountersPG]`.
    - `LocalSyncTimestampLayout`, `ParseSQLiteTimestamp`, `FormatISO8601`,
      `FormatSyncTimestamp`, `NormalizeSyncTimestamp`,
      `NormalizeLocalSyncTimestamp`, `NormalizeLocalSyncStateTimestamps`
      `[time.go:LocalSyncTimestampLayout]`, `[time.go:ParseSQLiteTimestamp]`,
      `[time.go:NormalizeLocalSyncStateTimestamps]`.
- **Push Sync (`Sync`)**:
    - `Sync`, `SyncStatus`, `New`, `(*Sync).DB`, `(*Sync).Close`,
      `(*Sync).EnsureSchema`, `(*Sync).Status`, `ReadStatus`, `ReadLastPushAt`
      `[sync.go:Sync]`, `[sync.go:SyncStatus]`, `[sync.go:New]`,
      `[sync.go:ReadStatus]`, `[sync.go:ReadLastPushAt]`.
    - `(*Sync).Push`, `(*Sync).PushWithOptions` `[push.go:Push]`,
      `[push.go:PushWithOptions]`.
    - Push helpers: `localSessionDependencyPushFingerprint`,
      `readLocalPushDependencyState`, `readPushSessionMessageComparisons`,
      `readPushSessionMessageComparisonsWithConn`, `pushDigest`
      `[push_fingerprint.go:localSessionDependencyPushFingerprint]`,
      `[push_fingerprint.go:readLocalPushDependencyState]`,
      `[push_fingerprint.go:readPushSessionMessageComparisons]`,
      `[push_fingerprint.go:readPushSessionMessageComparisonsWithConn]`,
      `[push_fingerprint.go:pushDigest]`; `fullPushRunStateKey`, `fullPushRun`,
      `fullPushRunTracker`, `incrementalPushRunStateKey`
      (`"pg_incremental_push_progress_v1"`), `incrementalPushRun`,
      `incrementalPushTracker` `[push_resume.go:fullPushRunStateKey]`,
      `[push_resume.go:fullPushRun]`,
      `[push_resume.go:incrementalPushRunStateKey]`,
      `[push_resume.go:incrementalPushRun]`,
      `[push_resume.go:incrementalPushTracker]`; `fullPushBackfillKeys`,
      `targetedBackfillKeys`, `runTargetedBackfills`,
      `canRetireTargetedBackfillRun` `[push_backfill.go:fullPushBackfillKeys]`,
      `[push_backfill.go:targetedBackfillKeys]`,
      `[push_backfill.go:runTargetedBackfills]`,
      `[push_backfill.go:canRetireTargetedBackfillRun]`; `existingSessionBatch`,
      `runPGBatchQueries`, `errPushExistingSessionBatch`
      `[push_existing_session_batch.go:existingSessionBatch]`,
      `[push_existing_session_batch.go:runPGBatchQueries]`,
      `[push_existing_session_batch.go:errPushExistingSessionBatch]`;
      `retryPushBatch`, `isTransientPGConnectionError`, `wrapTransientPGConn`,
      `errPushTransientPGConn`, `errLocalPushRead`
      `[push_retry.go:retryPushBatch]`,
      `[push_retry.go:isTransientPGConnectionError]`,
      `[push_retry.go:wrapTransientPGConn]`,
      `[push_retry.go:errPushTransientPGConn]`,
      `[push_retry.go:errLocalPushRead]`; `pushFrictionFindings`,
      `insertPGFrictionFindings` (`includeGroupKey` flag)
      `[friction.go:pushFrictionFindings]`,
      `[friction.go:insertPGFrictionFindings]`; `replacePGSessionAliases`,
      `pgSessionTombstoneIDs`, `insertPGTrashedSessionExclusions`,
      `deletePGScopedExcludedSessionRows`
      `[session_aliases.go:replacePGSessionAliases]`,
      `[session_aliases.go:pgSessionTombstoneIDs]`,
      `[session_aliases.go:insertPGTrashedSessionExclusions]`,
      `[codex_scope.go:deletePGScopedExcludedSessionRows]`.
- **Read-Mostly Mirror Store (`Store`)**:
    - `Store` (`var _ db.Store = (*Store)(nil)`,
      `var _ db.UnitBoundsQuerier = (*Store)(nil)`,
      `var _ db.FrictionReader = (*Store)(nil)`,
      `var _ db.FrictionIssueLinkWriter = (*Store)(nil)`) `[sessions.go:Store]`,
      `[store.go:18]`, `[unit_range.go:18]`, `[friction_list.go:205]`,
      `[friction_issue.go:334]`.
    - Constructors & lifecycle: `NewStore`, `NewHostedServeStore`,
      `NewHostedStore`, `DB`, `Close`, `SetCustomPricing`, `SetCursorSecret`,
      `ReadOnly`, `InsightGenerationAvailable`,
      `DetectInsightGenerationAvailability`, `GetSessionVersion`
      `[store.go:NewStore]`, `[store.go:NewHostedServeStore]`,
      `[store.go:NewHostedStore]`, `[store.go:Store.Close]`.
    - Sessions, curation & insights: `ListSessions`, `GetSidebarSessionIndex`,
      `GetSession`, `GetSessionFull`, `GetChildSessions`,
      `FindSessionIDsByPartial`, `FindSessionIDsByRawSuffix`, `EncodeCursor`,
      `DecodeCursor`, `GetStats`, `GetProjects`, `GetActiveProjectLabels`,
      `GetAgents`, `GetMachines`, `GetBranches`, `SearchBranchNames`,
      `GetMatchingMachineIDs`, `GetSessionTreeMarker`, `GetMachineLabels`,
      `GetMachineAliases` `[sessions.go:ListSessions]`,
      `[sessions.go:GetSidebarSessionIndex]`,
      `[sessions.go:Store.SearchBranchNames]`,
      `[machine_labels.go:Store.GetMachineLabels]`; `InsertInsight`,
      `DeleteInsight`, `ListInsights`, `GetInsight`, `GetCachedInsight`,
      `RenameSession`, `SoftDeleteSession`, `SoftDeleteSessions`,
      `RestoreSession`, `DeleteSessionIfTrashed`, `ListTrashedSessions`,
      `EmptyTrash` (`retryPGCuration` conflict retries)
      `[store.go:Store.InsertInsight]`, `[store.go:Store.RestoreSession]`,
      `[curation_retry.go:retryPGCuration]`; `StarSession`, `UnstarSession`,
      `ListStarredSessionIDs`, `BulkStarSessions`, `PinMessage`, `UnpinMessage`,
      `ListPinnedMessages` `[curation.go:StarSession]`,
      `[curation.go:PinMessage]`.
    - Messages, search, unit bounds & links: `GetMessages`, `GetMessagesWindow`,
      `GetAllMessages`, `GetResumeModelCounts`, `SearchSession`, `HasFTS`,
      `HasSemantic`, `MemoryBackendName`, `Search` (`searchKept` incremental key
      cache) `[messages.go:GetMessages]`, `[messages.go:Search]`,
      `[search_refresh.go:Store.searchKept]`; `SearchContent` (lexical/FTS via
      `pgFTSExpression`, `searchContentSemanticPG`, `searchContentHybridPG`)
      `[search_content.go:SearchContent]`,
      `[fts_expression.go:pgFTSExpression]`,
      `[search_content_semantic.go:Store.searchContentSemanticPG]`,
      `[search_content_hybrid.go:Store.searchContentHybridPG]`;
      `NearestUserBoundaries`, `RunExtents`
      `[unit_range.go:NearestUserBoundaries]`, `[unit_range.go:RunExtents]`;
      `RecentEdits` `[recentedits.go:Store.RecentEdits]`; `ListSecretFindings`,
      `SecretFindingSource` `[secret_findings.go:Store.ListSecretFindings]`;
      `SessionCommitLinks`, `CommitSessionLinks`
      `[commit_links.go:Store.SessionCommitLinks]`; `GetSessionTiming`
      `[session_timing.go:GetSessionTiming]`.
    - Projects & worktrees: `ListProjectIdentityObservations`,
      `BuildProjectIdentityMap`, `GetProjectInventory`, `ListProjectRules`,
      `ListArchiveWorktreeCandidates` (backed by `catalogSQL` ->
      `readbase.Catalog`) `[project_identity.go:ListProjectIdentityObservations]`,
      `[project_inventory.go:GetProjectInventory]`,
      `[project_rules.go:ListProjectRules]`,
      `[worktree_candidates.go:Store.ListArchiveWorktreeCandidates]`,
      `[catalog.go:catalogSQL]`.
    - Analytics, trends & activity report: `GetAnalyticsSummary`,
      `GetAnalyticsActivity`, `GetAnalyticsHeatmap`, `GetAnalyticsProjects`,
      `GetAnalyticsHourOfWeek`, `GetAnalyticsSessionShape`, `GetAnalyticsTools`,
      `GetAnalyticsSkills`, `GetAnalyticsVelocity`, `GetAnalyticsTopSessions`,
      `GetAnalyticsSignals`, `GetAnalyticsSignalSessions` (`keptAnalytics`,
      `resolveAnalyticsMessageScope`) `[analytics.go:GetAnalyticsSummary]`,
      `[analytics.go:GetAnalyticsSignalSessions]`,
      `[analytics_kept.go:keptAnalytics]`,
      `[analytics_scope.go:Store.resolveAnalyticsMessageScope]`;
      `GetSessionActivity` `[activity.go:GetSessionActivity]`; `GetTrendsTerms`,
      `TrendSessionVersions`, `TrendWindowSessions`, `VisitTrendMessages`
      `[trends.go:GetTrendsTerms]`, `[trends_parts.go:TrendSessionVersions]`;
      `GetActivityReport`, `BuildActivityReportArtifacts`,
      `GetSessionUsageRows`, `ActivityReportCandidateSource`,
      `ActivityReportSourceProbe`, `EncodeActivityReportToken`,
      `DecodeActivityReportToken` (`activityReportInputs`, `keptActivityReport`)
      `[activityreport.go:GetActivityReport]`,
      `[activityreport_probe.go:ActivityReportSourceProbe]`,
      `[activityreport_token.go:EncodeActivityReportToken]`,
      `[activityreport_inputs.go:Store.activityReportInputs]`,
      `[activityreport_kept.go:Store.keptActivityReport]`.
    - Usage, cache & plan usage: `GetSessionUsage`, `GetDailyUsage`,
      `GetTopSessionsByCost`, `GetUsageSessionCounts`,
      `GetUsageMatchingSessionCount`, `GetSessionUsageTotal`,
      `GetSessionPlanUsage`, `GetPlanUsageSessionCounts`
      `[usage.go:Store.GetSessionUsage]`, `[usage.go:GetDailyUsage]`,
      `[session_usage_totals.go:GetSessionUsageTotal]`,
      `[plan_usage.go:GetSessionPlanUsage]`; `ConfigureUsageCache`,
      `WarmUsageCache`, `WaitUsageCacheWarm` (`pgtest`), `UsageChangeRevision`,
      `LoadUsageChanges`, `snapshotRetained` (standby/non-cache-owner snapshot
      reads) `[usage_cache.go:ConfigureUsageCache]`,
      `[usage_cache_pgtest.go:WaitUsageCacheWarm]`,
      `[usage_changes.go:UsageChangeRevision]`,
      `[usage_standby.go:snapshotRetained]`.
    - Friction & frustration: `FrictionAvailable`, `FrictionDiagnosticsAvailable`,
      `DetectFrictionAvailability`, `FrictionPendingDates`,
      `FrictionSubjectsForDate`, `FrictionFindingsForSubjects`,
      `SaveFrictionDigest`, `GetFrictionDigest`, `LatestFrictionDigestDate`,
      `EarliestSessionDate`, `UpdateFrictionDigestRender`,
      `FrictionUsageForSessions`, `FrictionArchiveSpend`, `FrictionDigestDates`,
      `DiagnosticSignalsForDate`, `FrictionPendingDiagnosticDates`
      `[friction_digest.go:DetectFrictionAvailability]`,
      `[diagnostics.go:Store.DiagnosticSignalsForDate]`;
      `SaveFrictionIssueLink`, `AddFrictionIssueLink`,
      `AddFrictionIssueLinkUnlessPaused`, `SaveFrictionFilingState`,
      `DeleteFrictionIssueLink`, `FrictionIssueLinksWritable`
      `[friction_issue.go:SaveFrictionIssueLink]`; `ListFrictionFindings`,
      `ListFrictionDigests`, `ListFrictionPatterns`, `FrictionErrorGroups`
      `[friction_list.go:ListFrictionFindings]`,
      `[friction_groups.go:Store.FrictionErrorGroups]`; `StartFrustrationFill`
      `[frustration_fill.go:StartFrustrationFill]`.
- **Pricing & Vector Management**:
    - `PricingStore`, `NewPricingStore`, `GetPricingMetaContext`,
      `SetPricingMetaContext`, `ListModelPricing`, `InsertMissingModelPricing`,
      `ReconcilePricingCatalog`, `ReconcileModelPricingContext`,
      `InsertMissingGenAIPricing`, `UpsertGenAIPricing`
      `[pricing_store.go:PricingStore]`.
    - `VectorGenerationRow`, `ListVectorGenerations`, `DropVectorGeneration`,
      `VectorExtensionAvailable`, `LookupVectorGeneration`,
      `VectorChunkTableExists`, `ListVectorGenerationInfo`, `NewVectorSearcher`,
      `(*Store).SetVectorSearcher`, `(*Store).SetSemanticUnavailableReason`,
      `(*Store).SemanticReadiness`, `scanHostedSession`, `scanHostedUnits`
      `[vector_admin.go:VectorGenerationRow]`,
      `[vector_schema.go:VectorExtensionAvailable]`,
      `[vector_search.go:NewVectorSearcher]`,
      `[unit_scan.go:scanHostedSession]`, `[unit_scan.go:scanHostedUnits]`.
- **Raw Sync Custody, Projection & Parity**:
    - `RawDeviceAuthStore`
      (`var _ rawsync.DeviceAuthStore = (*RawDeviceAuthStore)(nil)`):
      `NewRawDeviceAuthStore`, `NewTenantRawDeviceAuthStore`, `EnrollDevice`,
      `AuthenticateCredential`, `IssueToken`, `AuthenticateToken`,
      `RevokeDevice` `[raw_device_auth_store.go:RawDeviceAuthStore]`.
    - `RawUploadStore`
      (`var _ rawsync.UploadSessionStore = (*RawUploadStore)(nil)`):
      `NewRawUploadStore`, `Close`, `Create`, `Status`, `Append`, `Open`,
      `Reset`, `Complete` (`isRawUploadDirectorySyncUnsupported` OS helpers)
      `[raw_upload_store.go:RawUploadStore]`,
      `[raw_upload_sync_unix.go:isRawUploadDirectorySyncUnsupported]`,
      `[raw_upload_sync_windows.go:isRawUploadDirectorySyncUnsupported]`.
    - `RawIngestStore`: `NewRawIngestStore`, `NewTenantRawIngestStore`,
      `NewHostedRawIngestStore`, `RecordVerifiedObject`,
      `RecordVerifiedObjects`, `MissingObjects`, `CommitManifest`,
      `RawJobHealth`, `ClaimRawParseJobs`, `HeartbeatRawParseJob`,
      `CompleteRawParseJob`, `RetryRawParseJob`, `FailRawParseJob`,
      `ReadRawSyncStatus` `[raw_ingest_store.go:RawIngestStore]`,
      `[raw_parse_jobs.go:ClaimRawParseJobs]`,
      `[raw_job_health.go:RawJobHealth]`,
      `[raw_sync_status.go:ReadRawSyncStatus]`.
    - `CheckRawSyncWritePrivileges`, `CanWriteRawSyncSchema`,
      `CheckHostedRuntimeWritable`, `CheckHostedVectorPrivileges`,
      `RejectHostedPush`, `ErrHostedProjectionOwned`, `RawRolloutBatch`
      `[raw_ingest_schema.go:CheckRawSyncWritePrivileges]`,
      `[raw_runtime_privileges.go:CheckHostedRuntimeWritable]`,
      `[raw_runtime.go:RejectHostedPush]`.
    - `RawProjectionOptions`, `RawProjectionStore`
      (`var _ rawderive.ProjectionSink = (*RawProjectionStore)(nil)`),
      `RawIdentityState` (`RawIdentityUnique`, `RawIdentityAmbiguous`,
      `RawIdentityGone`), `RawIdentity`, `RawIdentityError`, `RawPinReference`:
      `NewRawProjectionStore`, `SelectSourceGeneration`, `Project`, `Resolve`,
      `SetCuration`, `ExcludeTrashedSession`, `EmptyTrash`, `SetPin`,
      `SetPinReturningID`, `RemovePin`, `PinReferences`, `SettlePendingSignals`,
      `RepairFailedJobs`, `ScheduleCurrentHeads`, plus internal
      content/signal/pin helpers (`rawContentRevision`, `rawMessageKey`,
      `publishRawRecency`, `pinReferencePage`)
      `[raw_projection_fence.go:RawProjectionStore]`,
      `[raw_projection.go:RawProjectionStore.Project]`,
      `[raw_projection_identity.go:RawProjectionStore.Resolve]`,
      `[raw_projection_curation.go:RawProjectionStore.SetCuration]`,
      `[raw_projection_exclusions.go:RawProjectionStore.ExcludeTrashedSession]`,
      `[raw_projection_pins.go:RawProjectionStore.SetPin]`,
      `[raw_runtime.go:SettlePendingSignals]`,
      `[raw_projection_content.go:rawContentRevision]`,
      `[raw_projection_signals.go:publishRawRecency]`,
      `[raw_projection_pin_batch.go:RawProjectionStore.pinReferencePage]`.
    - `RawParityOptions`, `RawParityScope`, `RawParityCounts`,
      `RawParityReadiness`, `RawParityLegacyRef`, `RawParityDiscrepancy`,
      `RawParityReport` (`Passes`), `CompareRawParity`
      (`matchRawParityCandidates`, `compareRawParitySnapshots`)
      `[raw_parity.go:CompareRawParity]`,
      `[raw_parity_compare.go:matchRawParityCandidates]`,
      `[raw_parity_compare.go:compareRawParitySnapshots]`.
- **Multi-Tenant Hosted Adapter & Provisioning**:
    - `HostedStore` (`var _ db.Store = (*HostedStore)(nil)`,
      `var _ db.SessionSourceBinder = (*HostedStore)(nil)`,
      `var _ db.ActivityReportArtifactStore = (*HostedStore)(nil)`,
      `var _ db.ActivityReportProbeStore = (*HostedStore)(nil)`,
      `var _ db.ActivityReportTokenStore = (*HostedStore)(nil)`),
      `ErrHostedIdentityChanged`, `ErrHostedCursor`, `SessionSourceChanged`,
      `SessionSourceBinding`, plus hosted
      session/curation/report/machine/forward methods (including
      `SearchBranchNames`) and legacy curation/machine filter helpers
      (`legacyWrite`, `hostedMachinePredicate`, `hostedFilteredMachinesCTESQL`)
      `[hosted_store.go:HostedStore]`, `[session_source_binding.go:11]`,
      `[hosted_reports.go:346-348]`,
      `[hosted_curation.go:HostedStore.RenameSession]`,
      `[hosted_sessions.go:HostedStore.ListSessions]`,
      `[hosted_machines.go:HostedStore.GetMachines]`,
      `[hosted_forward.go:HostedStore.SearchBranchNames]`,
      `[hosted_forward.go:12-212]`,
      `[hosted_legacy_curation.go:HostedStore.legacyWrite]`,
      `[hosted_machine_filter.go:hostedMachinePredicate]`,
      `[hosted_machine_filter.go:hostedFilteredMachinesCTESQL]`.
    - `HostedTable`, `HostedForeignKey`, `InstallHostedTables`,
      `EnsureHostedTenant`, `CheckHostedTenant`, `ProvisionHostedVector`,
      `EmbedBatch` `[hosted_tenant_schema.go:InstallHostedTables]`,
      `[hosted_tenant.go:EnsureHostedTenant]`,
      `[hosted_tenant.go:CheckHostedTenant]`,
      `[hosted_vector_provision.go:ProvisionHostedVector]`,
      `[hosted_vector_worker.go:EmbedBatch]`.
- **PostgreSQL Tables & Schemas**:
    - Core & feature tables: `sessions`, `messages`, `usage_events`,
      `session_plan_usage`, `session_usage_totals`, `cursor_usage_events`,
      `cursor_usage_conversations`, `starred_sessions`, `excluded_sessions`,
      `session_aliases`, `commit_links`, `image_text`, `retained_commit_links`,
      `pinned_messages`, `model_pricing`, `model_pricing_bands`,
      `genai_pricing`, `pricing_meta`, `source_archives`,
      `source_project_identity_observations`,
      `source_project_identity_observation_scopes`,
      `source_session_project_identity_snapshots`,
      `source_session_project_identity_snapshot_scopes`,
      `source_worktree_project_mappings`,
      `source_worktree_project_mapping_scopes`, `tool_calls`,
      `tool_result_events`, `secret_findings`, `insights`, `sync_metadata`,
      `diagnostic_events`, `friction_findings`, `friction_digests`,
      `friction_digest_sessions`, `friction_patterns`, `friction_issue_links`,
      `friction_filing_state`, `session_frustration_counts`,
      `usage_session_changes` `[schema.go:coreDDL]`,
      `[session_usage_totals.go:sessionUsageTotalsDDL]`,
      `[friction_schema.go:frictionDDL]`,
      `[frustration_counts.go:ensureFrustrationCountsPG]`,
      `[usage_changes.go:installUsageChangeJournalPG]`.
    - Vector tables: `vector_generations`, `vector_generation_machines`,
      `vector_documents`, `vector_push_state`, `vector_chunks_g<id>`
      `[vector_schema.go:vectorBaseDDL]`,
      `[vector_schema.go:ensureVectorChunkTable]`.
    - Raw ingest, projection & hosted tables: `raw_devices`, `raw_device_tokens`,
      `raw_upload_sessions`, `raw_objects`, `raw_manifests`,
      `raw_manifest_entries`, `raw_manifest_objects`, `raw_source_heads`,
      `raw_ingest_jobs`, `raw_projection_rollouts`, `raw_source_projections`,
      `raw_projection_generations`, `raw_session_groups`,
      `raw_content_revisions`, `raw_message_dialogue`, `raw_session_branches`,
      `session_sources`, `raw_source_contributions`,
      `raw_session_public_aliases`, `raw_curation`, `raw_pins`,
      `raw_corpus_state`, `raw_embedding_outbox`, `raw_session_links`,
      `hosted_tenant_binding` `[raw_ingest_schema.go:rawIngestDDL]`,
      `[raw_projection_schema.go:rawProjectionDDL]`,
      `[raw_projection_links.go:rawLinksDDL]`, `[hosted_tenant.go:150]`.

## Invariants

- **TLS, Identifiers, & Data/Schema Versioning**:
    - `CheckSSL` rejects non-loopback plaintext DSNs unless `allowInsecure=true`;
      `quoteIdentifier` enforces `^[a-zA-Z_][a-zA-Z0-9_]*$` before interpolating
      schema/table identifiers into SQL `[connect.go:CheckSSL]`,
      `[connect.go:quoteIdentifier]`.
    - `CheckDataVersionCompat` rejects databases with
      `MAX(data_version) > db.CurrentDataVersion()` before schema DDL runs
      (`EnsureSchema`, `EnsureServeBaseSchema`, `NewRawProjectionStore`,
      `syncSelectedRawPRLinks`) `[schema.go:CheckDataVersionCompat]`,
      `[serve_maintenance.go:EnsureServeBaseSchema]`,
      `[raw_projection_fence.go:NewRawProjectionStore]`,
      `[raw_projection_rows.go:syncSelectedRawPRLinks]`.
    - `IsReadOnlyError` classifies SQLSTATE `25006` / `42501`; `OpenServeStore`
      and `StartBackground` fall back to read-only serving and usage-counter
      polling (`watchReadOnlyUsageCountersPG`) rather than failing startup,
      while `checkUsageCountersReady` gates Usage and Activity queries with
      `db.ErrDataPreparing` until `usage_output_tokens` backfill completes
      `[schema.go:IsReadOnlyError]`, `[backend.go:prepareServeStore]`,
      `[serve_maintenance.go:Store.StartBackground]`,
      `[serve_maintenance.go:Store.checkUsageCountersReady]`.
    - `ensuredSchemas` caches `pgSchemaStateSQL` MD5 digests (covering
      relation/index/column/constraint/trigger/function/extension OIDs) per
      `targetFingerprint` so daemon `Sync` instances skip `EnsureSchema` when
      unchanged; read failures count as changed and `forgetEnsuredSchemaLocked`
      clears both `schemaDone` and `ensuredSchemas`
      `[schema_cache.go:schemaUnchangedSinceEnsuredLocked]`,
      `[schema_cache.go:recordEnsuredSchemaLocked]`,
      `[schema_cache.go:forgetEnsuredSchemaLocked]`.
    - `schemaColumnMigrations` defines the shared idempotent
      `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` sequence (including
      `sessions.forked_from_session_id` and `friction_findings.error_group_key`)
      for both legacy setup and hosted provisioning, and `checkPushSchemaCompat`
      probes `friction_findings.error_group_key` before push
      `[schema_columns.go:schemaColumnMigrations]`, `[schema.go:181]`,
      `[friction_schema.go:22]`, `[schema.go:checkPushSchemaCompat]`.
- **Push Replication, Ownership, Backfills, & Resumability**:
    - `Sync` refuses empty/`"local"` machines, rejects `PushBatchSize != 0`, and
      rejects hosted-owned schemas (`RejectHostedPush` ->
      `ErrHostedProjectionOwned`) `[sync.go:New]`,
      `[backend.go:Backend.NewPusher]`, `[raw_runtime.go:RejectHostedPush]`.
    - `PushWithOptions` samples `cutoff := s.local.MirrorPushCutoff(ctx)` before
      listing sessions, no longer promotes `external_parent`,
      `relationship_provenance`, or `commit_links` backfills
      (`targetedBackfillKeys`) to full pushes (leaving `fullPushBackfillKeys`),
      instead runs `runTargetedBackfills` after clean incremental pushes
      (`!full && result.Errors == 0`) and retires interrupted full-push runs
      started solely for those keys (`canRetireTargetedBackfillRun`), includes
      `runCommitted` sessions in `vectorScope` so interrupted runs still
      reconcile vectors, advances `last_push_at` and backfill completion markers
      only when `result.Errors == 0`, writes `pg_push_marker` only after
      `savePushState` (`SetSyncStatesForDatabase`, guarded against
      `db.ErrDatabaseReplaced`, clearing `incrementalPushRunStateKey`), and
      defers vector export for `failedSessions` so vectors never outrun
      `sessions`/`messages` `[push.go:PushWithOptions]`,
      `[push.go:savePushState]`, `[push_backfill.go:fullPushBackfillKeys]`,
      `[push_backfill.go:targetedBackfillKeys]`,
      `[push_backfill.go:runTargetedBackfills]`,
      `[push_backfill.go:canRetireTargetedBackfillRun]`.
    - `pgSessionUpsert` and `sameSessionOwner` enforce multi-machine
      `owner_marker` ownership, honor `excluded_sessions` tombstones (including
      Codex page prefixes matched by `pgCodexScopeOwnerMatchSQL` in
      `deletePGScopedExcludedSessionRows` and legacy `vibe`/bare-Codex IDs via
      `pgSessionTombstoneIDs`), preserve remote user curation (`display_name`,
      `deleted_at`, `trash_includes_codex_pages`) unless
      `prompt_evidence_discarded` is set, carry/fingerprint
      `sessions.forked_from_session_id` (`"forked_from"` in session fingerprint
      payload), and migrate/lock curated Codex pages (`migrateCodexPages`)
      before retiring legacy thread rows `[push.go:sameSessionOwner]`,
      `[push.go:pgSessionUpsert]`, `[push.go:2877]`, `[push.go:3107]`,
      `[codex_scope.go:deletePGScopedExcludedSessionRows]`,
      `[session_aliases.go:pgSessionTombstoneIDs]`,
      `[codex_page_pins.go:migrateCodexPages]`.
    - `pushBatch` retries `pushBatchAttempt` via `retryPushBatch` on
      `errPushTransientPGConn` (classified by
      `isTransientPGConnectionError`/`wrapTransientPGConn`) with exponential
      backoff (`defaultPushBatchRetryMaxElapsed` 90s, `250ms`–`5s` interval)
      while never retrying `errLocalPushRead` or JSON decode errors
      `[push.go:pushBatch]`, `[push_retry.go:retryPushBatch]`,
      `[push_retry.go:isTransientPGConnectionError]`,
      `[push_retry.go:wrapTransientPGConn]`,
      `[push_retry.go:errPushTransientPGConn]`,
      `[push_retry.go:errLocalPushRead]`.
    - `insertPGTrashedSessionExclusions` writes whole-thread
      `include_codex_pages = TRUE` exclusions before exact-ID tombstones so a
      per-file tombstone never narrows a permanent thread exclusion
      `[session_aliases.go:insertPGTrashedSessionExclusions]`.
    - `pushMessages` reads from a single `BeginMessageSnapshot`, diffs 7 ordinal
      streams via `pushSuffixBoundary`, locks `pinned_messages` `FOR UPDATE`,
      and restores pins by `(source_uuid, role, content)` rank;
      `pushFrictionFindings` replaces session findings in 50-row
      `sanitizePG`-cleaned batches via `insertPGFrictionFindings(..., true)`
      (setting `error_group_key`, whereas `raw_projection_rows.go` passes
      `false`) `[push.go:pushMessages]`, `[push_suffix.go:pushSuffixBoundary]`,
      `[friction.go:pushFrictionFindings]`,
      `[friction.go:insertPGFrictionFindings]`, `[raw_projection_rows.go:249]`.
    - `readLocalPushDependencyState` and `localSessionDependencyPushFingerprint`
      share `hashLocalDependencyPayload` over prefetched local fingerprints
      (`pgUsageEventTimestampFingerprintText` keeps non-empty malformed
      timestamps verbatim so they are not conflated with NULL);
      `readPushSessionMessageComparisonsWithConn` batches remote reads at
      `pushComparisonBatchSize` (900) in two pipelined waves via
      `runPGBatchQueries` and `pushDigest.Scan` accepts both PostgreSQL `bytea`
      and CockroachDB hex digests
      `[push_fingerprint.go:hashLocalDependencyPayload]`,
      `[push_fingerprint.go:pgUsageEventTimestampFingerprintText]`,
      `[push_fingerprint.go:readPushSessionMessageComparisonsWithConn]`,
      `[push_existing_session_batch.go:runPGBatchQueries]`,
      `[push_fingerprint.go:pushDigest.Scan]`.
    - `newSessionBatch` pipelines via `pgx.Batch` (flushing at 8 MiB) and verifies
      creation/no-exclusion tags before falling back per session;
      `existingSessionBatch` pipelines metadata-only existing session updates
      (`prepareExistingSessionBatch`/`canQueue`/`queue`/`finish`) with
      sequential fallback on `errPushExistingSessionBatch`; `fullPushRun`
      checkpoints resume state (`pg_full_push_run_v1`) only across matching
      target/archive/generation/marker/data-version runs, and
      `incrementalPushRun`/`incrementalPushTracker` checkpoint per-session
      fingerprint hashes under `incrementalPushRunStateKey`
      (`"pg_incremental_push_progress_v1"`) during incremental pushes
      `[push_new_session_batch.go:newSessionBatch.finish]`,
      `[push_existing_session_batch.go:existingSessionBatch]`,
      `[push_existing_session_batch.go:errPushExistingSessionBatch]`,
      `[push_resume.go:fullPushRun.resumableAs]`,
      `[push_resume.go:incrementalPushRunStateKey]`,
      `[push_resume.go:incrementalPushRun]`,
      `[push_resume.go:incrementalPushTracker]`.
    - `syncProjectIdentityObservations` and `syncWorktreeMappings` enforce
      archive-salt consistency and exclusive `publicationScope` ownership when
      running project-filtered pushes; `syncCursorUsageTable` is a no-op when
      filtered `[project_identity_upsert.go:upsertSourceArchiveScope]`,
      `[worktree_mappings_push.go:Sync.syncWorktreeMappings]`,
      `[push.go:syncCursorUsageTable]`.
    - `backfillIsAutomatedPGWithProgress` and `backfillHostedAutomationPG`
      evaluate automation verdicts on bounded UTF-8 `bytea` prefixes
      (`auditAutomatedMatchingHashPG`, falling back to full text in 500-row
      batches), preserve verdicts when `prompt_evidence_discarded` is true,
      fence `sessions` updates on `s.<column>::text = v.version`, refresh
      affected session/raw quality signals, and reconcile parentless worker /
      `raw_session_links` spawn states (`clearableHeadlessWorkerPG`,
      `reconcileRawSpawnLinks`)
      `[automated_audit.go:auditAutomatedMatchingHashPG]`,
      `[automated_audit.go:writeAutomationVerdictsPG]`,
      `[automated_audit.go:reconcileRawSpawnLinks]`,
      `[automated_audit.go:backfillHostedAutomationPG]`.
    - `backfillMessageUsageCountersPG` populates
      `usage_output_tokens`/`usage_web_search_requests` in 5,000-row batches
      (`token_usage` CAS + `sessions.updated_at` bump);
      `fillMessageUsageCountersPG` logs and defers `isTransactionConflict`
      errors during push schema checks
      `[message_usage_counters.go:backfillMessageUsageCountersPG]`,
      `[message_usage_counters.go:fillMessageUsageCountersPG]`.
- **Read Serving, Search, Parameter Limits, & Cache Isolation**:
    - `Store.ReadOnly()` returns `true`; borrowed read-snapshot views
      (`s.readTx != nil`) forbid pool mutations (`requireOwnedPool` ->
      `db.ErrReadOnly`), disable concurrent sub-queries
      (`supportsConcurrentReads`), freeze pricing via `to_regclass` guards, and
      bypass persistent `UsageCacheReader` and `kept` caches
      `[store.go:Store.ReadOnly]`, `[store_runtime.go:Store.requireOwnedPool]`,
      `[store_runtime.go:Store.runIndependentReads]`,
      `[pricing.go:Store.loadPricingMap]`,
      `[usage_cache.go:ConfigureUsageCache]`, `[usage_kept.go:keptUsageVersion]`.
    - `snapshotRetained` serves standby and non-cache-owner primary reads
      (`usage`, `plan_usage`, `search`) inside `ReadOnly` `LevelRepeatableRead`
      transactions with frozen `pricingSnapshot`, keyed by
      `snapshotUsageVersion` (`usage_history_token` UUID + journal revision +
      `usage_session_changes` OID + pricing generation) and coalesced via
      `kept.Flights` (re-snapshotting if a flight returns a newer version)
      `[usage_standby.go:snapshotUsageVersion]`,
      `[usage_standby.go:snapshotRetained]`, `[usage_standby.go:snapshotLoad]`.
    - `retryPGCuration` retries complete curation/trash transactions up to 5 tries
      (`10ms`–`100ms` exponential backoff) only on `isTransactionConflict`
      `[curation_retry.go:retryPGCuration]`.
    - `IN`-list queries chunk at `maxPGVars` (500), cursor/report tokens are
      HMAC-SHA256 signed (`EncodeCursor`/`EncodeActivityReportToken`),
      `scanPGContentMatches`/`searchContentRegexPG` close `rows` before
      `deriveLexicalUnitsPG`, and `analytics.go` / `trends_parts.go` inline
      narrow window literals and `MATERIALIZED` CTEs to protect pgx generic
      query plans `[analytics.go:pgQueryChunked]`, `[sessions.go:EncodeCursor]`,
      `[search_content.go:scanPGContentMatches]`,
      `[trends_parts.go:pgTrendSessionWindow]`.
    - `pgFTSExpression` translates `db.ParseFTSExpression` Boolean ASTs to
      parameterized `ILIKE ... ESCAPE E'\\'` predicates (returning `"FALSE"`
      when empty); `searchKept` caches ordered `pgSearchKey` lists in
      `searchKept`/`trendsDisk`, incrementally re-querying only `changed` IDs on
      contiguous `usageHistoryCheckpoints` tokens and rolling back
      `SAVEPOINT search_journal` on read-tx permission errors
      `[fts_expression.go:pgFTSExpression]`,
      `[search_refresh.go:Store.searchKept]`,
      `[search_refresh.go:Store.searchUsageChanges]`.
    - `searchContentSemanticPG` and `searchContentHybridPG` require a wired
      `VectorSearcher` (unless `f.KeywordOnly`), over-fetch
      `max(f.Limit*4, db.SemanticOverfetchMin)`, lift sidebar-child exclusion
      via `db.SemanticContentSessionFilter` (`semanticAllowedSessionIDsPG`),
      apply `f.Scope` and subordinate penalties (`db.ApplySubordinatePenalty` /
      `db.RRFMerge`), classify unit-less hybrid keyword hits structurally
      (`classifyUnitlessHybridHitsPG`), let keyword anchors/snippets win on
      shared hybrid units (`enrichHybridMatchesPG`), and build/redact snippets
      from full message content (`enrichSemanticHitsPG`)
      `[search_content_semantic.go:Store.searchContentSemanticPG]`,
      `[search_content_semantic.go:Store.semanticAllowedSessionIDsPG]`,
      `[search_content_hybrid.go:Store.searchContentHybridPG]`,
      `[search_content_hybrid.go:Store.classifyUnitlessHybridHitsPG]`,
      `[search_content_hybrid.go:Store.enrichHybridMatchesPG]`.
    - `keptAnalytics` bypasses caching for `ActiveSince`, `"Local"` timezone, or
      `db.TerminationUsesTime`, skips standbys (`keptAnalyticsVersion`), and
      versions saved panels (`keptDashboardVersion`) on `sync_metadata` tokens;
      `resolveAnalyticsMessageScope` returns `nil` without a model filter and
      preserves `FormatISO8601` subsecond timestamps; `catalogSQL` delegates
      inventory/rules/worktree/identity queries to `readbase.Catalog`
      `[analytics_kept.go:keptAnalyticsWithLoads]`,
      `[analytics_kept.go:Store.keptDashboardVersion]`,
      `[analytics_scope.go:Store.resolveAnalyticsMessageScope]`,
      `[catalog.go:Store.catalog]`.
    - `ListSessions` loads per-session model summaries via `db.LoadSessionModels`
      and selects `sessions.forked_from_session_id` alongside
      `SearchBranchNames` (`(*Store).SearchBranchNames` and
      `(*HostedStore).SearchBranchNames`); `readDirectDailyUsage` populates
      `BranchBreakdowns` when `f.BranchBreakdowns` is set (attributed via
      `pgDailyUsageAttributedBranchColumn`) and `pgCursorUsageRowsSQLForBounds`
      excludes cursor usage rows whenever `f.RequiresSessionScope()`
      `[sessions.go:ListSessions]`, `[sessions.go:Store.SearchBranchNames]`,
      `[hosted_forward.go:HostedStore.SearchBranchNames]`,
      `[usage.go:readDirectDailyUsage]`,
      `[usage.go:pgCursorUsageRowsSQLForBounds]`.
    - `activityReportInputs` and `keptActivityReport` retain pre-read
      `LoadUsageChanges` revisions, invalidate cached reports on
      `usageJournalOID` changes or overlapping `changed`/Claude-peer/project-map
      updates, and reuse unmodified session activity runs (`pgActivityAllTime`)
      within `len(changed) <= max(64, len(previous.candidates)/4)`;
      `activityReportSessionsWhere` selects `s.git_branch` into
      `activity.SessionMeta.GitBranch`, and `activityreport_disk.go` versions
      disk parts with `pgActivityDiskVersion = "pg-activity-inputs-3|"`
      `[activityreport_inputs.go:Store.activityReportInputs]`,
      `[activityreport_inputs.go:Store.activityUsageInputs]`,
      `[activityreport_kept.go:Store.activityKeptVersion]`,
      `[activityreport_kept.go:Store.keptActivityReport]`,
      `[activityreport.go:Store.activityReportSessionsWhere]`,
      `[activityreport_disk.go:pgActivityDiskVersion]`.
    - `Mark`-based change journal (`usage_session_changes`) uses
      `DEFERRABLE INITIALLY DEFERRED` `trg_uc_stamp` to assign commit-ordered
      revisions, excluding `sessions.automation_audit_hash` so background audits
      do not invalidate usage/dashboard caches
      `[usage_changes.go:installUsageChangeJournalPG]`.
    - `SaveFrictionDigest` enforces monotonic digest revisions
      (`db.ErrFrictionDigestConflict`), single-digest subject membership
      (`db.ErrFrictionMembershipConflict`), and session row-version CAS
      (`db.ErrFrictionSubjectsChanged`); `frictionLinkTx` locks
      `friction_patterns` `FOR UPDATE`, `DeleteFrictionIssueLink` atomically
      pauses auto-filing, `ListFrictionFindings` populates `Retry` via
      `db.FrictionRetrySQL` and `db.FrictionRetryPosition`, and
      `FrictionErrorGroups` delegates to `db.ReadFrictionErrorGroups` (returning
      `db.ErrFrictionGroupsUnavailable` on missing column/table)
      `[friction_digest.go:SaveFrictionDigest]`,
      `[friction_issue.go:frictionLinkTx]`,
      `[friction_issue.go:DeleteFrictionIssueLink]`,
      `[friction_list.go:ListFrictionFindings]`,
      `[friction_groups.go:Store.FrictionErrorGroups]`.
    - `writeFrustrationCountBatch` guards `session_frustration_counts` with
      `rules_version <= EXCLUDED.rules_version` and `pg_try_advisory_xact_lock`
      \+ `FOR UPDATE OF c SKIP LOCKED`; `pgFrustrationQuery` only enables SQL
      regex prefiltering when `serverEncoding == "UTF8"`
      `[frustration_counts.go:writeFrustrationCountBatch]`,
      `[frustration_sql.go:pgFrustrationQuery]`.
- **Vectors**:
    - Requires `vector >= 0.8.0` with `halfvec` in a qualified extension schema;
      `publishVectorRecipe` writes `params` only when `NULL`;
      `parkSessionVectorDocs` shifts old ordinals `< 0` while search queries
      filter `d.ordinal >= 0`; scoped pushes promote to generation-wide unless
      `vector_generation_machines` carries this pusher's witness and generation
      IDs remain unchanged; `EmbedBatch` no longer preloads
      `existingChunkGenerationsTx`, while `writeSessionVectorsKeeping` uses
      `changedVectorDocuments` (replacing `hostedDocumentMetadataChanged`) and
      deletes stale `vector_push_state` and changed `doc_key` chunk rows across
      other generations when document sets or content hashes change
      `[vector_schema.go:vectorHalfvecAvailable]`,
      `[vector_schema.go:publishVectorRecipe]`,
      `[vector_push.go:parkSessionVectorDocs]`,
      `[vector_search.go:vectorSearcher.lookupDocs]`,
      `[vector_push.go:pushVectors]`, `[hosted_vector_worker.go:EmbedBatch]`,
      `[hosted_vector_worker.go:changedVectorDocuments]`,
      `[vector_push.go:writeSessionVectorsKeeping]`.
    - `scanHostedSession` scans `scanHostedUnits` inside a `ReadOnly`
      `LevelRepeatableRead` snapshot and checks `sessions` existence in the same
      transaction so concurrent restores cannot mask a deleted session
      `[unit_scan.go:scanHostedUnits]`, `[unit_scan.go:scanHostedSession]`.
- **Raw Custody, Hosted Projection, Tenant Isolation, & Parity**:
    - `raw_manifests`, `raw_manifest_entries`, and `raw_manifest_objects` are
      append-only via `raw_ingest_reject_accepted_mutation()`
      `[raw_ingest_schema.go:rawIngestAppendOnlyDDL]`.
    - `RawUploadStore.Append` enforces `expectedOffset` fencing and `File.Sync` on
      the `os.Root` spool *before* advancing `offset_bytes` in DB, while
      `isRawUploadDirectorySyncUnsupported` ignores only platform-unsupported
      directory-sync errnos (`EINVAL`/`ENOSYS`/`ENOTSUP` on Unix;
      `ERROR_ACCESS_DENIED`/`ERROR_INVALID_FUNCTION`/`ERROR_INVALID_HANDLE`/`ERROR_NOT_SUPPORTED`
      on Windows) `[raw_upload_store.go:Append]`,
      `[raw_upload_sync_unix.go:isRawUploadDirectorySyncUnsupported]`,
      `[raw_upload_sync_windows.go:isRawUploadDirectorySyncUnsupported]`.
    - `RawProjectionStore` enforces lease/head/tenant fencing (`ErrLeaseLost`),
      acquires locks in strict order (head -> lease -> sorted
      `lockHostedAliases` 256-bucket advisory locks -> sorted
      `raw_session_groups` -> `raw_corpus_state` singleton), isolates
      `piebald`/`hermes` source-local identities (`rawGroupID`, `rawBaseAlias`),
      computes deterministic `normalized-content-v1` revisions (omitting empty
      `rawPostV1SessionFields` such as `ForkedFromSessionID`) and per-message
      pin keys (`rawContentRevision`, `rawMessageKey`), writes `"forked_from"`
      edges in `raw_session_links` (`writeRawLinks`), separates mutable recency
      state in `raw_content_revisions.recency_state` (`publishRawRecency`),
      verifies effective pins against decoded payloads (`pinReferencePage`),
      reconciles longest-extension prefixes (`reconcileRawPrefixes`), and never
      acquires source-head locks after group locks (`SettlePendingSignals`)
      `[raw_projection_fence.go:RawProjectionStore.lockLease]`,
      `[raw_projection.go:RawProjectionStore.Project]`,
      `[hosted_legacy_curation.go:lockHostedAliases]`,
      `[raw_projection_content.go:rawGroupID]`,
      `[raw_projection_content.go:rawContentRevision]`,
      `[raw_projection_content.go:rawPostV1SessionFields]`,
      `[raw_projection_links.go:writeRawLinks]`,
      `[raw_projection_signals.go:publishRawRecency]`,
      `[raw_projection_pin_batch.go:RawProjectionStore.pinReferencePage]`,
      `[raw_projection_prefix.go:reconcileRawPrefixes]`,
      `[raw_runtime.go:SettlePendingSignals]`.
    - `OpenHosted`, `EnsureHostedTenant`, and `CheckHostedTenant` bind one schema
      immutably to one tenant (`hosted_tenant_binding` + `hosted_tenant_check` +
      `FORCE ROW LEVEL SECURITY`), enforce
      `search_path`/`agentsview.tenant_id`/`row_security = on` on every pool
      checkout, and reject privileged/non-isolated runtime roles
      `[connect.go:OpenHosted]`, `[hosted_tenant.go:EnsureHostedTenant]`,
      `[hosted_tenant.go:CheckHostedTenant]`,
      `[hosted_tenant_schema.go:InstallHostedTables]`.
    - `HostedStore` executes reads in `LevelRepeatableRead` transactions checking
      `(Identity, Selection, Corpus)` revisions (`ErrHostedIdentityChanged`),
      seals AES-256-GCM cursors to `(tenant, IdentityRevision)`, fails closed on
      raw/legacy identity collisions (`SessionIdentityError{State: "ambiguous"}`
      in both `resolve` and `legacyWriteOnce`), translates `ForkedFromSessionID`
      links via `hostedRefs.session` (`keep: true`), encodes enrolled raw device
      selectors injectively as `'raw-device:' || hex(device_id)` over active
      non-excluded branches (`hostedRawMachineSourceSQL`), restricts legacy
      deletes via `deleteLegacyExcludedSessionRows`, and uses
      `hosted_legacy_revision` trigger (`NOWAIT` + SQLSTATE `40001` retry) for
      legacy curation concurrency `[hosted_store.go:hostedRead]`,
      `[hosted_store.go:sealCursor]`,
      `[hosted_session_ids.go:HostedStore.resolve]`,
      `[hosted_session_ids.go:hostedRefs.session]`,
      `[hosted_legacy_curation.go:HostedStore.legacyWriteOnce]`,
      `[hosted_legacy_curation.go:deleteLegacyExcludedSessionRows]`,
      `[hosted_machine_filter.go:hostedRawMachineSourceSQL]`,
      `[hosted_legacy_revision.go:hostedLegacyRevisionBody]`.
    - `CompareRawParity` runs `REPEATABLE READ READ ONLY` snapshots, matches
      `(agent, parserID)` components via `matchRawParityCandidates` (keeping `~`
      host-prefixed and `piebald`/`hermes` IDs unmatchable unless
      `scopedMachineDevice=true`), compares unmasked struct/child fields and
      `raw_session_links` (including `"forked_from"` / `ForkedFromSessionID`)
      via `compareRawParitySnapshots`, and gates `Passes()` on `!Unstable`, zero
      pending/failed/unsupported heads, `Counts.Equal > 0`, and zero
      `Differs`/`LegacyOnly`/`HostedOnly`/`Ambiguous`/`Unmatchable`
      `[raw_parity.go:CompareRawParity]`,
      `[raw_parity.go:RawParityReport.Passes]`,
      `[raw_parity_compare.go:matchRawParityCandidates]`,
      `[raw_parity_compare.go:compareRawParitySnapshots]`.

## Side Effects

- **PostgreSQL / CockroachDB DDL, Triggers, & Locks**:
    - Schema/table/index/extension/trigger/function installation and `ALTER TABLE`
      migrations (`EnsureSchema`, `schemaColumnMigrations`,
      `EnsureServeBaseSchema`, `RunServeMaintenance`, `BuildToolSearchIndexes`,
      `ensureUsageChangeJournalPG`, `installAutomationAuditSchemaPG`,
      `ensureRawIngestSchemaPG`, `installRawProjectionUpgrade`,
      `EnsureHostedTenant`, `InstallHostedTables`, `ensureVectorChunkTable`,
      `DropVectorGeneration`, `ProvisionHostedVector`)
      `[schema.go:ensureSchemaPG]`,
      `[schema_columns.go:schemaColumnMigrations]`,
      `[serve_maintenance.go:RunServeMaintenance]`,
      `[usage_changes.go:ensureUsageChangeJournalPG]`,
      `[automated_audit_schema.go:installAutomationAuditSchemaPG]`,
      `[raw_ingest_schema.go:ensureRawIngestSchemaPG]`,
      `[raw_projection_schema.go:installRawProjectionUpgrade]`,
      `[hosted_tenant.go:EnsureHostedTenant]`,
      `[vector_admin.go:DropVectorGeneration]`,
      `[hosted_vector_provision.go:ProvisionHostedVector]`.
    - Session-level advisory locks (`pg_try_advisory_lock` + `discardPGConn` on
      unlock failure in `schema.go:createMissingToolSearchIndexesPG` and
      `serve_maintenance.go:withServeIndexAdvisoryLockPG`), transaction-level
      advisory locks (`migrateMoneyColumnsPG`, `writeFrustrationCountBatch`,
      `EnsureHostedTenant`, `lockHostedAliases`, `hosted_legacy_revision`), and
      `sync_metadata` row locks (`lockSyncMetadataRow`, `pricingSyncLockKey`).
- **Database DML & Transactions**:
    - Push, curation, pricing, friction, frustration, automation/usage-counter
      backfills, raw ingest/upload/job, raw projection, hosted curation, and
      vector workers execute transactional `INSERT`/`UPDATE`/`DELETE` across
      mirrored tables, `sync_metadata`, `raw_*` custody/projection tables,
      `vector_*` tables, and `hosted_tenant_binding`;
      `DetectInsightGenerationAvailability` and `DetectFrictionAvailability`
      probe capability inside rolled-back write transactions
      `[push.go:pushBatchAttempt]`, `[friction.go:pushFrictionFindings]`,
      `[session_aliases.go:replacePGSessionAliases]`,
      `[codex_scope.go:deletePGScopedExcludedSessionRows]`,
      `[automated_audit.go:backfillIsAutomatedPGCore]`,
      `[message_usage_counters.go:backfillMessageUsageCountersPG]`,
      `[store.go:DetectInsightGenerationAvailability]`,
      `[friction_digest.go:DetectFrictionAvailability]`,
      `[pricing.go:Sync.syncModelPricing]`,
      `[raw_ingest_store.go:CommitManifest]`,
      `[raw_projection.go:RawProjectionStore.Project]`,
      `[raw_projection_signals.go:publishRawRecency]`,
      `[hosted_legacy_curation.go:HostedStore.legacyWriteOnce]`,
      `[vector_push.go:pushVectors]`.
- **Connection Pools, Goroutines, & Timers**:
    - `OpenContext`/`OpenHosted` configure `*sql.DB` pools (resized up to 15 on
      serve via `sizeServePool`), and `OpenHosted` executes `set_config` on
      checkout `[connect.go:OpenHosted]`, `[store.go:sizeServePool]`.
    - Spawns background goroutines/timers for deferred serve maintenance and
      read-only usage-counter polling (`StartBackground`), usage cache warming
      (`WarmUsageCache`), frustration count backfill and async saves
      (`StartFrustrationFill`, `storeFrustrationCountsForRead`), upload spool
      cleanup (`NewRawUploadStore` 15m ticker until `Close`), pricing coalescing
      (`startPricingLoad`), trend workers (`GetTrendsTerms`), and parallel
      read/scan worker pools (`runIndependentReads`, `readActivityCandidates`,
      `scanFrustrationParallel`) `[serve_maintenance.go:Store.StartBackground]`,
      `[usage_cache.go:WarmUsageCache]`,
      `[frustration_fill.go:StartFrustrationFill]`,
      `[frustration_counts.go:storeFrustrationCountsForRead]`,
      `[raw_upload_store.go:NewRawUploadStore]`,
      `[pricing.go:Store.startPricingLoad]`, `[trends.go:loadTrendsTerms]`,
      `[store_runtime.go:Store.runIndependentReads]`.
- **Process-Wide & In-Memory Caches**:
    - Mutates process-wide `ensuredSchemas` `sync.Map`
      (`recordEnsuredSchemaLocked`, `forgetEnsuredSchemaLocked`), plus per-store
      `kept` memos and flight coalescers (`searchKept`, `activityInputs`,
      `activityKept`, `analytics`, `snapshotRetained`)
      `[schema_cache.go:ensuredSchemas]`,
      `[search_refresh.go:Store.searchKept]`,
      `[activityreport_inputs.go:Store.activityReportInputs]`,
      `[activityreport_kept.go:Store.keptActivityReport]`,
      `[analytics_kept.go:keptAnalyticsWithLoads]`,
      `[usage_standby.go:snapshotRetained]`.
- **Local SQLite & Filesystem Disk I/O**:
    - `Sync` mutates local `sync_state` watermarks, backfills, normalized
      timestamps, `pg_full_push_run_v1`, and `pg_incremental_push_progress_v1`
      checkpoints `[push.go:savePushState]`,
      `[push_resume.go:fullPushRunTracker.save]`,
      `[push_resume.go:incrementalPushTracker.save]`,
      `[time.go:NormalizeLocalSyncStateTimestamps]`.
    - `Store` opens/reads/writes disk caches (`trendsDisk`, `activityDisk`,
      `UsageCacheReader`), `RawUploadStore` spools/syncs `<uploadID>.part` files
      and directories under `raw-upload-spool` (`0o700`/`0o600`, respecting
      `isRawUploadDirectorySyncUnsupported`), and `EmbedBatch` uses
      `vector.NewVectorSpool` temp files `[usage_cache.go:ConfigureUsageCache]`,
      `[activityreport_disk.go:savePGActivityParts]`,
      `[search_refresh.go:Store.keepSearchKeys]`,
      `[analytics_kept.go:keptAnalyticsWithLoads]`,
      `[raw_upload_store.go:writeRawUploadChunk]`,
      `[raw_upload_sync_unix.go:isRawUploadDirectorySyncUnsupported]`,
      `[raw_upload_sync_windows.go:isRawUploadDirectorySyncUnsupported]`,
      `[hosted_vector_worker.go:EmbedBatch]`.
- **Logging & External Callbacks**:
    - Invokes `log.Printf` / `os.Stderr` warnings (`WarnInsecureSSL`, deferred
      schema/counter fill logs), `Sync` progress/test callbacks, and vector
      encoder callbacks (`VectorQueryEncoder`, `kitvec.EncodeFunc`)
      `[connect.go:WarnInsecureSSL]`,
      `[schema_cache.go:Sync.recordEnsuredSchemaLocked]`,
      `[message_usage_counters.go:fillMessageUsageCountersPG]`,
      `[serve_maintenance.go:Store.StartBackground]`,
      `[vector_search.go:vectorSearcher.PrepareSemanticSearch]`,
      `[hosted_vector_worker.go:EmbedBatch]`.

## Verification

- Run: `go test -tags fts5 ./internal/postgres`
- Run (with PostgreSQL test service): `make test-postgres`
