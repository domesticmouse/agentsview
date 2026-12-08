# sshremote

## Overview
Implements SSH-based remote synchronization: executing bounded scripts over `ssh`, provisioning/caching compatible remote `agentsview` binaries (from local build or GitHub releases), and serving/consuming zstd-compressed remote-sync protocol operations (`targets`, `manifest`, `archive`, `origin-metadata`).

## Interface
- `[errors.go:CommandError]` `type CommandError struct { ExitCode int; Stderr string; Offline bool; Remote *ServeError }` — Error from a remote SSH command invocation with methods `Error`, `HostUnavailable`, `RemoteRefused`, and `FailureSummary`.
- `[errors.go:ProvisionError]` `type ProvisionError struct { Err error }` — Provisioning failure wrapper with methods `Error`, `Unwrap`, `HostUnavailable`, and `FailureSummary`.
- `[exec.go:Runner]` `type Runner struct { Destination string; SSHPath string }` — Executes shell scripts over `ssh` with `Output` and `Stream`.
- `[identity.go:LocalBuild]` `type LocalBuild struct { Version string; Executable string }` — Computes release (`ReleaseID`) or content-addressed (`ContentID`) identifiers for the local binary.
- `[process.go:RunServeProcess]` `func RunServeProcess(op Op, stdin io.Reader, stderr io.Writer) int` — Remote `remote-sync serve` process entrypoint returning process exit status.
- `[process.go:WriteProbe]` `func WriteProbe(w io.Writer, version string) error` — Writes JSON `ProbeResult` to `w`.
- `[protocol.go:Op]` `type Op string` — Remote-sync operation (`OpTargets`, `OpManifest`, `OpArchive`, `OpOriginMetadata`) parsed by `ParseOp`.
- `[protocol.go:ErrorCode]` `type ErrorCode string` — Structured error codes (`CodeIncompatibleProtocol`, `CodeForbidden`, `CodeUnsupported`, `CodeInternal`) carried in `ServeError` (with `ServeExitCode = 2`) alongside `ProbeResult`.
- `[provision.go:Provisioner]` `type Provisioner struct { Runner Runner; Build LocalBuild; DataDir string; Host string; Progress func(detail string) }` — Discovers, verifies protocol compatibility, or installs a remote `agentsview` binary via `Ensure`.
- `[serve.go:Serve]` `func Serve(ctx context.Context, op Op, cfg config.Config, in io.Reader, out io.Writer) error` — Validates request/protocol/source-publishing rules and streams a zstd-compressed response for `op`.
- `[source.go:Source]` `type Source struct` — Remote-sync client (`NewSource`, `ReportProgress`, `Targets`, `Manifest`, `Archive`, `OriginMetadata`) communicating with a remote host over SSH.

