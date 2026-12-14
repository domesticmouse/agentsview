# internal/server

## Overview

`internal/server` implements the HTTP, SSE, OpenAPI, restricted-ingress, and
Chrome native-messaging server for AgentsView. It wires the embedded SPA
(`web.Assets`), Huma-typed `/api/v1` and `/api` endpoints, raw transfer/upload
handlers, real-time SSE streams (`Broadcaster`, `sessionwatch`), idle-shutdown
and sync-suspension tracking (`IdleTracker`), archive
freshness/write-serialization guards, and process/opener/replica orchestration
into a single `*Server` lifecycle.

## Interface

### Core Server, Lifecycle, and Configuration

- `Server`,
  `New(cfg config.Config, database db.Store, engine *sync.Engine, opts ...Option) *Server`
  (passing `service.WithT3Code(cfg.T3StateDB)` when wrapping `*db.DB`),
  `Option`, `VersionInfo` `[server.go:Server]`, `[server.go:New]`,
  `[server.go:Option]`, `[server.go:VersionInfo]`
- API version constants: `APIVersion` (`68`), `SyncPendingAPIVersion` (`15`),
  `UsageWaitAPIVersion` (`26`), `ArchiveWatchPushAPIVersion` (`27`),
  `KataAPIVersion` (`14`), `FrictionRunDateAPIVersion` (`64`),
  `FrictionAPIVersion` (`13`), `ScopedWatchPushAPIVersion` (`7`),
  `SubagentUsageAPIVersion` (`6`), `UsageRefreshAPIVersion` (`12`)
  `[server.go:APIVersion]`
- Server lifecycle & network helpers: `(*Server).Handler`,
  `(*Server).ListenAndServe`, `(*Server).Serve`, `(*Server).Shutdown`,
  `(*Server).SetPort`, `(*Server).SetGithubToken`, `(*Server).ConfigSnapshot`,
  `(*Server).SerializeArchiveWrite`, `CollectionOff`, `ListenAvailablePort`,
  `FindAvailablePort` `[server.go:Server.Handler]`,
  `[server.go:Server.ListenAndServe]`, `[server.go:Server.Serve]`,
  `[server.go:Server.Shutdown]`, `[server.go:Server.SetPort]`,
  `[server.go:Server.SetGithubToken]`,
  `[huma_routes_daemon.go:Server.ConfigSnapshot]`,
  `[huma_routes.go:Server.SerializeArchiveWrite]`,
  `[server.go:CollectionOff]`, `[server.go:ListenAvailablePort]`,
  `[server.go:FindAvailablePort]`
- Server options (`Option`):
    - Ingestion & sync: `WithIngestionReloader` (`IngestionReloader`),
      `WithIngestionFreshness` (`IngestionFreshness`),
      `WithSyncIntervalOverride`, `WithLocalSyncRunner` (`LocalSyncRunner`),
      `WithLocalResyncRunner` (`LocalResyncRunner`), `WithLocalCompactRunner`
      (`LocalCompactRunner`), `WithArchiveSources`,
      `WithHTTPRemoteCleanupRegistry`, `WithProjectIdentityBackfillFailure`,
      `WithCodexCloudStatus` `[server.go:WithIngestionReloader]`,
      `[server.go:WithIngestionFreshness]`, `[server.go:WithLocalSyncRunner]`,
      `[server.go:WithLocalResyncRunner]`, `[server.go:WithLocalCompactRunner]`,
      `[huma_routes_codex_cloud.go:WithCodexCloudStatus]`
    - Raw sync & replicas: `WithRawSyncServices` (`RawSyncDeviceAuth`,
      `RawSyncCustody`), `WithRawSyncUploads` (`RawSyncUploads`),
      `WithRawSyncStatus` (`RawSyncStatusReader`), `WithRawCaptureStatus`
      (`*rawwatch.StatusBoard`), `WithRawSyncJobHealth` (`RawSyncJobHealth`),
      `WithRawSyncTenant`, `WithVectorPushSource`, `WithReplicas`
      `[server.go:WithRawSyncServices]`, `[server.go:WithRawSyncUploads]`,
      `[server.go:WithRawSyncStatus]`,
      `[huma_routes_daemon.go:WithRawCaptureStatus]`,
      `[server.go:WithRawSyncJobHealth]`, `[server.go:WithRawSyncTenant]`,
      `[huma_routes_push.go:WithVectorPushSource]`,
      `[huma_routes_push.go:WithReplicas]`
    - Insights, recall, friction, embeddings, telemetry, daemon:
      `WithGenerateFunc`, `WithGenerateStreamFunc`,
      `WithInsightLogDrainTimeouts`, `WithFriction`, `WithKataConn`,
      `WithRecallCorpusMutationNotifier`, `WithRecallExtractionStatusProvider`
      (`RecallExtractionStatusProvider`, `RecallExtractionLifecycleController`),
      `WithMemoryRefreshRequester`, `WithEmbeddingsRuntime`
      (`EmbeddingsRuntime`, `EmbeddingsManager`, `EmbeddingsSetupStatus`),
      `WithEmbeddingsUnavailableReason`, `WithArtifactExchangeRunner`
      (`ArtifactExchangeRunner`, `ArtifactExchangeRequest`),
      `WithTelemetryCapture`, `WithDaemonPersistence`, `WithDaemonRestart`
      `[server.go:WithGenerateFunc]`, `[server.go:WithFriction]`,
      `[huma_routes_kata.go:WithKataConn]`,
      `[server.go:WithRecallExtractionStatusProvider]`,
      `[huma_routes_embeddings.go:WithEmbeddingsRuntime]`,
      `[artifact_exchange.go:WithArtifactExchangeRunner]`,
      `[telemetry_capture.go:WithTelemetryCapture]`,
      `[server.go:WithDaemonPersistence]`, `[server.go:WithDaemonRestart]`
    - Runtime & metadata: `WithVersion`, `WithDataDir`, `WithBaseContext`,
      `WithBasePath`, `WithBroadcaster`, `WithIdleTracker`,
      `WithSessionMutationNotifier`, `WithUpdateChecker` (`UpdateCheckFunc`),
      `WithChromeSetup`, `WithPprof` `[server.go:WithVersion]`,
      `[server.go:WithBasePath]`, `[server.go:WithBroadcaster]`,
      `[server.go:WithIdleTracker]`, `[update.go:UpdateCheckFunc]`,
      `[server.go:WithChromeSetup]`
