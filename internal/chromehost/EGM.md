# internal/chromehost

## Overview

Package `chromehost` defines the Chrome Native Messaging binary length-prefixed
framing codec and protocol constants (`frame.go`), along with OS-specific native
messaging host manifest paths, launcher script generation/matching, and
bounded-length Unix socket path selection (`install.go`) for the
`io.kenn.agentsview` host.

## Interface

- Framing & Protocol (`frame.go`):
    - `const FrameLimit = 64 << 20` `[frame.go:FrameLimit]` — Maximum frame
      payload size (64 MiB).
    - `const Version = 2` `[frame.go:Version]` — Wire encoding and request field
      protocol version shared with the Chrome extension.
    - `const UnsupportedBrowserFetchPath = "Unsupported browser fetch path"`
      `[frame.go:UnsupportedBrowserFetchPath]` — Extension error string synced
      with `frontend/chrome-extension/worker.js`.
    - `var ErrCompatibility` `[frame.go:ErrCompatibility]` — Recovery guidance
      instructing daemon restart, `agentsview source chrome setup`, extension
      reload, and re-sync.
    - `func ReadFrame(reader io.Reader) ([]byte, error)` `[frame.go:ReadFrame]` —
      Reads a 4-byte `binary.NativeEndian` length prefix followed by payload
      bytes.
    - `func WriteFrame(writer io.Writer, body []byte) error`
      `[frame.go:WriteFrame]` — Writes a 4-byte `binary.NativeEndian` length
      prefix followed by `body`.
- Installation Paths, Launchers & Socket Paths (`install.go`):
    - `const NativeHost = "io.kenn.agentsview"` `[install.go:NativeHost]`
    - `func ConfigRoot(home string) string` `[install.go:ConfigRoot]` — Resolves
      Chrome config root from `$CHROME_CONFIG_HOME`, `$XDG_CONFIG_HOME`, or
      `<home>/.config/google-chrome`.
    - `func ManifestPath(dataDir, home string) string` `[install.go:ManifestPath]`
      — Returns OS-specific `NativeMessagingHosts/io.kenn.agentsview.json` path.
    - `func LauncherPath(dataDir string) string` `[install.go:LauncherPath]` —
      Returns `<dataDir>/chrome/host` (with `.cmd` on `windows`).
    - `func BuildLauncher(executable, socket, platform string) string`
      `[install.go:BuildLauncher]` — Generates a `windows` batch or POSIX
      `#!/bin/sh` (`exec`) script invoking `chrome-host --socket <socket>`.
    - `func LauncherTargets(launcher, socket, platform string) bool`
      `[install.go:LauncherTargets]` — Checks whether `launcher` invokes
      `chrome-host --socket` with the properly escaped socket path.
    - `func MissingProgram(dataDir string) string` `[install.go:MissingProgram]` —
      Reads `LauncherPath(dataDir)` and returns the missing executable path
      referenced by an unmodified generated launcher.
    - `func MissingLauncherProgram(launcher string) string`
      `[install.go:MissingLauncherProgram]` — Reports a missing executable path
      referenced by an unmodified generated launcher for `runtime.GOOS`.
    - `func CheckProgram(program string) error` `[install.go:CheckProgram]` —
      Stats `program` and returns a recovery error if missing (`fs.ErrNotExist`
      / `syscall.ENOTDIR`) or the underlying `os.Stat` error otherwise.
    - `func SocketPath(dataDir string) (string, error)` `[install.go:SocketPath]`
      — Selects `<abs(dataDir)>/chrome/host.sock` or a hashed fallback under
      `$XDG_RUNTIME_DIR` / `os.TempDir()`.

## Invariants

- **Frame length & endianness**: `ReadFrame` and `WriteFrame` enforce
  `size <= FrameLimit` (`64 << 20`) and encode/decode the 4-byte length prefix
  in `binary.NativeEndian` `[frame.go:ReadFrame]`, `[frame.go:WriteFrame]`.
  `WriteFrame` returns `io.ErrShortWrite` if `writer.Write` writes `0, nil`
  `[frame.go:WriteFrame]`.
- **Extension protocol sync**: `Version` (`2`) and `UnsupportedBrowserFetchPath`
  must stay synchronized with `frontend/chrome-extension/worker.js`
  `[frame.go:Version]`, `[frame.go:UnsupportedBrowserFetchPath]`.
- **Platform quoting**: `launcherArg` wraps arguments in `"` (escaping `%` ->
  `%%`) when `platform == "windows"` and in `'` (escaping `'` -> `'"'"'`)
  otherwise `[install.go:BuildLauncher]`, `[install.go:LauncherTargets]`.
- **Unix socket length & directory privacy**: `SocketPath` requires
  `len(path) < 104` (`maxSocketPath`); when `<abs(dataDir)>/chrome/host.sock`
  exceeds 103 bytes, fallback roots on non-Windows platforms must satisfy
  `safefileio.ValidatePrivateDir(root)` `[install.go:SocketPath]`.

## Side Effects

- **Stream I/O**: `ReadFrame` and `WriteFrame` read from/write to the supplied
  `io.Reader` / `io.Writer` `[frame.go:ReadFrame]`, `[frame.go:WriteFrame]`.
- **Environment & filesystem checks**: `ConfigRoot` reads `CHROME_CONFIG_HOME`
  and `XDG_CONFIG_HOME` `[install.go:ConfigRoot]`; `SocketPath` reads
  `XDG_RUNTIME_DIR` and `os.TempDir()`, resolves `filepath.Abs`, and calls
  `safefileio.ValidatePrivateDir` on non-Windows fallback directories
  `[install.go:SocketPath]`; `MissingProgram` calls `os.ReadFile` on
  `LauncherPath(dataDir)` and (via `MissingLauncherProgram`) `os.Stat` on the
  parsed executable, and `CheckProgram` calls `os.Stat` on `program`
  `[install.go:MissingProgram]`, `[install.go:MissingLauncherProgram]`,
  `[install.go:CheckProgram]`.

## Verification

- Run: `go test -tags fts5 ./internal/chromehost`