## Invariants
- `[errors.go:newCommandError]` `Offline` is matched against `offlinePatterns` only when `ExitCode == 255` (`sshConnectionFailed`); `Remote` is parsed from the last non-empty stderr line only when `ExitCode == ServeExitCode` (`2`) and `ServeError.Code != ""`; `[errors.go:CommandError.RemoteRefused]` is true only for `CodeForbidden`; `[errors.go:ProvisionError.HostUnavailable]` always returns `false`; `[errors.go:summaryText]` strips CSI/OSC ANSI escapes, converts tabs to spaces, removes non-printable/invalid UTF-8, and truncates to `300` bytes.
- `[exec.go:validateScript]` Rejects remote scripts containing `'`, newlines, `!`, or `\` before wrapping in `sh -c '...'`; `[exec.go:Runner.command]` defaults empty `SSHPath` to `"ssh"`, sets `-T`, `BatchMode=yes`, `ConnectTimeout=10`, `Compression=no`, `ServerAliveInterval=15`, `ServerAliveCountMax=4`, `LC_ALL=C`, and `cmd.WaitDelay = 10s`.
- `[exec.go:boundedBuffer]` Retains at most the trailing `32 KiB` (`maxCapturedStderr`) of stderr; `[exec.go:commandStream.Close]` waits for `ssh` exit status only after `Read` reaches `io.EOF`, otherwise killing the child and returning `errStreamAbandoned`.
- `[identity.go:LocalBuild.ReleaseID]` Matches `^v?[0-9]+\.[0-9]+\.[0-9]+$` and normalizes with leading `"v"`; `[identity.go:LocalBuild.ContentID]` sanitizes non-`[0-9A-Za-z._+-]` characters to `'_'` (default `"unknown"`) and appends the first 16 hex chars of the executable SHA-256.
- `[protocol.go:ParseOp]` Accepts only `"targets"`, `"manifest"`, `"archive"`, or `"origin-metadata"`; `[process.go:reportServeError]` writes one JSON `ServeError` line to stderr and returns `ServeExitCode` (`2`).
- `[provision.go:requireIdentity]` Accepts only `^[0-9A-Za-z._+-]+$`; `[provision.go:Provisioner.Ensure]` selects only a binary whose `ProbeResult.ProtocolVersion == remotesync.ProtocolVersion` (preferring cached releaseID, cached contentID, then `PATH`); `[provision.go:Provisioner.install]` falls back to streaming the local executable only when release download is unavailable and remote platform matches `localPlatform()`.
- `[release.go:parsePlatform]` Only Linux/Darwin and `amd64`/`x86_64` or `arm64`/`aarch64` are supported; `[release.go:lockCacheDir]` serializes per-version cache directory operations in-process; `[release.go:releaseFetcher.Fetch]` verifies tarball SHA-256 digests against `SHA256SUMS` and maps HTTP 404 to `errReleaseNotFound`.
- `[serve.go:Serve]` Caps JSON request reads at `64 MiB` (`maxServeRequestBytes`), requires `req.ProtocolVersion == remotesync.ProtocolVersion` (`CodeIncompatibleProtocol`), refuses to serve when `db.ArchiveOnlyAt(ctx, cfg.DBPath)` is true (`CodeForbidden`), and compresses responses at `zstd.SpeedDefault`.
- `[source.go:Source.ensure]` Guarded by `s.mu`; runs `Provisioner.Ensure` once per `Source`, allowing at most one reprovision retry (`s.reprovisioned`) on `binaryMissingExit` (`69`) with `Remote == nil`.
- `[source.go:zstdChecked.Read]` Fails with `errShellOutput` on non-zstd output (`>= 4` bytes not starting with `0x28 0xb5 0x2f 0xfd`); `[source.go:decodeTargets]` rejects decompressed `OpTargets` payloads over `64 MiB` (`maxTargetsBytes`); `[source.go:Source.startArchive]` peeks 1 byte before returning `*remotesync.ArchiveStream`.
- `[stdout_unix.go:pollableStdout]` Duplicates fd 1 via `F_DUPFD_CLOEXEC` and clears `O_NONBLOCK` on restore; `[stdout_other.go:pollableStdout]` is a no-op on non-Unix platforms.

## Side Effects
- `[exec.go:Runner.Stream]` Spawns `ssh` subprocesses via `consolewindow.CommandContext`, writes stdin, captures stderr, reads stdout, and kills abandoned child processes.
- `[identity.go:executableHash]` Stats and reads the local executable on disk and caches SHA-256 digests in package-global `hashCache` under `hashCacheMu`.
- `[process.go:RunServeProcess]` Registers OS signal handlers (`SIGPIPE`, `SIGHUP`/`SIGINT`/`SIGTERM`), mutates fd 1 non-blocking mode via `pollableStdout`, loads local config via `config.LoadReadOnlyFor`, and writes JSON errors to stderr.
- `[release.go:releaseFetcher.Fetch]` Mutates package-level `cacheDirLocks`, makes outbound HTTP GET requests, creates `<CacheDir>/<version>` (`0700`), writes temporary `.download-*` files, and atomically replaces `SHA256SUMS` and tarballs.
- `[provision.go:Provisioner.Ensure]` Runs probe and install scripts over SSH, downloads/caches tarballs under `DataDir/ssh-binaries`, invokes `Provisioner.Progress`, installs binaries under `$HOME/.cache/agentsview/bin/$id/agentsview` (`0755`), updates `.last-used` timestamps, and prunes stale `.tmp-*` (`>1d`) and unused cached dirs (`>30d`).
- `[serve.go:Serve]` Spawns a request-reader goroutine, opens `cfg.DBPath` read-only via `db.ArchiveOnlyAt`, reads `remotesync` data, and writes zstd frames to `out`.
- `[source.go:Source]` Mutates `Source` state under `s.mu`, invokes `Provisioner.Ensure` / `Progress`, opens SSH streams, and drains trailing bytes to `io.Discard`.

## Verification
- Run: `go test -tags fts5 ./internal/sshremote`