- Restricted ingress, signing, startup probe, and Chrome host:
    - `(*Server).RestrictedHandler`, `(*Server).StartRestrictedListener`,
      `RestrictedListener` `[request_signing.go:Server.RestrictedHandler]`,
      `[request_signing_listener.go:Server.StartRestrictedListener]`,
      `[request_signing_listener.go:RestrictedListener]`
    - `(*Server).EnableStartupProbe`, `(*Server).DisableStartupProbe`,
      `(*Server).StartupProbeChallenge`, `ValidStartupProbeResponse`
      `[startup_probe.go:Server.EnableStartupProbe]`,
      `[startup_probe.go:Server.DisableStartupProbe]`,
      `[startup_probe.go:Server.StartupProbeChallenge]`,
      `[startup_probe.go:ValidStartupProbeResponse]`
    - `(*Server).ServeChromeHost` `[chrome_host.go:Server.ServeChromeHost]`
    - Route registration & HTTP param/response helpers:
      `(*Server).registerTypedAPIRoutes`, `configureRouteGroup`,
      `parseIntParam`, `parseBoolParam`, `parseNonNegativeIntParam`,
      `clampLimit`, `writeJSON`, `writeError`
      `[huma_route_groups.go:Server.registerTypedAPIRoutes]`,
      `[huma_route_groups.go:configureRouteGroup]`, `[params.go:clampLimit]`,
      `[response.go:writeJSON]`
- Streaming, idle tracking, OpenAPI, and shared DTOs:
    - `Broadcaster`, `NewBroadcaster`, `Event`, `(*Broadcaster).Emit`,
      `(*Broadcaster).Subscribe`, `(*Broadcaster).SubscribeWakes`
      `[broadcaster.go:Broadcaster]`, `[broadcaster.go:NewBroadcaster]`
    - `SSEStream`, `(*SSEStream).Send`, `(*SSEStream).SendWithID`,
      `(*SSEStream).SendJSON`, `(*SSEStream).ForceWriteDeadlineNow`
      `[sse.go:SSEStream]`
    - `IdleTracker`, `NewIdleTracker`, `(*IdleTracker).SetSyncIdle`,
      `(*IdleTracker).Wrap`, `(*IdleTracker).BeginWork`, `(*IdleTracker).Do`,
      `(*IdleTracker).Touch`, `(*IdleTracker).Run`,
      `(*IdleTracker).DisableShutdown` `[idle.go:IdleTracker]`,
      `[idle.go:NewIdleTracker]`
    - `OpenAPISpec`, `OpenAPIJSON` `[openapi.go:OpenAPISpec]`,
      `[openapi.go:OpenAPIJSON]`
    - Shared schema/filter/response types: `BoolIncludeInput`,
      `AnalyticsFilterInput`, `DataProjectsInput`, `PingInfo`, `Opener`,
      `SessionListFilters`, `UsageFilterInput`, `UsageSummaryInput`,
      `Comparison`, `ProjectTotal`, `ModelTotal`, `AgentTotal`, `BranchTotal`,
      `CacheStats`, `UnsupportedUsage`, `UsageSummaryResponse`,
      `ResyncRequiredHeader` `[huma_routes.go:BoolIncludeInput]`,
      `[huma_routes_analytics.go:AnalyticsFilterInput]`,
      `[huma_routes_data.go:DataProjectsInput]`,
      `[huma_routes_health.go:PingInfo]`, `[openers.go:Opener]`,
      `[huma_routes_sessions.go:SessionListFilters]`,
      `[huma_routes_usage.go:UsageFilterInput]`,
      `[huma_routes_usage.go:UsageSummaryInput]`, `[usage.go:BranchTotal]`,
      `[usage.go:UsageSummaryResponse]`,
      `[huma_routes_sync.go:ResyncRequiredHeader]`

### HTTP / Huma Route Surface

- SPA, OpenAPI, Startup & Debug: `GET /` (`handleSPA`), `GET /api/openapi`
  (`humaConfig`), `GET /_agentsview/startup` (`describeStartupProbe`),
  optional `GET /debug/pprof/{,cmdline,profile,symbol,trace}` and
  `POST /debug/pprof/symbol` (`WithPprof`) `[server.go:Server.routes]`,
  `[server.go:Server.humaConfig]`, `[startup_probe.go:describeStartupProbe]`
- Health & Daemon: `GET /api/ping` (`registerHealthRoutes`),
  `GET /api/v1/daemon/raw-sync` & `POST /api/v1/daemon/{persist,restart}`
  (`registerDaemonRoutes`) `[huma_routes_health.go:registerHealthRoutes]`,
  `[huma_routes_daemon.go:registerDaemonRoutes]`
