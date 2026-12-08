# scripts/memory-e2e

## Overview
Opt-in end-to-end verification harness (`package main`) that evaluates live AgentsView memory recall behavior in `claude` (Claude Code) and `codex` (Codex CLI) sessions. For each selected client, it provisions an isolated synthetic git repository, records a two-turn live source session, locates and syncs the resulting transcript into an isolated `agentsview` archive, launches `agentsview serve` on loopback, executes multi-run behavioral test cases, parses JSONL event traces, grades tool usage and session citations, and writes `aggregate-result.json`.

## Interface
- `[main.go:main]`, `[main.go:run]` CLI entrypoint and orchestrator with flags parsed in `[main.go:parseConfig]`:
  - `--live` (`bool`, default `false`): required opt-in flag to run authenticated live sessions.
  - `--client` (`string`, default `"all"`): `"claude"`, `"codex"`, or `"all"`.
  - `--runs` (`int`, default `3`): attempts per behavioral case.
  - `--case` (`string`, default `""`): optional filter for `"explicit-decision"`, `"implicit-failure"`, `"later-correction"`, or `"current-context"`.
  - `--output` (`string`, default `""`): artifact directory (defaults to `<repo>/.test-data-memory-e2e-<UTC YYYYMMDDTHHMMSSZ>`).
  - `--agentsview-bin` (`string`, default `""`): prebuilt `agentsview` binary path (otherwise built from `./cmd/agentsview`).
  - `--claude-model` (`string`, default `"claude-sonnet-5"`), `--codex-model` (`string`, default `"gpt-5.6-luna"`), `--effort` (`string`, default `"medium"`), `--timeout` (`duration`, default `5m`).
- `[main.go:clientName]`, `[main.go:config]`, `[main.go:behaviorCase]`, `[main.go:parsedTrace]`, `[main.go:runResult]`, `[main.go:clientResult]`, `[main.go:verificationReport]`, `[main.go:fixtureServer]` Core runner, trace, grading, and server structs.
- `[main.go:sourceRangePattern]`, `[main.go:phraseSeparatorPattern]`, `[main.go:sourceFirstOrdinal]`, `[main.go:sourceLastOrdinal]` Grading regexes and source ordinal bounds (`0` to `3`).
- `[main.go:runClient]`, `[main.go:initFixtureProject]`, `[main.go:runSourceSession]`, `[main.go:findClientSessionFile]`, `[main.go:syncSourceSession]`, `[main.go:installCodexFixtureSkill]`, `[main.go:startFixtureServer]`, `[main.go:stop]`, `[main.go:runBehaviorSession]`, `[main.go:executeAgent]` Fixture setup, server management, and live agent execution helpers.
- `[main.go:parseAgentTrace]`, `[main.go:parseClaudeEvent]`, `[main.go:parseCodexEvent]`, `[main.go:normalizeMemoryTool]`, `[main.go:gradeBehaviorRun]`, `[main.go:containsSourceRange]`, `[main.go:normalizePhrase]` Trace decoding and behavioral grading functions.

## Invariants
- `[main.go:parseConfig]`, `[main.go:selectedClients]`, `[main.go:selectCases]` Requires `--live=true`, `--runs >= 1`, `--timeout >= 1s`, `--client` in `{"all", "claude", "codex"}`, `--case` (if non-empty) in the 4 defined cases, and execution within a repository tree containing `go.mod` (`[main.go:repositoryRoot]`).
- `[main.go:runSourceSession]`, `[main.go:findClientSessionFile]`, `[main.go:syncSourceSession]` Requires a non-empty `SessionID` from the source trace, locates the `.jsonl` file containing `sessionID` under `$CODEX_HOME/sessions` (`~/.codex/sessions`) or `$CLAUDE_CONFIG_DIR/projects` (`~/.claude/projects`), and verifies `agentsview session sync` emits a non-empty `id`.
- `[main.go:startFixtureServer]`, `[main.go:stop]` Polls `GetAPIV1VersionWithResponse` for HTTP 200 within 20s; shuts down via `os.Interrupt` with a 5s grace window before `Process.Kill()`.
- `[main.go:parseAgentTrace]`, `[main.go:normalizeMemoryTool]` Allocates a 4 MiB scanner buffer, skips blank or non-`{` lines, fails on malformed JSON, and accepts only `search_content`, `get_messages`, and `get_memory_status` from an `agentsview` MCP server.
- `[main.go:gradeBehaviorRun]`, `[main.go:containsSourceRange]` Requires non-empty `FinalAnswer`, `normalizePhrase` matches for all `ExpectedPhrases`, both `search_content` and `get_messages` when `RequiresHistory` holds, neither when `ForbidsHistory` holds, and canonical session ID + `0-3` range citation when `RequiresCitation` holds.

## Side Effects
- `[main.go:run]`, `[main.go:prepareAgentsView]`, `[main.go:initFixtureProject]`, `[main.go:installCodexFixtureSkill]`, `[main.go:writeJSON]` Creates artifact directories (`0o700`), compiles `bin/agentsview` if `--agentsview-bin` is unset, copies `SKILL.md` for Codex fixtures, reads existing client `.jsonl` transcripts, and writes `source-session.jsonl`, `server.log`, `trace.jsonl`, `stderr.txt`, and `aggregate-result.json`.
- `[main.go:runClient]`, `[main.go:syncSourceSession]`, `[main.go:startFixtureServer]`, `[main.go:runBehaviorSession]` Spawns `go build`, `git init`/`rev-parse`/`status`, `claude`, `codex`, `agentsview session sync`, and `agentsview serve` with isolated `AGENTSVIEW_DATA_DIR`, `AGENTSVIEW_MEMORY_MODE=hosted-reader`, `AGENTSVIEW_MEMORY_SERVER`, and `DO_NOT_TRACK=1`.
- `[main.go:startFixtureServer]`, `[main.go:executeAgent]` Binds `127.0.0.1:0` for loopback HTTP serving and runs live authenticated `claude`/`codex` LLM + MCP sessions.
- `[main.go:main]` Writes progress/report paths to stdout, errors to stderr, and exits `2` on flag/config errors or `1` on runtime/grading failures.

## Verification
- Run: `go test -tags fts5 ./scripts/...`
