# internal/rawderive

## Overview

Package `rawderive` implements the custody-to-parse derivation pipeline for raw
archives: loading and verifying canonical manifests (`ManifestLoader`),
materializing read-only object trees (`Materializer`), parsing transcripts
locally or inside a Linux-sandboxed subprocess (`ProviderParser`,
`SubprocessParser`, `RunParserChild`), planning local continuation captures
(`PlanLocalCapture`), preparing isolated sync configs (`PrepareLocalSource`),
and coordinating bounded concurrent lease workers (`Worker`).

## Interface

- `[job.go:ErrLeaseLost]`, `[job.go:MaxClaimBatchSize]`,
  `[job.go:MaxLeaseOwnerBytes]`, `[job.go:ValidLeaseOwner]`,
  `[job.go:JobLease]`: Fenced lease token model and worker/queue claim bounds.
- `[limits.go:ParserRuntimeVersion]`, `[limits.go:MaxMaterializedBytes]`,
  `[limits.go:ErrSizeLimit]`: Shared runtime version and
  materialization/subprocess output limits.
- `[manifest.go:ManifestStore]`, `[manifest.go:ManifestLoader]`,
  `[manifest.go:ManifestLoader.Load]`: Verified manifest loader over
  `rawsync.ObjectStore`.
- `[materializer.go:ObjectStore]`, `[materializer.go:Materializer]`,
  `[materializer.go:Materialization]`,
  `[materializer.go:Materialization.Root]`,
  `[materializer.go:Materialization.EntryPath]`,
  `[materializer.go:CleanAbandonedMaterializations]`,
  `[materializer.go:Materializer.Materialize]`,
  `[materializer.go:Materializer.MaterializeEntries]`: Isolated read-only file
  materialization, canonical entry lookup, and cleanup.
- `[parser.go:ParsedManifest]`, `[parser.go:ProviderParser]`,
  `[parser.go:NewProviderParser]`, `[parser.go:ProviderParser.Parse]`,
  `[parser.go:SourceKeyEndsWithEntry]`: Provider matching,
  `WithoutFilesystemProjectDiscovery` parsing, stable path mapping, and error
  redaction.
- `[local.go:LocalSource]`, `[local.go:PrepareLocalSource]`,
  `[local_capture.go:PlanLocalCapture]`, `[suppression.go:SuppressionFor]`:
  Local continuation capture planning, `sync.EngineConfig` setup, and
  legacy/current Codex revert suppression lookup.
- `[retry.go:RetryPolicy]`, `[retry.go:RetryDecision]`,
  `[retry.go:CommittedProjectionError]`, `[retry.go:ErrProjectionRetrying]`,
  `[retry.go:ErrProjectionFailed]`: Exponential retry policy and
  already-committed projection error markers.
- `[worker.go:JobQueue]`, `[worker.go:ManifestSource]`,
  `[worker.go:SourceMaterializer]`, `[worker.go:SourceParser]`,
  `[worker.go:ProjectionSink]`, `[worker.go:WorkerConfig]`,
  `[worker.go:Worker]`, `[worker.go:BatchResult]`, `[worker.go:NewWorker]`,
  `[worker.go:Worker.RunBatch]`: Bounded concurrent lease-processing pipeline
  with heartbeats and error redaction.
- `[subprocess.go:ParserChildFlag]`, `[subprocess.go:ErrSandboxUnavailable]`,
  `[subprocess.go:SubprocessParser]`, `[subprocess.go:NewSubprocessParser]`,
  `[subprocess.go:RunParserChild]`,
  `[subprocess.go:SubprocessParser.Preflight]`,
  `[subprocess.go:SubprocessParser.Parse]`: Hosted subprocess parser and Linux
  namespace/chroot/rlimit/seccomp sandbox (`subprocess_linux*.go`,
  `subprocess_bootstrap*_linux.go`, `subprocess_unsupported.go`).

## Invariants

