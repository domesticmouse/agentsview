---
name: agentsview-elephant
description: >-
  Use BEFORE searching files (grep, find, globbing, or opening source files) or
  exploring, planning, reviewing, or modifying code in AgentsView to load the
  EGM architectural map (EGM.md), subsystem contracts (**/EGM.md), and active
  design specs in docs/internal/ and docs/agents/. Also re-run after modifying
  public symbols, flags, schemas, or invariants once the corresponding EGM.md
  contracts are updated.
---

# AgentsView Elephant Context Loader

Load AgentsView's Elephant-Goldfish Model (EGM) blueprints, package contracts,
and design specifications **before searching files** (`grep`, `find`, globbing,
or opening source files) or editing code, and re-run this skill after updating
`EGM.md` contracts for public symbol, flag, schema, or invariant changes.

## Loading Workflow (Before Searching Files or Editing Code)

1. Consult this skill and read `EGM.md` at the repository root **before
   searching files** (`grep`, `find`, globbing, or opening source files) to
   orient on system boundaries, global invariants, global side effects, and
   verification commands.
1. Walk the EGM blueprint-to-package hierarchy top-down (`Hay` to `Peanuts`):
   read the relevant top-level blueprint (`cmd/EGM.md`, `internal/EGM.md`,
   `frontend/EGM.md`, `desktop/EGM.md`, `plugins/EGM.md`, or
   `scripts/EGM.md`), then read intermediate and leaf `EGM.md` contracts for
   every directory you expect to touch **before** running file searches or
   opening implementation files.
1. Load the matching active design spec(s) in `docs/internal/` and owning
   operational or domain guide(s) in `docs/agents/`, `frontend/AGENTS.md`,
   `GLOSSARY.md`, `DESIGN.md`, `PRODUCT.md`, or `SECURITY.md`. If
   `docs/designs/SITEMAP.md` exists (created by `/egm-draft`), read it as
   well.
1. Check cross-cutting invariants before editing:
    - SQLite single-writer and in-place migration rules (`internal/db/EGM.md`,
      `docs/agents/storage.md`).
    - Backend read and compile-time parity across SQLite, PostgreSQL, and
      ClickHouse (`internal/backendcontract/EGM.md`,
      `internal/readbase/EGM.md`).
    - OpenAPI and generated client synchronization (`frontend/scripts/EGM.md`,
      `internal/apiclient/EGM.md`).
    - `hold-first-paint.js` CSP hash synchronization across
      `internal/server/EGM.md`, `frontend/EGM.md`, and `desktop/EGM.md`.
1. Confirm exact symbol names and implementation details in the target source
   files after orienting via `EGM.md`; contracts guide navigation and
   invariants rather than replacing direct source reads before edits.

## EGM Architectural Map (Top-Level Blueprints)

| Subtree     | Blueprint         | Scope                                                                                       |
| :---------- | :---------------- | :------------------------------------------------------------------------------------------ |
| Root        | `EGM.md`          | System overview, top-level boundaries, global invariants, side effects, and verification    |
| `cmd/`      | `cmd/EGM.md`      | `agentsview` CLI/daemon, `benchgate`, `perfsim`, and `testfixture` entrypoints              |
| `internal/` | `internal/EGM.md` | Core Go packages for archive, parsers, sync, replicas, server, MCP, recall, and raw custody |
| `frontend/` | `frontend/EGM.md` | Svelte 5 SPA, Vite+/Vitest config, Paraglide i18n, API codegen, and Chrome extension        |
| `desktop/`  | `desktop/EGM.md`  | Tauri v2 Rust desktop shell, sidecar build scripts, and startup splash UI                   |
| `plugins/`  | `plugins/EGM.md`  | Installable Claude Code and Codex plugins (`agentsview-memory`)                             |
| `scripts/`  | `scripts/EGM.md`  | Operational build, release, docs check/deploy, memory E2E, and leased test-runner scripts   |
| `docs/`     | `docs/README.md`  | Zensical site and embedded guides (kept free of `EGM.md` files per `docs/embed_test.go`)    |

Note: `docs/` intentionally contains no `EGM.md` files because
`docs/embed_test.go` requires every top-level `docs/*.md` file (other than
`docs/README.md`, `docs/changelog.md`, and `docs/contributing.md`) to be
embedded in `docs/embed.go`.

## Subsystem Contract Routing (`**/EGM.md`)

Read the matching leaf or intermediate contract(s) for your task area:

