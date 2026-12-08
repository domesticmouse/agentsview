# internal/rawclient

## Overview
Package `rawclient` implements the laptop-side HTTP client for the authenticated raw-ingest transport, covering scoped `avdt_` bearer token exchange, missing-object negotiation, resumable chunked object uploads, manifest-last commits with durable receipts, and hosted raw-sync status queries.

## Interface
- `[client.go:CodeUnauthorized]`, `[client.go:CodeInvalidRequest]`, `[client.go:CodeNotFound]`, `[client.go:CodeConflict]`, `[client.go:CodeMissingObject]`, `[client.go:CodeHeadConflict]`, `[client.go:CodeUploadOffset]`, `[client.go:CodeChecksumMismatch]`, `[client.go:CodeGatewayTimeout]`, `[client.go:CodeInternal]`: Wire error code constants.
- `[client.go:APIError]`, `[client.go:APIError.Error]`, `[client.go:AsAPIError]`: Structured HTTP API error carrying status, code, message, and conflict/offset hint fields.
- `[client.go:Config]`, `[client.go:Client]`, `[client.go:NewClient]`, `[client.go:NewStatusClient]`: Client configuration and constructors (`NewClient` for `negotiate`/`upload`/`commit` scopes; `NewStatusClient` for `status` scope only).
- `[upload.go:Client.MissingObjects]`, `[upload.go:Client.UploadObject]`: Object deduplication negotiation and resumable chunked `PATCH` upload loop.
- `[commit.go:Client.CommitManifest]`: Submits canonical manifest commits and validates returned `rawsync.CommitResult` receipts.
- `[status.go:Client.Status]`: Fetches and presence-validates hosted `rawsync.Status`.

## Invariants
- `[client.go:newClient]`, `[client.go:refuseRedirects]`: Requires valid `BaseURL` with scheme and host plus non-empty `DeviceID` and `Credential`; copies `HTTPClient` (default 10m timeout) and forces `CheckRedirect` to `http.ErrUseLastResponse` so 307/308 redirects cannot replay credentials; defaults `ChunkBytes` to `4 << 20` (clamped to `rawsync.DefaultUploadChunkBytes`) and `TokenMargin` to `1m`.
- `[tokens.go:tokenProvider.token]`, `[tokens.go:tokenProvider.exchange]`, `[client.go:Client.do]`: Serializes token refreshes via a 1-buffered channel; accepts cached tokens only while `time.Now().Add(margin).Before(expires)`; requires `issued.Token != ""` and `issued.DeviceID == p.deviceID`; retries HTTP 401 at most once after invalidating the cached token.
- `[client.go:rawHTTPTransport.Do]`, `[client.go:decodeAPIError]`: Caps error response bodies at `64 KiB` (`maxErrorBodyBytes`); falls back to `CodeInternal` when JSON error decoding fails.
- `[upload.go:Client.MissingObjects]`, `[upload.go:Client.UploadObject]`: Requires canonical `rawsync.ObjectRef` inputs and strictly increasing, subset-valid responses; verifies matching `SHA256`, `Length`, and `uploadID` on start/PATCH responses; prefers `Upload-Offset`/`Upload-Complete` headers; caps consecutive `CodeUploadOffset` adoptions at 8 (`maxUploadOffsetConflicts`); sends a final empty PATCH if `offset == Length` before `complete == true`.
- `[commit.go:Client.CommitManifest]`, `[status.go:Client.Status]`: Requires non-empty `Receipt` passing `rawsync.ValidateCommitResult`; `Status` rejects missing required JSON keys (except designated nullable fields) rather than zero-filling.

## Side Effects
- `[tokens.go:tokenProvider.exchange]`, `[status.go:Client.Status]`, `[upload.go:Client.MissingObjects]`, `[upload.go:Client.UploadObject]`, `[commit.go:Client.CommitManifest]`: Execute outbound HTTP/HTTPS requests signed/wrapped via `requestsign.ClientFromEnvironment`.
- `[upload.go:Client.UploadObject]`: Reads chunk slices from caller-supplied `io.ReaderAt`.
- `[tokens.go:tokenProvider]`: Acquires `sync.Mutex` and channel lock to cache and invalidate bearer tokens and expirations in memory without persisting or logging device credentials.

## Verification
- Run: `go test -tags fts5 ./internal/rawclient`
