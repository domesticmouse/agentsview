# testjsonl

## Overview
Provides synthetic JSONL, JSON, and SQLite fixture builders for Antigravity, ChatGPT, Codex, Kiro, Qoder, Claude, and Gemini session transcripts in tests.

## Interface
- `[antigravity.go:AntigravityTitleSchema]` `[antigravity.go:AntigravitySummary]` `[antigravity.go:WriteAntigravityBrainTranscript]` `[antigravity.go:WriteAntigravitySummaries]` — Synthetic Antigravity transcript and `conversation_summaries.db` writers.
- `[chatgpt.go:ChatGPTImageExport]` `func ChatGPTImageExport() map[string]string` — Returns synthetic ChatGPT export files with image payload fixtures.
- `[codex_image.go:SolidPNGBase64]` `[codex_image.go:CodexImageGenerationCallJSON]` `[codex_image.go:CodexImageGenerationEndJSON]` — Synthetic PNG and Codex image-generation JSONL line builders.
- `[kiro.go:KiroSubAgentExplanation]` `[kiro.go:KiroUserJSON]` `[kiro.go:KiroAssistantJSON]` `[kiro.go:KiroToolCallJSON]` `[kiro.go:KiroToolResultJSON]` `[kiro.go:KiroSubAgentStartJSON]` `[kiro.go:KiroSubAgentCompleteJSON]` — Synthetic Kiro session JSONL record builders.
- `[qoder.go:QoderTitleID]` `[qoder.go:QoderProjectDir]` `[qoder.go:QoderTitleSchema]` `[qoder.go:QoderTitleRoot]` `[qoder.go:IsolateQoderHome]` `[qoder.go:QoderAppDataDir]` `[qoder.go:WriteQoderTranscript]` `[qoder.go:SetQoderTitle]` — Isolated Qoder home/transcript/title-DB fixture helpers.
- `[testjsonl.go:ClaudeUserJSON]` `[testjsonl.go:ClaudeUserWithSessionIDJSON]` `[testjsonl.go:ClaudeMetaUserJSON]` `[testjsonl.go:ClaudeToolResultUserJSON]` `[testjsonl.go:ClaudeAssistantJSON]` `[testjsonl.go:ClaudeQueuedCommandJSON]` `[testjsonl.go:ClaudeSnapshotJSON]` `[testjsonl.go:ClaudeEntryJSON]` — Synthetic Claude JSONL record builders.
- `[testjsonl.go:CodexSessionMetaJSON]` `[testjsonl.go:CodexSessionMetaWithFieldsJSON]` `[testjsonl.go:CodexSubagentSessionMetaJSON]` `[testjsonl.go:CodexSubagentSessionMetaVariantJSON]` `[testjsonl.go:CodexAgentMessageJSON]` `[testjsonl.go:CodexSubagentActivityJSON]` `[testjsonl.go:CodexForkedSessionMetaJSON]` `[testjsonl.go:CodexTurnContextWithIDJSON]` `[testjsonl.go:CodexMsgJSON]` `[testjsonl.go:CodexFunctionCallJSON]` `[testjsonl.go:CodexFunctionCallArgsJSON]` `[testjsonl.go:CodexFunctionCallFieldsJSON]` `[testjsonl.go:CodexFunctionCallWithCallIDJSON]` `[testjsonl.go:CodexCodeModeWaitOutput]` `[testjsonl.go:CodexFunctionCallOutputJSON]` `[testjsonl.go:CodexTurnContextJSON]` `[testjsonl.go:CodexTokenCountJSON]` `[testjsonl.go:CodexTokenCountWithCacheWriteJSON]` — Synthetic Codex JSONL record builders.
- `[testjsonl.go:JoinJSONL]` `[testjsonl.go:SessionBuilder]` `[testjsonl.go:NewSessionBuilder]` `[testjsonl.go:ClaudeAssistantUsage]` — Fluent builder (`AddClaude*`, `AddCodex*`, `AddRaw`, `String`, `StringNoTrailingNewline`) for multi-line JSONL fixtures.
- `[testjsonl.go:GeminiToolCall]` `[testjsonl.go:GeminiThought]` `[testjsonl.go:GeminiMsgOpts]` `[testjsonl.go:GeminiUserMsg]` `[testjsonl.go:GeminiAssistantMsg]` `[testjsonl.go:GeminiSessionJSON]` — Synthetic Gemini session JSON builders.

