# Antigravity Compatibility and Trace Review Audit

- **Date:** 2026-12-14
- **Scope:** Antigravity (Agy) customization compatibility (`.agents/`, plugins,
  hooks, MCP) and Antigravity trace ingestion/review correctness
  (`internal/parser`, `internal/ingest`, `internal/mcp`, `cmd/agentsview`).

## Summary

AgentsView already has substantial Antigravity support: dual parsers for
`antigravity` (Desktop/IDE) and `antigravity-cli` (CLI and T3 Code ACP), a
project-scoped Antigravity plugin CLI (`agentsview agent antigravity`), and
repo-local rules/skills under `AGENTS.md` and `.agents/skills/`.

This review identified one factual mismatch between the workspace plugin's
assumptions and Antigravity's runtime behavior, four trace-review correctness
gaps (two high impact), and several targeted functionality improvements.

| Priority | Area                 | Finding                                                                                                                                                    |
| :------- | :------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------------------- |
| High     | Customizations / MCP | Antigravity namespaces plugin MCP servers (`agentsview-traces_agentsview`) rather than shadowing global `agentsview`                                       |
| High     | Trace Correctness    | Antigravity tool calls have empty `tool_calls.file_path`, hiding all Agy edits from `get_recent_edits` and file-level signals                              |
| High     | Trace Correctness    | Brain transcript parser reads only `transcript.jsonl`, ignoring `truncated_fields` and `transcript_full.jsonl`                                             |
| Medium   | Trace Correctness    | Prompt envelope stripping (`<USER_REQUEST>`, `<ADDITIONAL_METADATA>`, `<USER_SETTINGS_CHANGE>`) runs only on `antigravity-cli`, not `antigravity`          |
| Medium   | Trace Correctness    | Newer Agy tools (`swarm`, `run_workflow`, `read_file`, `edit_file`, `write_file`, `run_command`, `call_mcp_tool`, etc.) lack taxonomy or detail formatting |
| Low      | Functionality        | `ParsedToolCall.SubagentSessionID` is not populated on `invoke_subagent`/`swarm` calls; MCP `agent` hints omit `antigravity-cli`                           |

______________________________________________________________________

## 1. Agy Customizations and Plugin Compatibility

### 1.1 Plugin MCP Server Namespacing vs. Assumed Shadowing

- **Files:**
    - [.agents/plugins/agentsview-traces/mcp_config.json](../../.agents/plugins/agentsview-traces/mcp_config.json)
    - [internal/antigravityplugin/plugin.go](../../internal/antigravityplugin/plugin.go)
    - [cmd/agentsview/agent_antigravity.go](../../cmd/agentsview/agent_antigravity.go)
    - [docs/mcp.md](../mcp.md)
    - [docs/designs/antigravity-project-plugin.md](./antigravity-project-plugin.md)
- **Finding:** The project plugin design assumes that registering `"agentsview"`
  in `<project>/.agents/plugins/agentsview-traces/mcp_config.json` shadows a
  global `"agentsview"` (`--profile memory`) server in
  `~/.gemini/config/mcp_config.json` so a single stdio process exposes all ~24
  tools. At Antigravity runtime, plugin MCP servers are **namespaced** as
  `<plugin_name>_<server_name>`. Both `agentsview` (global 5-tool memory
  profile) and `agentsview-traces_agentsview` (workspace 24-tool full profile)
  run concurrently.
- **Impact:**
    - Spawns two `agentsview mcp` stdio processes per workspace and duplicates the
      5 memory tools (`search_content`, `get_messages`,
      `get_compaction_summaries`, `get_memory_status`, `agentsview_skills`).
    - The `memory_env_shadowed` warning in
      [cmd/agentsview/agent_antigravity.go](../../cmd/agentsview/agent_antigravity.go)
      and the Antigravity section of [docs/mcp.md](../mcp.md) inaccurately
      claim shadowing. When `AGENTSVIEW_MEMORY_SERVER` or `AGENTSVIEW_MEMORY_PG`
      is set, the global `agentsview` server continues querying the remote
      target while `agentsview-traces_agentsview` queries the local
      daemon/SQLite archive (split-brain rather than shadowing).
- **Recommendations:**
    - Update `memory_env_shadowed`, [docs/mcp.md](../mcp.md), and
      [docs/designs/antigravity-project-plugin.md](./antigravity-project-plugin.md)
      to document actual `<plugin>_<server>` namespacing and how to avoid
      split-brain or duplicate processes.
    - Consider bundling a concise, progressive-disclosure
      `skills/agentsview-trace-review/SKILL.md` in `agentsview-traces` (zero
      always-on rules-budget cost) that directs Agy to
      `agentsview-traces_agentsview` for trace review (`get_tool_calls`,
      `get_recent_edits`, `get_child_sessions`, `get_session_usage`,
      `get_friction_digest`) instead of the 5-tool global server.
    - Consider adding a `--disabled` flag to
      `agentsview agent antigravity install` that writes `"disabled": true` in
      `plugin.json` for shared repositories where not all teammates have
      `agentsview` installed.

