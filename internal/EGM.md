# internal

## Overview

Internal Go packages implementing AgentsView's durable SQLite archive, provider
transcript parsers, filesystem watching and sync engine, read-only mirror
backends (PostgreSQL/CockroachDB and ClickHouse), HTTP/SSE/OpenAPI/MCP servers,
CLI service abstraction, usage/pricing/analytics/activity computation, recall
memory extraction, friction detection, hosted raw custody/derivation, and shared
test/utility packages.

## Subdirectories & Boundaries

- `activity`: [./activity/EGM.md](./activity/EGM.md) - Backend-agnostic activity
  query resolution, single-pass streaming interval/run aggregation, cost
  allocation, and session paging.
- `antigravityplugin`: [./antigravityplugin/EGM.md](./antigravityplugin/EGM.md)
  \- Config-only project-scoped Antigravity trace-review plugin rendering,
  semantic JSON classification, symlink confinement, and atomic lifecycle
  management.
- `apiclient`: [./apiclient/EGM.md](./apiclient/EGM.md) - Go HTTP client
  combining `oapi-codegen-dd/v3` generated methods with daemon transport
  setup, archive freshness tracking, and raw unbuffered requests.
- `archivepush`: [./archivepush/EGM.md](./archivepush/EGM.md) - Coordinates
  single-replica pushes from local SQLite to PostgreSQL or ClickHouse with
  pricing refresh and friction review.
- `archivesource`: [./archivesource/EGM.md](./archivesource/EGM.md) - Reads,
  caches SQLite index catalogs for, drains, rebuilds, and materializes
  retained provider history from Docbank backups or local archive directories.
- `artifact`: [./artifact/EGM.md](./artifact/EGM.md) - Content-addressed
  immutable session artifacts, Docbank vault repository, advisory-locked
  folder transport, SQLite export/import coordinators, and single-session push
  codec.
- `assets`: [./assets/EGM.md](./assets/EGM.md) - Content-addressed local image
  asset store (`asset://<sha256><ext>`) restricted to passive raster image
  formats.
- `backendbench`: [./backendbench/EGM.md](./backendbench/EGM.md) - Package
  documentation stub declaring opt-in cross-backend store benchmarks.
- `backendcontract`: [./backendcontract/EGM.md](./backendcontract/EGM.md) -
  Compile-time interface satisfaction assertions across `internal/db`,
  `internal/postgres`, `internal/clickhouse`, and `internal/storage`.
- `capture`: [./capture/EGM.md](./capture/EGM.md) - Bounded, recoverable
  one-shot execution and usage reporting for single `claude` and `codex`
  invocations.
- `chromehost`: [./chromehost/EGM.md](./chromehost/EGM.md) - Chrome Native
  Messaging 4-byte native-endian framing codec and OS-specific host
  manifest/launcher/socket path resolution.
- `clickhouse`: [./clickhouse/EGM.md](./clickhouse/EGM.md) - ClickHouse
  read-only replica backend (`storage.Replica`, `db.Store`), incremental
  archive push, derived usage rollups, vector search, and analytics.
- `codexcloud`: [./codexcloud/EGM.md](./codexcloud/EGM.md) - Discovers Codex
  homes/logins and syncs hosted Codex app-server threads and plan usage into
  zstd mirror files.
- `config`: [./config/EGM.md](./config/EGM.md) - Loads, layers, migrates,
  validates, and atomically persists AgentsView configuration (`config.toml`),
  deployment overrides, and telemetry claims.
- `ctxio`: [./ctxio/EGM.md](./ctxio/EGM.md) - Context-checked `io.Reader` and
  `io.Writer` adapters.
- `cursorusage`: [./cursorusage/EGM.md](./cursorusage/EGM.md) - HTTP client for
  the Cursor Admin API with pacing, `Retry-After`/exponential backoff, and
  `money.Money` normalization.
- `db`: [./db/EGM.md](./db/EGM.md) - Durable local SQLite archive, schema
  migrations, `Store` contract, query dialect parity, FTS5/trigram/CJK/vector
  search, usage/pricing, analytics, recall, friction, and project/worktree
  governance.
- `dbtest`: [./dbtest/EGM.md](./dbtest/EGM.md) - Shared test-database lifecycle
  utilities, fixture seeders, and cross-backend store parity assertions.
- `e2e`: [./e2e/artifact_sync_test.go](./e2e/artifact_sync_test.go) -
  `//go:build e2e` test-only package (`e2e_test`, no `EGM.md`) verifying
  two-instance folder-transport artifact sync, restart replay, corrupt
  checkpoint quarantine, and resolved branch push PR links
  (`[e2e/artifact_sync_test.go:TestArtifactSyncTwoInstanceFolder]`,
  `[e2e/artifact_sync_test.go:TestArtifactSyncResolvedPushLink]`).
