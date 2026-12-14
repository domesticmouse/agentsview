# plugins/agentsview-memory

## Overview

Installable native plugin package (`agentsview-memory`, version `0.1.2`) for
Claude Code and Codex wiring AgentsView conversation-history recall via the
`memory` MCP server profile (`[.mcp.json:mcpServers]`,
`[.claude-plugin/plugin.json:mcpServers]`, and
`[.codex-plugin/plugin.json:mcpServers]` running
`agentsview mcp --profile memory` with `AGENTSVIEW_MEMORY_*` env vars), a
`SessionStart` lifecycle hook (`[hooks/hooks.json:hooks]` matching
`startup|resume|clear|compact`), a bounded `haiku` search subagent
(`[agents/agentsview-search-conversations.md:name]`), a generated search skill
(`agentsview skills install`), and `[README.md]` documenting installation
routes, hosted role env vars (`AGENTSVIEW_MEMORY_MODE`, `AGENTSVIEW_MEMORY_PG`,
`AGENTSVIEW_MEMORY_TARGET`, `AGENTSVIEW_MEMORY_SERVER`,
`AGENTSVIEW_MEMORY_SERVER_TOKEN_FILE`, `AGENTSVIEW_DISABLE_AUTO_SYNC`), and
`agentsview doctor memory` diagnostics.

## Subdirectories & Boundaries

- `.claude-plugin`: [./.claude-plugin/plugin.json](./.claude-plugin/plugin.json)
  — Claude Code plugin manifest (`version` `0.1.2`) declaring
  `mcpServers.agentsview` (`agentsview mcp --profile memory`).
- `.codex-plugin`: [./.codex-plugin/plugin.json](./.codex-plugin/plugin.json) —
  Codex plugin manifest (`version` `0.1.2`) specifying `"skills"`
  (`./skills/`), `"mcpServers"` (`./.mcp.json`), and `"interface"` marketplace
  metadata.
- `agents`:
  [./agents/agentsview-search-conversations.md](./agents/agentsview-search-conversations.md)
  — Bounded `haiku` search subagent (`agentsview-search-conversations`)
  querying `search_content` and `get_messages` over a single MCP server.
- `hooks`: [./hooks/hooks.json](./hooks/hooks.json) — `SessionStart` hook
  configuration with `"matcher": "startup|resume|clear|compact"` invoking
  `scripts/session-start.sh`.
- `scripts`: [./scripts/EGM.md](./scripts/EGM.md) — Fail-open `session-start.sh`
  hook wrapper executing `agentsview memory session-start --hook` when
  `agentsview` is on `PATH`.
- `skills/agentsview-finding-history`:
  [./skills/agentsview-finding-history/SKILL.md](./skills/agentsview-finding-history/SKILL.md)
  — Generated recall skill defining single-server `hybrid` `search_content`
  defaults, `get_messages` verification, explicit failure/fallback rules
  (never silently falling back from remote to local SQLite), CLI fallback
  flags, and external secret references.