## Invariants
- `[antigravity.go:WriteAntigravityBrainTranscript]` `[antigravity.go:WriteAntigravitySummaries]` Write transcripts to `<root>/brain/<id>/.system_generated/logs/transcript.jsonl`, default empty `WorkspaceURIs` to `"[]"`, upsert `conversation_summaries` on `conversation_id`, and fail the test via `require.NoError` on I/O or SQLite error.
- `[codex_image.go:SolidPNGBase64]` `[codex_image.go:CodexImageGenerationCallJSON]` `[codex_image.go:CodexImageGenerationEndJSON]` Hardcode `status = "completed"` on Codex image payloads and panic on PNG/JSON encoding errors.
- `[kiro.go:kiroRecord]` `[kiro.go:KiroSubAgentStartJSON]` `[kiro.go:KiroSubAgentCompleteJSON]` Preserve deterministic struct field order, omit empty `id`/`timestamp`, hardcode `parentExecutionId = "exec-1"`, allow `fields` in `KiroSubAgentCompleteJSON` to overwrite base keys via `maps.Copy`, and panic via `mustMarshal` on marshal errors.
- `[qoder.go:IsolateQoderHome]` `[qoder.go:QoderAppDataDir]` `[qoder.go:WriteQoderTranscript]` `[qoder.go:SetQoderTitle]` Resolve symlinks on `t.TempDir()`, map OS app-data roots by `runtime.GOOS`, write Qoder JSONL with a fixed timestamp (`"2026-06-04T09:47:27.966Z"`), upsert `chat_sessions` on `session_id`, and fail via `require.NoError` on error.
- `[testjsonl.go:CodexMsgJSON]` `[testjsonl.go:CodexFunctionCallJSON]` `[testjsonl.go:CodexTurnContextJSON]` `[testjsonl.go:CodexTokenCountJSON]` Use `"input_text"` for `role == "user"` else `"output_text"`, hardcode `call_id = "call_test"` and `payload.cwd = "/tmp"`, and compute `total_tokens = inputTokens + outputTokens`.
- `[testjsonl.go:JoinJSONL]` `[testjsonl.go:SessionBuilder.String]` Join lines with `"\n"` and always append a trailing `"\n"`.
- `[testjsonl.go:GeminiAssistantMsg]` `[testjsonl.go:GeminiSessionJSON]` `[testjsonl.go:mustMarshal]` Hardcode `status = "success"` on tool calls and panic on JSON marshal failure.

## Side Effects
- `[antigravity.go:github.com/mattn/go-sqlite3]` Blank import registers the `sqlite3` `database/sql` driver globally at package init.
- `[antigravity.go:WriteAntigravityBrainTranscript]` `[antigravity.go:WriteAntigravitySummaries]` Create directories (`0o755`), write files (`0o644`), and create/upsert rows in `<root>/conversation_summaries.db`.
- `[qoder.go:IsolateQoderHome]` `[qoder.go:QoderTitleRoot]` `[qoder.go:WriteQoderTranscript]` `[qoder.go:SetQoderTitle]` Create temp/data directories (`0o755`), set `HOME`, `USERPROFILE`, `XDG_CONFIG_HOME`, and `APPDATA` via `t.Setenv`, write `.jsonl` files (`0o644`), and create/upsert rows in SQLite `chat_sessions`.
- `[testjsonl.go:SessionBuilder]` `Add*` methods mutate `b.lines` in place on the receiver.

## Verification
- Run: `go test -tags fts5 ./internal/testjsonl`