- `export`: [./export/EGM.md](./export/EGM.md) - Versioned JSON export
  contracts, JCS canonical JSON digesting, pricing resolution, deterministic
  project/worktree identity derivation, and UTC reporting finalization.
- `friction`: [./friction/EGM.md](./friction/EGM.md) - Pure in-memory
  session-review friction detection, Markdown/JSON digest rendering, and
  scale-preserving USD math (with `./filing` and `./review`).
- `fsevents`: [./fsevents/EGM.md](./fsevents/EGM.md) - macOS CoreServices
  `FSEventStream` and libdispatch serial queue CGo bindings (`darwin && cgo`).
- `gittrailer`: [./gittrailer/EGM.md](./gittrailer/EGM.md) - Discovers active
  agent sessions from env vars, installs Git commit hooks, and stamps
  `Agent-Session` trailers.
- `httputil`: [./httputil/EGM.md](./httputil/EGM.md) - Stateless `Retry-After`
  parsing and transient HTTP status classification helpers.
- `imagetext`: [./imagetext/EGM.md](./imagetext/EGM.md) - Time-budgeted OCR
  passes over retained image assets via `glmocr.Client`.
- `importer`: [./importer/EGM.md](./importer/EGM.md) - Imports Claude.ai,
  ChatGPT, and Gemini Apps Takeout archives and runs browser-relay syncs
  across Claude.ai, ChatGPT, Gemini Apps, and Grok Web.
- `ingest`: [./ingest/EGM.md](./ingest/EGM.md) - Converts `parser.ParseResult`
  into normalized `db.*` rows, derived signals, secret findings, and friction
  updates, and handles provider history reconciliation.
- `insight`: [./insight/EGM.md](./insight/EGM.md) - Builds prompts and runs AI
  insight generation across local agent CLIs or OpenAI-compatible HTTP
  endpoints.
- `integrations`: [./integrations/EGM.md](./integrations/EGM.md) - Intermediate
  blueprint grouping optional external service clients (currently Docbank).
- `jsonutil`: [./jsonutil/EGM.md](./jsonutil/EGM.md) - Generic
  `encoding/json/v2` helpers marshaling and unmarshaling `time.Duration` as
  integer nanoseconds.
- `kata`: [./kata/EGM.md](./kata/EGM.md) - Optional spoke HTTP client for Kata
  issue tracker discovery, readiness probing, and issue management.
- `kept`: [./kept/EGM.md](./kept/EGM.md) - Single-flight deduplication, bounded
  memory/disk caching, gob row encoding, and periodic sweep management.
- `lockctx`: [./lockctx/EGM.md](./lockctx/EGM.md) - Context-cancellable
  `sync.Locker` acquisition helper.
- `mcp`: [./mcp/EGM.md](./mcp/EGM.md) - Read-only AgentsView MCP server over
  stdio and StreamableHTTP with profile gating, response budgets, and call
  logging.
- `mcpdiscovery`: [./mcpdiscovery/EGM.md](./mcpdiscovery/EGM.md) - Publishes and
  lists local HTTP MCP endpoint metadata and separate bearer token files.
- `money`: [./money/EGM.md](./money/EGM.md) - Exact signed `int64` microdollar
  type, overflow-checked arithmetic, per-million pricing, USD formatting, and
  SQL scanning.
- `parser`: [./parser/EGM.md](./parser/EGM.md) - Session discovery,
  fingerprinting, parsing, and provider abstractions across 84 registered AI
  coding agents, S3 sources, and virtual containers.
- `parsertest`: [./parsertest/EGM.md](./parsertest/EGM.md) - Shared test helper
  package for stubbing `parser.AgentDef` entries and Hermes SQLite fixtures.
- `pathutil`: [./pathutil/EGM.md](./pathutil/EGM.md) - Local path normalization,
  OS-aware comparison keys, missing-leaf-tolerant symlink resolution, and Git
  pointer resolution.
- `poller`: [./poller/EGM.md](./poller/EGM.md) - Interval-driven background job
  scheduler with jitter, cooldowns, exponential failure backoff, and bounded
  triggers.
- `postgres`: [./postgres/EGM.md](./postgres/EGM.md) - PostgreSQL/CockroachDB
  replica, serving, pgvector search, raw-sync custody/projection, parity
  verification, and multi-tenant hosted storage adapter.
- `power`: [./power/EGM.md](./power/EGM.md) - Cross-platform probe reporting
  whether the host is running on battery power.
