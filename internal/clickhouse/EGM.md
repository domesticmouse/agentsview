# clickhouse

## Overview

ClickHouse read-only replica backend (`package clickhouse`) implementing
`storage.Replica` and `db.Store` for multi-machine serving alongside incremental
archive push (`Sync`) from a local SQLite source. It manages versioned
`ReplacingMergeTree` and derived `MergeTree` schemas, pricing catalogs, usage
rollups, semantic vector embeddings, analytics, full-text/regex/hybrid search,
and activity report derivation.

## Interface

- **Backend & Connection Management**:
    - `Backend` (`[backend.go:Backend]`), `ReplicaTarget`
      (`[backend.go:ReplicaTarget]`) implementing `storage.Replica` (`Name`,
      `DisplayName`, `Targets`, `ResolveTarget`, `ValidateTarget`, `NewPusher`,
      `OpenStore`, `OpenServeStore`, `Status`, `LastPushAt`,
      `VectorGenerations`, `OpenVectorSearcher`).
    - `DefaultDatabase` (`[connect.go:DefaultDatabase]`), `Target`
      (`[connect.go:Target]`), `(Target).DatabaseName`
      (`[connect.go:Target.DatabaseName]`), `CheckTransportSecurity`
      (`[connect.go:CheckTransportSecurity]`), `RedactDSN`
      (`[connect.go:RedactDSN]`), `TargetFingerprint`
      (`[connect.go:TargetFingerprint]`), `Open` (`[connect.go:Open]`),
      `OpenForAdmin` (`[connect.go:OpenForAdmin]`), `IsPermissionError`
      (`[connect.go:IsPermissionError]`).
- **Schema & Maintenance**:
    - `SchemaVersion` (`[schema.go:SchemaVersion]`, value `14`), `EnsureSchema`
      (`[schema.go:EnsureSchema]`), `EnsureSchemaOn`
      (`[schema.go:EnsureSchemaOn]`), `CheckSchemaCompat`
      (`[schema.go:CheckSchemaCompat]`), `CheckDataVersionCompat`
      (`[schema.go:CheckDataVersionCompat]`).
    - `EnsureServeBaseSchema` (`[serve_maintenance.go:EnsureServeBaseSchema]`),
      `EnsureServeBaseSchemaOn`
      (`[serve_maintenance.go:EnsureServeBaseSchemaOn]`), `RunServeMaintenanceOn`
      (`[serve_maintenance.go:RunServeMaintenanceOn]`).
    - Mirror DDL tables (`[schema.go:mirrorTables]`): `sync_metadata`,
      `source_archives`, `sessions` (with `id_tail` bloom filter skip index),
      `messages`, `usage_events`, `session_plan_usage`, `session_usage_totals`,
      `cursor_usage_events`, `cursor_usage_conversations`, `model_pricing`,
      `model_pricing_bands`, `genai_pricing`, `pricing_meta`,
      `usage_event_prices`, `usage_price_contexts`, `usage_price_models`,
      `source_project_identity_observations`,
      `source_session_project_identity_snapshots`,
      `source_worktree_project_mappings`, `tool_calls`, `tool_result_events`,
      `commit_links`, `image_text`, `retained_commit_links`, `secret_findings`,
      `vector_generations`, `vector_documents`, `vector_chunks`,
      `vector_push_state`, `starred_sessions`, `pinned_messages`.
    - Derived DDL tables and views: `usage_messages` and `usage_messages_mv`
      (`[schema_usage_messages.go:usageMessagesSchema]`),
      `terminal_event_snapshots` and `terminal_event_snapshots_mv`
      (`[schema_terminal_events.go:terminalEventSnapshotsCreateSQL]`,
      `[schema_terminal_events.go:terminalEventSnapshotView]`),
      `usage_session_snapshots`
      (`[schema_usage_messages.go:usageSessionSnapshotsCreateSQL]`),
      `prepared_usage` and `prepare_usage`
      (`[schema_usage_messages.go:ensurePreparedUsage]`,
      `[schema_usage_messages.go:createPreparedUsageView]`), `usage_rollup`
      (`[usage_rollup.go:chUsageRollupTableSQL]`).
