# internal/capture

## Overview

Package `capture` implements bounded, recoverable one-shot execution and usage
reporting for single non-interactive `claude` and `codex` invocations. It
validates invocation arguments and non-overlapping directory layouts, isolates
concurrent Claude launches via advisory file locks, spawns and forwards signals
to the provider process while correlating Codex `thread.started` JSONL events,
copies and seals raw transcript sources into a `TranscriptBundle`
(`sources/bundle.json`), ingests transcripts into an isolated SQLite database
with custom pricing, and persists/replays sealed or failed `Result` payloads
(`result.json`, `agentsview.one-shot-usage` v1).

## Interface

- Execution, Replay & Exit Code (`capture.go`):
    - `const ReportFailureExitCode = 70` `[capture.go:ReportFailureExitCode]`
    - `type RunOptions struct` (`Provider`, `OccurrenceID`, `CaptureDir`,
      `ResultPath`, `ProviderRoot`, `ProviderSessionID`, `ClaudeWorkDir`,
      `WorkDir`, `Command`, `Environment`, `Streams`, `Limits`, `CustomPricing`,
      `AgentsViewVersion`) `[capture.go:RunOptions]`
    - `type ReportOptions struct` (`CaptureDir`, `ResultPath`, `Stdout`,
      `BeforeFinalize`, `CustomPricing`, `LoadCustomPricing`,
      `AgentsViewVersion`) `[capture.go:ReportOptions]`
    - `type RunOutcome struct` (`ExitCode`, `Execution`, `Reporting`)
      `[capture.go:RunOutcome]`
    - `func Run(ctx context.Context, opts RunOptions) (RunOutcome, error)`
      `[capture.go:Run]`
    - `func Report(ctx context.Context, opts ReportOptions) (ReportingOutcome, error)`
      `[capture.go:Report]`
- Provider Invocation & Streams (`invocation.go`):
    - `type Provider string` (`ProviderClaude`, `ProviderCodex`)
      `[invocation.go:Provider]`, `[invocation.go:ProviderClaude]`,
      `[invocation.go:ProviderCodex]`
    - `type Streams struct` (`Stdin`, `Stdout`, `Stderr`)
      `[invocation.go:Streams]`
    - `func ValidUUID(value string) bool` `[invocation.go:ValidUUID]`
    - `func ProducerRoot(provider Provider, explicit string) (string, error)`
      `[invocation.go:ProducerRoot]`
    - `func ClaudeProjectDir(dir string) string`
      `[invocation.go:ClaudeProjectDir]`
- Transcript Bundle & Result Wire Contracts (`bundle.go`, `types.go`,
  `state.go`):
    - `const TranscriptBundleSchemaName = "agentsview.one-shot-transcripts"`,
      `const TranscriptBundleSchemaVersion = 1`
      `[bundle.go:TranscriptBundleSchemaName]`,
      `[bundle.go:TranscriptBundleSchemaVersion]`
    - `type TranscriptSource struct`, `type TranscriptBundle struct`,
      `func DecodeTranscriptBundle(r io.Reader) (TranscriptBundle, error)`
      `[bundle.go:TranscriptSource]`, `[bundle.go:TranscriptBundle]`,
      `[bundle.go:DecodeTranscriptBundle]`
    - `const ResultSchemaName = "agentsview.one-shot-usage"`,
      `const ResultSchemaVersion = 1` `[types.go:ResultSchemaName]`,
      `[types.go:ResultSchemaVersion]`
    - `type AssuranceState string` (`AssuranceComplete`, `AssurancePartial`,
      `AssuranceUnavailable`), `type ReportingState string`
      (`ReportingComplete`, `ReportingFailed`), `type ReasonCode string`
      (`ReasonNoSession`..`ReasonReasoningAbsent`) `[types.go:AssuranceState]`,
      `[types.go:ReportingState]`, `[types.go:ReasonCode]`
    - `type Schema struct`, `type Result struct`, `type ProviderIdentity struct`,
      `type ExecutionOutcome struct`, `type TokenUsage struct`,
      `type Cost struct`, `type SourceProvenance struct`,
      `type Assurance struct`, `type ReportingOutcome struct`,
      `type ProducerMetadata struct` `[types.go:Result]`,
      `[types.go:ProviderIdentity]`, `[types.go:ExecutionOutcome]`,
      `[types.go:TokenUsage]`, `[types.go:Cost]`, `[types.go:SourceProvenance]`
    - `func DecodeResult(r io.Reader) (Result, error)` `[types.go:DecodeResult]`
    - `type Limits struct` (`MarshalJSONTo`, `UnmarshalJSONFrom`),
      `func DefaultLimits() Limits` `[state.go:Limits]`,
      `[state.go:DefaultLimits]`

## Invariants

- **Invocation & executable rules**: `ProviderClaude` rejects session-reuse
  flags (`-c`, `--continue`, `-r`, `--resume`, `--fork-session`, `--from-pr`,
  `--teleport`), requires `-p`/`--print` and `--session-id` (minting a
  lowercase UUIDv4 if omitted) for direct calls, and requires `ClaudeWorkDir`
  only for wrapper calls `[invocation.go:prepareInvocation]`,
  `[capture.go:prepareRun]`. `ProviderCodex` requires `codex exec --json`,
  rejects `resume` and `--ephemeral`, and rejects pre-supplied
  `ProviderSessionID` `[invocation.go:prepareInvocation]`. Windows refuses
  `.bat`/`.cmd` executables `[executable_windows.go:resolveChildCommand]`.
