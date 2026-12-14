# cmd/testfixture

## Overview

Standalone CLI generator (`package main`) that creates a fresh, populated SQLite
fixture database at `-out` for end-to-end and UI tests. Seeds model pricing and
deterministic synthetic sessions covering token usage, termination statuses,
mixed/XSS tool output, linked duration-showcase subagents, tool sequences,
recent edits, and project identity reclassification observations.

## Interface

- `[main.go:main]`, `[main.go:run]` Entrypoint and CLI runner accepting required
  `-out <path>` flag (`flag.String("out", "", "output database path")`).
- `[main.go:sessionSpec]`, `[main.go:specs]` Specification struct (including
  `gitBranch`) and 12 base session definitions (`small-2`, `small-5`,
  `mixed-content-7`, `medium-8`, `medium-100`, `large-200`, `large-1500`,
  `xlarge-5500`, `subagent-1`, `subagent-2`, `fork-1`, `empty-0`), with
  `gitBranch` populated across 10 entries (`"main"`, `"feature/login"`,
  `"fix/crash"`, `"release/v2"`) and empty on `large-1500` and `empty-0`.
- `[main.go:createSessionFixture]`, `[main.go:createDurationShowcaseFixture]`,
  `[main.go:createToolSequencesFixture]`,
  `[main.go:createRecentEditsFixture]`,
  `[main.go:createProjectReclassificationFixture]` Fixture builders populating
  specialized test scenarios.
- `[main.go:generateMessages]`, `[main.go:generateMixedContentMessages]`,
  `[main.go:generateContent]`, `[main.go:countUserMessages]`,
  `[main.go:buildDurationShowcaseMessages]`,
  `[main.go:buildDurationSubagentMessages]` Deterministic message, token
  usage, and `ToolCall`/`ToolResultEvent` builders.

## Invariants

- `[main.go:run]` Fails with usage error if `-out` is empty, removes any
  existing file at `-out` (allowing only `nil` or `os.ErrNotExist`) before
  calling `db.Open`, and propagates `os.Interrupt` via `signal.NotifyContext`.
- `[main.go:run]`, `[main.go:createSessionFixture]`,
  `[main.go:generateMessages]` Anchors base timestamps at `UTC now - 30d`
  (`10:00` UTC) using `time.RFC3339Nano` so generated sessions stay within the
  default 1-year analytics window; copies `spec.gitBranch` onto
  `db.Session.GitBranch`; skips `InsertMessages` and leaves `FirstMessage`
  unset when `spec.msgCount == 0`.
- `[main.go:createSessionFixture]`, `[main.go:generateMessages]` Assigns
  `claude-opus-4-20250514` when `index % 3 == 1` and
  `claude-sonnet-4-20250514` otherwise, alternating user/assistant roles at
  1-minute steps with deterministic modular token counts and
  `HasThinking`/`HasToolUse` flags.
- `[main.go:generateMixedContentMessages]` Embeds a `Read` `ToolCall`
  (`tu_mixed_read`) on ordinal `3` with `<script>alert("xss")</script>`
  payload and matching `ResultContentLength` for `mixed-content-7`.
- `[main.go:createToolSequencesFixture]` Loads
  `dbtest.ToolSequencesExampleMessages`, stamps 1-minute ordinals and `+2s`
  completed/errored `ResultEvents`, and pads up to ordinal `< 54` before
  calling `ReplaceSessionMessages`.
- `[main.go:createDurationShowcaseFixture]`,
  `[main.go:buildDurationShowcaseMessages]`,
  `[main.go:buildDurationSubagentMessages]` Links parent `Task` `ToolCall`
  (`tu_task_subagent`) to subagent `test-session-duration-subagent-1` via
  `SubagentSessionID`, omits child `ResultEvents` so child durations stay
  unknown, and emits explicit `"started"`/`"completed"` `ResultEvents` on
  `tu_bash_slow`.
- `[main.go:createRecentEditsFixture]`,
  `[main.go:createProjectReclassificationFixture]` Explicitly populates
  `ToolCall.FilePath` (`"/src/server/handler.go"`) for
  `GET /api/v1/recent-edits` and seeds matching
  `export.ProjectIdentityObservation` rows (`WorktreeLinked`, `CheckoutBranch`).

## Side Effects

- `[main.go:run]` Deletes any existing file at `-out` (`os.Remove`) and
  creates/initializes a SQLite database via `db.Open`.
- `[main.go:run]`, `[main.go:createSessionFixture]`,
  `[main.go:createDurationShowcaseFixture]`,
  `[main.go:createToolSequencesFixture]`,
  `[main.go:createRecentEditsFixture]`,
  `[main.go:createProjectReclassificationFixture]` Calls
  `UpsertModelPricingContext`, `UpsertSession`, `InsertMessages`,
  `ReplaceSessionMessages`, and `UpsertProjectIdentityObservation` on
  `*db.DB`.
- `[main.go:main]`, `[main.go:run]` Writes per-fixture progress lines to stdout
  and fatal errors to stderr with exit code `1` via `log.Fatal`.

## Verification

- Run: `go test -tags fts5 ./cmd/testfixture`
