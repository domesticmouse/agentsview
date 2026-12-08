# remotesource

## Overview
Constructs the transport-specific `remotesync.Source` implementation (`HTTPSource` or SSH-provisioned source) for a configured `config.RemoteHost`.

## Interface
- `Options`: Configuration struct with `Version` (collector build version) and `DataDir` (directory storing the downloaded release cache for SSH hosts) `[remotesource.go:Options]`.
- `For(rh config.RemoteHost, opts Options) (remotesync.Source, error)`: Returns a `remotesync.HTTPSource` for empty or `"http"` transport, or constructs an `sshremote.Source` backed by the running executable for `"ssh"` transport `[remotesource.go:For]`.

## Invariants
- Empty `rh.Transport` defaults to `config.RemoteTransportHTTP` `[remotesource.go:For]`.
- HTTP transport requires a non-empty `rh.Token`, returning an error otherwise `[remotesource.go:For]`.
- Any `rh.Transport` other than `""`, `config.RemoteTransportHTTP`, or `config.RemoteTransportSSH` is rejected with an error `[remotesource.go:For]`.
- SSH transport requires `os.Executable()` to resolve without error `[remotesource.go:For]`.

## Side Effects
- Calls `os.Executable()` and initializes an `sshremote.Provisioner`-backed source when `rh.Transport` is `config.RemoteTransportSSH` `[remotesource.go:For]`.

## Verification
- Run: `go test -tags fts5 ./internal/remotesource`
