# AgentsView Blueprint

## System Overview

AgentsView is a local-first session archive, single-process daemon, CLI, MCP
server, Svelte 5 web UI, and Tauri desktop application for developers who run
multiple AI coding agents. It discovers, fingerprints, and parses upstream
transcripts across 84 registered `AgentDef` definitions into a durable local
SQLite archive (`internal/db`), optionally replicates or serves read-only
history via PostgreSQL/CockroachDB (`internal/postgres`) or ClickHouse
(`internal/clickhouse`), supports hosted raw-archive custody and sandboxed
derivation (`internal/rawsync`, `internal/rawderive`), and exposes
HTTP/SSE/OpenAPI, MCP, and desktop interfaces without mutating or uploading
local history unless explicitly configured.

## Local Interface & Invariants

- `[docker-bake.hcl:oci]` - Docker Bake matrix target building `linux/amd64` and
  `linux/arm64` OCI tarballs
  (`${OCI_OUTPUT_DIR}/${platform.architecture}.oci.tar`) from `Dockerfile`,
  passing `VERSION`, `COMMIT`, and `BUILD_DATE` build arguments and setting
  OCI image labels (using `BUILD_DATE`, `REVISION`, and `OCI_VERSION`).
- `[docker-bake.hcl:VERSION]` / `[docker-bake.hcl:OCI_VERSION]` /
  `[docker-bake.hcl:COMMIT]` / `[docker-bake.hcl:REVISION]` /
  `[docker-bake.hcl:BUILD_DATE]` / `[docker-bake.hcl:OCI_OUTPUT_DIR]` - Input
  variables defaulting to `"dev"`, `"dev"`, `"unknown"`, `"unknown"`, `""`,
  and `"./dist"`.
- `[Makefile:build]` / `[Makefile:build-release]` / `[Makefile:test]` - Root
  build and verification orchestration compiling Go (`CGO_ENABLED=1`,
  `-tags fts5`, `-trimpath`) against `.sqlite-include/sqlite3.h` (`go-sqlite3`
  amalgamation header), restoring
  `internal/pricing/snapshot/litellm_snapshot.json.gz`, and embedding
  `frontend/dist`.
- `[go.mod:go]` - Go `1.27.5` module `go.kenn.io/agentsview` ignoring
  `node_modules` from `./...` patterns.

## Subdirectories & System Boundaries

- `cmd`: [./cmd/EGM.md](./cmd/EGM.md) - Executable Go CLI/daemon
  (`cmd/agentsview`), benchmark regression gate (`cmd/benchgate`), synthetic
  corpus benchmark driver (`cmd/perfsim`), and synthetic fixture DB builder
  (`cmd/testfixture`).
- `desktop`: [./desktop/EGM.md](./desktop/EGM.md) - Tauri v2 Rust desktop shell
  (`src-tauri`), splash HTML, sidecar preparation scripts, and
  AppImage/updater packaging helpers.
- `docs`: [./docs/README.md](./docs/README.md) - Public Zensical documentation
  site, embedded MCP guide corpus (`embed.go`), markdown source checks, and
  Playwright screenshot generator (kept free of `EGM.md` files per
  `docs/embed_test.go`).
- `frontend`: [./frontend/EGM.md](./frontend/EGM.md) - Embedded Svelte 5 web UI,
  Vite+ build/Vitest config, Paraglide JS i18n, Orval OpenAPI client
  generator, and Manifest V3 Chrome browser-sync extension.
- `internal`: [./internal/EGM.md](./internal/EGM.md) - Core Go packages for
  SQLite storage (`db`), 84-agent parsing (`parser`), file watching and
  ingestion (`sync`, `ingest`), HTTP/SSE/Huma server (`server`),
  `SessionService` (`service`, `servicehttp`), MCP (`mcp`), replicas
  (`postgres`, `clickhouse`), vector search (`vector`), recall (`recall`),
  friction (`friction`), pricing (`pricing`), and hosted raw
  custody/derivation (`raw*`).
- `plugins`: [./plugins/EGM.md](./plugins/EGM.md) - Installable Claude Code and
  Codex plugin packages (`agentsview-memory` v0.1.2).
- `scripts`: [./scripts/EGM.md](./scripts/EGM.md) - Operational build, wheel
  packaging, release installers, docs checks/deploy, memory E2E harness,
  QwenPaw fixture generator, and leased/sharded test runners.
- `support`:
  [./support/launchd/io.agentsview.pg-serve.plist](./support/launchd/io.agentsview.pg-serve.plist)
  — macOS `launchd` service plist (`io.agentsview.pg-serve`) for running
  `agentsview pg serve --no-browser`.
- `testdata`: [./testdata/golden/](./testdata/golden/) — Root checked-in test
  fixtures covering CLI export/usage/activity golden outputs
  (`testdata/golden/*`) and redacted Visual Studio Copilot OpenTelemetry trace
  samples (`testdata/visualstudio-copilot/redacted/*`).