- Sessions, Commits, Annotations, Pins, Starred, Openers:
    - `GET /api/v1/sessions`, `GET /api/v1/sessions/sidebar-index`,
      `GET /api/v1/session-ids/resolve`, `GET /api/v1/sessions/{id}`,
      `GET /api/v1/sessions/{id}/{messages,commits,file-references,tool-calls,tool-sequences,children,activity,timing,usage,watch,export,md,directory,search}`,
      `GET /api/v1/events`,
      `POST /api/v1/sessions/{id}/{publish,resume,open,restore}`,
      `POST /api/v1/sessions/{upload,batch-delete}`,
      `PATCH /api/v1/sessions/{id}/rename`, `DELETE /api/v1/sessions/{id}`,
      `DELETE /api/v1/sessions/{id}/permanent`, `GET|DELETE /api/v1/trash`
      `[huma_routes_sessions.go:registerSessionRoutes]`
    - `POST /api/v1/commits/sessions`
      `[huma_routes_commits.go:registerCommitRoutes]`,
      `PATCH /api/v1/sessions/{id}/labels` & `PUT /api/v1/sessions/{id}/parent`
      `[huma_routes_session_annotations.go:registerSessionAnnotationRoutes]`
    - `GET /api/v1/pins`, `GET /api/v1/sessions/{id}/pins`,
      `POST|DELETE /api/v1/sessions/{id}/messages/{messageId}/pin`,
      `DELETE /api/v1/sessions/{id}/pin-references/{messageKey}`
      `[huma_routes_pins.go:registerPinRoutes]`
    - `GET /api/v1/starred`, `PUT|DELETE /api/v1/sessions/{id}/star`,
      `POST /api/v1/starred/bulk`
      `[huma_routes_starred.go:registerStarredRoutes]`
    - `GET /api/v1/openers` `[huma_routes_openers.go:registerOpenersRoutes]`
- Analytics, Activity, Trends, Usage, Recent Edits, Metadata:
    - `GET /api/v1/analytics/{summary,activity,heatmap,projects,hour-of-week,sessions,velocity,tools,skills,top-sessions,signals,signal-sessions}`
      `[huma_routes_analytics.go:registerAnalyticsRoutes]`
    - `GET /api/v1/activity/report`,
      `GET /api/v1/activity/report/{report_id}/sessions`
      `[huma_routes_activity.go:registerActivityRoutes]`,
      `[huma_routes_activity_sessions.go:Server.humaActivityReportSessions]`,
      `[activity_report_tokens.go:encodeActivityToken]`
    - `GET /api/v1/trends/terms` `[huma_routes_trends.go:registerTrendsRoutes]`,
      `GET /api/v1/recent-edits`
      `[huma_routes_recentedits.go:registerRecentEditsRoutes]`
    - `GET /api/v1/usage/{summary,summary/stream,comparison,pairwise-comparison,top-sessions}`
      `[huma_routes_usage.go:registerUsageRoutes]`
    - `GET /api/v1/{projects,machines,branches,branch-names,agents,stats,session-stats,version,memory/status,update/check}`
      `[huma_routes_metadata.go:registerMetadataRoutes]`
- Search, Recall, Memory, Insights, Friction, Kata, Secrets:
    - `GET /api/v1/search`, `GET /api/v1/search/content`
      `[huma_routes_search.go:registerSearchRoutes]`
    - `GET /api/v1/recall/entries`, `GET /api/v1/recall/entries/{id}`,
      `POST /api/v1/recall/entries/{id}/review`,
      `GET /api/v1/recall/extraction/{status,progress}`,
      `POST /api/v1/recall/extraction/activate`,
      `POST /api/v1/recall/extraction/generations/{fingerprint}/retire`,
      `POST /api/v1/recall/{query,import}`
      `[huma_routes_recall.go:registerRecallRoutes]`
    - Build-tagged `//go:build evalingest`:
      `POST /api/v1/recall/eval/trajectories`
      `[recall_eval_ingest.go:Server.registerEvalIngestRoutes]` (no-op under
      `!evalingest`
      `[recall_eval_ingest_off.go:Server.registerEvalIngestRoutes]`)
    - Optional hidden `POST /api/v1/memory/refresh`
      `[memory_refresh.go:Server.registerMemoryRefreshRoute]` and
      `POST /api/v1/telemetry/events` (`WithTelemetryCapture`)
      `[telemetry_capture.go:Server.registerTelemetryCaptureRoute]`
    - `GET /api/v1/insights`, `GET /api/v1/insights/{id}`,
      `GET /api/v1/insights/{id}/{export,md}`,
      `POST /api/v1/insights/{id}/publish`, `DELETE /api/v1/insights/{id}`,
      `POST /api/v1/insights/generate`
      `[huma_routes_insights.go:registerInsightsRoutes]`
    - `GET /api/v1/friction/digests`, `GET /api/v1/friction/digests/{date}`,
      `GET /api/v1/friction/digests/{date}/md`,
      `GET /api/v1/friction/{findings,patterns}`, `POST /api/v1/friction/run`,
      `POST /api/v1/diagnostics`
      `[huma_routes_friction.go:registerFrictionRoutes]`,
      `[huma_routes_diagnostics.go:Server.humaAppendDiagnostic]`
    - `POST|PUT|DELETE /api/v1/friction/patterns/{fingerprint}/issue`
      `[huma_routes_friction_issue.go:registerFrictionIssueRoutes]`,
      `GET /api/v1/kata/status` `[huma_routes_kata.go:registerKataRoutes]`
    - `GET /api/v1/secrets`, `POST /api/v1/secrets/scan`
      `[huma_routes_secrets.go:registerSecretsRoutes]`
