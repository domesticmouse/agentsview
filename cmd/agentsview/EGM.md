# cmd/agentsview

## Overview

`cmd/agentsview` is the main CLI, daemon, and replica-runtime package
(`package main`) for AgentsView. It builds the Cobra command tree, normalizes
legacy flags and deployment-mode arguments, manages single-writer SQLite archive
ownership (`db.write.lock`) and daemon runtime discovery (`daemon.lock.owner`,
`startup-state.json`), orchestrates out-of-process sync workers (`sync-worker`)
and filesystem watchers/unwatched pollers, exposes HTTP/Caddy/Chrome-host/MCP
servers, and drives local, PostgreSQL/ClickHouse replica, hosted-raw, S3/SSH
remote-sync, vector-embedding, and recall-extraction workflows.

## Interface

### Entrypoint, CLI Tree, Diagnostics, and Help

- `[main.go:main]` Process entrypoint dispatching early hook fast-paths
  (`git-trailer`, `git-trailer-prepare`, `rawderive.RunParserChild`) before
  enabling fixture secret denylists, temp-dir fallback, and
  `[legacy_flags.go:executeCLI]`.
- `[legacy_flags.go:executeCLI]` /
  `[legacy_flags.go:executeCLIWithLegacyFlagCompat]` Normalizes single-dash
  long flags, applies `[deployment_args.go:deploymentArgs]` (`serve` or
  `replica pg serve` when deployment mode is configured), tracks archive
  freshness, and executes the Cobra tree.
- `[cli.go:newRootCommand]` Builds the root `agentsview` command
  (`--version`/`-v`) with four command groups (`[cli.go:groupCore]`,
  `[cli.go:groupData]`, `[cli.go:groupUsage]`, `[cli.go:groupMeta]`) and
  custom terminal-width-aware help (`[help_root.go:rootAgentGuide]`).
- `[cli.go:newVersionCommand]` / `[cli.go:newOpenAPICommand]` /
  `[agents.go:newAgentsCommand]` Standalone metadata commands: `version`
  (human or schema-v1 JSON build/commit/date), `openapi` (offline OpenAPI 3.1
  JSON or `--yaml` spec via `server.OpenAPISpec`), and `agents` /
  `source list` (supported agents, default dirs, env overrides, and
  `ContentCapabilities` in text or schema-v1 JSON without a daemon or DB).
- `[command_groups.go:groupCommands]` Registers canonical domains (`source`,
  `project`, `report`, `replica`, `index`) and hides/deprecates 16 legacy
  spellings while keeping `sync` visible;
  `[cli_search.go:newCLISearchCommand]` exposes `cli search`.
- `[cli_diagnostics.go:installCLIDiagnostics]` /
  `[cli_diagnostics.go:processCLIError]` /
  `[terminal_sanitize.go:sanitizeTerminal]` Classifies flag/argument
  validation errors, wraps exit codes (`[cli.go:exitCodeFromError]`), renders
  human or JSON diagnostics, and strips C0/DEL/C1 control bytes and bare `\r`
  from human-mode CLI output.
- `[exitcodes.go:tokenUseExitOK]` Defines scripting exit codes (`0` OK, `1`
  error, `2` not found / parity fail / raw-sync incomplete, `3` no token data
  / data version too new, `4` export cursor reset, `5` conversation revision
  changed, `6` conversation session not found, `64` usage, `65` validation,
  `69` unavailable).

### Daemon, Serve Runtime, Locks, and Updates

- `[cli.go:newServeCommand]` / `[cli.go:newServeStatusCommand]` /
  `[cli.go:newServeStopCommand]` / `[cli.go:newServeRestartCommand]` Foregound
  and lifecycle `serve` commands (`--background`, `--replace`, `--base-path`,
  `--check-data-version`, `--skip-initial-sync`, `--pprof`, `--restart-port`,
  `config.RegisterServePFlags`).
- `[daemon.go:newDaemonCommand]` Canonical `daemon` command group with `start`,
  `status`, `stop`, and `restart` subcommands (`[daemon.go:runDaemonStart]`,
  `[daemon.go:runDaemonStatus]`, `[daemon.go:runDaemonStop]`,
  `[daemon.go:runDaemonRestartAttached]`).
- `[main.go:runServe]` / `[serve_restart.go:runServeLoop]` /
  `[serve_runtime.go:startServerWithOptionalCaddy]` Orchestrates locks, SQLite
  opening, sync/audit loops, background pollers, vector serving,
  HTTP/Chrome-host listeners, optional managed Caddy
  (`[managed_caddy.go:startManagedCaddy]`,
  `[managed_caddy_windows.go:newCaddyGuard]`,
  `[managed_caddy_other.go:newCaddyGuard]`), and in-process restarts.
- `[serve_background.go:runServeBackgroundCommand]` /
  `[serve_background.go:startServeBackground]` /
  `[serve_background.go:ensureBackgroundServe]` /
  `[serve_background_lock.go:classifyBackgroundLaunchLockResult]` Background
  launch lock (`serve.background.lock`, with OS contention classification in
  `[serve_background_lock_other.go:backgroundLaunchLockErrorMeansContention]`
  and
  `[serve_background_lock_windows.go:backgroundLaunchLockErrorMeansContention]`),
  detached child spawning
  (`[serve_background_unix.go:configureServeBackgroundCommand]`,
  `[serve_background_windows.go:configureServeBackgroundCommand]`), and
  readiness polling.
- `[serve_replacement.go:prepareForegroundServeDaemon]` /
  `[serve_lifecycle.go:stopWritableDaemonRecordsSafely]` /
  `[serve_lifecycle.go:stopOrphanedCaddyChild]` Safe incumbent PID/create-time
  verification, graceful stop (`10s` grace), and replacement coordination.
