# Research: Antigravity `invoke_subagent`, `swarm`, and Newer Tool Payloads

- **Ticket:**
  [domesticmouse/agentsview#3](https://github.com/domesticmouse/agentsview/issues/3)
- **Parent Map:**
  [domesticmouse/agentsview#1](https://github.com/domesticmouse/agentsview/issues/1)
- **Unblocks:** #6 (file_path extraction, prompt envelope stripping, tool
  taxonomy), #7 (`SubagentSessionID` linking, MCP `antigravity` agent hints)
- **Primary Sources Checked:**
    - AgentsView codebase (`internal/parser/`, `internal/ingest/`,
      `internal/sync/`, `internal/db/`, `internal/server/`, `internal/mcp/`,
      `internal/skills/`, `frontend/src/`)
    - `docs/internal/session-format-sources.md` (Antigravity IDE and CLI
      provenance)
    - Local producer schema observations across 1,409 Antigravity brain
      transcripts (1,299 `antigravity` Desktop + 110 `antigravity-cli`), 200
      recent `conversations/*.db` SQLite databases, both
      `conversation_summaries.db` stores, and the live Antigravity runtime tool
      declarations. All examples below are strictly synthetic/redacted.

______________________________________________________________________

## 1. `invoke_subagent` and `swarm` Payloads & `SubagentSessionID` Consumption

### 1.1 `invoke_subagent` Input & Output Schema

Observed across 718 calls (670 `antigravity` Desktop, 48 `antigravity-cli`):

- **Input JSON keys:**

    - Standard single-subagent form (717/718):
        - `TypeName` (required string, e.g. `"self"`, `"research"`, `"browser"`)
        - `Role` (required string, 2–5 word job-title role)
        - `Prompt` (required string)
        - `Model` (optional string enum: `"inherit"`, `"flash_lite"`, `"flash"`,
          `"pro"`)
        - `Workspace` (optional string enum: `"inherit"`, `"branch"`, `"share"`)
    - Legacy plural form (1/718, `antigravity-cli`): `Subagents` array plus
      optional `toolAction`, `toolSummary`.

- **Output payload shape (identical in both `transcript.jsonl` `GENERIC` steps
  and SQLite `steps.step_payload` `generic.result.result` after stripping
  leading `Created At:` / `Completed At:` lines):**

    - **Not pure JSON.** The producer wraps a protojson object in a fixed prefix
      line and a trailing guidance sentence:

    ```text
    Created the following subagent:
    {
      "conversationId": "11111111-2222-4333-8444-555555555555",
      "logAbsoluteUri": "file:///path/to/brain/11111111-2222-4333-8444-555555555555/.system_generated/logs/transcript.jsonl",
      "workspaceUris": [
        "file:///path/to/workspace"
      ]
    }
    The subagent will send you a message when it has completed its task or requires guidance. There is no need to poll for its response.
    ```

    - Legacy plural form (1/718): uses `"Created the following subagents:"`
      followed by one or more JSON objects and
      `"The subagents will send you a message when they have completed their task or requires guidance. There is no need to poll for their responses."`.
    - **Parsing detail:** Protojson intermittently emits two spaces after `:`
      (e.g. `"conversationId":  "..."`), and trailing prose follows the closing
      `}`. Naive `json.Unmarshal` on the full tool output fails on 100% of
      observed calls. Extraction should check the
      `"Created the following subagent"` prefix (or scan for the embedded JSON
      object starting at `{`), decode the JSON value with `jsontext.NewDecoder`
      / `json.UnmarshalRead` (or `gjson`), and validate `conversationId` via
      `canonicalAgyCascadeID`.

### 1.2 `swarm` Input & Output Schema

- **Input JSON keys (verified from Antigravity runtime tool declaration):**

    - `action` (required enum: `"status"`, `"models"`, `"add"`, `"model"`,
      `"kill"`, `"title"`)
    - `name` (string: roster name or base name for `add`/`model`/`kill`; expands
      to `<name>-1`..`<name>-<k>` when `n` or `tasks` is set)
    - `brief` (string: assignment posted to the board for `add`)
    - `model` (optional string for `add`/`model`)
    - `fork` (optional string: existing member roster name or `"coordinator"`)
    - `workspace` (optional enum: `"inherit"`, `"share"`, `"branch"`)
    - `n` (optional integer: number of homogeneous copies
      `<name>-1`..`<name>-<n>`)
    - `tasks` (optional string array: per-worker targets
      `<name>-1`..`<name>-<len(tasks)>`)
    - `title` (string for `title`), `all` (boolean for `models`)

- **Output payload shape:** **0 `swarm` tool calls** were present across all
  1,409 local `transcript.jsonl` files and 200 recent `conversations/*.db`
  files. Per `AGENTS.md` ("parse what the producer writes"), the exact `swarm`
  `add` tool-result format remains **unverified against recorded producer
  data** and should not have a speculative result-output parser added until a
  real recorded `swarm` `add` output is observed.

### 1.3 Desktop `conversation_summaries.db` Confirmation

`docs/internal/session-format-sources.md` (lines 6075–6076) previously marked
`parent_conversation_id` and `workspace_uris` on Antigravity Desktop as
unconfirmed. Direct read-only schema inspection of
`~/.gemini/antigravity/conversation_summaries.db` confirms both are populated on
Desktop:

- `parent_conversation_id`: populated on 718 / 1,401 rows, with `nesting_depth`
  values `0` (683), `1` (246), `2` (461), `3` (11).
- `workspace_uris`: populated on 1,392 / 1,401 rows.
- `antigravity_provider.go:165-166` already reads `summaries.parent(src.ID)` and
  sets `sess.ParentSessionID = antigravityIDPrefix + parent` (`RelSubagent`).

### 1.4 How `ParsedToolCall.SubagentSessionID` Is Stored and Consumed

| Layer                | File & Lines                                                                                                                                                                | Behavior                                                                                                                                                                                                                                                                                                                                                             |
| :------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Parser               | `internal/parser/types.go:1792, 1874`                                                                                                                                       | `ParsedToolCall.SubagentSessionID` (single string) and `ParsedToolResultEvent.SubagentSessionID` (per-event string).                                                                                                                                                                                                                                                 |
| Ingest               | `internal/ingest/convert.go:256, 277`                                                                                                                                       | Copies both fields verbatim to `db.ToolCall` and `db.ToolResultEvent`.                                                                                                                                                                                                                                                                                               |
| DB storage & linking | `internal/db/db.go:3067-3068`, `internal/db/sessions.go:2321-2385`                                                                                                          | Stored in `tool_calls.subagent_session_id TEXT` (partial index `idx_tool_calls_subagent`) and `tool_result_events.subagent_session_id TEXT`. `LinkSubagentSessions` joins `tc.subagent_session_id = s.id` using **only** `tool_calls.subagent_session_id` (not `tool_result_events`). Self-referential edges (`tc.session_id = tc.subagent_session_id`) are ignored. |
| DB timing            | `internal/db/timing_activity.go:47`                                                                                                                                         | Checks `call.SubagentSessionID != nil` for subagent turn timing attribution.                                                                                                                                                                                                                                                                                         |
| Server               | `internal/server/export_markdown.go:122, 349, 385, 396`; `internal/server/huma_routes_sessions.go:724, 772`                                                                 | Anchors child transcripts inline beneath the spawning tool call in Markdown exports; surfaces `subagent_session_id` in usage breakdown responses.                                                                                                                                                                                                                    |
| MCP                  | `internal/mcp/history.go:63, 74, 258, 315, 332`                                                                                                                             | Returns `subagent_session_id` on `get_tool_calls` calls and `result_events`.                                                                                                                                                                                                                                                                                         |
| Frontend             | `frontend/src/lib/components/content/ToolBlock.svelte:152`, `SessionVitals.svelte:121, 716-752`, `CallGroup.svelte:64`, `CallRow.svelte:39`, `messages.svelte.ts:1057-1061` | Renders inline expandable subagent jump when `isTask` (`Category == "Task"`) and `toolCall.subagent_session_id` is non-empty.                                                                                                                                                                                                                                        |

**Key constraints for ticket #7:**

1. **Prefix parity is mandatory:** `tool_calls.subagent_session_id` must match
   `sessions.id`, so `antigravity` Desktop must stamp `"antigravity:" + uuid`
   and `antigravity-cli` must stamp `"antigravity-cli:" + uuid`. Because
   `loadAntigravityStepsWithRawCount` (`antigravity.go`) and
   `renderAntigravityBrainTranscriptSteps` (`antigravity_brain_transcript.go`)
   are shared across both providers, linking should run as a shared helper
   parameterized by `idPrefix` (guarding `uuid != sessionRawID`) after tool
   results are collected.
1. **Multi-worker cardinality limit:** `tool_calls.subagent_session_id` is a
   single `TEXT` column, so a single multi-worker spawn call (`swarm` with
   `n`/`tasks` or plural `invoke_subagent`) can only link one ID in
   `tool_calls.subagent_session_id` (while
   `conversation_summaries.parent_conversation_id` still links every child
   session to the parent for `get_child_sessions`).

______________________________________________________________________

## 2. File-Path Argument Keys vs. `content.go` and `engine_repository_touches.go`

### 2.1 Observed Antigravity Path Argument Keys

| Tool Name                    | Observed Calls (`agy` / `cli`) | Path / Directory Argument Keys                          |
| :--------------------------- | :----------------------------- | :------------------------------------------------------ |
| `read_file`                  | 26,103 / 2,375                 | `Path`                                                  |
| `edit_file`                  | 4,388 / 638                    | `Path`                                                  |
| `write_file`                 | 2,626 / 357                    | `Path`                                                  |
| `view_file`                  | 207 / 341                      | `AbsolutePath` (and `AbsolutePathURI` per provenance)   |
| `write_to_file`              | 0 / 22                         | `TargetFile`                                            |
| `replace_file_content`       | 0 / 1                          | `TargetFile`                                            |
| `multi_replace_file_content` | (provenance)                   | `TargetFile`                                            |
| `list_dir`                   | 0 / 1                          | `DirectoryPath` (and `DirectoryPathURI` per provenance) |
| `grep_search`                | 0 / 1                          | `SearchPath` (and `SearchPathURI` per provenance)       |
| `run_workflow`               | 15 / 0                         | `ScriptPath` (5), `Cwd` (5)                             |
| `run_command`                | 18,350 / 1,111                 | `Cwd` (262)                                             |

### 2.2 Gaps in Current Codebase

1. **`internal/parser/content.go` (`resolveFilePath` lines 522–533,
   `ResolveFilePathFromJSON` lines 538–543):**
    - Only checks lowercase `file_path`, `path`, `filePath`, `file`.
    - `internal/ingest/convert.go:243-246` falls back to
      `parser.ResolveFilePathFromJSON(call.InputJSON)` when
      `ParsedToolCall.FilePath == ""`.
    - None of `antigravity.go`, `antigravity_cli.go`, or
      `antigravity_brain_transcript.go` sets `ParsedToolCall.FilePath`.
    - **Impact:** `tool_calls.file_path` is `NULL` for 100% of Antigravity
      `Edit`, `Write`, and `Read` calls, so `get_recent_edits`
      (`internal/db/recentedits.go`) returns zero Antigravity edits.
1. **`internal/parser/content.go` (`reduceToolInputToPaths` lines 757–780):**
    - Only preserves `file_path`, `path`, `notebook_path`, `dir_path` during
      redacted rendering (Antigravity's `ToolUseRenderingCandidates` branch at
      lines 646–648 currently collapses redacted headers to
      `formatToolHeader(category, name)` without path).
1. **`internal/sync/engine_repository_touches.go` vs.
   `internal/db/repository_touches.go`:**
    - `structuredTouchPath` (`engine_repository_touches.go:201-226`) already
      extracts `notebook_path`, `Path`, `TargetFile`, `AbsolutePath`,
      `DirectoryPath`, `SearchPath`, plus `parser.FileURIPath`-decoded
      `AbsolutePathURI`, `DirectoryPathURI`, `SearchPathURI` (and
      `repositoryTouchTargets:175` checks `Cwd`).
    - **Newly surfaced gap:** `db.IsRepositoryTouchAgent`
      (`internal/db/repository_touches.go:17-24`) returns `true` for
      `AgentClaude`, `AgentCodex`, and `AgentAntigravityCLI`, but returns
      **`false`** for `AgentAntigravity` (Desktop), even though Desktop emits
      the identical structured path keys.

______________________________________________________________________

## 3. Newer Antigravity Tool Names & Prompt Envelope Tags

### 3.1 Tool Taxonomy & Detail Formatting Gaps

Comparing all 32 tool names observed across the 1,409 transcripts (plus declared
`swarm` and `list_plugin_accounts`) against `internal/parser/taxonomy.go` and
`internal/parser/antigravity_cli.go:1952-2022` (`agyToolDetail`):

| Tool Name              | Observed (`agy` / `cli`) | Current `NormalizeToolCategory` | Suggested Category     | Primary Detail Key(s) for `agyToolDetail`                            |
| :--------------------- | :----------------------- | :------------------------------ | :--------------------- | :------------------------------------------------------------------- |
| `swarm`                | declared                 | `"Other"`                       | `"Task"`               | `action`, `name`                                                     |
| `run_workflow`         | 15 / 0                   | `"Other"`                       | `"Task"`               | `Description`, `ScriptPath`                                          |
| `enter_plan_mode`      | 290 / 0                  | `"Other"`                       | `"Tool"`               | `reason`                                                             |
| `exit_plan_mode`       | 1,163 / 0                | `"Other"`                       | `"Tool"`               | (none / tool name)                                                   |
| `finish`               | 80 / 0                   | `"Other"`                       | `"Tool"`               | (none / tool name)                                                   |
| `update_focus`         | 1,976 / 0                | `"Other"`                       | `"Tool"`               | `focus`                                                              |
| `update_steps`         | 1,751 / 0                | `"Other"`                       | `"Tool"`               | (none / step count)                                                  |
| `list_resources`       | 2 / 0                    | `"Other"`                       | `"Read"`               | `ServerName`                                                         |
| `read_resource`        | 8 / 0                    | `"Other"`                       | `"Read"`               | `Uri`, `ServerName`                                                  |
| `search_marketplace`   | 14 / 0                   | `"Other"`                       | `"Tool"`               | `queries`                                                            |
| `list_plugin_accounts` | declared                 | `"Other"`                       | `"Tool"`               | (none / tool name)                                                   |
| `lookup_skill`         | 2 / 0                    | `"Other"`                       | `"Read"` (or `"Tool"`) | `skill_name`                                                         |
| `webview_browser`      | 126 / 0                  | `"Other"`                       | `"Tool"`               | `intention`                                                          |
| `list_dir`             | 0 / 1                    | `"Other"`                       | `"Read"`               | `DirectoryPath` / `DirectoryPathURI`                                 |
| `read_file`            | 26,103 / 2,375           | `"Read"` (via Gemini)           | `"Read"`               | `Path` (missing in `agyToolDetail`)                                  |
| `edit_file`            | 4,388 / 638              | `"Edit"` (via Gemini)           | `"Edit"`               | `Path` (missing in `agyToolDetail`)                                  |
| `write_file`           | 2,626 / 357              | `"Write"` (via Gemini)          | `"Write"`              | `Path` (missing in `agyToolDetail`)                                  |
| `run_command`          | 18,350 / 1,111           | `"Bash"` (via Gemini)           | `"Bash"`               | `toolSummary`, `CommandLine` (missing in `agyToolDetail`)            |
| `call_mcp_tool`        | 631 / 105                | `"Tool"` (via Warp)             | `"Tool"`               | `ServerName`, `ToolName` (missing in `agyToolDetail`)                |
| `grep_search`          | 0 / 1                    | `"Grep"` (via Gemini)           | `"Grep"`               | `Query` (missing in `agyToolDetail`)                                 |
| `invoke_subagent`      | 670 / 48                 | `"Task"`                        | `"Task"`               | Currently checks `name`, `TypeName`; should prefer or include `Role` |

Note: `read_file`/`edit_file`/`write_file` in `agyToolDetail` also need to fall
back to `file_path`/`path` only if needed, while Antigravity itself always emits
`Path`.

### 3.2 Prompt Envelope Tags (`antigravity` Desktop vs. `antigravity-cli`)

- **Where the envelope appears:**

    - In `brain/<uuid>/.system_generated/logs/transcript.jsonl` (and
      `transcript_full.jsonl`), **100%** of `USER_EXPLICIT` steps in both
      `antigravity` Desktop (2,337/2,337) and `antigravity-cli` (210/210)
      contain `<USER_REQUEST>...</USER_REQUEST>` +
      `<ADDITIONAL_METADATA>...</ADDITIONAL_METADATA>`, with optional
      `<USER_SETTINGS_CHANGE>...</USER_SETTINGS_CHANGE>` (535 Desktop
      occurrences) and nested `<SKILL>...</SKILL>` (345 Desktop occurrences)
      inside `<ADDITIONAL_METADATA>`.
    - In SQLite `conversations/<uuid>.db` (`USER_INPUT` step_type 14), **0 / 100**
      recent Desktop DBs and **0 / 100** recent CLI DBs contained
      `<USER_REQUEST>` — the SQLite protobuf stores structured `items` without
      the XML envelope.
    - Because `antigravity.go` and `antigravity_brain_transcript.go` never call
      `extractAntigravityCLIUserRequest`, brain-only Desktop sessions and
      Desktop fallback sessions retain raw XML envelope tags in `content` and
      `first_message`.

- **Regex match rate and Desktop edge case:**

    - `antigravityCLIUserRequestRegex`
      (`internal/parser/antigravity_cli.go:1028-1030`):
        ```go
        `(?s)^<USER_REQUEST>(.*)</USER_REQUEST>\s*<ADDITIONAL_METADATA>.*?</ADDITIONAL_METADATA>\s*(?:<USER_SETTINGS_CHANGE>.*?</USER_SETTINGS_CHANGE>\s*)?$`
        ```
    - Matches **210 / 210 (100%)** of `antigravity-cli` `USER_EXPLICIT` steps and
      **2,326 / 2,337 (99.5%)** of `antigravity` Desktop `USER_EXPLICIT` steps.
    - **11 Desktop misses (0.5%):** Inline file/artifact review comment turns
      where Antigravity Desktop prepends plain text before `<USER_REQUEST>`
      (e.g.
      `"The user has left some comments on their files.\n\nPlease respond..."`
      or `"Comments on artifact URI: file://..."`) while still appending
      `<USER_REQUEST>...</USER_REQUEST><ADDITIONAL_METADATA>...</ADDITIONAL_METADATA>`
      at the end. Because the regex anchors with `^<USER_REQUEST>`, those 11
      turns miss stripping and retain the raw `<ADDITIONAL_METADATA>` tail.

______________________________________________________________________

## 4. Current MCP `agent` Parameter Handling & Schema Descriptions

### 4.1 Per-Tool `agent` Filter Behavior

| MCP Tool              | Definition Location           | Current `jsonschema` Description                               | Backend CSV Support (`antigravity,antigravity-cli`)                                                                       |
| :-------------------- | :---------------------------- | :------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------ |
| `list_sessions`       | `internal/mcp/tools.go:383`   | `"Filter by agent (e.g. claude, codex, gemini, antigravity)."` | **Yes** (`internal/db/query_dialect.go:968-970`, `splitCSV`)                                                              |
| `search_content`      | `internal/mcp/tools.go:1111`  | `"Restrict to one agent."`                                     | **Yes** in SQL (`internal/db/search_content.go:258-261` → `BuildSessionBaseFilterSQL`), despite schema saying "one agent" |
| `get_usage_summary`   | `internal/mcp/tools.go:1511`  | `"Filter by agent."`                                           | **Yes** (`internal/db/usage_filter_sql.go:25`, `CSVFilterValues`)                                                         |
| `compare_usage`       | `internal/mcp/reports.go:193` | `"Filter both sides by agent."`                                | **Yes** (`internal/db/usage.go:1192`, `CSVFilterValues`)                                                                  |
| `get_tool_usage`      | `internal/mcp/reports.go:29`  | `"Filter by agent."`                                           | **Yes** (`internal/db/analytics_where.go:21`, `CSVFilterValues`)                                                          |
| `get_quality_signals` | `internal/mcp/reports.go:29`  | `"Filter by agent."`                                           | **Yes** (`internal/db/analytics_where.go:21`, `CSVFilterValues`)                                                          |
| `get_term_trends`     | `internal/mcp/reports.go:29`  | `"Filter by agent."`                                           | **Yes** (`internal/db/analytics_where.go:21`, `CSVFilterValues`)                                                          |
| `get_activity_report` | `internal/mcp/reports.go:122` | `"Filter by agent."`                                           | **Yes** (`internal/db/activityreport.go` → `BuildAnalyticsWhere`, `CSVFilterValues`)                                      |
| `query_recall`        | `internal/mcp/tools.go:298`   | `"Filter by agent."`                                           | **No — exact match only** (`internal/db/recall.go:1552-1555`: `agent = ?`)                                                |
| `list_recall`         | `internal/mcp/tools.go:339`   | *(no `jsonschema` tag)*                                        | **No — exact match only** (`internal/db/recall.go:1552-1555`: `agent = ?`)                                                |

### 4.2 `agentsview_skills`

`internal/mcp/skills.go` serves the bundled `agentsview-finding-history`
Markdown guide rendered from
`internal/skills/templates/finding-history.md.tmpl`. It currently contains no
guidance distinguishing `antigravity` (Desktop/IDE) from `antigravity-cli`
(standalone CLI and T3 Code ACP) or noting that CSV `agent` filters work on
session/content/usage/analytics tools (but not recall tools).