- **Sync / Pusher**:
    - `Sync` (`[sync.go:Sync]`), `SyncStatus` (`[sync.go:SyncStatus]`), `New`
      (`[sync.go:New]`), `ReadStatus` (`[sync.go:ReadStatus]`),
      `(Sync).EnsureSchema` (`[sync.go:Sync.EnsureSchema]`), `(Sync).Close`
      (`[sync.go:Sync.Close]`), `(Sync).Push` (`[sync.go:Sync.Push]`),
      `(Sync).Status` (`[sync.go:Sync.Status]`), `(Sync).PushWithOptions`
      (`[push.go:PushWithOptions]`).
    - `SessionContent` (`[push_fingerprint.go:SessionContent]`), `fullPushRun` /
      `pendingFullPushRun` / `readRunFingerprints`
      (`[push_resume.go:fullPushRun]`, `[push_resume.go:Sync.pendingFullPushRun]`,
      `[push_resume.go:Sync.readRunFingerprints]`), `dashboardFactsVersion` /
      `computeDashboardFacts` (`[dashboard_facts.go:dashboardFactsVersion]`,
      `[dashboard_facts.go:computeDashboardFacts]`).
    - Mirror usage pricing push: `usagePricer`, `syncUsagePrices`,
      `priceUsageBatch`, `adoptPendingUsageModels`, `pruneUsagePrices`
      (`[usage_prices_push.go:usagePricer]`,
      `[usage_prices_push.go:Sync.syncUsagePrices]`,
      `[usage_prices_push.go:Sync.priceUsageBatch]`,
      `[usage_prices_push.go:Sync.adoptPendingUsageModels]`,
      `[usage_prices_push.go:Sync.pruneUsagePrices]`).