- `[daemon_runtime.go:DaemonRuntime]` /
  `[daemon_runtime.go:WriteDaemonRuntimeWithAuthAndNoSync]` /
  `[daemon_runtime.go:FindDaemonRuntime]` /
  `[daemon_runtime.go:FindWritableDaemonRuntime]` /
  `[daemon_runtime.go:tryAcquireDaemonOwnerLock]` /
  `[runtime_warning.go:reportRuntimeRecordWrite]` Kit runtime registry,
  `daemon.lock.owner` flock ownership, legacy `server.*.json` migration,
  non-fatal runtime-record write warnings
  (`[runtime_warning.go:warnRuntimeRecordWrite]`), and
  `[startup_state.go:startupStateWriter]` (`startup-state.json`).
- `[write_lock.go:writeOwnerLock]` / `[write_lock.go:acquireWriteOwnerLock]` /
  `[write_lock.go:tryAcquireNamedLock]` Exclusive non-blocking OS flock
  helpers for `db.write.lock` and `vectors.write.lock`.
- `[transport.go:ensureTransportContext]` /
  `[transport.go:detectTransportContext]` / `[transport.go:newService]` /
  `[transport.go:newPGReadService]` / `[saved_remote.go:applySavedRemote]` /
  `[saved_remote.go:resolveSavedReadService]` /
  `[remote_read_commands.go:registerRemoteReadFlags]` Resolves HTTP daemon vs
  direct read-only SQLite vs PostgreSQL read backends;
  `[saved_remote.go:addLocalReadFlag]`,
  `[saved_remote.go:savedRemoteSelected]`, and
  `[remote_read_commands.go:noticeLocalArchive]` auto-select saved `[remote]`
  config on read commands (`session`, `projects`, `health`, `usage daily`,
  `activity report`, `stats`, `insight`, `recall`, `mcp`,
  `memory session-start --mode hosted-reader`) unless `--server`, `--pg`,
  `--target`, or `--local` is passed, enforce `--local` mutual exclusion with
  `--server`/`--pg`, and emit local-archive notices on local-only/offline
  commands (`export`, `token-use`, `--offline`).
- `[cli.go:newUpdateCommand]` / `[update.go:runUpdate]` Self-update check and
  binary replacement (`--check`, `--yes`, `--force`) with daemon stop/restart
  lifecycle.

### Ingestion, Sync Workers, Watchers, and Background Jobs

- `[cli.go:newSyncCommand]` / `[sync.go:doSync]` / `[sync.go:runLocalSync]` /
  `[sync.go:runConfiguredLocalAndRemotes]` Incremental and full-resync
  local/remote sync via daemon HTTP/SSE (`[daemon_push.go:postDaemonPush]`) or
  direct write-locked SQLite.
- `[sync_worker.go:newSyncWorkerCommand]` /
  `[sync_worker.go:runSyncWorkerContext]` /
  `[sync_worker.go:runSyncWorkerResyncBuild]` /
  `[sync_profile.go:startSyncProfile]` /
  `[sync_profile.go:startSyncWorkerProfile]` Hidden
  `sync-worker --mode <startup|sync|resync-build|audit>` subprocess streaming
  NDJSON `[sync_worker.go:workerLine]` progress/results (receiving
  `AGENTSVIEW_SYNC_WORKER_PRIVACY` / `[sync_worker.go:syncWorkerPrivacy]`),
  plus best-effort CPU/heap/trace profiling (`--cpuprofile`, `--memprofile`,
  `--trace`, `AGENTSVIEW_SYNC_PROFILE_DIR`, `AGENTSVIEW_SYNC_PROFILE_TRACE`,
  and `[sync_profile.go:startHeapSnapshots]`).
- `[worker_pass.go:runWorkerWritePass]` / `[worker_pass.go:runWorkerSyncPass]` /
  `[worker_pass.go:runForegroundWorkerSyncPass]` /
  `[worker_pass.go:workerRetryableResult]` /
  `[worker_pass.go:queueWorkerRetries]` / `[main.go:runWorkerResyncBuild]`
  Exclusive sync-lock handoff closing the SQLite writer, releasing
  `db.write.lock`, running `sync-worker` with `AGENTSVIEW_SYNC_WORKER_PRIVACY`
  forwarding, handing partial file/deferred failures (`OnlyFileFailures`,
  `FileRetry`, `DeferredRetry`, `PlaceholdersDeleted`) back to the daemon
  retry queue, and reacquiring lock/writer.
- `[ingestion_reload.go:daemonIngestion]` / `[main.go:startFileWatcher]` /
  `[unwatched_poll.go:sharedUnwatchedPollCoordinator]` /
  `[live_activity.go:startLiveActivityPoller]` Live provider reload, recursive
  OS file watching (budget `[watch_budget_linux.go:recursiveWatchBudget]` /
  `[watch_budget_other.go:recursiveWatchBudget]`), unwatched/symlink root
  polling, and reader `EnsureFresh` catch-up.
- `[main.go:startPeriodicSync]` / `[main.go:startArchiveAudit]` /
  `[main.go:runArchiveAudit]` /
  `[sync_lifecycle.go:completeWorkerStartupReconciliation]` /
  `[analytics_prewarm.go:startAnalyticsPrewarm]` /
  `[analytics_prewarm.go:runAnalyticsPrewarm]` Periodic source/remote
  reconciliation, 24h/backoff archive audits (probing pending
  startup/scoped-upgrade reconciliation at `archiveAuditRetryInitial` `1h`
  under `runWorkerSyncPassExclusive`), startup watch-root gap reconciliation,
  and background dashboard analytics prewarming (startup, sync wakes, timezone
  wakes, and quarter-hourly date rollovers when
  `!hosted && !database.ReadOnly()`).