### 1.2 Repository Rules and Skills

- **Rules:** [AGENTS.md](../../AGENTS.md) (13,192 bytes) and
  [frontend/AGENTS.md](../../frontend/AGENTS.md) (1,897 bytes) are well under
  Antigravity's 24,000-byte per-file rule cap and 20,000-token aggregate rules
  budget.
- **Skills:** `.agents/skills/` (`agentsview-elephant`,
  `localization-paraglide`, `testing-without-tautologies`,
  `sync-harness-icons`) have valid YAML frontmatter and follow progressive
  disclosure. `disable-model-invocation: true` in
  [sync-harness-icons/SKILL.md](../../.agents/skills/sync-harness-icons/SKILL.md)
  is honored by Antigravity.

### 1.3 `plugins/agentsview-memory/` (Future Agy Port Notes)

[plugins/agentsview-memory](../../plugins/agentsview-memory/EGM.md)
intentionally targets Claude Code and Codex today. If native Antigravity support
is added later, four incompatibilities must be addressed:

1. **Manifest layout:** Native Agy plugins require root `plugin.json`,
   `mcp_config.json`, and root `hooks.json` (not `.claude-plugin/plugin.json`,
   `.mcp.json`, or `hooks/hooks.json`).
1. **Hook schema:**
   [plugins/agentsview-memory/hooks/hooks.json](../../plugins/agentsview-memory/hooks/hooks.json)
   uses Claude's
   `{"hooks": {"SessionStart": [{"matcher": ..., "hooks": [...]}]}}` wrapper.
   Agy expects named top-level hooks with a flat `SessionStart` handler array
   (`{"agentsview-memory": {"SessionStart": [{"type": "command", "command": "..."}]}}`).
1. **Hook I/O contract:**
   [cmd/agentsview/memory.go](../../cmd/agentsview/memory.go)
   (`runSessionStartHook`) reads snake_case JSON (`session_id`,
   `transcript_path`) and writes plain text to stdout. Agy sends camelCase
   protojson (`conversationId`, `transcriptPath`, `workspacePaths`,
   `artifactDirectoryPath`) and strictly parses stdout as protojson (`{}` or
   `{"injectSteps": [{"systemMessage": {"systemMessage": "..."}}]}`).
1. **Subagent format:**
   [agents/agentsview-search-conversations.md](../../plugins/agentsview-memory/agents/agentsview-search-conversations.md)
   uses Claude-specific `model: haiku` and `mcp__...` tool names.

______________________________________________________________________

## 2. Correctness Bugs for Reviewing Agy Traces

### 2.1 High: Antigravity Tool Calls Have Empty `tool_calls.file_path`

- **Files:**
    - [internal/ingest/convert.go](../../internal/ingest/convert.go)
      (`ConvertToolCallsContext`)
    - [internal/parser/content.go](../../internal/parser/content.go)
      (`resolveFilePath`, `ResolveFilePathFromJSON`)
    - [internal/db/recentedits.go](../../internal/db/recentedits.go)
      (`BuildRecentEditsQuery`)
    - [internal/ingest/signals.go](../../internal/ingest/signals.go),
      [internal/ingest/friction.go](../../internal/ingest/friction.go),
      [internal/db/archive_content.go](../../internal/db/archive_content.go)
- **Root cause:** None of `antigravity.go`, `antigravity_cli.go`, or
  `antigravity_brain_transcript.go` sets `ParsedToolCall.FilePath`.
  `ConvertToolCallsContext` therefore falls back to
  `parser.ResolveFilePathFromJSON(call.InputJSON)`, which only checks
  lowercase `file_path`, `path`, `filePath`, and `file`. Antigravity tool
  calls instead use:
    - `Path` (`read_file`, `edit_file`, `write_file`)
    - `TargetFile` (`write_to_file`, `replace_file_content`,
      `multi_replace_file_content`)
    - `AbsolutePath` and `AbsolutePathURI` (`view_file`) These exact keys are
      already handled in
      [internal/sync/engine_repository_touches.go](../../internal/sync/engine_repository_touches.go)
      for repository touches, but not in `tool_calls.file_path` extraction.
- **Impact:** `tool_calls.file_path` is `NULL` for Antigravity edits, writes,
  and reads. Consequently:
    - `get_recent_edits` (MCP, `/api/v1/recent-edits`, UI) returns **zero**
      Antigravity edits
      (`WHERE tc.category IN ('Edit','Write') AND tc.file_path IS NOT NULL AND tc.file_path <> ''`).
    - File-level quality signals, friction patterns, and redacted tool-use
      rendering lose file attribution for Antigravity sessions.