- **Read-Only Store (`*Store` implementing `db.Store`)**:
    - Store lifecycle & cursors: `Store` (`[store.go:Store]`), `NewStore`
      (`[store.go:NewStore]`), `NewStoreFromDB` (`[store.go:NewStoreFromDB]`),
      `MemoryBackendName` (`[store.go:Store.MemoryBackendName]`), `DB`
      (`[store.go:Store.DB]`), `Close` (`[store.go:Store.Close]`), `ReadOnly`
      (`[store.go:Store.ReadOnly]`), `HasFTS` (`[store.go:Store.HasFTS]`),
      `SetCustomPricing` (`[store.go:Store.SetCustomPricing]`),
      `SetCursorSecret` (`[store.go:Store.SetCursorSecret]`), `EncodeCursor`
      (`[store.go:Store.EncodeCursor]`), `DecodeCursor`
      (`[store.go:Store.DecodeCursor]`).
    - Sessions, messages & bindings: `FindSessionIDsByPartial`,
      `FindSessionIDsByRawSuffix`, `GetStats`, `GetProjects`,
      `GetActiveProjectLabels`, `GetAgents`, `GetMachines`, `GetBranches`,
      `SearchBranchNames` (`[sessions.go:Store.FindSessionIDsByPartial]` through
      `[sessions.go:Store.SearchBranchNames]`); `ListStarredSessionIDs`,
      `ListPinnedMessages`, `ListSecretFindings`, `GetMachineLabels`,
      `GetMachineAliases`, `SecretFindingSource`, `GetMessages`,
      `GetMessagesWindow`, `GetAllMessages`, `GetSessionActivity`,
      `GetSessionTiming`, `ListSessions`, `GetSidebarSessionIndex`,
      `GetSession`, `GetSessionFull`, `ListTrashedSessions`, `GetChildSessions`,
      `GetSessionVersion`, `GetMatchingMachineIDs`, `GetSessionTreeMarker`
      (`[sessions_base.go:Store.ListStarredSessionIDs]` through
      `[sessions_base.go:Store.GetSessionTreeMarker]`); `GetResumeModelCounts`
      (`[messages.go:GetResumeModelCounts]`); `SessionSourceChanged`,
      `SessionSourceBinding`
      (`[session_source_binding.go:Store.SessionSourceChanged]`,
      `[session_source_binding.go:Store.SessionSourceBinding]`).
    - Search, edits & unit bounds: `Search`, `SearchSession`, `SearchContent`
      (`[search.go:(*Store).Search]` through
      `[search.go:(*Store).SearchContent]`); `RecentEdits`
      (`[recentedits.go:(*Store).RecentEdits]`); `NearestUserBoundaries`,
      `RunExtents` (`[unit_range.go:Store.NearestUserBoundaries]`,
      `[unit_range.go:Store.RunExtents]`).
    - Vector search: `LookupVectorGeneration`
      (`[vector_search.go:LookupVectorGeneration]`), `ListVectorGenerationInfo`
      (`[vector_search.go:ListVectorGenerationInfo]`), `NewVectorSearcher`
      (`[vector_search.go:NewVectorSearcher]`),
      `(vectorSearcher).PrepareSemanticSearch`
      (`[vector_search.go:vectorSearcher.PrepareSemanticSearch]`),
      `(vectorSearcher).ResolveMessageUnits`
      (`[vector_search.go:vectorSearcher.ResolveMessageUnits]`),
      `(Store).SetVectorSearcher`
      (`[vector_search.go:Store.SetVectorSearcher]`),
      `(Store).SetSemanticUnavailableReason`
      (`[vector_search.go:Store.SetSemanticUnavailableReason]`),
      `(Store).HasSemantic` (`[vector_search.go:Store.HasSemantic]`).
    - Analytics & trends: `GetAnalyticsSummary`, `GetAnalyticsActivity`,
      `GetAnalyticsHeatmap`, `GetAnalyticsProjects`, `GetAnalyticsHourOfWeek`,
      `GetAnalyticsSessionShape`, `GetAnalyticsTools`, `GetAnalyticsSkills`,
      `GetAnalyticsVelocity`, `GetAnalyticsTopSessions`, `GetAnalyticsSignals`,
      `GetAnalyticsSignalSessions`, `GetTrendsTerms`
      (`[analytics_base.go:Store.GetAnalyticsSummary]` through
      `[analytics_base.go:Store.GetTrendsTerms]`); internal SQL/memo helpers
      `loadAnalyticsSessions`, `analyticsSQL`, `chPopulateFrustrationMarkers`,
      `chAnalyticsFactSets`, `chFrustrationPromptsSQL`, `chFactsKnown`
      (`[analytics.go:Store.loadAnalyticsSessions]`,
      `[analytics.go:analyticsSQL]`,
      `[analytics.go:Store.chPopulateFrustrationMarkers]`,
      `[analytics.go:chAnalyticsFactSets]`,
      `[frustration_sql.go:chFrustrationPromptsSQL]`,
      `[dashboard_facts.go:chFactsKnown]`).
    - Usage & plan counts: `CHUsageAggregateRow`
      (`[usage.go:CHUsageAggregateRow]`), `GetDailyUsage`,
      `GetTopSessionsByCost`, `GetUsageSessionCounts`,
      `GetUsageMatchingSessionCount`, `GetSessionPlanUsage`,
      `GetSessionUsageTotal`, `GetSessionUsage`
      (`[usage.go:Store.GetDailyUsage]` through
      `[usage.go:Store.GetSessionUsage]`); `GetPlanUsageSessionCounts`
      (`[plan_usage_counts.go:GetPlanUsageSessionCounts]`); pricing catalog &
      contexts `chUsagePriceFormatVersion`, `chLoadPricingCatalog`,
      `chUsagePricingDigest`, `chUsagePriceContext`, `usagePriceContexts`,
      `pricingSnapshot` (`[usage_prices.go:chUsagePriceFormatVersion]`,
      `[usage_prices.go:chLoadPricingCatalog]`,
      `[usage_prices.go:chUsagePricingDigest]`,
      `[usage_prices.go:chUsagePriceContext]`,
      `[usage_prices.go:Store.usagePriceContexts]`,
      `[usage_prices.go:Store.pricingSnapshot]`).
    - Activity reports: `StartBackground`
      (`[activityreport_disk.go:Store.StartBackground]`),
      `ActivityReportSourceProbe`
      (`[activityreport_probe.go:Store.ActivityReportSourceProbe]`),
      `EncodeActivityReportToken`
      (`[activityreport_token.go:Store.EncodeActivityReportToken]`),
      `DecodeActivityReportToken`
      (`[activityreport_token.go:Store.DecodeActivityReportToken]`),
      `GetActivityReport`, `BuildActivityReportArtifacts`,
      `ActivityReportCandidateSource`, `GetSessionUsageRows`
      (`[activityreport.go:(*Store).GetActivityReport]` through
      `[activityreport.go:(*Store).GetSessionUsageRows]`); SQL pricing & memo
      helpers `activityUsageSourceFor`, `keptActivityUsageSums`,
      `readActivityUsageSums`, `clickActivityUsageSQL`
      (`[activityusage_sql.go:activityUsageSourceFor]`,
      `[activityusage_sql.go:Store.keptActivityUsageSums]`,
      `[activityusage_sql.go:Store.readActivityUsageSums]`,
      `[activityusage_sql.go:clickActivityUsageSQL]`).
    - Catalog, identities, worktrees & commit links: `catalog` / `catalogSQL`
      (`[catalog.go:Store.catalog]`, `[catalog.go:catalogSQL]`),
      `ListProjectIdentityObservations`, `BuildProjectIdentityMap`
      (`[project_identity.go:ListProjectIdentityObservations]`,
      `[project_identity.go:BuildProjectIdentityMap]`), `GetProjectInventory`
      (`[project_inventory.go:GetProjectInventory]`), `ListProjectRules`
      (`[project_rules.go:ListProjectRules]`), `ListArchiveWorktreeCandidates`
      (`[worktree_candidates.go:Store.ListArchiveWorktreeCandidates]`),
      `SessionCommitLinks`, `CommitSessionLinks`
      (`[commit_links.go:Store.SessionCommitLinks]`,
      `[commit_links.go:Store.CommitSessionLinks]`).
    - Part tracking & memo byte estimation: `finalRows` / `prepareFinalRows` /
      `finalRowsChange.settle` (`[final_rows.go:finalRows]`,
      `[final_rows.go:Store.prepareFinalRows]`,
      `[final_rows.go:finalRowsChange.settle]`); `dailyUsageRowsBytes` and byte
      estimators (`[memo_bytes.go:dailyUsageRowsBytes]`,
      `[memo_bytes.go:dailyUsageRowBytes]`,
      `[memo_bytes.go:analyticsSessionBytes]`,
      `[memo_bytes.go:sessionListingBytes]`).