- `[codex_cloud_jobs.go:codexCloudSyncJob]` /
  `[codex_cloud_jobs.go:codexCloudLiveJob]` /
  `[codex_retry_log_job.go:codexRetryLogJob]` /
  `[t3_delegations_job.go:t3DelegationsJob]` /
  `[branch_push_links.go:branchPushLinksJob]` /
  `[conversation_prune_schedule.go:conversationPruneJob]` /
  `[pricing_schedule.go:pricingRefreshJob]` / `[image_text.go:imageTextJob]` /
  `[launch_parent_pending.go:launchParentJob]` /
  `[setup_telemetry.go:startSetupTelemetry]` Periodic `poller.Job` tasks
  (including 1m `codexRetryLogJob` polling `engine.SyncCodexRetryLogs` in
  `runServe` and `archivePushWatch.run`, and 1m `t3DelegationsJob` replaying
  `service.ReplayT3Delegations` in `runServe` and `openWriteDBWith` when
  `!cfg.NoSync && !archiveOnly`) and background telemetry/lifecycle workers.
- `[artifact_sync.go:runArtifactFolderSync]` /
  `[artifact_sync.go:runDaemonArtifactExchange]` /
  `[archive_source.go:withAttachedSources]` /
  `[remote_source_sync.go:runRemoteSourceSyncPass]` /
  `[remote_sync_cmd.go:newRemoteSyncCommand]` Artifact folder sync, attached
  archive draining, S3 root sync, and hidden `remote-sync` (`probe`, `serve`)
  commands.

### Sessions, Projects, Stats, Usage, Activity, and Export

- `[session.go:newSessionCommand]` Session command group (`materialize`, `get`,
  `usage`, `usage-batch`, `diagnose`, `list`, `messages`, `compactions`,
  `retries`, `tool-calls`, `commits`, `export`, `sync`, `watch`, `search`,
  `label`, `parent`) with persistent `--format`, `--json`, `--server`,
  `--server-token-file`, `--local` (via
  `[remote_read_commands.go:registerRemoteReadFlags]`), and `--pg` flags.
- `[session_list.go:newSessionListCommand]` /
  `[session_list_render.go:sessionActivityTime]` /
  `[session_get.go:newSessionGetCommand]` /
  `[session_messages.go:newSessionMessagesCommand]` /
  `[session_search.go:newSessionSearchCommand]` /
  `[session_tool_calls.go:newSessionToolCallsCommand]` /
  `[session_commits.go:newSessionCommitsCommand]` /
  `[session_compactions.go:newSessionCompactionsCommand]` /
  `[session_retries.go:newSessionRetriesCommand]` Session inspection
  (`session list` adding `--branch` and `--model`; `session search` adding
  `--branch`; `session compactions` adding `--include-automated`,
  `--include-one-shot`, `--include-children`, `--exclude-label`,
  `--latest-only`, and `--max-bytes`; `session retries` reading Codex retry
  events directly from local SQLite), human-mode `session list` table
  formatting (`[session_list_render.go:isSessionRecentlyActive]`,
  `[session_list_render.go:humanizeSessionAge]`,
  `[session_list_render.go:truncName]`), and
  substring/regex/FTS/semantic/hybrid search.
- `[session_usage.go:newSessionUsageCommand]` /
  `[session_usage_batch.go:newSessionUsageBatchCommand]` /
  `[session_diagnose.go:newSessionDiagnoseCommand]` /
  `[cli.go:newTokenUseCommand]` / `[token_use.go:runTokenUse]` Per-session and
  batch token/cost/context diagnosis.
- `[session_annotate.go:newSessionLabelCommand]` /
  `[session_annotate.go:newSessionParentCommand]` /
  `[session_sync.go:newSessionSyncCommand]` /
  `[session_watch.go:newSessionWatchCommand]` /
  `[session_export.go:newSessionExportCommand]` /
  `[session_materialize.go:newSessionMaterializeCommand]` /
  `[session_push.go:newPushSessionCommand]` Session annotation, live NDJSON
  watching, source export, native-resume materialization, and remote ingest
  push (`push <session-id>`).
- `[cli.go:newProjectsCommand]` / `[projects.go:readProjects]` /
  `[projects.go:writeProjects]` /
  `[project_identities.go:newProjectIdentitiesCommand]` /
  `[cli.go:newHealthCommand]` / `[health.go:runHealth]` /
  `[cli.go:newPruneCommand]` / `[prune.go:Pruner]` /
  `[stats.go:newStatsCommand]` / `[why.go:newWhyCommand]` Workspace projects,
  health, pruning, stats, and git-blame `why`.
- `[cli.go:newUsageCommand]` / `[usage.go:runUsageDaily]` /
  `[usage.go:runUsageStatusline]` / `[usage_cursor.go:newUsageCursorCommand]`
  / `[usage_grok.go:newUsageGrokCommand]` / `[cli.go:newActivityCommand]` /
  `[cli.go:newActivityReportCommand]` / `[activity.go:runActivityReport]` /
  `[archive_query_backend.go:archiveQueryBackend]` /
  `[machine_labels.go:machineLabelCatalog]` Daily/statusline usage,
  Cursor/Grok usage imports, paged activity reports (`activity report` adding
  `--branch`), and optional machine-label enrichment
  (`[machine_labels.go:machineLabelsForKeys]`).
- `[export.go:newExportCommand]` / `[export.go:newExportSessionsCommand]` /
  `[export_conversations.go:newExportConversationsCommand]` /
  `[export_reporting.go:newExportHourCommand]` /
  `[export_reporting.go:newExportDayCommand]` /
  `[export_reporting.go:newExportDigestCommand]` /
  `[export_range.go:newExportRangeCommand]` /
  `[export_profile.go:bindExportProfile]` Session summary (`sessions`, adding
  `--start-folder` and `--fields` while deprecating `--start-folders` and
  `--include-locality`; `status`), incremental conversation (`changes`,
  `message`, `session`), UTC reporting exports, and hidden profiling flag
  binding (`--cpuprofile`, `--memprofile`, `--trace`).