- Sync, Remote Sync, Raw Sync, Push, Transfers, Session Ingest, Data, Import,
  Export, Assets, Embeddings, Config, Settings:
    - `POST /api/v1/{sync,resync,sync/remotes,sessions/sync}`,
      `GET /api/v1/sync/status` `[huma_routes_sync.go:registerSyncRoutes]`
    - `GET /api/v1/changes/stream`
      `[huma_routes_changes.go:registerChangeStreamRoutes]`,
      `GET /api/v1/codex-cloud/status`
      `[huma_routes_codex_cloud.go:registerCodexCloudRoutes]`
    - `GET /api/v1/remote-sync/targets`
      `[huma_routes_remote_sync.go:registerRemoteSyncRoutes]`,
      `POST /api/v1/remote-sync/{manifest,origin-metadata,archive}` and
      `POST /api/v1/artifacts/exchange`
      `[huma_routes_transfers.go:describeTransferRoutes]`
    - `POST /api/v1/sessions/ingest` `[session_push.go:describeSessionPushRoute]`
    - `POST /api/v1/raw-sync/{tokens,objects/missing,manifests,uploads}`,
      `GET /api/v1/raw-sync/{status,health}`,
      `HEAD|PATCH /api/v1/raw-sync/uploads/{upload_id}`
      `[huma_routes_raw_sync.go:registerRawSyncRoutes]`,
      `[huma_routes_raw_sync_health.go:registerRawSyncHealthRoute]`,
      `[huma_routes_raw_upload.go:registerRawUploadRoutes]`
    - `POST /api/v1/push/{replica}` `[huma_routes_push.go:registerPushRoutes]`
    - `GET /api/v1/data/{projects,projects/{project_key}/sessions,project-rules,project-reclassification/candidates}`,
      `POST /api/v1/data/{compact,migrate-images/preview,migrate-images,strip-images/preview,strip-images}`
      `[huma_routes_data.go:registerDataRoutes]`
    - `GET|POST /api/v1/import/claude-ai/chrome`,
      `GET|POST /api/v1/import/chatgpt/projects`,
      `PUT /api/v1/import/chatgpt/projects/selection`,
      `DELETE /api/v1/import/chatgpt/projects/{id}`,
      `POST /api/v1/import/{platform}/sync`,
      `POST /api/v1/import/claude-ai/sync/results/{id}`,
      `POST /api/v1/import/{claude-ai,chatgpt}`
      `[huma_routes_import.go:registerImportRoutes]`
    - `POST /api/v1/export/conversations/initialize`
      `[huma_routes_conversation_export.go:registerConversationExportRoutes]`,
      `GET /api/v1/assets/{filename}`
      `[huma_routes_assets.go:registerAssetRoutes]`
    - `POST /api/v1/embeddings/{setup,build,switch-drain}`,
      `GET /api/v1/embeddings/{status,generations}`,
      `POST /api/v1/embeddings/generations/{id}/{activate,retire}`
      `[huma_routes_embeddings.go:registerEmbeddingsRoutes]`
    - `GET|POST /api/v1/config/{github,terminal}`,
      `POST /api/v1/config/recall/test`
      `[huma_routes_config.go:registerConfigRoutes]`,
      `[recall_settings.go:Server.humaTestRecall]`, `GET|PUT /api/v1/settings`,
      `GET|POST /api/v1/settings/worktree-mappings`,
      `PUT|DELETE /api/v1/settings/worktree-mappings/{id}`,
      `POST /api/v1/settings/worktree-mappings/{apply,preview,reclassify}`,
      `PUT|DELETE /api/v1/settings/session-project-assignments/{session_id}`
      `[huma_routes_settings.go:registerSettingsRoutes]`,
      `[worktree_mappings.go:worktreeMappingsResponse]`

### Subdirectories

- None.

## Invariants

- **Middleware order & base path**: `Server.Handler` wraps `s.mux` in order:
  `idle.Wrap` -> optional `basePath` redirect/strip -> `cspMiddleware` ->
  `authMiddleware` -> `hostCheckMiddleware` -> `corsMiddleware` ->
  `gzipMiddleware` -> `logMiddleware` -> `archiveStaleMiddleware` -> `s.mux`
  `[server.go:Server.Handler]`. Missing files under `assets/` return 404
  rather than falling back to `index.html`; `serveIndexWithBase` rewrites
  `href="/` and `src="/` before injecting `<base>`
  `[server.go:Server.handleSPA]`, `[server.go:Server.serveIndexWithBase]`.
