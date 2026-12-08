# cmd

## Overview
Executable Go command-line entrypoints for AgentsView, grouping the primary `agentsview` CLI/daemon binary with standalone benchmark gating, synthetic corpus simulation, and E2E test-fixture generation tools.

## Subdirectories & Boundaries
- `agentsview`: [./agentsview/EGM.md](./agentsview/EGM.md) - Main CLI, daemon, HTTP/Caddy/Chrome-host/MCP server, out-of-process `sync-worker` coordinator, file watching/polling, and local, replica, hosted-raw, S3/SSH, vector-embedding, and recall workflows.
- `benchgate`: [./benchgate/EGM.md](./benchgate/EGM.md) - Standalone benchmark regression gate comparing baseline and candidate `go test -bench` outputs using `benchfmt`, `benchmath.AssumeNothing` median summaries, and Mann-Whitney U significance.
- `perfsim`: [./perfsim/EGM.md](./perfsim/EGM.md) - Synthetic workload generator and performance benchmark harness driving `sync.Engine` and `db.DB` over Claude/Codex JSONL or OpenCode v1/v2 SQLite corpora.
- `testfixture`: [./testfixture/EGM.md](./testfixture/EGM.md) - CLI generator creating a fresh synthetic SQLite fixture database at `-out` for E2E and UI tests across usage, XSS content, linked subagents, tool sequences, recent edits, and project reclassification.