### Archive, Database Maintenance, Raw Sync, and Capture

- `[archive.go:newArchiveCommand]` Raw archive command group (`copy`, `capture`,
  `import`, `reparse`, `verify`, `sources`, `backup`, `restore`, `extract`).
- `[db_compact.go:newDBCommand]` Database maintenance group (`compact`, `strip`,
  `migrate`, `adopt-machine`, `repair-projects`) implemented across
  `[db_compact.go:newDBCompactCommand]`, `[db_strip.go:newDBStripCommand]`,
  `[db_migrate.go:newDBMigrateCommand]`,
  `[db_adopt_machine.go:newDBAdoptMachineCommand]`, and
  `[db_repair_projects.go:newDBRepairProjectsCommand]`.
- `[parse_diff.go:newParseDiffCommand]` / `[classifier.go:newClassifierCommand]`
  / `[classifier_wiring.go:applyClassifierConfig]` Parser regression diffing
  (`parse-diff`) and automated-session classifier hash clearing
  (`classifier rebuild`).
- `[raw_sync.go:newRawSyncCommand]` / `[raw_sync.go:resolveRawSyncConnection]` /
  `[daemon_raw_sync.go:daemonRawSync]` /
  `[daemon_raw_sync.go:newDaemonRawSync]` /
  `[serve_lifecycle.go:rawSyncStatusLines]` Raw-sync client commands (`watch`,
  `[raw_sync_backfill.go:newRawSyncBackfillCommand]`, `status`,
  `[raw_sync_clean.go:newRawSyncCleanUploadsCommand]`,
  `[raw_sync_server_status.go:newRawSyncServerStatusCommand]`) resolving
  connection settings from flags, env vars, and `[raw_sync]` config (`server`,
  `device_id`, `allow_insecure_http`, `credential_file`), plus the
  daemon-hosted raw-capture/upload supervisor (`daemonRawSync`) publishing
  `rawwatch.StatusBoard` state for `serve status` and `daemon status`.
- `[capture.go:newCaptureCommand]` Producer wrapper commands (`capture run`,
  `capture report`).
- `[cli.go:newImportCommand]` / `[import.go:importSessions]` /
  `[import_chrome.go:syncChrome]` / `[import_chrome.go:browserSyncNames]` /
  `[chrome.go:newChromeCommand]` / `[chrome.go:newChromeHostCommand]` /
  `[chrome_unix.go:registerChromeHost]` File archive imports (`claude-ai`,
  `chatgpt`, `gemini-apps`), Chrome `--sync` across
  `importer.BrowserPlatforms()` (`claude-ai`, `chatgpt`, `gemini-apps`,
  `grok-web`, with `grok-web` restricted to `--sync`), and Chrome
  native-messaging setup/relay.

### Embeddings, Recall, Friction, Insights, Kata, MCP, Secrets, and Replicas

- `[embeddings.go:newEmbeddingsCommand]` Vector index commands (`build`,
  `switch`, `list`, `activate`, `retire`) plus
  `[embeddings.go:embeddingManager]` and `[embeddings.go:newVectorEncoder]`.
- `[embed_scheduler.go:embedScheduler]` /
  `[embed_scheduler.go:setupVectorServing]` /
  `[embed_scheduler.go:installDirectVectorSearcher]` /
  `[embed_scheduler.go:migrateLocalModel]` /
  `[embed_scheduler.go:installGranite30M]` /
  `[embeddings_setup.go:liveVectorServing]` /
  `[local_embeddings.go:resolveLocalEmbeddings]` /
  `[local_embeddings.go:lazyLocalEncoder]` / `[query_keepwarm.go:queryWarmer]`
  / `[archive_vectors.go:clearUsageOnlyVectors]` Deferred daemon vector
  startup, battery-aware build scheduling, Nomic-to-Granite 30M local model
  migration, browser download setup, `Prepare` approval gating
  (`errLocalDownloadNotApproved`), Ollama keep-warm, and usage-only local
  vector clearing.
- `[recall.go:newRecallCommand]` / `[recall_extract.go:newRecallExtractCommand]`
  / `[extract_scheduler.go:extractScheduler]` /
  `[extract_scheduler.go:enableExtractScan]` /
  `[extract_scheduler.go:fullSecretScan]` Recall entries (`list`, `get`,
  `query`, `stats`, `brief`, `import`) and LLM extraction (`extract run`,
  `status`, `activate`, `retire`, `doctor`, `preview`) with paged
  (`extractScanPage`) pre-extraction secret scans.
- `[memory.go:newMemoryCommand]` / `[memory.go:runSessionStartHook]` /
  `[memory.go:printCompactionHistoryHint]` /
  `[memory_parent.go:findLaunchParent]` /
  `[memory_parent.go:launchParent.record]` / `[agent_setup.go:newAgentCommand]`
  / `[agent_antigravity.go:newAgentAntigravityCommand]` /
  `[skills.go:newSkillsCommand]` / `[doctor.go:newDoctorCommand]` /
  `[doctor_memory.go:newDoctorMemoryCommand]` Memory `session-start`
  hook/refresh (recording launcher parents and printing compaction history
  hints), agent/Antigravity/skill installers, and sync/memory doctors.
- `[friction.go:newFrictionCommand]` / `[friction.go:newFrictionRunCommand]` /
  `[friction.go:runFrictionReview]` / `[friction.go:offerFrictionOnDaemon]` /
  `[friction_groups.go:newFrictionGroupsCommand]` /
  `[friction_issue.go:newFrictionFileCommand]` /
  `[friction_schedule.go:startLocalFrictionReview]` Friction Log (`run` with
  interactive terminal prompt to enable Friction Log, `digest`, `findings`,
  `groups` over `db.FrictionErrorGroupReader`, `patterns`, `file`, `link`,
  `unlink`) and periodic review.