- **Fix:** Populate `ParsedToolCall.FilePath` in the Antigravity parsers (or
  extend `resolveFilePath` to also check `Path`, `TargetFile`, `AbsolutePath`,
  and `file://`-stripped `AbsolutePathURI`) and bump the parser data version
  so existing Antigravity sessions reparse in place.

### 2.2 High: `transcript_full.jsonl` and `truncated_fields` Are Not Read

- **Files:**
  [internal/parser/antigravity_brain_transcript.go](../../internal/parser/antigravity_brain_transcript.go)
  (`readAntigravityBrainTranscript`, `fillAntigravityDBStepsFromBrain`)
- **Root cause:** Antigravity writes compact
  `brain/<uuid>/.system_generated/logs/transcript.jsonl` (truncating large
  fields and marking them with `truncated_fields`) alongside untruncated
  `transcript_full.jsonl`. AgentsView only opens `transcript.jsonl`.
- **Impact:** When `fillAntigravityDBStepsFromBrain` backfills cleared SQLite
  steps—or when parsing brain-only sessions—large tool outputs, thinking
  blocks, and tool arguments remain truncated even when full payloads are
  available in `transcript_full.jsonl`.
- **Fix:** When a `transcript.jsonl` entry carries `truncated_fields` (or when
  `transcript_full.jsonl` exists within the size cap), resolve the
  corresponding `step_index` from `transcript_full.jsonl`.

### 2.3 Medium: Prompt Envelope Stripping Only Runs on `antigravity-cli`

- **Files:**
  [internal/parser/antigravity_cli.go](../../internal/parser/antigravity_cli.go)
  (`extractAntigravityCLIUserRequest`),
  [internal/parser/antigravity.go](../../internal/parser/antigravity.go),
  [internal/parser/antigravity_brain_transcript.go](../../internal/parser/antigravity_brain_transcript.go)
- **Root cause:** Antigravity Desktop (`~/.gemini/antigravity`) wraps user
  prompts in the same
  `<USER_REQUEST>...</USER_REQUEST><ADDITIONAL_METADATA>...</ADDITIONAL_METADATA><USER_SETTINGS_CHANGE>...</USER_SETTINGS_CHANGE>`
  envelope as `antigravity-cli`, but `extractAntigravityCLIUserRequest` is
  only invoked in `antigravity_cli.go`.
- **Impact:** Desktop brain transcripts and DB messages carrying this envelope
  keep raw XML metadata tags in `content` and `first_message`.
- **Fix:** Share the envelope-stripping pass across both `antigravity` and
  `antigravity-cli` parsers (and bump data version for in-place reparse).

### 2.4 Medium: Missing Tool Taxonomy and Detail Formatting for Newer Agy Tools

- **Files:** [internal/parser/taxonomy.go](../../internal/parser/taxonomy.go)
  (`NormalizeToolCategory`),
  [internal/parser/antigravity_cli.go](../../internal/parser/antigravity_cli.go)
  (`agyToolDetail`)
- **Gaps:**
    - `taxonomy.go` leaves `swarm` and `run_workflow` in `"Other"` instead of
      `"Task"`, and leaves `list_resources`, `read_resource`, `update_focus`,
      `update_steps`, `search_marketplace`, and `list_plugin_accounts` in
      `"Other"` instead of `"Read"` / `"Tool"`.
    - `agyToolDetail` does not format `read_file`, `edit_file`, `write_file`
      (`Path`), `run_command` (`CommandLine` / `toolSummary`), `swarm`
      (`action`, `name`), `run_workflow` (`Description` / `ScriptPath`),
      `call_mcp_tool` (`ServerName`, `ToolName`), `update_focus` (`focus`), or
      `invoke_subagent`'s `Role`.

______________________________________________________________________

## 3. Additional Functionality Suggestions

1. **Populate `ParsedToolCall.SubagentSessionID` on `invoke_subagent` and
   `swarm` calls:** Child sessions are already linked to parents via
   `conversation_summaries.parent_conversation_id` (so `get_child_sessions`
   works), but linking the parent's `invoke_subagent` tool call directly to
   the child `conversationId` returned in its tool result enables direct
   call-to-subagent jumps in trace views.
1. **Clarify `antigravity` vs. `antigravity-cli` in MCP schemas:**
   [internal/mcp/tools.go](../../internal/mcp/tools.go) documents `agent` with
   `(e.g. claude, codex, gemini, antigravity)`. Passing `agent: "antigravity"`
   silently excludes `antigravity-cli` (standalone CLI and T3 Code ACP)
   sessions. Documenting `antigravity,antigravity-cli` in the schema
   description or `agentsview_skills` prevents agents reviewing traces from
   missing CLI/ACP sessions.