- **Integration Test Helpers (`//go:build chtest`)**:
    - `TestingAlphaID` (`[testing.go:TestingAlphaID]`), `TestingBetaID`
      (`[testing.go:TestingBetaID]`), `TestingNewPushedStore`
      (`[testing.go:TestingNewPushedStore]`).
- **Subdirectories**:
    - [`./chtest/EGM.md`](./chtest/EGM.md): Integration test harness managing
      ClickHouse containers and isolated per-test databases.

## Invariants

- **Read-only store & transport security**:
    - `Store.ReadOnly` unconditionally returns `true`, and `Store` embeds
      `readbase.MirrorStubs` so mirror instances reject local writes
      (`[store.go:Store.ReadOnly]`).
    - `CheckTransportSecurity` rejects non-loopback targets without verified TLS
      unless `allowInsecure` is explicitly enabled
      (`[connect.go:CheckTransportSecurity]`,
      `[backend.go:Backend.ValidateTarget]`); `Target.DatabaseName` enforces
      `[A-Za-z_][A-Za-z0-9_]*` (`[connect.go:Target.DatabaseName]`,
      `[connect.go:validIdentifier]`).
    - `connectOptions` sets `final=1` on connections and configures pool sizes
      (`defaultMaxOpenConns=12`, `pageMaxOpenConns=4`,
      `compactionReadTimeout=1h`) (`[connect.go:connectOptions]`,
      `[connect.go:openPages]`, `[connect.go:openCompaction]`).
- **Schema compatibility, versioning & migrations**:
    - `CheckDataVersionCompat` rejects mirrors where `MAX(data_version)` exceeds
      `db.CurrentDataVersion()` (`[schema.go:CheckDataVersionCompat]`);
      `CheckSchemaCompat` verifies all `mirrorTables`, derived tables,
      `updated_at` timestamp column types, and required backfill markers unless
      deferred (`[schema.go:checkSchemaCompatOptions]`).
    - `OpenServeStore` tolerates `IsPermissionError` on `EnsureServeBaseSchema` by
      switching to non-writable schema mode, while failing on non-permission
      errors (`[backend.go:Backend.OpenServeStore]`).
    - `usage_messages_mv` and `terminal_event_snapshots_mv` assign odd revisions
      (`toUInt128(push_version)*2 + 1`), whereas one-time startup backfills
      assign even revisions (`toUInt128(push_version)*2`) so live inserts win
      for equal `push_version`
      (`[schema_usage_messages.go:ensureUsageMessages]`,
      `[schema_terminal_events.go:ensureTerminalEventSnapshots]`).
    - Snapshot granularity rebuilds (`usage_session_snapshots`), `prepared_usage`
      rebuilds, and `usage_rollup` partition builds avoid missing-table windows:
      `EXCHANGE TABLES` is probed first (`chExchangeSupported`) and skipped on
      NFS/no-exchange servers
      (`[schema_snapshot_granularity.go:rebuildUsageSnapshots]`,
      `[schema_usage_messages.go:chExchangeSupportedSinceStart]`);
      `prepared_usage` and `usage_rollup` publish via `REPLACE PARTITION` from
      verified staging tables
      (`[schema_usage_messages.go:publishPreparedUsageBuild]`,
      `[usage_rollup.go:buildUsageRollup]`).
    - `ensuredSchemas` skips caching (`recordEnsuredSchema` returns `false`) while
      any `usage_session_snapshots_rebuild_*` table is pending
      (`[schema_cache.go:recordEnsuredSchema]`).