- `[insight.go:newInsightCommand]` / `[kata.go:newKataCommand]` /
  `[diagnostics.go:newDiagnosticsCommand]` / `[secrets.go:newSecretsCommand]`
  / `[mcp.go:newMCPCommand]` / `[mcp_status.go:newMCPStatusCommand]` /
  `[mcp_calls.go:newMCPCallsCommand]` /
  `[request_signing.go:newSigningCommand]` /
  `[git_trailer.go:newGitHookCommand]` Insights, Kata status, diagnostic
  append, secret scan/list, MCP stdio/HTTP server, request-signing keygen, and
  git hooks.
- `[backends.go:replicaBackends]` / `[replica_cmd.go:newReplicaCommand]` /
  `[replica.go:runReplicaPush]` / `[replica.go:runReplicaStatus]` /
  `[replica.go:runReplicaServe]` / `[replica_watch.go:runReplicaPushWatch]` /
  `[cli.go:newPGCommand]` / `[cli.go:newClickHouseCommand]` /
  `[pg.go:pgReplica]` / `[pg_raw_derive.go:prepareHostedPGServe]` /
  `[pg_raw_derive.go:newPGHostedProvisionCommand]` /
  `[pg_raw_derive.go:newPGRawReparseCommand]` /
  `[pg_raw_parity.go:newPGRawParityCommand]` /
  `[pg_vectors.go:newPGVectorsCommand]` /
  `[pg_tool_search.go:newPGToolSearchIndexCommand]` /
  `[pg_hosted_embeddings.go:prepareHostedEmbeddings]` /
  `[pg_service.go:newPGServiceCommand]` /
  `[pg_service.go:newClickHouseServiceCommand]` /
  `[pg_service_manager.go:newServiceManager]` PostgreSQL (`pg` / `replica pg`)
  and ClickHouse (`clickhouse` / `replica clickhouse`) replica push, watch,
  read-only serve, hosted tenant provisioning (`hosted-provision`), raw
  reparse (`raw-reparse`), derivation/parity/embeddings, and
  `launchd`/`systemd` service management (`replica pg service` /
  `replica clickhouse service` over `[pg_service_manager.go:serviceKind]`,
  `[pg_service_manager.go:pgServiceKind]`,
  `[pg_service_manager.go:clickHouseServiceKind]`,
  `[pg_service_manager.go:serviceManager]`,
  `[pg_service_manager.go:buildServiceSpec]`).
- `[archive_write_backend.go:archiveWriteBackend]` /
  `[archive_write_backend.go:resolveArchiveWriteBackend]` /
  `[archive_write_backend.go:daemonArchiveWriteBackend]` /
  `[archive_write_backend.go:localArchiveWriteBackend]` /
  `[replica_watch_health.go:replicaWatchHealth]` /
  `[pg_watch_loop.go:pushLoop]` / `[pg_watch_loop.go:newPushLoopWithLabel]` /
  `[replica_serve_watch.go:attachReplicaServeWatch]` Daemon-delegated vs local
  write-locked replica push/watch routing
  (`[archive_write_backend.go:daemonPushProgress]`,
  `[archive_write_backend.go:archivePushWatchWatcherOptions]`,
  `[archive_write_backend.go:watchBatchIsAffirmativelyNonData]`, scheduled
  `RemoteHosts` loops on `lane.onReady` for `pg` watches), throttled (`2s`)
  in-flight push progress tracking (`LastProgressAt`, `PushPhase`,
  `SessionsDone`, `SessionsTotal`), coalesced push/backoff loop
  (`[pg_watch_loop.go:pushReason]`), and `pg serve --push-watch` lifecycle
  wiring (`[replica_serve_watch.go:validateReplicaServeWatchFlags]`,
  `[replica_serve_watch.go:loadReplicaServeWatch]`).
- `[replica_embed.go:replicaEmbedder]` /
  `[replica_recipe.go:adoptReplicaVectorConfig]` /
  `[replica_recipe.go:decodeReplicaRecipe]` /
  `[vector_push_source.go:vectorPushSource]` /
  `[replica_vector_search.go:wireReplicaVectorSearch]` /
  `[replica_vector_search.go:wireReplicaReadVectorSearch]` /
  `[replica_vector_search.go:blockHostedReplicaRead]` Replica push `--embed`
  builds, fingerprint-verified PostgreSQL recipe adoption, lazy read-only
  `vectors.db` push export, and shared replica semantic-search wiring.

### Subdirectories

- None documented (`cmd/agentsview/testdata` is excluded as test fixture data).

## Invariants

- `[classifier_wiring.go:applyClassifierConfig]` Must be invoked before opening
  SQLite or PostgreSQL whenever config is loaded so `db` user-automation rules
  and `pricing` aliases are installed consistently.
- `[write_lock.go:acquireWriteOwnerLock]` / `[main.go:openWriteDBWith]` /
  `[main.go:rejectLiveWritableDaemonBeforeDirectWrite]` Direct SQLite archive
  writes (outside `sync-worker` children) must verify no live/starting
  writable daemon or `daemon.lock.owner` exists and acquire `db.write.lock`
  before opening the writable database.
- `[serve_background.go:runServeBackgroundCommand]` /
  `[serve_background_lock.go:classifyBackgroundLaunchLockResult]` /
  `[serve_background_lock_windows.go:backgroundLaunchLockErrorMeansContention]`
  /
  `[serve_background_lock_other.go:backgroundLaunchLockErrorMeansContention]`
  / `[serve_replacement.go:prepareForegroundServeDaemon]`
  `serve.background.lock` must be acquired before loading config or mutating
  startup state because config loading can write `config.toml` (cursor secret
  and auth token); on Windows, any non-nil lock probe error is treated as lock
  contention (`locked=false, err=nil`).
