# sessionmaterialize

## Overview

Installs ("materializes") Claude, Codex, and Pi native session transcripts (plus
Claude auxiliary `tool-results/` and `subagents/` trees and Codex paginated
ancestor rollouts) into the local agent directory from attached archive
snapshots, retained/directory archives, S3 roots, remote host mirrors, or owned
local configured roots, stripping active Claude worktree bindings or relocating
Pi session headers before publishing files safely without overwriting differing
destinations.

## Interface

- `Result`: Materialization summary struct (`Source`, `Paths`, `Cwd`, `Command`,
  `Status`, `ConfigDir`, `ProjectOverride`) `[source.go:Result]`.
- `Materialize(ctx context.Context, cfg config.Config, args ...any) (Result, error)`:
  Entrypoint accepting `(session, cwd)` or `(database, session, cwd)` and
  delegating to `MaterializeWithDB` `[source.go:Materialize]`.
- `MaterializeWithDB(ctx context.Context, cfg config.Config, database *db.DB, session *db.Session, cwd string) (Result, error)`:
  Dispatches `"claude"` (`source.go`, `claude.go`), `"codex"` (`codex.go`,
  `codex_lineage.go`), and `"pi"` (`pi.go`) sessions, resolves and validates
  source files, applies provider-specific transforms, publishes
  dependencies/ancestors before the primary file (`publish.go`), and returns
  the resume command `[source.go:MaterializeWithDB]`.

## Invariants

- **Entrypoint & agent dispatch**: `Materialize` requires 2 or 3 `args` with
  non-nil `*db.Session` and non-empty `cwd`; `MaterializeWithDB` requires
  `session.Agent` in `{"claude", "pi", "codex"}` and normalizes `cwd` via
  `filepath.Abs(cwd)` before verifying it is an existing directory (`os.Stat`)
  `[source.go:Materialize]`, `[source.go:MaterializeWithDB]`.
- **Retained-archive & directory-owner routing**: `useRetained` keeps configured
  snapshot sources authoritative before directory owners (`directory:`
  snapshot IDs) and routes `archive://` `FilePath` sessions without owners to
  retained storage; `hasDirectoryOwner` detects `directory:` owners
  `[source.go:useRetained]`, `[source.go:hasDirectoryOwner]`. For Claude
  (`readRetainedSource`) and Codex (`materializeCodexSaved`), directory-owned
  sessions route to `archivesource.Retained`, snapshot
  `archivesource.ErrSnapshotUnavailable` errors fall back to
  `archivesource.Retained` when `hasDirectoryOwner(owners)` is true, and local
  sessions hitting `errSourceUnavailable` check
  `archivesource.HasRetainedSession` before falling back to
  `archivesource.Retained` `[source.go:MaterializeWithDB]`,
  `[source.go:readRetainedSource]`, `[codex.go:materializeCodex]`,
  `[codex.go:materializeCodexSaved]`.
- **Local root ownership & uniqueness**: `ownedLocalRoots`, `ownsLocalFile`,
  `pathMachine`, and `uniqueLocalSource` restrict local discovery to
  configured non-S3 roots owned by `session.Machine` (attributing paths by
  longest configured root prefix without resolving symlinks) and require a
  single physical file (`os.SameFile`) `[source.go:ownedLocalRoots]`,
  `[source.go:ownsLocalFile]`, `[source.go:pathMachine]`,
  `[source.go:uniqueLocalSource]`. Primary/auxiliary local files must be
  regular files contained within `root`/boundary after symlink resolution,
  capped at `512 MiB` (`maxSourceBytes`), and pass post-read
  `os.SameFile`/`Size`/`ModTime` TOCTOU checks `[source.go:readLocalSource]`,
  `[source.go:readStableFile]`.