- `tools`: [./tools/go.mod](./tools/go.mod) — Dedicated Go `1.27.5` tool module
  (`go.kenn.io/agentsview/tools`, pinned via `tools/go.sum`) providing
  `huma-check` and `kennlint` for `[Makefile:KIT_TOOL]`.

## Global Invariants

- **Single-Writer SQLite Archive & Daemon Lock Ordering**: `internal/db`
  serializes archive writes through `DB.mu` and 1-connection writer pools
  while `cmd/agentsview` coordinates exclusive write ownership across
  `db.write.lock`, `daemon.lock.owner`, `serve.background.lock`, and
  out-of-process `sync-worker` handoffs; `OpenReadOnly` and replica `Store`
  implementations (`internal/postgres`, `internal/clickhouse`,
  `internal/readbase`) never mutate archive data (`db.ErrReadOnly`).
- **Incremental In-Place Archive Continuity**: SQLite schema and parser
  migrations upgrade in place without dropping or recreating user history;
  resync rebuilds (`internal/sync`) write to a staged temp DB under a write
  barrier before swapping, and missing-source reconciliation tombstones only
  authoritative local roots after ruling out incomplete/symlink-gated
  discovery.
- **Cross-Backend Read & Compile-Time Parity**: `internal/backendcontract`
  enforces `db.Store`, `storage.Replica`, `storage.Pusher`,
  `storage.ReplicaStore`, and vector contracts at compile time, while
  `internal/readbase` and `internal/db`'s `QueryDialect` align query,
  analytics, usage, and transcript semantics across SQLite, PostgreSQL, and
  ClickHouse.
- **Generated API & CSP Hash Synchronization**:
  `frontend/scripts/generate-api-client.mjs --check` keeps `openapi.yaml`,
  `internal/apiclient/client.gen.go`, and `frontend/src/lib/api/generated`
  synchronized, while `internal/server` (`holdFirstPaintScriptHash`) and
  `desktop/src-tauri/tauri.conf.json` (`app.security.csp`) pin the exact
  SHA-256 hash of `hold-first-paint.js` (inlined verbatim by
  `frontend/vite.config.ts` and copied into `desktop/ui/index.html`).
- **Provider Registry Parity & Local-First Security**: Every `AgentDef` in
  `internal/parser` (`Registry`) maps 1:1 to a `ProviderFactory` and
  `ProviderMigrationMode`; loopback binding, `Host`-header DNS-rebinding
  checks, constant-time bearer auth, RFC 9421 signing
  (`internal/requestsign`), non-symlink path confinement, passive raster asset
  whitelisting (`internal/assets`), and secret redaction (`internal/secrets`)
  fail closed across daemon, Tauri, extension, and raw-sync boundaries.
- **Exact Financial & Content-Addressed Contracts**: Token costs use
  overflow-checked signed `int64` microdollars (`internal/money`,
  `frontend/src/lib/money.ts`); raw custody, Docbank vaults, and pricing
  snapshots verify SHA-256 content digests and canonical JSON
  (`internal/serdejson`, `internal/export`, `internal/rawsync`,
  `internal/artifact`).

## Global Side Effects

- **Local Filesystem & Embedded Databases**: Reads upstream agent transcript
  directories and SQLite stores (`internal/parser`, `internal/rawcapture`);
  creates, migrates, compacts, and swaps `sessions.db`, `vectors.db`,
  `raw-archive`, `checkpoint.db`, `usage-cache-v*.db`, `kept` disk caches,
  runtime locks, and `config.toml` inside `DataDir` and OS cache/runtime dirs.
- **OS Watching, Subprocesses & Desktop Integration**: Registers macOS
  `FSEvents`/kqueue, Linux `inotify`/`fsnotify`, and Windows I/O completion
  watches; spawns `sync-worker`, `rawderive` sandboxed parser children,
  `caddy`, `git`, `gh`, `ssh`, agent CLIs (`claude`, `codex`, `copilot`,
  `gemini`, `kiro`), and editor/terminal openers; manages Tauri sidecar
  lifecycle, system tray/menus, and Chrome Native Messaging hosts.
- **Network & External Replicas**: Binds loopback HTTP/SSE/Huma/MCP servers;
  executes optional outbound PostgreSQL/CockroachDB, ClickHouse, S3, SSH,
  GitHub Gist/Releases, Kata, Docbank, Cursor, LiteLLM/GenAI/OpenRouter
  pricing, Ollama/OpenAI embedding/OCR/insight, and opt-in PostHog telemetry
  requests.

## System Verification

- Run: `make test` (full Go suite; or `make test-short`)
- Run: `make vet` and `make lint`
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
- Run: `cargo test --manifest-path desktop/src-tauri/Cargo.toml`
- Run: `make docs-check`