- `pricing`: [./pricing/EGM.md](./pricing/EGM.md) - Runtime pricing catalog
  facade, embedded offline snapshots, model normalization, aliases, billing
  policies, and catalog reconciliation.
- `pricingrefresh`: [./pricingrefresh/EGM.md](./pricingrefresh/EGM.md) -
  Orchestrates SQLite/Store model pricing lifecycle: seeding fallbacks,
  reconciling online catalogs, and cooldown gating.
- `rawarchive`: [./rawarchive/EGM.md](./rawarchive/EGM.md) - Owns the local
  raw-archive vault, portable capture packaging/import/seeding, archive-only
  copy, extraction, Docbank backup/restore, and scratch reparsing.
- `rawcapture`: [./rawcapture/EGM.md](./rawcapture/EGM.md) - Captures
  provider-owned raw source files and live SQLite online backups into
  `rawcheckpoint.Store` without parsing transcripts.
- `rawcheckpoint`: [./rawcheckpoint/EGM.md](./rawcheckpoint/EGM.md) - Local
  SQLite transport-state database and content-addressed object spool for
  hosted raw sync.
- `rawclient`: [./rawclient/EGM.md](./rawclient/EGM.md) - Laptop-side HTTP
  client for authenticated raw-ingest token exchange, missing-object
  negotiation, chunked uploads, and manifest commits.
- `rawderive`: [./rawderive/EGM.md](./rawderive/EGM.md) - Custody-to-parse
  derivation pipeline: manifest loading, read-only materialization,
  isolated/sandboxed provider parsing, and concurrent lease workers.
- `rawpath`: [./rawpath/EGM.md](./rawpath/EGM.md) - Validates logical relative
  paths for hosted raw sync and computes cross-platform lowercase comparison
  keys.
- `rawsync`: [./rawsync/EGM.md](./rawsync/EGM.md) - Core domain types, canonical
  manifest validation, device auth, artifact-backed object storage, custody
  service, and resumable upload protocol.
- `rawtest`: [./rawtest/EGM.md](./rawtest/EGM.md) - Synthetic provider fixtures
  and local-oracle-to-PostgreSQL parity assertions for integration tests.
- `rawupload`: [./rawupload/EGM.md](./rawupload/EGM.md) - Drains finalized
  generations from `rawcheckpoint.Store` over `Transport` with failure
  classification.
- `rawwatch`: [./rawwatch/EGM.md](./rawwatch/EGM.md) - Processes watcher batches
  and runs bounded/full repair audits and finite backfill passes into
  `rawcheckpoint.Store`.
- `readbase`: [./readbase/EGM.md](./readbase/EGM.md) - Shared read-side SQL
  builders, scanners, analytics orchestration, activity pricing, catalog
  inventory, and read-only store stubs.
- `recall`: [./recall/EGM.md](./recall/EGM.md) - Recall memory domain model,
  review-state validation, deterministic ranking, prompt-injection
  sanitization, context rendering, and offline extraction.
- `remotesource`: [./remotesource/EGM.md](./remotesource/EGM.md) - Transport
  selector constructing HTTP or SSH `remotesync.Source` instances for
  `config.RemoteHost`.
- `remotesync`: [./remotesync/EGM.md](./remotesync/EGM.md) - HTTP/SSH remote
  transcript synchronization, target authorization, PAX tar/delta streaming,
  fail-closed extraction, and mirror journaling.
- `requestsign`: [./requestsign/EGM.md](./requestsign/EGM.md) - Strict RFC 9421
  HMAC-SHA256 HTTP request signing/verification, private key/policy
  validation, and SQLite nonce replay protection.
- `secrets`: [./secrets/EGM.md](./secrets/EGM.md) - Pure-Go secret detection,
  verification, and redaction across text, sliding windows, JSON, and JSONL
  streams.
- `serdejson`: [./serdejson/EGM.md](./serdejson/EGM.md) - Reproduces Rust
  `serde_json` 1.x byte output, number classification, `zmij` float
  formatting, and `chrono` UTC RFC3339 timestamps.
- `server`: [./server/EGM.md](./server/EGM.md) - HTTP, SSE, OpenAPI,
  restricted-ingress, and Chrome native-messaging server orchestrating the
  embedded SPA, Huma `/api/v1` routes, raw sync, and archive write
  serialization.
- `service`: [./service/EGM.md](./service/EGM.md) - Transport-neutral
  `SessionService` interface, DTOs, API version gates, and direct/read-only
  backends.