- **Claude materialization**: Requires a valid UUID for the host-stripped
  session ID; when `database != nil` and `ArchiveSessionOwners` finds owners,
  `owners[0].NativeSessionID` and `owners[0].Source.DeviceID` must match the
  stripped session ID and `session.Machine` `[source.go:MaterializeWithDB]`.
  Remote/S3 sessions (`host != ""`) require non-empty `session.FilePath`; S3
  requires `parser.S3ProviderFor(parser.AgentClaude)`,
  `host == "" || host == session.Machine`, matching `S3SessionID`, configured
  `s3://` root matching `machine`, clean relative auxiliary paths without `\`,
  and `<= 512 MiB` total bytes; mirrors require `host` in `cfg.RemoteHosts`
  `[source.go:MaterializeWithDB]`, `[source.go:readS3Source]`.
  `session.SourceSessionID` must match `session.Machine` if host-prefixed and
  pass UUID validation `[source.go:MaterializeWithDB]`. `claudeDestination`
  requires `CLAUDE_CONFIG_DIR` (if set) to be absolute and restricts
  `CLAUDE_CODE_PROJECT_DIR_NAME` to `^[A-Za-z0-9_-]{1,64}$` excluding Windows
  reserved names (`con`, `prn`, `aux`, `nul`, `com0..9`, `lpt0..9`)
  `[claude.go:claudeDestination]`. `clearClaudeWorktree` validates every JSONL
  line and `"worktree-state"` `sessionId`, requires at least one matching
  `"user"`/`"assistant"` record with non-null `message.content`, and appends
  `{"type":"worktree-state","worktreeSession":null,...}` only when the latest
  state for `sessionID` has a non-null `worktreeSession`
  `[claude.go:clearClaudeWorktree]`.
- **Codex materialization & lineage**: `materializeCodex` requires `"codex:"`
  prefix with a valid UUID thread ID (`parser.CodexThreadIDFromSessionKey`)
  `[codex.go:materializeCodex]`. `materializeCodexSaved` enforces
  `owners[0].NativeSessionID == raw` and
  `owners[0].Source.DeviceID == session.Machine`, reading via
  `archivesource.ReadCodexSnapshot` or `archivesource.Retained`
  `[codex.go:materializeCodexSaved]`. `materializeCodexS3` pairs
  `sessions`/`archived_sessions` S3 roots (`codexSiblingRoot`) matching
  `session.Machine` and validates selected paths with `rawpath.Validate`
  `[codex.go:materializeCodexS3]`, `[codex.go:codexSiblingRoot]`. Mirror reads
  lock `remotesync.MirrorDir` via `remotesync.AcquireMirrorLock` and pair
  sibling roots via `codexMirrorRoots`; local reads pair
  sibling/home-associated roots via `codexLocalRoots` (`ProviderMetadata`) and
  lazily discover remaining owned roots via `resolve`
  `[codex.go:materializeCodexFilesystem]`, `[codex.go:codexMirrorRoots]`,
  `[codex.go:codexLocalRoots]`. `codexLineage` and `inspectCodexPage` walk
  `history_base` chains within the `512 MiB` (`maxSourceBytes`) budget:
  decoding `.jsonl` / `.jsonl.zst` (`newCodexZstdReader` with 128 MiB decoder
  memory / 64 MiB window), capping `session_meta` first line at 16 MiB,
  validating `"legacy"`/`"paginated"` `history_mode`, requiring timestamped
  filenames for paginated/base/multi-rollout pages, and rejecting loops,
  invalid `history_base`, incompatible offsets, or ambiguous rollouts
  `[codex_lineage.go:codexLineage]`, `[codex_lineage.go:inspectCodexPage]`,
  `[codex_lineage.go:newCodexZstdReader]`. `installCodex` installs
  `YYYY/MM/DD/<base>` under `capture.ProducerRoot(capture.ProviderCodex, "")`,
  rejects non-directory date folders (`rejectLinkedCodexDateDirs`), checks
  both `sessions` and `archived_sessions` for existing rollouts before
  publishing, and includes a `codex resume` hint via `codexResumedCopy` when
  differing bytes are an already-resumed copy `[codex.go:installCodex]`,
  `[codex.go:rejectLinkedCodexDateDirs]`, `[codex.go:codexResumedCopy]`.
- **Pi materialization**: `materializePi` resolves `cwd` via
  `filepath.EvalSymlinks`, requires a non-empty `"pi:"` ID without `~` or
  `\x00`, rejects `archive://` retained/attached sources, and reads from
  mirrors (`AcquireMirrorLock` + `SafeRemappedRemotePath`) or owned local
  roots via `findPiSource` (scanning candidates up to
  `maxPiHeaderBytes = 1 MiB` via `piHeaderMatches` before bounded
  `readStableFile`) `[pi.go:materializePi]`, `[pi.go:findPiSource]`,
  `[pi.go:piHeaderMatches]`. `relocatePiHeader` validates `"session"` headers
  (matching `id` or filename) and rewrites only `cwd` and missing/non-string
  `id` while preserving all other bytes `[pi.go:relocatePiHeader]`.
  `piDestination` resolves `PI_CODING_AGENT_DIR` (default `~/.pi/agent`),
  `PI_CODING_AGENT_SESSION_DIR`, or `sessionDir` from `<agentDir>/settings.json`
  and `<cwd>/.pi/settings.json` (up to 8 MiB, project overriding global),
  defaulting to `sessions/--<encoded-cwd>--` with SHA-256 `--<hex16>--`
  fallback when > 255 bytes `[pi.go:piDestination]`,
  `[pi.go:piSettingsSessionDir]`. On `errDestinationDiffers`, `materializePi`
  emits a `pi --session` resume hint if the destination already holds the same
  session `[pi.go:materializePi]`, `[pi.go:piResumeCommand]`.
