# scripts/qwenpaw-fixtures

## Overview
Synthetic fixture generator (`gen.py`) and provenance guide (`README.md`) for QwenPaw session parser tests. Validates an upstream QwenPaw checkout's `session.py` AST shape without importing or executing upstream Python code, then rebuilds a sanitized `qwenpaw/` tree of five JSON session fixtures covering root `sessions/`, `sessions/console/`, `system` tool calls/results, channel-scoped filenames containing `@` and `.`, and empty sessions.

## Interface
- `[gen.py:main]`, `[gen.py:_parse_args]` CLI entrypoint (`python3 scripts/qwenpaw-fixtures/gen.py`) requiring `--qwenpaw-src <Path>` and `--out <Path>`.
- `[gen.py:_verify_source_shape]` Parses `<qwenpaw_src>/src/qwenpaw/app/runner/session.py` via `ast.parse` without importing QwenPaw.
- `[gen.py:_msg]`, `[gen.py:_pair]`, `[gen.py:_wrap]`, `[gen.py:_write]` Message/session envelope builders and UTF-8 JSON serializer.
- `[gen.py:_build_default_basic]`, `[gen.py:_build_default_tool_use]`, `[gen.py:_build_default_console]`, `[gen.py:_build_note_keeper_channel_scoped]`, `[gen.py:_build_researcher_empty]` Builders for the five fixture files.
- `[gen.py:_reject_symlink]` Path safety guard rejecting symlinked `--out` or `--out/qwenpaw` targets.

## Invariants
- `[gen.py:_verify_source_shape]`, `[gen.py:main]` Requires `<qwenpaw_src>/src/qwenpaw/app/runner/session.py` to exist, parse via `ast.parse`, and define both module-level function `_atomic_write_json` and class `SessionManager` with method `save_session_state`; never imports or executes QwenPaw code.
- `[gen.py:_reject_symlink]`, `[gen.py:main]` Refuses symlinked `--out` or `--out/qwenpaw` paths and avoids `Path.resolve()` so `shutil.rmtree` deletes only the literal `qwenpaw/` subtree.
- `[gen.py:_wrap]`, `[gen.py:_write]` Emits `{"agent": {"memory": {"content": [[msg, []], ...]}, "toolkit": {"active_groups": []}, "name": agent_name, "_sys_prompt": "redacted"}}` formatted as UTF-8 JSON (`ensure_ascii=False`, `indent=2`, trailing newline) with synthetic-only content.

## Side Effects
- `[gen.py:_verify_source_shape]`, `[gen.py:main]`, `[gen.py:_write]` Reads `session.py` from `--qwenpaw-src`, deletes any existing `<out>/qwenpaw` directory via `shutil.rmtree`, recreates `<out>/qwenpaw`, and writes five JSON fixtures (`default/sessions/default_1700000000000.json`, `default/sessions/main_main.json`, `default/sessions/console/default_1700000000001.json`, `note_keeper/sessions/user@example.com_1700000000002.json`, `researcher/sessions/empty.json`).
- `[gen.py:main]` Prints `Wrote QwenPaw fixtures under <out_root>` to stdout and returns `0` (or raises `SystemExit` on validation/symlink failure).

## Verification
- Run: `python3 scripts/qwenpaw-fixtures/gen.py --help`
- Run: `go test -tags fts5 ./internal/parser -run TestQwenPawFixtures`