- **Auth, DNS-rebinding, CORS, and localhost checks**:
    - `protectedPath` gates `/api/` and `/debug/pprof/` (when `pprofEnabled`),
      leaving static/SPA routes unauthenticated
      `[auth.go:Server.protectedPath]`.
    - Token verification uses `subtle.ConstantTimeCompare`; `?token=` query auth
      is accepted only on SSE paths (`/events`, `/changes/stream`, `*/watch`);
      machine-auth paths (`sessionPushPath`, `/api/v1/remote-sync/`,
      `/api/v1/artifacts/exchange`) and required auth fail closed if
      `AuthToken == ""` `[auth.go:Server.authMiddlewareRequired]`,
      `[auth.go:isSSEPath]`.
    - Raw-sync own-auth paths authenticate via `s.rawSyncDeviceAuth` (never legacy
      `AuthToken`), enforce per-route scopes and `s.rawSyncTenant` equality, and
      bound auth context to `min(WriteTimeout, 5s)` when `force` is true
      `[auth.go:Server.isRawSyncOwnAuthPath]`,
      `[auth.go:Server.authenticateRawSyncRequest]`.
    - `isLocalhostRequest` and `isLocalhostContext` return `false` when
      `restrictedIngress` is active or `X-Forwarded-For`/`X-Real-IP`/`Forwarded`
      headers are present, requiring `net.IP.IsLoopback()`
      `[auth.go:isLocalhostRequest]`, `[huma_routes.go:isLocalhostContext]`.
    - `hostCheckMiddleware` rejects non-allowlisted `Host` headers (403) on
      protected non-remote-auth requests (allowing up-interface IPs on port in
      `bindAll` mode); `corsMiddleware` rejects disallowed origins (403) on
      `OPTIONS` and mutating methods for non-remote-auth `/api/` requests
      `[server.go:hostCheckMiddleware]`, `[server.go:corsMiddleware]`.
    - Restricted ingress (`RestrictedHandler` / `StartRestrictedListener`) binds
      loopback only, allows at most one running listener on `Server`, requires
      `AuthToken != ""` when any key has `grant == "reader"`, rejects reload
      changes to `ExternalURL`/`ReplayDB`/`Listen`, and restricts routes to
      `contributor` vs `reader` allowlists in `restrictedOperation`
      `[request_signing.go:Server.RestrictedHandler]`,
      `[request_signing.go:restrictedOperation]`,
      `[request_signing_listener.go:StartRestrictedListener]`.
- **Archive freshness, read-only/mirror guards, and write serialization**:
    - `archiveStaleMiddleware` runs `EnsureFresh` on `/api/` endpoints outside
      probes (`archiveFreshnessProbe`, which exempts `/api/ping`,
      `/api/v1/version`, `/api/v1/sync/status`, and `/api/v1/daemon/raw-sync`)
      and `archiveFreshnessExempt`, adds `NotCollectingHeader` on
      `CollectionOff(noSync, readOnly)` session reads, adds `ArchiveStaleHeader`
      when stale/pending, and rejects archive writes when `WriterClosed()` with
      `503` + `Retry-After: 5` `[server.go:archiveFreshnessProbe]`,
      `[server.go:Server.archiveStaleMiddleware]`,
      `[huma_routes.go:writerClosedResponse]`.
    - `SerializeArchiveWrite` and `tryArchiveWrite` serialize mutations through
      `s.engine` (or lazily constructed `s.onDemandEngine`) and reject
      `s.cfg.HostedRawMode()` or `local.ReadOnly()` with `db.ErrReadOnly`
      `[huma_routes.go:SerializeArchiveWrite]`,
      `[huma_routes.go:tryArchiveWrite]`.
    - `requireSourceSync` rejects `HostedRawMode()` (403) and delegates to
      `local.RequireSourceSync` (`db.ErrArchiveOnly` -> 403);
      `syncEngineForRequest` and local-only handlers (`data/compact`,
      `strip-images`, `migrate-images`, `sync/remotes`, `remote-sync/*`,
      `push/*`, `changes/stream`, `export/conversations/initialize`,
      `worktree-mappings*`) assert `s.db.(*db.DB)` (501 in remote/mirror mode),
      while `humaAppendDiagnostic` requires `s.frictionRunAllowed(ctx)` (403
      otherwise) and returns `503` (`"diagnostic writes are unavailable"`) when
      `s.db` is not a writable non-`UsageOnly` `*db.DB` (and `422`/`409` on
      `db.ErrInvalidDiagnostic`/`db.ErrDiagnosticConflict`)
      `[huma_routes_sync.go:requireSourceSync]`,
      `[huma_routes_data.go:humaDataCompact]`,
      `[huma_routes_settings.go:localWorktreeMappingHumaDB]`,
      `[huma_routes_diagnostics.go:Server.humaAppendDiagnostic]`.
    - Restricted ingress forces `SkipRecording: true` on
      `POST /api/v1/recall/query`, suppresses write/local capabilities in
      `GET /api/v1/version`, and blocks `reveal=true` / localhost-only routes
      `[recall.go:Server.handleQueryRecallEntries]`,
      `[huma_routes_metadata.go:humaGetVersion]`,
      `[huma_routes_sessions.go:requireLocalReveal]`.