- **Publishing order & safety**: Auxiliary files (and ancestor Codex pages)
  publish before the primary file; all destinations are staged in temp files
  first, and existing destination files abort publishing unless they are
  regular files with byte-identical content `[source.go:MaterializeWithDB]`,
  `[codex.go:installCodex]`, `[publish.go:publishFiles]`.

## Side Effects

- Queries `database.ArchiveSessionOwners` when `database != nil` and invokes
  `archivesource.HasRetainedSession`, `archivesource.Retained`,
  `archivesource.MaterializeSnapshot`, and `archivesource.ReadCodexSnapshot`
  `[source.go:MaterializeWithDB]`, `[source.go:readSnapshotSource]`,
  `[source.go:readRetainedSource]`, `[codex.go:materializeCodex]`,
  `[codex.go:materializeCodexSaved]`.
- Reads `CLAUDE_CONFIG_DIR`, `CLAUDE_CODE_PROJECT_DIR_NAME`, `CODEX_HOME`,
  `PI_CODING_AGENT_DIR`, `PI_CODING_AGENT_SESSION_DIR`, `os.UserHomeDir()`,
  and Pi `settings.json` files (`<agentDir>/settings.json`,
  `<cwd>/.pi/settings.json`) `[claude.go:claudeDestination]`,
  `[codex.go:installCodex]`, `[pi.go:piDestination]`,
  `[pi.go:piSettingsSessionDir]`.
- Walks/stats/reads local and mirror directories (`os.Stat`, `os.Lstat`,
  `filepath.EvalSymlinks`, `filepath.WalkDir`, including walking `sessions`
  and `archived_sessions` roots before Codex publishing), acquires/releases
  `remotesync.AcquireMirrorLock` for mirrors, extracts/cleans up
  `archivesource` temp trees, and fetches/lists S3 objects via `parser`
  `[source.go:MaterializeWithDB]`, `[codex.go:materializeCodexS3]`,
  `[codex.go:materializeCodexFilesystem]`, `[codex.go:installCodex]`,
  `[pi.go:materializePi]`, `[pi.go:findPiSource]`.
- Creates destination directories (`0o700`), writes and `fsync`s temp files,
  renames via `atomicfile.RenameNoReplace`, and cleans up temp files
  `[publish.go:publishFiles]`.

## Verification

- Run: `go test -tags fts5 ./internal/sessionmaterialize`