- `[manifest.go:ManifestLoader.Load]`,
  `[materializer.go:Materializer.materializeValidated]`,
  `[materializer.go:ensureMaterializedPath]`: Enforces canonical SHA-256 and
  `MaxCanonicalBytes`/`MaxTotalBytes` bounds, rejects path escapes, restores
  modtimes, chmods files `0o400` and directories `0o500`, and keeps
  `Materialization.Cleanup` mutex-guarded and retryable.
- `[parser.go:ProviderParser.Parse]`, `[parser.go:matchProviderSource]`,
  `[parser.go:stablePathMap.resolve]`: Tombstones short-circuit without
  materialization; host filesystem project discovery is disabled
  (`parser.WithoutFilesystemProjectDiscovery`); worker inodes/devices are
  zeroed and `materialized.Root()` is scrubbed from emitted file paths and
  errors. `[parser.go:matchProviderSource]` restricts hosted (`!localArchive`)
  Pi-family path-keyed (`source.Key == source.DisplayPath`) matching to
  `materialized.EntryPath(sourceEntry)`. `[parser.go:stablePathMap.resolve]`
  skips `parser.ParseVirtualSourcePath` stripping for
  `parser.IsPiRawCaptureAgent` providers (preserving literal `'#'` in
  filenames) and, when `isWindowsClientPath(manifest.Manifest.SourceKey)`
  holds, resolves unambiguous Windows drive/UNC keys and materialized-relative
  keys via `rawpath.PlatformKey`.
- `[worker.go:NewWorker]`, `[worker.go:Worker.processLease]`: Enforces
  `1 <= BatchSize <= MaxClaimBatchSize`,
  `0 < HeartbeatInterval < LeaseDuration`, attempt budget `<= MaxAttempts+1`,
  `AttemptTimeout`-bounded heartbeats (`startHeartbeat`), allowlisted
  diagnostics (`jobErrorDiagnostic`), and preservation of
  `CommittedProjectionError` / `ErrLeaseLost`.
- `[subprocess.go:SubprocessParser.Parse]`, `[subprocess.go:RunParserChild]`,
  `[subprocess_bootstrap_linux.go:raw_parser_close_inherited_fds]`,
  `[subprocess_linux.go:isolateParser]`: Enforces `0 < WallTimeout <= 5m`,
  `"READY\n"` wire handshake, `64 KiB` stderr / `512 MiB` stdout caps, pre-Go
  C constructor FD close (`SYS_close_range`),
  `CLONE_NEWUSER|CLONE_NEWNS|CLONE_NEWNET`, read-only `chroot`, `setrlimit`,
  and `SECCOMP_FILTER_FLAG_TSYNC` BPF syscall allowlisting on
  `linux && cgo && (amd64 || arm64)` (`ErrSandboxUnavailable` elsewhere).

## Side Effects

- `[materializer.go:Materializer.materializeValidated]`,
  `[materializer.go:Materialization.Cleanup]`,
  `[materializer.go:CleanAbandonedMaterializations]`,
  `[subprocess.go:SubprocessParser.execute]`: Create, chmod, and remove
  temporary materialization and sandbox jail directories on disk.
- `[worker.go:Worker.RunBatch]`, `[worker.go:Worker.startHeartbeat]`: Spawn
  per-lease worker goroutines and heartbeat ticker goroutines, mutating job
  leases/retries/failures and projections via injected interfaces.
- `[subprocess.go:runParserProcess]`, `[subprocess.go:RunParserChild]`,
  `[subprocess_bootstrap_linux.go]`, `[subprocess_linux.go:isolateParser]`:
  Spawn `--internal-raw-parser` subprocesses, close inherited FDs `>= 3`,
  mutate mount namespaces, `chroot`, `rlimit`, `PR_SET_NO_NEW_PRIVS`, and
  install process-wide seccomp BPF filters.

## Verification

- Run: `go test -tags fts5 ./internal/rawderive`