- **Push ordering, resumability & deduplication**:
    - `PushWithOptions` runs `EnsureSchema` and `CheckDataVersionCompat` before
      writes, checks `currentSessionRowSQL` for legacy rows, resumes interrupted
      full pushes only when `DatabaseID`, `Scope`, `SchemaVersion`, and
      `DataVersion` match (`[push_resume.go:Sync.pendingFullPushRun]`,
      `[push_resume.go:Sync.readRunFingerprints]`), writes
      `sessions.forked_from_session_id` (included in `snapshotFingerprint` only
      when set, and selected in `sessionCols`) (`[schema.go:266]`,
      `[push.go:sessionRow]`, `[push_fingerprint.go:snapshotFingerprint]`,
      `[sessions.go:sessionCols]`), computes `dashboardFacts` at `DateTime64(6)`
      precision (`[dashboard_facts.go:computeDashboardFacts]`,
      `[dashboard_facts.go:storedDateTime64]`), and advances cursor/revision
      metadata (`lastPushCutoffKeyBase`) and `compactAfterRewrite` only when
      `result.Errors == 0` (`[push.go:PushWithOptions]`,
      `[push.go:pushWithOptions]`).
    - `syncUsagePrices` / `priceUsageBatch` / `adoptPendingUsageModels` price
      uncovered mirror keys under `chUsagePriceFormatVersion` (`5`) in
      `usagePriceInsertBatch` (`20000`) batches, leave new models `pending`
      until `adoptUsageModels` covers the mirror before advancing
      `usagePricedDigestKey` and `usagePricedCursorKey`, and `pruneUsagePrices`
      retains inactive digest partitions for `usagePriceRetention`
      (`24 * time.Hour`) (`[usage_prices.go:chUsagePriceFormatVersion]`,
      `[usage_prices_push.go:usagePriceInsertBatch]`,
      `[usage_prices_push.go:Sync.syncUsagePrices]`,
      `[usage_prices_push.go:Sync.adoptPendingUsageModels]`,
      `[usage_prices_push.go:Sync.pruneUsagePrices]`).
    - Per-batch writes insert children before parents and price usage rows before
      deleting vanished older-version rows (`push_version < version`) and
      finally inserting `usage_session_snapshots` and `sessions`
      (`[push.go:pushSessionBatch]`, `[push.go:dependentTables]`,
      `[push.go:deleteVanishedRows]`).
    - Append fast-path falls back to full session rewrite whenever
      `keptRowsPublished` detects missing/stale prefix ordinals or
      `insertCarriedSnapshots` misses a carried row
      (`[push.go:pushSessionBatch]`, `[push_append.go:keptRowsPublished]`,
      `[push_append.go:insertCarriedSnapshots]`).
    - `syncProjectIdentityObservations` enforces `source_archives`
      `source_archive_salt` equality
      (`[project_identity_upsert.go:upsertSourceArchiveScope]`);
      `syncModelPricing` writes expanded OpenRouter ownership before replacing
      `model_pricing` and retires ownership afterward
      (`[pricing_push.go:syncModelPricing]`).
    - `pushVectors` defers sessions that failed row push or drifted in
      `SessionDocs`, writes `vector_documents` and `vector_chunks` before
      deleting stale rows and inserting `vector_push_state`, bounds HTTP delete
      keys to `vectorFlushKeysBytes` (`96 KiB`), and skips/clears vectors for
      usage-only archives (`[vector_push.go:pushVectors]`,
      `[vector_push.go:flushVectorBatch]`,
      `[vector_push.go:vectorFlushKeysLimit]`).
