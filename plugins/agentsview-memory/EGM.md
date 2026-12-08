# plugins/agentsview-memory

## Overview
Installable native plugin package (`agentsview-memory`, version `0.1.1`) for Claude Code and Codex wiring AgentsView conversation-history recall via the `memory` MCP server profile (`[.mcp.json:mcpServers]` / `[.claude-plugin/plugin.json:mcpServers]` running `agentsview mcp --profile memory` with `AGENTSVIEW_MEMORY_*` env vars), a `SessionStart` lifecycle hook (`[hooks/hooks.json:SessionStart]`), a bounded haiku search subagent (`[agents/agentsview-search-conversations.md:name]`), and a generated search skill (`agentsview skills install`).

## Subdirectories & Boundaries
- `scripts`: [./scripts/EGM.md](./scripts/EGM.md) - Fail-open `session-start.sh` hook wrapper executing `agentsview memory session-start --hook` when `agentsview` is on `PATH`.
- `skills/agentsview-finding-history`: [./skills/agentsview-finding-history/SKILL.md](./skills/agentsview-finding-history/SKILL.md) - Generated recall skill defining single-server `hybrid` `search_content` defaults, `get_messages` verification, explicit failure/fallback rules (never silently falling back from remote to local SQLite), CLI fallback flags, and external secret references.
