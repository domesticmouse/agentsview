# internal/mcpdiscovery

## Overview
Package `mcpdiscovery` publishes and lists runtime discovery metadata and bearer token paths for local AgentsView HTTP MCP listeners inside a private directory using `go.kenn.io/kit/daemon` and `go.kenn.io/kit/safefileio` `[discovery.go:Publish]`, `[discovery.go:List]`.

## Interface
- `Endpoint` (`PID int`, `Transport string`, `URL string`, `BackendURL string`, `TokenPath string`) `[discovery.go:Endpoint]`
- `Publish(directory, address, token, backendURL string) (func() error, error)` `[discovery.go:Publish]`
- `List(directory string) ([]Endpoint, error)` `[discovery.go:List]`

## Invariants
- `Publish` normalizes unspecified IP hosts (`0.0.0.0` -> `127.0.0.1`, other unspecified -> `::1`), sets `URL` to `"http://" + net.JoinHostPort(host, port) + "/mcp"`, creates `directory` with mode `0o700`, writes non-empty `token` to a separate `mcp-token-*` file (never storing the raw token in `Endpoint`), and cleans up the token file on failure or when the returned cleanup closure runs `[discovery.go:Publish]`.
- `List` is purely observational: it returns an empty slice when `directory` does not exist (`os.ErrNotExist`), validates private directory permissions via `safefileio.ValidatePrivateDir`, and returns only live `agentsview-mcp` records (`daemon.RuntimeProcessAlive`) with `Transport: "http"` `[discovery.go:List]`.

## Side Effects
- Filesystem I/O: `Publish` creates `directory` (`os.MkdirAll`), creates/writes `mcp-token-*` temp files (`os.CreateTemp`), writes runtime metadata (`daemon.RuntimeStore.Write`), and removes both record and token files on rollback or cleanup (`os.Remove`) `[discovery.go:Publish]`.
- Directory & process inspection: `List` calls `os.Stat`, `safefileio.ValidatePrivateDir`, `daemon.RuntimeStore.List`, and `daemon.RuntimeProcessAlive` `[discovery.go:List]`.

## Verification
- Run: `go test -tags fts5 ./internal/mcpdiscovery`