- **Query correctness, caching & concurrency**:
    - Activity and usage reports gate on `checkUsageBackfillReady` /
      `checkActivityBackfillsReady`
      (`[activityreport_disk.go:checkUsageBackfillReady]`,
      `[activityreport_disk.go:checkActivityBackfillsReady]`), pin a
      `partsSnapshot` via `withPartsSnapshot` (`[usage.go:withPartsSnapshot]`),
      validate `usageCaptureStable` / `usageRowsVersion` (tracked incrementally
      via `finalRows` with `smallFinalPartRows = 8192`, `maxFinalKeys = 2_000`,
      and `finalRowsChange.settle` against active parts) before committing
      memory or disk caches (`[usage.go:usageRowsVersion]`,
      `[usage_disk.go:usageCaptureStable]`, `[final_rows.go:finalRows]`,
      `[final_rows.go:finalRowsChange.settle]`), and bound memo entries using
      `memo_bytes.go` size estimators (`dailyUsageRowsBytes = 128 << 20`,
      `[memo_bytes.go:dailyUsageRowsBytes]`). `dailyUsageForCatalog` and
      `usageSessionBranches` populate `BranchBreakdowns` when
      `f.BranchBreakdowns` is set, `chCursorUsageRowsWhere` excludes cursor usage
      rows whenever `f.RequiresSessionScope()` is true
      (`[usage.go:dailyUsageForCatalog]`,
      `[usage.go:Store.usageSessionBranches]`,
      `[usage.go:chCursorUsageRowsWhere]`), and `activityReportSessions` selects
      `s.git_branch` into `m.GitBranch`
      (`[activityreport.go:Store.activityReportSessions]`).
    - `readActivityUsageSums` / `clickActivityUsageSQL` evaluate SQL survivor
      selection, ASOF rate/band/bucket pricing via external tables, `cityHash64`
      tie-breaking, and `Int128` overflow flags
      (`[activityusage_sql.go:Store.readActivityUsageSums]`,
      `[activityusage_sql.go:clickActivityUsageSQL]`), while
      `usagePriceContexts` caps inline known-ID lookups at
      `maxKnownPriceContextIDs` (`2048`)
      (`[usage_prices.go:Store.usagePriceContexts]`).
    - `loadAnalyticsSessions` uses `dashboard_facts_version = 1` (`chFactsKnown`)
      fast paths before scanning messages/tool calls
      (`[analytics.go:Store.loadAnalyticsSessions]`,
      `[analytics.go:chAnalyticsFactSets]`,
      `[dashboard_facts.go:dashboardFactsVersion]`), and
      `chPopulateFrustrationMarkers` / `chFrustrationPromptsSQL` prefilter plain
      ASCII prompts with `SETTINGS final = 0` outer reads and
      `PREWHERE ... SETTINGS final = 1` key filtering
      (`[analytics.go:Store.chPopulateFrustrationMarkers]`,
      `[frustration_sql.go:chFrustrationPromptsSQL]`).
    - Token counts clamp to `[0, db.MaxPlausibleTokens]`
      (`[usage.go:chClampTokens]`,
      `[schema_usage_messages.go:usageSessionSnapshotsCreateSQL]`),
      `usage_rollup` reads verify timezone alignment to 900-second buckets and
      guard `Int128` sums against `Int64` overflow
      (`[usage_rollup_read.go:(*Store).usageRollupZoneAligned]`,
      `[usage_rollup_read.go:chUsageRollupGroupsSQL]`).
    - `DecodeCursor` verifies 2-part HMAC-SHA256 tokens with `hmac.Equal` under
      `cursorMu` (`[store.go:Store.DecodeCursor]`);
      `EncodeActivityReportToken`/`DecodeActivityReportToken` copy
      `cursorSecret` under `cursorMu.RLock()`
      (`[activityreport_token.go:Store.EncodeActivityReportToken]`).
    - `Search` / `SearchContent` reset any
      `f.Limit <= 0 || f.Limit > db.Max*Limit` back to `db.DefaultSearchLimit` /
      `db.DefaultContentSearchLimit`, reject malformed modes/sources/regexes
      with `&db.SearchInputError`, and require a non-nil vector searcher for
      semantic or non-keyword-only hybrid search (`[search.go:(*Store).Search]`,
      `[search.go:(*Store).SearchContent]`,
      `[search_content_hybrid.go:searchContentHybrid]`,
      `[search_content_semantic.go:searchContentSemantic]`).

## Side Effects