- **Route-specific validation, size limits, and protocol contracts**:
    - `humaTimeout` and `withTimeout` skip `http.TimeoutHandler` when
      `WriteTimeout <= 0` and omit timeouts on long/stream/raw routes
      (`getLong`, `postLong`, `stream`, `raw`); Huma error hook remaps 422
      validation errors to 400 and `db.ErrWriterClosed` to 503
      `[middleware.go:Server.withTimeout]`, `[huma_routes.go:configureHuma]`,
      `[huma_routes.go:registerRoute]`.
    - `gzipMiddleware` buffers responses `< 512` bytes before compressing,
      excludes `HEAD`, `Range`, non-`/api/` paths, `text/event-stream`,
      `204`/`304`, and `isStreamingPath` endpoints `[compress.go:shouldGzip]`,
      `[compress.go:isStreamingPath]`.
    - `POST /api/v1/sessions/ingest` enforces
      `AcceptSessionPush && RequireAuth && AuthToken != ""`,
      `Content-Encoding: ""|"identity"`, `Content-Type: application/json`, 64
      MiB cap (`artifact.MaxSessionPushBytes`), non-blocking
      `sessionPushMu.TryLock()`, and sets `X-AgentsView-Push-Error` on future
      data version or required archive rebuild
      `[session_push.go:handleSessionPush]`.
    - `POST /api/v1/artifacts/exchange` requires localhost + loopback `Host`,
      `1 MiB` unknown-member-rejecting JSON, absolute `Target`, and active
      `IdleTracker.BeginWork()`
      `[artifact_exchange.go:Server.handleArtifactExchange]`.
    - `POST /api/v1/telemetry/events` caps bodies at 4 KiB
      `[telemetry_capture.go:Server.registerTelemetryCaptureRoute]`.
    - Raw sync caps: bearer header 128 B, token body 4 KiB, custody bodies 1 MiB,
      upload start body 4 KiB, upload chunk `rawsync.DefaultUploadChunkBytes`
      with 15m read timeout (`RequestBody.Required = false` on `PATCH` to allow
      empty-body finalization) `[huma_routes_raw_sync.go:rawSyncBearer]`,
      `[huma_routes_raw_upload.go:registerRawUploadRoutes]`.
    - `POST /api/v1/recall/import` and `POST /api/v1/recall/eval/trajectories`
      reject writes against default production `DataDir`/`DBPath` (403) unless
      `allow_production_import=true`; `GET /api/v1/recall/entries` ranked
      pagination validates cursor `FilterHash` and `RecallQueryRevision`
      consistency (409 on drift) `[recall.go:Server.handleListRecallEntries]`,
      `[recall.go:Server.handleImportRecallEntries]`,
      `[recall_eval_ingest.go:Server.handleIngestEvalTrajectory]`.
    - `GET /api/v1/assets/{filename}` rejects `".."`, `"/"`, `"\\"` and extensions
      outside `safeImageTypes` (`.png`, `.jpg`, `.jpeg`, `.webp`, `.gif`);
      `assetCache` verifies `assets.Reference` equality and
      `7d / 64 entries / 64 MiB` limits `[assets.go:safeImageTypes]`,
      `[asset_cache.go:assetCache.put]`, `[huma_routes_assets.go:humaGetAsset]`.
    - `Broadcaster` enforces buffer cap `8` on `Subscribe` (dropping when full),
      leading+trailing coalescing by `minInterval`, and capacity `1` uncoalesced
      wake signals `[broadcaster.go:Broadcaster.Emit]`,
      `[broadcaster.go:Subscribe]`.
    - `IdleTracker` excludes `/api/ping` from sync-activity tracking, triggers
      `onSyncIdle` when `activeExternal == 0`, triggers `onIdle` only when
      `activeExternal == 0 && activeWork == 0`, rejects new external requests
      (503) and `BeginWork` (`false`) once `draining`, and disables only
      shutdown (`timeout = 0`) in `DisableShutdown`
      `[idle.go:IdleTracker.Wrap]`, `[idle.go:IdleTracker.nextWait]`.
    - Remote sync (`POST /api/v1/sync/remotes`) allowlists requested hosts against
      `s.cfg.RemoteHosts` (403 otherwise) and redacts host credentials in
      failure payloads; transfer routes validate
      `X-AgentsView-Remote-Sync-Version` (426 on mismatch)
      `[huma_routes_sync.go:resolveRemoteSyncHosts]`,
      `[huma_routes_remote_sync.go:requireRemoteSyncProtocol]`.
    - `POST /api/v1/push/{replica}` validates watch batch paths against
      `unsafeWindowsWatchPath` and `pushWatchScopeRoots`, acquires single-slot
      `pushTurn`, and requires explicit confirmation on destructive image
      maintenance routes (`migrate-images`, `strip-images`)
      `[huma_routes_push.go:validatePushWatchScope]`,
      `[huma_routes_data.go:humaDataStripImages]`.
    - OpenAPI schemas mutated at registration time (`SessionTiming.slowest_call`,
      `ServiceUsagePairwiseComparisonDelta.costPerSessionDelta`) panic if
      expected schema definitions are absent
      `[huma_routes_sessions.go:Server.registerSessionRoutes]`,
      `[huma_routes_usage.go:Server.registerUsageRoutes]`.
    - Activity report tokens/cursors (`activityReportTokenVersion = 1`,
      `activitySessionCursorVersion = 2`, `export.ActivityReportSchemaVersion`)
      reject mismatched versions, digests, timezones, and
      `bucket_start`/`bucket_end` pairs; `humaActivityReportSessions` returns
      `501` if `s.db` lacks
      `db.ActivityReportArtifactStore`/`db.ActivityReportTokenStore` and returns
      `RefreshRequired: true` with a new `ReportID` when `Probe` or `Digest`
      drifts `[activity_report_tokens.go:activityReportTokenPayload]`,
      `[huma_routes_activity_sessions.go:Server.humaActivityReportSessions]`.
    - Markdown export (`loadExportSessionTree`, `generateExportMarkdownTree`)
      guards against cycles via `visited`, expands children only for `depth`
      `"1"` or `"all"`, redacts secrets unless `reveal`, and caps fallback
      diff/write lines at 200; `validateFrictionReviewRequest` and
      `buildFrictionReviewPayload` restrict `friction_review` to single digest
      dates without project/session filters and strip `p0_alerts` and recurrence
      metadata before hashing `[export_markdown.go:Server.loadExportSessionTree]`,
      `[insights_friction.go:Server.validateFrictionReviewRequest]`,
      `[insights_friction.go:withoutRecurrence]`.
    - `autoFileFriction` runs only when `s.cfg.Friction.Kata.AutoFile`,
      `s.frictionRunner != nil`, `kataCfg.Enabled`, `kataCfg.Hub`, and writable
      `filing.Store` hold, capping new issues at `frictionAutoFilePerPass`
      (`20`) per pass and holding `s.idle.BeginWork()`
      `[friction_autofile.go:Server.autoFileFriction]`.
    - `resolveCursorProjectDirFromSessionFile` extracts Cursor project directories
      only beneath `agent-transcripts`, and
      `parseIntParam`/`parseBoolParam`/`parseNonNegativeIntParam`/`clampLimit`
      reject malformed or negative query parameters with `400`
      `[cursor_dir.go:cursorProjectDirNameFromTranscriptPath]`,
      `[params.go:parseNonNegativeIntParam]`
    - `PUT /api/v1/settings` and Recall configuration (`huma_routes_settings.go`,
      `settings.go`, `recall_settings.go`): accepts `archive_content`,
      `sync_include_cwd_prefixes` (home-expanded and required to be absolute via
      `filepath.IsAbs`), `result_content_blocked_categories`,
      `friction_run_date` (with `friction_enabled`, checked via
      `review.CheckRunDate` after `frictionEnableError` verifies
      `frictionCanEnable()` and `frictionRunAllowed`), and `recall_extract` (which
      must be the sole non-zero field in the request and enforces
      `recallWritable` plus `recallEndpoint` HTTPS/local-HTTP checks);
      `POST /api/v1/config/recall/test` enforces `recallWritable` and the saved
      server `Timeout` (defaulting to `120s`); and `humaGetSettings` computes
      `RestartRequired` using `ToolResultImages()`, `activeArchiveContent`,
      `activeCwdPrefixes`, `activeBlockedCategories`, and `activeRecallExtract`
      `[huma_routes_settings.go:Server.humaGetSettings]`,
      `[huma_routes_settings.go:Server.humaUpdateSettings]`,
      `[settings.go:settingsUpdateRequest]`,
      `[recall_settings.go:Server.saveRecallExtract]`,
      `[recall_settings.go:Server.humaTestRecall]`,
      `[recall_settings.go:Server.recallWritable]`.
    - `POST /api/v1/sessions/sync` returns HTTP 409 with code `session_not_found`
      (`service.SessionNotFoundCode`) on `db.ErrSessionExcluded`,
      `db.ErrSessionTrashed`, `service.ErrSessionNotFound`, or
      `syncpkg.ErrSourceFileNotFound` (and `session_refresh_not_started` on
      `syncpkg.ErrSessionRefreshNotStarted` when `UsageRefresh` is set), and
      `finishLocalSync` calls `replayT3Delegations` on manual (`!scheduled`)
      syncs when `s.engine == nil`
      `[huma_routes_sync.go:Server.humaSyncSession]`,
      `[huma_routes_sync.go:Server.finishLocalSync]`,
      `[huma_routes_sync.go:Server.replayT3Delegations]`.
    - `POST /api/v1/friction/run` sets `req.ReviewSession` to
      `s.syncEngineForLocal(ctx, local).ReviewFrictionSession` on writable
      `*db.DB` non-dry runs and returns `frictionRunConflictError` with partial
      `Reports` on `review.ErrStaleSubjects` (`409`) or mid-run failure when
      `len(out) > 0` `[huma_routes_friction.go:Server.humaRunFrictionReview]`,
      `[huma_routes_friction.go:frictionRunConflictError]`.