- `[daemon_runtime.go:daemonRuntimeCompatibilityError]` /
  `[daemon_runtime.go:reclaimStaleOwnerLockedRecord]` /
  `[serve_lifecycle.go:stopWritableDaemonRecordsSafely]` Daemon discovery
  requires matching `API == daemonAPIVersion` and
  `Data == db.CurrentDataVersion()`; process signaling and stale record
  cleanup require verified OS process create-time/identity checks before
  touching PIDs or files.
- `[startup_state.go:startupStateFileName]` /
  `[daemon_runtime.go:UnmarkDaemonStarting]` `startup-state.json` is valid
  only while `IsDaemonStarting` is true and is always removed before releasing
  the daemon start lock.
- `[worker_pass.go:workerWritePassLocked]` / `[worker_pass.go:workerNeverRan]` /
  `[worker_pass.go:launchSyncWorkerProcess]` /
  `[worker_pass.go:workerRetryableResult]` /
  `[worker_pass.go:queueWorkerRetries]` / `[main.go:runWorkerResyncBuild]`
  Out-of-process worker handoffs must run under `engine.RunExclusive` in fixed
  order (close writer -> release `db.write.lock` -> run `sync-worker` with
  `AGENTSVIEW_SYNC_WORKER_PRIVACY` forwarding -> reacquire lock -> reopen
  writer); callers may fall back in-process only on `errWorkerSpawn` or
  `errWorkerHandoff`, never after a worker launched and failed, and partial
  file/deferred failures (`OnlyFileFailures`, `FileRetry`, `DeferredRetry`,
  `PlaceholdersDeleted`) are handed back to the daemon retry queue via
  `queueWorkerRetries`.
- `[sync_worker.go:runSyncWorkerStartup]` /
  `[sync_worker.go:runSyncWorkerResyncBuild]` Only `startup`, `sync`, and
  `audit` modes call `runSyncWorkerStartup`, where `startup` runs as sole
  archive writer and may run `ResyncAll` while `sync` and `audit` reject
  `database.NeedsResync()` so parent daemon readers are never stranded;
  `resync-build` runs `runSyncWorkerResyncBuild` against `db.OpenReadOnly`
  specifically to stage a replacement archive when a resync is needed.
- `[main.go:startArchiveAudit]` / `[main.go:runArchiveAudit]` Pending startup or
  scoped-upgrade reconciliation probes at `archiveAuditRetryInitial` (`1h`)
  and coordinates under `runWorkerSyncPassExclusive` before falling back to
  the daily audit interval.
- `[main.go:probeWatchRecoveryScope]` /
  `[unwatched_poll.go:availableUnwatchedPollScopes]` Watch/unwatched
  reconciliation excludes paths overlapping missing or symlink-gated roots so
  empty discovery never tombstones baselined sessions.
- `[ingestion_reload.go:daemonIngestion.applySaved]` /
  `[ingestion_reload.go:ingestionWatchers.stop]` Hot-reloading providers
  starts replacement watchers before stopping old watchers, and watcher
  shutdown always stops the watcher before stopping the unwatched poller.
- `[archive_sync_lane.go:archiveSyncLane.canPush]` /
  `[replica_watch.go:vectorReconcile]` /
  `[archive_write_backend.go:resolveArchiveWriteBackend]` /
  `[archive_write_backend.go:watchBatchIsAffirmativelyNonData]` /
  `[pg_watch_loop.go:pushLoop]` Local-owner replica push waits until a
  complete startup sync sets `ready`; scoped vector pushes downgrade to full
  generation reconciliation on errors, skips, or deferred sessions;
  `resolveArchiveWriteBackend` refuses direct writes if a writable daemon is
  running or unresponsive (or `RequireDaemon` / `HostedRawMode` is set),
  `[archive_write_backend.go:requireDaemonSourceSync]` rejects daemon
  push-watch on archive-only DBs, `watchBatchIsAffirmativelyNonData`
  suppresses watch notifications only when every non-rename/non-full-sync path
  is `parser.ChangedPathNonData`, and `pushLoop` serializes pushes on one
  goroutine with exponential backoff (`debounce` to `maxRetry`) and a `30s`
  (`defaultFlushTimeout`) shutdown flush.
- `[replica_embed.go:replicaEmbedder.BeginExport]` /
  `[replica_recipe.go:adoptReplicaVectorConfig]` /
  `[replica_recipe.go:decodeReplicaRecipe]` /
  `[vector_push_source.go:vectorPushSource.openIndex]` /
  `[replica_serve_watch.go:validateReplicaServeWatchFlags]` /
  `[replica_vector_search.go:wireReplicaVectorSearch]` /
  `[replica_vector_search.go:blockHostedReplicaRead]` Recipe adoption requires
  PostgreSQL (`backend.Name() == "pg"`) with `len(recipes) == 1` whose
  `decodeReplicaRecipe` reproduces the stored fingerprint and `Params`
  verbatim; `vectorPushSource` caches only successful `vectors.db` opens
  (never missing files/errors) and `replicaEmbedder.BeginExport` rejects
  active generations whose fingerprint mismatches the recipe
  (`storage.ErrVectorSourceNotReady`); `pg serve --push-watch` rejects
  `--no-sync` and `raw_tenant`/`raw_derivation`
  (`[replica_serve_watch.go:loadReplicaServeWatch]`),
  `wireReplicaVectorSearch` records unavailability on store without failing
  construction unless query encoder setup or store queries fail, and
  `blockHostedReplicaRead` disables direct-read semantic search in
  `HostedRawMode`.