| Task Area                                  | Subsystem Contracts (`EGM.md`)                                                                                                                                                                                                                                                                        |
| :----------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CLI, daemon & service layer                | `cmd/agentsview/EGM.md`, `internal/config/EGM.md`, `internal/service/EGM.md`, `internal/servicehttp/EGM.md`                                                                                                                                                                                           |
| SQLite archive & storage parity            | `internal/db/EGM.md`, `internal/storage/EGM.md`, `internal/backendcontract/EGM.md`, `internal/readbase/EGM.md`                                                                                                                                                                                        |
| Read-only mirrors                          | `internal/postgres/EGM.md`, `internal/clickhouse/EGM.md`, `internal/archivepush/EGM.md`                                                                                                                                                                                                               |
| Parsers, watchers & sync                   | `internal/parser/EGM.md`, `internal/sync/EGM.md`, `internal/ingest/EGM.md`, `internal/poller/EGM.md`, `internal/sessionwatch/EGM.md`, `internal/fsevents/EGM.md`                                                                                                                                      |
| HTTP/SSE/Huma API & MCP                    | `internal/server/EGM.md`, `internal/apiclient/EGM.md`, `internal/mcp/EGM.md`, `frontend/scripts/EGM.md`                                                                                                                                                                                               |
| Usage, pricing, activity & signals         | `internal/usagefacts/EGM.md`, `internal/pricing/EGM.md`, `internal/pricingrefresh/EGM.md`, `internal/money/EGM.md`, `internal/activity/EGM.md`, `internal/signals/EGM.md`                                                                                                                             |
| Vector search, recall & friction           | `internal/vector/EGM.md`, `internal/recall/EGM.md`, `internal/recall/extract/EGM.md`, `internal/friction/EGM.md`                                                                                                                                                                                      |
| Hosted raw custody, remote sync & archives | `internal/rawsync/EGM.md`, `internal/rawcapture/EGM.md`, `internal/rawcheckpoint/EGM.md`, `internal/rawupload/EGM.md`, `internal/rawwatch/EGM.md`, `internal/rawderive/EGM.md`, `internal/rawarchive/EGM.md`, `internal/remotesync/EGM.md`, `internal/sshremote/EGM.md`, `internal/codexcloud/EGM.md` |
| Frontend SPA & Chrome extension            | `frontend/src/EGM.md`, `frontend/src/lib/EGM.md`, `frontend/src/lib/api/EGM.md`, `frontend/src/lib/stores/EGM.md`, `frontend/src/lib/components/EGM.md`, `frontend/chrome-extension/EGM.md`                                                                                                           |
| Tauri desktop shell                        | `desktop/src-tauri/EGM.md`, `desktop/src-tauri/src/EGM.md`, `desktop/scripts/EGM.md`                                                                                                                                                                                                                  |

## Active Design Specs & Authoritative Guides

### Active Design Specs (`docs/internal/`)

- `docs/internal/background-sync-efficiency.md` -- watcher and background sync
  runtime and cost-model contracts
- `docs/internal/clickhouse-mirror.md` -- ClickHouse push and read-only serve
  design
- `docs/internal/codex-cloud-source.md` -- `codex-cloud` hosted source design
- `docs/internal/codex-incremental-streaming-design.md` -- Codex incremental
  checkpoints and streamed imports
- `docs/internal/huma-api-routes.md` -- Huma route groups and OpenAPI ownership
- `docs/internal/local-session-archive.md` -- local session archive design and
  limits
- `docs/internal/performance-gates.md` and
  `docs/internal/performance-simulator.md` -- archive/sync regression gates
  and `cmd/perfsim`
- `docs/internal/recall-extraction.md` -- automatic recall extraction design
  contracts
- `docs/internal/session-format-sources.md` -- provider format provenance
  inventory
- `docs/internal/ssh-remote-sync.md` -- SSH remote sync transport design
- `docs/internal/usage-aggregate-cache.md` and
  `docs/internal/usage-aggregate-cache-implementation.md` -- SQLite usage
  aggregate rollup cache design and constraints
- `docs/internal/visual-studio-copilot-traces.md` -- Visual Studio Copilot trace
  format spec

Dated benchmark, research, and adaptation provenance notes in `docs/internal/`
(such as `docs/internal/*-adaptation.md`, `docs/internal/*-2026-*.md`,
`docs/internal/clickhouse-performance.md`,
`docs/internal/performance-investigation.md`,
`docs/internal/pg-usage-native-optimization.md`, and
`docs/internal/usage-page-after-write-benchmark.md`) hold historical rationale
and measurement evidence when investigating those subsystems. If
`docs/designs/SITEMAP.md` is added later via `/egm-draft`, check it for new EGM
design specs.

### Owning Guides & Domain References

Route to these owning files without duplicating their rules:

- Repository & frontend rules: `AGENTS.md`, `frontend/AGENTS.md`
- Subsystem operational guides: `docs/agents/storage.md`,
  `docs/agents/background-work.md`, `docs/agents/testing.md`,
  `docs/agents/build.md`, `docs/agents/s3-providers.md`
- Domain, UI, product & security: `GLOSSARY.md`, `DESIGN.md`, `PRODUCT.md`,
  `SECURITY.md`

## Maintaining Contracts After Code Changes

- After modifying **public symbols, flags, schemas, or invariants** (or
  verification commands in a directory):
    1. Update the corresponding directory `EGM.md` contract(s) (and parent
       blueprint `EGM.md` when subsystem boundaries change).
    1. Re-run this skill (`agentsview-elephant`) to re-check affected blueprints,
       cross-cutting invariants, and routing entries (or run `/egm-drift-report`
       or `/egm-bootstrap` with `target_filename="EGM.md"` for broader audits).
- Never add `EGM.md` files under `docs/`.