## Side Effects

- **Locks & concurrency primitives**:
    - `Server.mu` (`sync.RWMutex`), `settingsApplyMu`, `onDemandReconfigureMu`,
      `sessionPushMu` (`TryLock`), `pushTurn` channel semaphore, `chromeHost.mu`
      / `chromeConnection.mu` / `chromeHost.syncMu`, `Broadcaster.mu`,
      `IdleTracker.mu`, `activityReportCache.mu`, `openerCacheMu`,
      `configureHumaOnce`, `remoteSyncZstdPool` (`sync.Pool`),
      `activityReportFlights` (`kept.Flights`), and `s.httpRemoteCleanupRegistry`
      `[server.go:Server]`, `[huma_routes_settings.go:humaUpdateSettings]`,
      `[session_push.go:handleSessionPush]`, `[huma_routes_push.go:pushTurn]`,
      `[chrome_host.go:chromeHost]`, `[broadcaster.go:Broadcaster]`,
      `[idle.go:IdleTracker]`.
- **Goroutines & timers**:
    - `Server.Serve` runs `activityReports.Run` and `assetCache.Run` (minute
      expiration ticker); `Server.Shutdown` shuts down `restrictedListener` and
      `httpSrv` concurrently and closes `chrome`, `attachments`, and `engine`
      `[server.go:Server.Serve]`, `[server.go:Server.Shutdown]`.
    - `StartRestrictedListener` runs `RestrictedListener.serve`; `ServeChromeHost`
      spawns `acceptChromeHost` and `chromeHost.read` goroutines
      `[request_signing_listener.go:StartRestrictedListener]`,
      `[chrome_host.go:Server.ServeChromeHost]`.
    - `IdleTracker.Run` runs an idle timer loop and spawns `go t.onIdle()`;
      `Broadcaster.Emit` schedules `time.AfterFunc` `[idle.go:IdleTracker.Run]`,
      `[broadcaster.go:Broadcaster.Emit]`.
    - Long/streaming handlers spawn background workers for log draining
      (`humaGenerateInsight`), session tree watches (`humaEvents`, delegating to
      `sessionwatch` via `sessionMonitor`/`sessionTreeMonitor`), conversation
      export initialization (`humaChangeStream`), embeddings wait
      (`humaEmbeddingsBuild`), and detached subprocess reaping
      (`humaResumeSession`, `humaResumeWithOpener`, `launchOpener`)
      `[huma_routes_insights.go:humaGenerateInsight]`,
      `[huma_routes_sessions.go:humaEvents]`,
      `[events.go:Server.sessionMonitor]`,
      `[huma_routes_changes.go:humaChangeStream]`,
      `[huma_routes_embeddings.go:humaEmbeddingsBuild]`,
      `[openers.go:launchOpener]`.