- `[archive_vectors.go:clearUsageOnlyVectors]` /
  `[pg_hosted_embeddings.go:prepareHostedEmbeddings]` /
  `[pg_service_manager.go:validateServiceSpec]` /
  `[pg_service_manager.go:resolveServiceBinPath]` `clearUsageOnlyVectors`
  acquires `vectors.write.lock` before clearing both message and recall vector
  indexes when `ArchiveContent.UsageOnly()` is true; `prepareHostedEmbeddings`
  is disabled when `!Vector.Enabled || ArchiveContent.UsageOnly()` and skips
  `postgres.EmbedBatch` when `raw_corpus_state.corpus_revision` matches the
  last drained revision; service installation rejects
  `AGENTSVIEW_PG_URL`/`AGENTSVIEW_CLICKHOUSE_URL` env vars
  (`[pg_service_manager.go:rejectEnvDependentServicePGURL]`,
  `[pg_service_manager.go:rejectEnvDependentServiceClickHouseURL]`),
  env-expanded URLs, and `"` or control runes in paths, mapping Homebrew
  Cellar paths back to stable `<prefix>/bin` or `<prefix>/opt/<formula>/bin`
  symlinks (`[pg_service_manager.go:homebrewStableBinPath]`).
- `[terminal_sanitize.go:sanitizeTerminal]` /
  `[session_list_render.go:sessionActivityTime]` /
  `[session_list_render.go:isSessionRecentlyActive]` Human-mode CLI rendering
  strips C0/DEL/C1 control bytes and bare `\r` while keeping `\n`, `\t`, and
  valid UTF-8; `session list` resolves activity time as
  `EndedAt -> StartedAt -> CreatedAt` and marks sessions active within `15m`
  (`resumeActiveWindow`).
- `[saved_remote.go:applySavedRemote]` / `[saved_remote.go:addLocalReadFlag]` /
  `[remote_read_commands.go:registerRemoteReadFlags]` Read commands
  auto-select `[remote]` from `config.toml` unless `--server`, `--pg`,
  `--target`, or `--local` is passed, and `--local` is mutually exclusive with
  `--server` and `--pg`; `session retries` and `friction groups` read SQLite
  (or `--pg` for `friction groups`) directly and reject `--server`.
- `[embed_scheduler.go:acquireVectorsWriteLockWithRetry]` /
  `[embed_scheduler.go:migrateLocalModel]` /
  `[local_embeddings.go:lazyLocalEncoder]` / `[embeddings_setup.go:Close]` /
  `[extract_scheduler.go:extractScheduler.Stop]` /
  `[extract_scheduler.go:enableExtractScan]` Vector and extraction writes
  serialize via `vectors.write.lock` or `db.write.lock`; scheduler `Stop()`
  blocks until active workers exit before closing underlying indexes; local
  Nomic setups auto-migrate to Granite 30M when automatic embedding is active,
  `lazyLocalEncoder.Prepare` fails with `errLocalDownloadNotApproved` before
  scanning when model download approval is missing, and `enableExtractScan`
  runs paged (`extractScanPage`) secret scans ahead of non-battery extraction
  passes.
- `[hosted_raw.go:openServeDBWith]` / `[embeddings.go:requireVectorEnabled]` /
  `[pg_raw_derive.go:prepareHostedPGServe]` Hosted raw mode forces read-only
  local SQLite without write locks and rejects local
  write/vector/capture/import commands (`config.ErrHostedRawMode`), while
  hosted PG derivation checks `RawDerivation`, auth, cursor secret, and
  runtime/vector DB privileges.
- `[managed_caddy.go:validateServeConfig]` /
  `[transport.go:guardDaemonAutoStartConfig]` /
  `[mcp.go:normalizeMCPHTTPAddr]` Non-loopback daemon, Caddy, or MCP HTTP
  binds require authentication (or explicit `--http-allow-insecure` on MCP);
  Caddy proxy requires HTTPS with readable TLS certs or HTTP without TLS
  certs.
- `[command_groups.go:commandMoves]` / `[cli_diagnostics.go:isProtocolCommand]`
  Legacy and canonical Cobra command instances are built independently via
  `move.new()` so flag state is never shared; hidden non-legacy protocol
  commands (`chrome-host`, `sync-worker`, `remote-sync`, `git-trailer*`) are
  exempt from CLI diagnostic wrapping.
- `[malloc_tuning_linux.go:tune_malloc]` On Linux glibc builds, `M_ARENA_MAX=2`
  and `M_TRIM_THRESHOLD=1<<20` are set via a C constructor before `main` when
  env vars are unset so Go runtime threads inherit bounded arenas.
- `[agent_antigravity.go:newAgentAntigravityCommand]` /
  `[agent_antigravity.go:resolveAntigravityProjectRoot]` /
  `[agent_antigravity.go:collectAntigravityWarnings]` Never loads
  `config.toml`, opens SQLite, or starts a daemon; omitting `--dir` requires a
  Git repository root (returning exit `65` via `cliValidationError` outside a
  repo rather than falling back to `cwd`); emits `memory_env_split_brain` when
  remote memory env targets are set (explaining concurrent
  `agentsview-traces_agentsview` local archive behavior); delegates all plugin
  manifest reads/writes/removals (`0o755`/`0o644`) to
  `internal/antigravityplugin` and sanitizes human-mode output via
  `sanitizeTerminal`.

## Side Effects

- **Filesystem & Locks**: `[main.go:mustLoadConfig]`,
  `[tempdir.go:ensureUsableTempDir]`, `[main.go:setupLogFile]`,
  `[write_lock.go:tryAcquireNamedLock]`, `[daemon_runtime.go:runtimeStore]`,
  `[startup_state.go:writeStartupState]`,
  `[serve_background.go:runServeBackgroundCommand]`,
  `[replica_watch_health.go:replicaWatchHealth]`,
  `[archive_vectors.go:clearUsageOnlyVectors]`,
  `[sync_profile.go:startSyncProfile]`,
  `[sync_profile.go:startSyncWorkerProfile]`, and
  `[export_profile.go:bindExportProfile]` create `DataDir`/runtime dirs and
  `0700` worker profile dirs, rotate `debug.log` (`10 MB` cap), write
  `startup-state.json`, runtime records, watch health JSON, CPU/trace
  profiles, and periodic atomic heap snapshots
  (`[sync_profile.go:startHeapSnapshots]`), and hold OS flocks
  (`db.write.lock`, `vectors.write.lock`, `daemon.lock.owner`, `daemon.lock`,
  `serve.background.lock`, `<backend>-watch.lock`).