- **Path isolation, parent safety & permissions**: `captureDir`, `providerRoot`,
  and `resultPath` must not overlap (`paths.go`, using `filepath.Rel` or
  Darwin case-insensitive prefix checks); `resultPath` in `Run` cannot be
  `"-"` (`Report` permits `"-"`) `[paths.go:validateResultPath]`,
  `[paths.go:validateProviderRootPath]`, `[capture.go:prepareRun]`. Ancestor
  directories and capture entries reject symlinks, world/group-writable
  non-sticky directories (Unix), untrusted extended ACLs (macOS CGO; non-CGO
  Darwin rejects ACL operations), or non-allowed SIDs/DACLs (Windows)
  `[permissions_unix.go:verifyCaptureParentSafety]`,
  `[permissions_acl_darwin.go:verifyCaptureParentACL]`,
  `[permissions_windows.go:verifyCaptureParentSafety]`.
- **Claude isolation & Codex marker correlation**: Claude captures acquire an
  `flock` under
  `.agentsview-capture-reservations/<sha256(root)>/<sha256(id)>.lock` (guarded
  by `registry.lock`) and reject pre-existing Claude sources
  `[claude_reservation.go:reserveClaudeSession]`,
  `[sources.go:rejectExistingClaudeSources]`. Codex captures tee child stdout
  into `threadMarker` (`type == "thread.started"`, valid UUID `thread_id`),
  latching `ReasonCorrelationUnavailable` on line overflow or
  `ReasonCorrelationConflict` on multiple IDs `[invocation.go:threadMarker]`.
- **Strict JSON contracts & bounded limits**: `DecodeTranscriptBundle`
  (`maxContractSources = 128`, `application/jsonl`, `claude/projects/` or
  `codex/sessions/` prefixes, unique `Path` and `SessionID`) and
  `DecodeResult` (`USD` currency, non-empty `Sources` when
  `ReportingComplete`, valid `ReasonCode`s) reject unknown members and
  trailing JSON `[bundle.go:DecodeTranscriptBundle]`,
  `[types.go:DecodeResult]`. `validateLimits` enforces positive bounds,
  `MaxResultBytes >= 64 KiB`, `MaxSourceBytes <= MaxTotalBytes`,
  `Quiescence < FinalizationWait`, and `MaxSources <= 128`
  `[state.go:validateLimits]`.
- **Quiescence, TOCTOU copy, sealing & attempt preservation**: `finalize` awaits
  a single matching root stable for `Limits.Quiescence` (`500ms`) within
  `Limits.FinalizationWait` (`15s`), copies `.jsonl` files via
  `copyStableSource` checking `os.Lstat` size/mtime before and after, seals
  `bundle.json` and `result.json` (SHA-256 in `manifest.SealedDigest`), and
  preserves existing `ReportingFailed` attempts against transient overwrites
  or oversized results `[capture.go:finalize]`,
  `[source_store.go:copyStableSource]`, `[state.go:captureState.storeAttempt]`,
  `[capture.go:encodeAndStoreResult]`.
- **Assurance, usage, cost & exit code rules**: `applyUsageResult` folds Codex
  `CacheCreationTokens` into `InputTokens` and marks Codex captures
  `AssurancePartial` (`ReasonCodexCacheWriteAbsent`, `ReasonReasoningAbsent`);
  Claude requires all referenced `SubagentSessionID`s to be captured
  `[capture.go:applyUsageResult]`,
  `[sources.go:validateClaudeSubagentReferences]`. `ReportFailureExitCode`
  (`70`) is returned when child exit info is missing or child exited `0` with
  a reporting error `[capture.go:executionExitCode]`,
  `[capture.go:storeRunResult]`.

## Side Effects

- **Filesystem & permissions**: Creates/locks/removes capture directories
  (`0o700`), `manifest.json`, `result.json`, `capture.lock`,
  `.source-staging`, `sources/`, `bundle.json`, and ephemeral `capture.db*`
  (`0o600`), cleans/verifies paths with `os.Lstat` / `os.Chmod` /
  `atomicfile.Replace`, clears macOS extended ACLs (`acl_set_fd_np`), and sets
  Windows protected DACLs (`SetNamedSecurityInfo`) `[state.go:createState]`,
  `[source_store.go:persistSourcePaths]`,
  `[permissions_unix.go:secureCaptureDirectory]`,
  `[permissions_acl_darwin.go:secureCaptureDirectoryACL]`,
  `[permissions_windows.go:applyCaptureDirectoryDACL]`.
- **File locks & process/signal management**: Acquires `gofrs/flock` advisory
  locks (`capture.lock`, `registry.lock`, session locks), spawns child
  processes in new process groups (`Setpgid: true` /
  `CREATE_NEW_PROCESS_GROUP`), forwards `SIGINT`/`SIGTERM` (escalating to
  `SIGKILL` / `CTRL_BREAK_EVENT` / `Kill()`), reads
  `CLAUDE_CONFIG_DIR`/`CODEX_HOME`/`os.Environ`, and writes results to disk or
  stdout `[claude_reservation.go:reserveClaudeSession]`,
  `[invocation.go:runChild]`, `[invocation.go:ProducerRoot]`,
  `[signals_unix.go:forwardSignals]`, `[signals_windows.go:forwardSignals]`.
- **Isolated SQLite DB, sync & global pricing**: Removes stale `capture.db*`,
  initializes `db.OpenFreshIsolatedContext`, seeds fallback pricing, sets
  package-level `pricing.SetConfiguredAliases`, runs
  `syncer.Engine.SyncPathsContext`, and queries
  `service.SessionUsageWithRequiredSubagents`
  `[sources.go:openCaptureEngine]`, `[sources.go:ingest]`,
  `[sources.go:loadCapturedUsage]`.

## Verification

- Run: `go test -tags fts5 ./internal/capture`