- **ClickHouse DDL, mutations & data writes**:
    - Creates databases and tables, alters columns (`LowCardinality`,
      `MATERIALIZE COLUMN`), adds/drops skipping indexes, drops
      partitions/staging tables, updates/recreates views, and runs
      `EXCHANGE TABLES` / `REPLACE PARTITION` /
      `SYSTEM WAIT|STOP|START|REFRESH VIEW` (`[schema.go:EnsureSchemaOn]`,
      `[schema_views.go:ensureView]`,
      `[schema_usage_messages.go:ensurePreparedUsage]`,
      `[schema_snapshot_granularity.go:rebuildUsageSnapshots]`,
      `[serve_maintenance.go:RunServeMaintenanceOn]`,
      `[usage_rollup.go:buildUsageRollup]`).
    - Executes `ALTER TABLE ... UPDATE` mutations (`[schema.go:typePricingTimes]`,
      `[dialogue_storage.go:dedupeStoredDialogue]`) and
      `OPTIMIZE TABLE ... FINAL` (`[compact.go:compactRewrittenTables]`).
    - Performs native batch `INSERT`s and `DELETE FROM` mutations across mirror,
      pricing, usage-price (`usage_event_prices`, `usage_price_contexts`,
      `usage_price_models`), curation, identity, worktree, commit-link, and
      vector tables (`[push.go:pushSessionBatch]`,
      `[push.go:deleteMirrorSessions]`, `[pricing_push.go:replaceModelPricing]`,
      `[usage_prices_push.go:Sync.insertUsagePrices]`,
      `[usage_prices_push.go:Sync.pruneUsagePrices]`,
      `[curation_push.go:replaceCuration]`,
      `[project_identity_upsert.go:syncProjectIdentityObservations]`,
      `[worktree_mappings_push.go:commitWorktreeMappingPublication]`,
      `[commit_links.go:Sync.replaceRetainedCommitLinks]`,
      `[vector_push.go:flushVectorBatch]`).
- **SQLite & local vector reads**:
    - Reads local archive sessions, curation state, pricing tables, Cursor usage,
      project identities, worktree mappings, and vector exports from `s.local`
      and `s.vectorSource` during push (`[push.go:pushWithOptions]`,
      `[pricing_push.go:syncModelPricing]`,
      `[project_identity_upsert.go:syncProjectIdentityObservations]`,
      `[vector_push.go:pushVectors]`).
- **Disk I/O & network calls**:
    - Opens ClickHouse TCP/HTTP connections (`[connect.go:openWithOptions]`,
      `[connect.go:openBulk]`) and invokes query embedding callbacks `v.encode`
      (`[vector_search.go:vectorSearcher.PrepareSemanticSearch]`).
    - Opens and reads/writes disk caches `clickhouse-activity-reports` and
      `clickhouse-usage` keyed by credential-redacted host/database hash
      (`[activityreport_disk.go:Store.openActivityReportDisk]`,
      `[usage.go:Store.GetTopSessionsByCost]`, `[search.go:(*Store).Search]`,
      `[analytics_base.go:Store.GetTrendsTerms]`).
- **Goroutines, locks & process-global state**:
    - Spawns background maintenance/warm-up and report sweep goroutines
      (`[activityreport_disk.go:Store.StartBackground]`), lock-renewal
      goroutines (`[schema_usage_messages.go:rebuildPreparedUsage]`), and
      parallel activity/pairing workers
      (`[activityreport.go:startActivityReportPairs]`,
      `[activitypairing.go:Store.readActivitySessionInputs]`).
    - Acquires mutexes/singleflights (`connMu`, `cursorMu`, `vectorMu`,
      `usageVersions`, `usageExtent`, `usageRollups`, `probeCache.mu`,
      `coverageCache`, `deltaCache`, `pricing.mu`, `priceContexts.mu`,
      `frustrationMarkers`, `analyticsListings`, `trendsReads`, `searchReads`)
      and updates package-level `ensuredSchemas`
      (`[schema_cache.go:ensuredSchemas]`).
    - Emits diagnostic logs via `log.Print`/`log.Printf` and `os.Stderr`
      (`[activityreport_disk.go:Store.StartBackground]`,
      `[serve_maintenance.go:RunServeMaintenanceOn]`,
      `[push.go:pushWithOptions]`).

## Verification

- Run: `go test -tags fts5 ./internal/clickhouse/...` (and
  `make test-clickhouse`)