- **Databases & Vector/Custody Stores**: `[main.go:openDBWithOpener]`,
  `[main.go:openReadOnlyDBWithScopedUpgrade]`,
  `[archive.go:newArchiveCommand]`, `[db_compact.go:runDBCompactDirect]`,
  `[db_migrate.go:runDBMigrate]`, `[db_strip.go:runDBStrip]`,
  `[embed_scheduler.go:setupVectorServing]`,
  `[archive_vectors.go:clearUsageOnlyVectors]`,
  `[vector_push_source.go:vectorPushSource]`,
  `[pg_hosted_embeddings.go:prepareHostedEmbeddings]`,
  `[pg_raw_derive.go:newPGHostedProvisionCommand]`,
  `[pg_raw_derive.go:newPGRawReparseCommand]`,
  `[pg_raw_sync.go:pgRawSyncCustody]`, `[raw_sync.go:runRawSyncWatch]`,
  `[daemon_raw_sync.go:daemonRawSync]`,
  `[t3_delegations_job.go:t3DelegationsJob]`, and
  `[analytics_prewarm.go:startAnalyticsPrewarm]`
  read/write/compact/clear/prewarm SQLite (`sessions.db`), `vectors.db`,
  Docbank artifact repositories (`raw-sync`), and `checkpoint.db`, replay T3
  delegated-run links, provision hosted PG tenant/vector schemas,
  schedule/repair raw projection jobs, and connect to PostgreSQL and
  ClickHouse replicas.
- **Process Spawning & Signals**: `[worker_pass.go:launchSyncWorkerProcess]`,
  `[serve_background.go:startServeBackgroundProcess]`,
  `[update.go:restartDaemonAfterUpdate]`,
  `[managed_caddy.go:startManagedCaddy]`,
  `[pg_raw_derive.go:newHostedRawParser]`,
  `[pg_service_launchd.go:launchdManager]`,
  `[pg_service_systemd.go:systemdManager]`, `[why.go:newWhyCommand]`,
  `[recall.go:currentGitRoot]`, and `[stats.go:resolveGitHubTokenForHost]`
  spawn child processes (`sync-worker`, `serve`, `caddy`, `rawderive`,
  `launchctl`, `systemctl`, `loginctl`, `git`, `gh`), register
  `SIGINT`/`SIGTERM`/`SIGUSR1` handlers, and send
  `SIGTERM`/`SIGKILL`/`SIGUSR1` signals
  (`[serve_lifecycle.go:stopDaemonProcessWithIdentity]`,
  `[replica_watch_lifecycle_unix.go:notifyReplicaWatchLifecycle]`,
  `[replica_watch_lifecycle_windows.go:notifyReplicaWatchLifecycle]`).
- **Network & IPC**: `[serve_runtime.go:startServerWithOptionalCaddy]`,
  `[mcp.go:newMCPCommand]`, `[chrome.go:relayChromeHost]`,
  `[daemon_push.go:postDaemonPush]`,
  `[archive_write_backend.go:daemonArchiveWriteBackend]`,
  `[daemon_archive_watch.go:watchDaemonArchive]`,
  `[embeddings.go:preflightEmbeddingsServer]`,
  `[pg_hosted_embeddings.go:prepareHostedEmbeddings]`,
  `[replica_vector_search.go:wireReplicaVectorSearch]`,
  `[query_keepwarm.go:ollamaJSON]`,
  `[recall_extract.go:newRecallExtractDoctorCommand]`,
  `[session_push.go:sendSessionPush]`, `[raw_sync.go:runRawSyncWatch]`,
  `[daemon_raw_sync.go:daemonRawSync]`,
  `[remote_source_sync.go:runRemoteSourceSyncPass]`,
  `[usage_cursor.go:runUsageCursor]`,
  `[branch_push_links.go:branchPushLinksJob]`, and
  `[pricing_schedule.go:pricingRefreshJob]` bind TCP/Unix sockets and make
  HTTP/SSE/S3/GitHub/LLM/embedding API requests.
- **System Integration & User Output**: `[chrome.go:setupChrome]` /
  `[chrome_windows.go:registerChromeHostKey]` /
  `[chrome_unix.go:registerChromeHost]`, `[pg_service.go:runServiceInstall]` /
  `[pg_service_manager.go:newServiceManager]`, `[agent_setup.go:setupItems]`,
  `[agent_antigravity.go:newAgentAntigravityCommand]`,
  `[skills.go:runSkillsInstall]`, `[git_trailer.go:newGitHookCommand]`, and
  `[malloc_tuning_linux.go:tune_malloc]` install Chrome manifests/registry
  keys, LaunchAgents/systemd units, agent hooks/MCP/skills, project-scoped
  Antigravity plugins (`<project>/.agents/plugins/agentsview-traces/`), git
  hooks, and glibc `mallopt` settings; commands read `os.Args`/`os.Stdin`/env
  vars, write JSON/tables/OpenAPI/NDJSON/heartbeat progress
  (`[archive_write_backend.go:daemonPushProgress]`,
  `[agents.go:newAgentsCommand]`, `[cli.go:newVersionCommand]`,
  `[cli.go:newOpenAPICommand]`) to stdout and warnings
  (`[runtime_warning.go:reportRuntimeRecordWrite]`,
  `[machine_labels.go:machineLabelCatalog]`) to stdout/stderr/log, and call
  `os.Exit` via `[main.go:fatal]` or `[cli.go:exitCodeFromError]`.

## Verification

- Run: `go test -tags fts5 ./cmd/agentsview`
