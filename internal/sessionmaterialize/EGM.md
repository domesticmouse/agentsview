# sessionmaterialize

## Overview
Installs ("materializes") a Claude session's native JSONL transcript and auxiliary subdirectories (`tool-results/`, `subagents/`) into the local Claude project directory from attached archive snapshots, S3 roots, remote host mirrors, or local configured roots, stripping active worktree bindings before publishing files safely without overwriting differing destinations.

## Interface
- `Result`: Materialization summary struct (`Source`, `Paths`, `Cwd`, `Command`, `Status`, `ConfigDir`, `ProjectOverride`) `[source.go:Result]`.
- `Materialize(ctx context.Context, cfg config.Config, args ...any) (Result, error)`: Entrypoint accepting `(session, cwd)` or `(database, session, cwd)` and delegating to `MaterializeWithDB` `[source.go:Materialize]`.
- `MaterializeWithDB(ctx context.Context, cfg config.Config, database *db.DB, session *db.Session, cwd string) (Result, error)`: Resolves and validates source files, clears active worktree state, publishes dependencies before the primary `.jsonl`, and returns the resume command `[source.go:MaterializeWithDB]`.

## Invariants
- `Materialize` requires 2 or 3 `args` with non-nil `*db.Session` and non-empty `cwd`; `MaterializeWithDB` requires `session.Agent == "claude"`, normalizes `cwd` via `filepath.Abs(cwd)` before verifying it is an existing directory (`os.Stat`), and requires a valid UUID for the host-stripped session ID `[source.go:Materialize]`, `[source.go:MaterializeWithDB]`.
- When `database != nil` and `ArchiveSessionOwners` finds owners, `owners[0].NativeSessionID` and `owners[0].Source.DeviceID` must match the stripped session ID and `session.Machine` `[source.go:MaterializeWithDB]`.
- Remote/S3 sessions (`host != ""`) require non-empty `session.FilePath`; S3 requires `host == "" || host == session.Machine`; mirrors require `host` in `cfg.RemoteHosts`; `session.SourceSessionID` must match `session.Machine` if host-prefixed and pass UUID validation `[source.go:MaterializeWithDB]`.
- Local transcript discovery must resolve to a single physical file (`os.SameFile`); primary/auxiliary files must be regular files contained within `root` after symlink resolution, capped at 512 MiB total, and pass a post-read `os.SameFile`/`Size`/`ModTime` TOCTOU check `[source.go:MaterializeWithDB]`.
- S3 sources require `parser.S3ProviderFor(parser.AgentClaude)`, matching `S3SessionID`, configured `s3://` root matching `machine`, clean relative auxiliary paths without `\`, and `<= 512 MiB` total bytes `[source.go:MaterializeWithDB]`.
- Destination directory resolution requires `CLAUDE_CONFIG_DIR` (if set) to be absolute and restricts `CLAUDE_CODE_PROJECT_DIR_NAME` to `^[A-Za-z0-9_-]{1,64}$` excluding Windows reserved names (`con`, `prn`, `aux`, `nul`, `com0..9`, `lpt0..9`) `[claude.go:claudeDestination]`, `[source.go:MaterializeWithDB]`.
- Worktree clearing validates every JSONL line and `"worktree-state"` `sessionId`, requires at least one matching `"user"`/`"assistant"` record with non-null `message.content`, and appends `{"type":"worktree-state","worktreeSession":null,...}` only when the latest state for `sessionID` has a non-null `worktreeSession` `[claude.go:clearClaudeWorktree]`, `[source.go:MaterializeWithDB]`.
- Auxiliary files publish before the primary `.jsonl`; all destinations are staged in temp files first, and existing destination files abort publishing unless they are regular files with byte-identical content `[source.go:MaterializeWithDB]`, `[publish.go:publishFiles]`.

## Side Effects
- Queries `database.ArchiveSessionOwners` when `database != nil` `[source.go:MaterializeWithDB]`.
- Reads `CLAUDE_CONFIG_DIR`, `CLAUDE_CODE_PROJECT_DIR_NAME`, and `os.UserHomeDir()` `[source.go:MaterializeWithDB]`.
- Walks/stats/reads local and mirror directories (`os.Stat`, `os.Lstat`, `filepath.EvalSymlinks`, `filepath.WalkDir`), acquires/releases `remotesync.AcquireMirrorLock` for mirrors, extracts/cleans up `archivesource.MaterializeSnapshot` temp trees for snapshots, and fetches/lists S3 objects via `parser` `[source.go:MaterializeWithDB]`.
- Creates destination directories (`0o700`), writes and `fsync`s temp files, renames via `atomicfile.RenameNoReplace`, and cleans up temp files `[source.go:MaterializeWithDB]`, `[publish.go:publishFiles]`.

## Verification
- Run: `go test -tags fts5 ./internal/sessionmaterialize`
