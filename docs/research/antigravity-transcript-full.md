# Research: Antigravity `transcript_full.jsonl` and `truncated_fields` Format

- **Issue:**
  [domesticmouse/agentsview#2](https://github.com/domesticmouse/agentsview/issues/2)
- **Parent map:**
  [domesticmouse/agentsview#1](https://github.com/domesticmouse/agentsview/issues/1)
- **Blocks:**
  [domesticmouse/agentsview#5](https://github.com/domesticmouse/agentsview/issues/5)
- **Date:** 2026-12-14
- **Evidence class:** `no-public-source` (verified against AgentsView source
  code and statistical/structural inspection of 1,409 local Antigravity brain
  log pairs: 1,299 IDE/Desktop + 110 CLI; all examples below are strictly
  synthetic).

## Summary

Antigravity writes two line-aligned JSONL files in every conversation's brain
log directory (`brain/<uuid>/.system_generated/logs/`): `transcript.jsonl`
(compact) and `transcript_full.jsonl` (untruncated). Across all 1,409 observed
local conversations (109,566 total lines), both files always coexist with
identical line counts and identical `step_index` sequences. `transcript.jsonl`
middle-truncates `content` and `thinking` above ~4 KiB and `tool_calls[].args`
values above ~2 KiB, marking affected lines with `"truncated_fields": [...]` (a
JSON array of field names). Crucially, `transcript.jsonl` also JSON-stringifies
every value inside `tool_calls[].args` (e.g. `"\"/workspace/file.go\""`,
`"5000"`), whereas `transcript_full.jsonl` stores native JSON values and never
carries `truncated_fields`. Observed `transcript_full.jsonl` sizes peak at 4.85
MiB (p50 168–273 KiB, ~2x compact), well below AgentsView's existing 64 MiB cap
(`maxAntigravityBrainTranscriptBytes`). Neither `internal/rawcapture` nor
`internal/rawderive` captures Antigravity files, and
`docs/internal/session-format-sources.md` does not yet mention
`transcript_full.jsonl` or `truncated_fields`.

______________________________________________________________________

## 1. On-Disk Schema: `truncated_fields`, `step_index`, and Encoding Differences

### 1.1 File Coexistence and Line / `step_index` Mapping

Inspected across 1,409 local conversations (1,299 under
`~/.gemini/antigravity/brain/*/.system_generated/logs/` and 110 under
`~/.gemini/antigravity-cli/brain/*/.system_generated/logs/`):

| Metric                                                                 | `antigravity` (IDE/Desktop) |  `antigravity-cli` |
| ---------------------------------------------------------------------- | --------------------------: | -----------------: |
| Conversations with both `transcript.jsonl` and `transcript_full.jsonl` |        1,299 / 1,299 (100%) |   110 / 110 (100%) |
| Conversations with only one file                                       |                           0 |                  0 |
| Backed by `conversations/<uuid>.db`                                    |       1,279 (20 brain-only) | 110 (0 brain-only) |
| Total JSONL lines (`transcript.jsonl` / `transcript_full.jsonl`)       |           100,615 / 100,615 |      8,951 / 8,951 |
| JSON parse errors                                                      |                       0 / 0 |              0 / 0 |
| Line-count mismatches between compact and full                         |                           0 |                  0 |
| `step_index` sequence or set mismatches                                |                           0 |                  0 |
| Files containing duplicate `step_index` values                         |                           2 |                  0 |

Key mapping invariants:

- **1:1 line-order and `step_index` parity:** Line `i` of `transcript.jsonl` and
  line `i` of `transcript_full.jsonl` always represent the exact same step and
  carry the same `step_index`, `source`, `type`, `status`, and `created_at`.
- **Duplicate `step_index` edge case:** In 2 of 1,299 IDE conversations, the
  same `step_index` appears on two distinct lines (with different
  `source`/`type`, e.g., after a conversation rollback/branch in the same
  log). Both `transcript.jsonl` and `transcript_full.jsonl` record the exact
  same duplicated sequence in the same line order. Matching strictly by
  `step_index` in a `map[int]entry` (as `fillAntigravityDBStepsFromBrain`
  currently does in `internal/parser/antigravity_brain_transcript.go:507-510`)
  overwrites the earlier occurrence with the later one; resolving by line
  index (or reading `transcript_full.jsonl` directly) preserves 1:1
  correspondence.

### 1.2 Exact Structure of `truncated_fields` and Truncation Markers

- **JSON type:** Top-level array of strings (`[]string`), present only on lines
  of `transcript.jsonl` where at least one field was truncated.
- **Presence:**
    - `transcript.jsonl`: present on 25,062 / 100,615 lines (1,252 / 1,299 files)
      in `antigravity`, and 2,408 / 8,951 lines (104 / 110 files) in
      `antigravity-cli`.
    - `transcript_full.jsonl`: **never present** (0 / 109,566 lines).
- **Observed values:** Exclusively subsets of three field names (a single line
  may list multiple):
    - `"content"`: 20,945 lines (`antigravity`), 1,940 lines (`antigravity-cli`)
    - `"tool_calls"`: 3,970 lines (`antigravity`), 444 lines (`antigravity-cli`)
    - `"thinking"`: 434 lines (`antigravity`), 42 lines (`antigravity-cli`)
- **Truncated step types observed:** `GENERIC` (tool outputs, ~75% of truncated
  lines), `PLANNER_RESPONSE` (~18%), `SYSTEM_MESSAGE` (~6%), plus smaller
  counts of `CHECKPOINT`, `VIEW_FILE`, `USER_INPUT`, and `RUN_COMMAND`.
- **Middle-truncation mechanics:**
    - **`content` and `thinking`:** Fields exceeding ~4,096 bytes are
      middle-truncated to ~2,048 prefix bytes + `\n<truncated <N> bytes>\n` +
      ~2,048 suffix bytes (max observed truncated length: 4,121 chars; max
      observed full `content` length: 94,074 chars; max observed full `thinking`
      length: 31,507 chars).
    - **`tool_calls[].args`:** Argument values exceeding ~2,048 bytes (serialized)
      are middle-truncated to ~2,070–2,072 chars with
      `\n<truncated <N> bytes>\n` (max observed full serialized arg length:
      109,011 chars).

### 1.3 Non-Truncation Difference: `tool_calls[].args` Value Encoding

A structural diff across all lines revealed a second difference that occurs even
when `truncated_fields` is **absent** (24,777 lines in `antigravity`, 2,590
lines in `antigravity-cli`):

- In **`transcript.jsonl`**, every value inside `tool_calls[].args` is a
  **JSON-encoded string** (`map[string]string`). Across 20,155 sampled
  argument values in 200 conversations (100 IDE + 100 CLI), 100% were JSON
  strings (`"\"/workspace/app.go\""`, `"5000"`, `"true"`, `"[...]"`). When
  truncated, the string contains `<truncated N bytes>` and is no longer valid
  JSON.
- In **`transcript_full.jsonl`**, `tool_calls[].args` values are **native JSON
  types** (`string`, `number`, `boolean`, `array`, `object`), matching the raw
  arguments sent to the tool.

Synthetic example of the same planner step in both files:

```json
// transcript.jsonl (compact)
{
  "step_index": 3,
  "source": "MODEL",
  "type": "PLANNER_RESPONSE",
  "status": "DONE",
  "created_at": "2026-12-14T00:00:01Z",
  "thinking": "<first ~2048 bytes>\n<truncated 5120 bytes>\n<last ~2048 bytes>",
  "tool_calls": [
    {
      "name": "read_file",
      "args": {
        "Path": "\"/workspace/project/src/example.go\"",
        "StartLine": "1"
      }
    }
  ],
  "truncated_fields": ["thinking"]
}
```

```json
// transcript_full.jsonl (full)
{
  "step_index": 3,
  "source": "MODEL",
  "type": "PLANNER_RESPONSE",
  "status": "DONE",
  "created_at": "2026-12-14T00:00:01Z",
  "thinking": "<full untruncated reasoning text>",
  "tool_calls": [
    {
      "name": "read_file",
      "args": {
        "Path": "/workspace/project/src/example.go",
        "StartLine": 1
      }
    }
  ]
}
```

**Why this matters for AgentsView:** `antigravityBrainToolCalls`
(`internal/parser/antigravity_brain_transcript.go:216-233`) stores
`InputJSON: call.Get("args").Raw`. When reading `transcript.jsonl`, `InputJSON`
contains double-quoted string values
(`{"Path":"\"/workspace/project/src/example.go\""}`), so downstream
`gjson.Get(inputJSON, "Path").Str` extracts literal surrounding quotes instead
of a clean path. Reading `transcript_full.jsonl` directly eliminates both field
truncation and double-encoded `tool_calls[].args`.

### 1.4 Additional Top-Level Fields Observed in Both Files

Both `transcript.jsonl` and `transcript_full.jsonl` share the exact same
top-level key set (apart from `truncated_fields`):

- Currently read by `antigravity_brain_transcript.go`: `step_index`, `source`,
  `type`, `status`, `created_at`, `content`, `thinking`, `tool_calls`.
- Present on disk but currently ignored by `antigravity_brain_transcript.go`:
  `model`, `input_tokens`, `cache_read_tokens`, `output_tokens`, `error`,
  `media`, `exit_code`.

______________________________________________________________________

## 2. File Sizes and Current Size / Memory Caps

### 2.1 Observed Size Distribution

| Metric          | `antigravity` `transcript.jsonl` (n=1,299) | `antigravity` `transcript_full.jsonl` (n=1,299) | `antigravity-cli` `transcript.jsonl` (n=110) | `antigravity-cli` `transcript_full.jsonl` (n=110) |
| --------------- | -----------------------------------------: | ----------------------------------------------: | -------------------------------------------: | ------------------------------------------------: |
| Min             |                                      432 B |                                           432 B |                                     2.36 KiB |                                          2.33 KiB |
| Median (p50)    |                                   79.5 KiB |                                       167.8 KiB |                                    117.0 KiB |                                         272.8 KiB |
| p90             |                                  348.7 KiB |                                       715.1 KiB |                                    300.0 KiB |                                         770.5 KiB |
| p95             |                                  511.5 KiB |                                        1.01 MiB |                                    469.1 KiB |                                         928.0 KiB |
| p99             |                                  994.0 KiB |                                        1.93 MiB |                                    830.7 KiB |                                          1.85 MiB |
| Max             |                                   3.42 MiB |                                        4.85 MiB |                                     1.10 MiB |                                          2.05 MiB |
| Mean            |                                  152.3 KiB |                                       316.9 KiB |                                    159.8 KiB |                                         351.7 KiB |
| Files > 1 MiB   |                                         13 |                                              67 |                                            1 |                                                 5 |
| Files > 10 MiB  |                                          0 |                                               0 |                                            0 |                                                 0 |
| Files > 64 MiB  |                                          0 |                                               0 |                                            0 |                                                 0 |
| Max single line |                                   41.7 KiB |                                       137.2 KiB |                                     28.4 KiB |                                         112.2 KiB |

- **Full-to-compact ratio:** p50 = 2.17x (`antigravity`) / 1.91x
  (`antigravity-cli`), p95 = 4.53x / 3.77x, max = 7.26x / 5.71x.
- Even the largest observed `transcript_full.jsonl` (4.85 MiB) is **< 8%** of
  the current 64 MiB cap.

### 2.2 Current Caps and Enforcement in `internal/parser`

- **Byte cap constant:**
  `maxAntigravityBrainTranscriptBytes = maxTrajectorySidecarBytes = 64 << 20`
  (**64 MiB**), defined in
  `internal/parser/antigravity_brain_transcript.go:64` and
  `internal/parser/antigravity_cli.go:32`.
- **`readAntigravityBrainTranscript`
  (`internal/parser/antigravity_brain_transcript.go:157-211`):**
    - Reads the entire file into memory via
      `io.ReadAll(io.LimitReader(f, maxAntigravityBrainTranscriptBytes+1))`.
    - Returns an error (`"antigravity brain transcript %s exceeds %d-byte cap"`)
      if `len(data) > 64 MiB`.
    - Allocates a full `string(data)` copy (peak ~2x file size before GC) and
      splits lines via `strings.SplitSeq`, parsing each line with `gjson.Parse`
      and sorting stably by `stepIndex`.
- **Caller error handling:**
    - `antigravityProvider.parseSession`
      (`internal/parser/antigravity.go:127-137, 185-192`) and
      `antigravityCLIProvider.parseSessionWithStatus`
      (`internal/parser/antigravity_cli.go:140-163, 227-228`): when the SQLite
      `.db` decodes (`dbOK == true`), any `brainErr` (including cap exceeded) is
      silently ignored and DB backfill is skipped. Only when neither `.db` nor a
      covering `.trajectory.json` sidecar yields a transcript does `brainErr`
      fail the parse.
    - `parseAntigravityBrainTranscriptSession`
      (`internal/parser/antigravity_brain_transcript.go:431-441`, standalone
      brain-only IDE sessions): returns the cap error directly.
- **`fillAntigravityDBStepsFromBrain`
  (`internal/parser/antigravity_brain_transcript.go:500-543`):**
    - Enforces **no additional size or memory cap** beyond
      `readAntigravityBrainTranscript`.
    - Builds
      `byStep := make(map[int]antigravityBrainTranscriptEntry, len(entries))` and
      patches only three gap cases via a `switch` on each DB step:
        1. Cleared tool output
           (`len(msg.ToolResults) == 1 && msg.ToolResults[0].ContentLength == 0 && isAntigravityBrainToolOutput(entry)`)
        1. Cleared assistant thinking
           (`msg.Role == RoleAssistant && msg.ThinkingText == "" && entry.thinking != ""`)
        1. Undecoded `SYSTEM` message
           (`!step.decoded && entry.source == "SYSTEM" && entry.content != ""`)
    - Does not backfill `tool_calls` (cleared `tool_calls` are restored from
      SQLite `metadata.tool_call` by `restoreAntigravityClearedToolCalls` in
      `internal/parser/antigravity.go:490-533`).

______________________________________________________________________

## 3. Raw Custody, Watchers, Fingerprinting, and Format Provenance

### 3.1 `internal/rawcapture` and `internal/rawderive`

- Neither `antigravityProvider`
  (`internal/parser/antigravity_provider.go:653-679`) nor
  `antigravityCLIProvider`
  (`internal/parser/antigravity_cli_provider.go:1039-1073`) implements
  `parser.RawCaptureProvider`. Both inherit
  `Capabilities.Source.RawCapture = CapabilityUnsupported` from
  `jsonlFileProviderSourceCapabilities()`
  (`internal/parser/provider_capabilities.go:15-27`).
- Consequently, `internal/rawcapture` and `internal/rawderive` do **not**
  capture, materialize, or derive `transcript.jsonl`, `transcript_full.jsonl`,
  or any other Antigravity files.

### 3.2 Companions, Fingerprints, Watchers, and Event Routing

Currently, every Antigravity discovery, fingerprint, watch, and change-routing
surface knows only `antigravityBrainTranscriptName` (`"transcript.jsonl"`):

- **Companion fingerprints:**
    - `antigravityIDECompanionPaths` (`internal/parser/antigravity.go:50-77`):
      includes `transcript.jsonl` for `.db` sessions; returns `nil` for
      standalone brain-transcript sessions
      (`"has no companions: it is the whole of what that session is parsed from"`).
    - `antigravityCLICompanionPaths`
      (`internal/parser/antigravity_cli.go:1419-1449`): includes
      `transcript.jsonl` for `.db` and `.pb` sessions, not
      `transcript_full.jsonl`.
- **Watch plans (`IncludeGlobs`):**
    - `antigravitySourceSet.WatchPlan`
      (`internal/parser/antigravity_provider.go:331-344`),
      `antigravityCLISourceSet.WatchPlan`
      (`internal/parser/antigravity_cli_provider.go:533-546`), and
      `antigravityCLIContainerWatchRoot`
      (`internal/parser/antigravity_cli_provider.go:588-633`) all watch
      `*/.system_generated/logs` with `IncludeGlobs` containing only
      `"transcript.jsonl"`.
- **Changed-path routing:**
    - `antigravityBrainTranscriptConversation`
      (`internal/parser/antigravity_brain_transcript.go:82-105`), used by
      `antigravity_provider.go:484-487` and
      `antigravity_cli_provider.go:788-792`, matches only
      `filepath.Base(clean) == "transcript.jsonl"`.

### 3.3 `docs/internal/session-format-sources.md`

- Both `## Antigravity IDE (antigravity)`
  (`docs/internal/session-format-sources.md:5932-6114`) and
  `## Antigravity CLI (antigravity-cli)`
  (`docs/internal/session-format-sources.md:6115-6295`) document
  `brain/<uuid>/.system_generated/logs/transcript.jsonl` (evidence class
  `no-public-source`; checked 2026-09-26, 2026-12-01, 2026-12-02) and its role
  in backfilling `CLEARED` SQLite steps (data version 199).
- Neither section mentions `transcript_full.jsonl`, `truncated_fields`, or the
  `tool_calls[].args` string-encoding difference.

______________________________________________________________________

## Implications for Ticket #5 (Design)

1. **Prefer `transcript_full.jsonl` when present and within cap, falling back to
   `transcript.jsonl`:** Because `transcript_full.jsonl` is 100% co-present in
   observed data, ~2x larger (max 4.85 MiB vs 64 MiB cap), and fixes **both**
   field truncation and double-JSON-encoded `tool_calls[].args`, preferring
   `transcript_full.jsonl` directly (with graceful fallback to
   `transcript.jsonl` when missing or over cap) is simpler and cleaner than
   parsing `transcript.jsonl` and selectively patching `truncated_fields`
   lines from `transcript_full.jsonl`.
1. **Streaming vs `io.ReadAll`:** Even at 64 MiB, `io.ReadAll` + `string(data)`
   allocates ~128 MiB per parse; switching `readAntigravityBrainTranscript` to
   streaming line scanning (bounded by `io.LimitReader`) would halve peak
   memory if a large `transcript_full.jsonl` is ever encountered.
1. **Fingerprinting and watcher updates:** Any design that reads
   `transcript_full.jsonl` should include it in `antigravityIDECompanionPaths`
   (for both `.db` and standalone brain sessions),
   `antigravityCLICompanionPaths`, `WatchPlan` `IncludeGlobs`, and
   `SourcesForChangedPath` routing, plus bump the Antigravity parser data
   version and update `docs/internal/session-format-sources.md`.
1. **Duplicate `step_index` handling:** Consider whether
   `fillAntigravityDBStepsFromBrain` needs special handling if duplicate
   `step_index` lines occur alongside SQLite steps.