- `servicehttp`: [./servicehttp/EGM.md](./servicehttp/EGM.md) - HTTP/SSE
  `service.SessionService` and `SessionAnnotator` implementation
  (`*httpBackend`) backed by `apiclient`.
- `sessionmaterialize`:
  [./sessionmaterialize/EGM.md](./sessionmaterialize/EGM.md) - Materializes a
  Claude session's native JSONL transcript and auxiliary directories into the
  local Claude project directory.
- `sessionwatch`: [./sessionwatch/EGM.md](./sessionwatch/EGM.md) - Polls session
  DB state and source-file mtime to trigger fallback direct syncs and emit
  change ticks.
- `shellquote`: [./shellquote/EGM.md](./shellquote/EGM.md) - Shell-quoting
  helpers for POSIX shells and PowerShell commands.
- `signals`: [./signals/EGM.md](./signals/EGM.md) - Computes session health
  scores, tool-call failure/retry/edit-churn/sequence signals, heuristics,
  context pressure, outcomes, and incremental folding.
- `skills`: [./skills/EGM.md](./skills/EGM.md) - Embeds, renders, and classifies
  AgentsView skill, license, subagent, and MCP instruction templates.
- `sshremote`: [./sshremote/EGM.md](./sshremote/EGM.md) - SSH remote-sync
  execution, binary provisioning/caching, and zstd-compressed remote-sync
  protocol serving/client.
- `storage`: [./storage/EGM.md](./storage/EGM.md) - Backend-agnostic storage
  contracts separating the local SQLite Archive from Replicas, vector export,
  and vector search.
- `stringutil`: [./stringutil/EGM.md](./stringutil/EGM.md) - String interning,
  idempotent UTF-8/control-character sanitization, and UTF-8 boundary-safe
  truncation.
- `sync`: [./sync/EGM.md](./sync/EGM.md) - Session ingestion, filesystem
  watching, root reconciliation, incremental/staged Codex parsing, resync
  rebuilds, S3 hydration, and parse-drift auditing.
- `t3code`: [./t3code/EGM.md](./t3code/EGM.md) - Read-only lookup mapping T3
  Code thread links or thread IDs in T3 Code's SQLite state database
  (`[t3code/threads.go:NativeSession]`) to native agent session IDs, with
  synthetic test fixtures (`[t3code/t3test/fixture.go:Write]`).
- `telemetry`: [./telemetry/EGM.md](./telemetry/EGM.md) - Opt-in, allowlisted
  PostHog telemetry wrapper (`kittelemetry`) for daemon lifecycle and web UI
  events.
- `testjsonl`: [./testjsonl/EGM.md](./testjsonl/EGM.md) - Synthetic JSONL, JSON,
  and SQLite transcript fixture builders for tests.
- `testutil`: [./testutil/EGM.md](./testutil/EGM.md) - Shared test helpers for
  git isolation, Windows file change times, private temp dirs, deadlock
  inspection, and wildcard-listen gating.
- `timeutil`: [./timeutil/EGM.md](./timeutil/EGM.md) - UTC RFC3339Nano
  formatting, date/timestamp validation, relative-since parsing, and local
  timezone resolution.
- `update`: [./update/EGM.md](./update/EGM.md) - GitHub Releases version check,
  local update cache, SHA-256 verification, safe archive extraction, and
  atomic self-replacement.
- `usagefacts`: [./usagefacts/EGM.md](./usagefacts/EGM.md) - Normalizes message
  token JSON and usage events into canonical `Fact` records with plausibility
  clamping and dedup keys.
- `vector`: [./vector/EGM.md](./vector/EGM.md) - Local SQLite + `sqlite-vec`
  (`vectors.db`) semantic index, mirror sync, generation builds, chunk
  reuse/repair, KNN search, and snapshot exports.
- `volumeid`: [./volumeid/EGM.md](./volumeid/EGM.md) - Cross-platform stable
  64-bit filesystem volume identifiers derived from `st_dev` (Darwin volume
  UUIDs and mount paths).
- `web`: [./web/EGM.md](./web/EGM.md) - Embeds compiled frontend `dist/` and
  `fallback/` assets into the Go binary.
- `worktree`: [./worktree/EGM.md](./worktree/EGM.md) - Normalizes, validates,
  and resolves explicit and dynamic worktree-to-project mapping rules.
- `xaiusage`: [./xaiusage/EGM.md](./xaiusage/EGM.md) - Parses and validates xAI
  account usage CSV exports into `db.CursorUsageEvent` slices.
- `zstdframe`: [./zstdframe/EGM.md](./zstdframe/EGM.md) - Bounded-memory zstd
  frame layout inspection (complete vs. torn trailing frames), decoding, and
  CRC-enabled encoding.