- **Database, cache, and config mutations**:
    - Queries and mutates `db.Store` / `*db.DB` across sessions, messages,
      commits, pins, stars, labels, parent links, analytics, usage, search,
      secrets, insights, friction digests/links (including `autoFileFriction`
      Kata filing and `humaAppendDiagnostic` writes), recall
      entries/reviews/extractions, worktree mappings, project assignments,
      compaction, image stripping/migration, diagnostics, session ingest, and
      raw-sync/custody/upload services
      `[huma_routes_sessions.go:registerSessionRoutes]`,
      `[huma_routes_data.go:registerDataRoutes]`,
      `[huma_routes_recall.go:registerRecallRoutes]`,
      `[huma_routes_raw_sync.go:registerRawSyncRoutes]`,
      `[huma_routes_diagnostics.go:Server.humaAppendDiagnostic]`,
      `[friction_autofile.go:Server.autoFileFriction]`.
    - Mutates persisted user config via `s.cfg.SaveGithubToken`,
      `s.cfg.SaveTerminalConfig`, `s.cfg.SaveSettings`, `s.cfg.EnsureAuthToken`,
      `s.cfg.UpdateChatGPT`, and triggers `s.ingestionReloader` /
      `onDemand.ReconfigureSources`
      `[huma_routes_config.go:humaSetGithubConfig]`,
      `[huma_routes_settings.go:humaUpdateSettings]`,
      `[chatgpt_projects.go:Server.updateChatGPTProjects]`.
    - Mutates in-memory `activityReportCache`, `assetCache`, `s.onDemandEngine`,
      `s.onDemandArchiveSources`, `s.startupProbeKey`, and OpenAPI component
      schemas `[activity_report_cache.go:activityReportCache]`,
      `[asset_cache.go:assetCache]`, `[huma_routes_sync.go:finishLocalSync]`,
      `[startup_probe.go:Server.EnableStartupProbe]`.
- **Disk & network I/O, SSE streams, and subprocesses**:
    - Disk I/O: reads embedded SPA assets, `<DataDir>/assets`, runtime socket/lock
      files (`daemon.Listen`, `ServeChromeHost`), scan dirs (`checkScanFolder`),
      Cursor workspace trees (`resolveCursorProjectDirFromSessionFile`), session
      `cwd` files, `os.UserCacheDir()` prompt files, and temp upload/zip staging
      directories (`stageUpload`/`commitUpload`,
      `ImportClaudeAI`/`ImportChatGPT`) `[server.go:Server.ListenAndServe]`,
      `[chrome_host.go:Server.ServeChromeHost]`,
      `[cursor_dir.go:resolveCursorProjectDirFromSessionFile]`,
      `[upload.go:commitUpload]`,
      `[huma_routes_import.go:registerImportRoutes]`.
    - Network & IPC: GitHub Gist/token HTTP calls (`api.github.com`), update
      checks, Kata hub RPCs (including `autoFileFriction` issue
      creation/reopening), remote sync/replica pushes, Chrome native host socket
      frames, SSE streams (`Broadcaster`, `SSEStream`), JSON response/error
      logging (`writeJSON`, `writeError`), and HTTP response header/deadline
      mutations (`http.ResponseController`, `gzip`)
      `[export.go:createGistWithURL]`,
      `[friction_autofile.go:Server.autoFileFriction]`,
      `[huma_routes_push.go:humaReplicaPush]`,
      `[huma_routes_remote_sync.go:remoteSyncArchiveHTTP]`,
      `[sse.go:SSEStream]`, `[response.go:writeJSON]`,
      `[compress.go:gzipMiddleware]`.
    - Subprocesses: invokes `gh auth token`, configured `generateStreamFunc` /
      `generateFunc` LLM agents, `frictionRunner`, `artifactExchangeRunner`,
      macOS `open`/`osascript`, `rex`, detected editor/terminal/file-manager
      launchers, and Windows launchers (Explorer at `%SystemRoot%\explorer.exe`
      with double-quoted folder `CmdLine` for commas via `filesOpenerCommand`,
      `windows-terminal`/`wt.exe` with `;` escaping,
      `powerShellArg`/`commandWithDir` PowerShell quoting, and
      `detectTerminalWindows` launching
      `cmd.exe /c start "" powershell.exe -NoLogo -NoExit -EncodedCommand`)
      `[export.go:resolveGitHubToken]`,
      `[huma_routes_insights.go:humaGenerateInsight]`,
      `[openers.go:openerCandidatesFor]`, `[openers.go:launchOpener]`,
      `[openers_files_other.go:filesOpenerCommand]`,
      `[openers_files_windows.go:filesOpenerCommand]`,
      `[resume.go:powerShellArg]`, `[resume.go:detectTerminalWindows]`,
      `[resume.go:launchResumeInOpener]`, `[rex.go:resumeInRex]`.

## Verification

- Run: `go test -tags fts5 ./internal/server`
