# internal/gittrailer

## Overview
Package `gittrailer` discovers active AI coding agent session identifiers from environment variables, installs `prepare-commit-msg` and `commit-msg` Git hooks, and stamps `Agent-Session` trailers on non-interactive commits without corrupting untouched commit templates `[session.go:Discover]`, `[hook.go:Install]`, `[stamp.go:PrepareTemplate]`, `[stamp.go:Stamp]`.

## Interface
- `Session` (`Agent, ID string`) `[session.go:Session]`
- `Discover(getenv func(string) string) (Session, error)` `[session.go:Discover]`
- `Install(repoDir string) error` `[hook.go:Install]`
- `PrepareTemplate(ctx context.Context, file, source string) error` `[stamp.go:PrepareTemplate]`
- `Stamp(ctx context.Context, file string, session Session) error` `[stamp.go:Stamp]`

## Invariants
- Session validation: `Agent` must match `^[a-z0-9][a-z0-9-]{0,31}$`; `"claude"` and `"codex"` IDs must be UUIDs (`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`), while other agent IDs must match `^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`; `AGENT_SESSION_ID` matches `"goose"` only when matching `^[0-9]{8}_[0-9]{1,19}$` `[session.go:Session.validate]`, `[session.go:Discover]`.
- Discovery precedence: non-empty `AGENTSVIEW_SESSION_AGENT` or `AGENTSVIEW_SESSION_ID` overrides all harness variables and requires both fields; two or more active harness variables (`CLAUDE_CODE_SESSION_ID`, `CODEX_THREAD_ID`/`CODEX_SESSION_ID`, `CURSOR_CONVERSATION_ID`, `OPENCODE_SESSION_ID`, `PI_SESSION_ID` with `OMPCODE`, `QWEN_CODE_SESSION_ID`, `AGENT_SESSION_ID`, `HERMES_SESSION_ID`) return an ambiguity error `[session.go:Discover]`.
- Hook installation atomicity: `Install` inspects both `prepare-commit-msg` and `commit-msg` before writing; any conflicting existing hook aborts with manual merge instructions and writes nothing; hooks are created exclusively (`os.O_EXCL`, `0o755`) `[hook.go:Install]`, `[hook.go:installHook]`.
- Template marker & stamping preconditions: `PrepareTemplate` writes `file + ".agentsview-template-origin"` (`0o600`) only when `source == "template"` and removes it otherwise; `Stamp` unconditionally consumes the marker file, no-ops if `GIT_EDITOR != ":"` or `session.ID == ""` or `core.commentChar=auto` with template origin or when only comments/diff/template/signoff remain, and stamps `"Agent-Session: <agent>:<id>"` via `git interpret-trailers` `[stamp.go:PrepareTemplate]`, `[stamp.go:Stamp]`, `[stamp.go:cleanMessage]`.

## Side Effects
- Process spawning (`git` via `go.kenn.io/kit/git/cmd.Runner`): runs `git rev-parse --git-path hooks`, `git var GIT_COMMITTER_IDENT`, `git config --get-regexp ^core\.comment(char|string)$`, `git stripspace --strip-comments`, and `git interpret-trailers --in-place` (modifying `file` on disk) `[hook.go:hookPath]`, `[stamp.go:generatedSignoff]`, `[stamp.go:commentStrings]`, `[stamp.go:cleanMessage]`, `[stamp.go:Stamp]`.
- Filesystem & syscall I/O: creates hook directories (`os.MkdirAll`), creates/chmods hook scripts (`0o755`), checks executable permissions via `syscall.Access` on non-Windows (`executable_unix.go`) or returns `true` unconditionally on Windows because Git for Windows runs hooks without an execute bit (`executable_windows.go`), and reads/writes/removes commit message and `.agentsview-template-origin` files `[hook.go:installHook]`, `[executable_unix.go:executable]`, `[executable_windows.go:executable]`, `[stamp.go:PrepareTemplate]`, `[stamp.go:consumeTemplateMarker]`.
- Environment reads: `Discover` reads session env vars via `getenv`, and `Stamp` reads `os.Getenv("GIT_EDITOR")` `[session.go:Discover]`, `[stamp.go:Stamp]`.

## Verification
- Run: `go test -tags fts5 ./internal/gittrailer`
