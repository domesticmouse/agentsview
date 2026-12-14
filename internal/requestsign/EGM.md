# requestsign

## Overview

Implements AgentsView's strict RFC 9421 HMAC-SHA256 HTTP request signing and
verification profile, including outbound `http.Client` wrapping,
environment-based client configuration, private key/policy file validation via
`secretref` and OS-specific permission checks, SQLite-backed durable nonce
replay protection validated via `safefileio`, and inbound `http.Handler`
verification middleware.

## Interface

- `MaxBodyBytes`, `MaxHeaderBytes`: Protocol limits of 4 MiB for bodies and 16
  KiB for headers/URIs `[profile.go:MaxBodyBytes]`,
  `[profile.go:MaxHeaderBytes]`.
- `ErrInvalid`, `ErrReplay`: Sentinel errors for signature validation failures
  and replay/replay-store failures `[profile.go:ErrInvalid]`,
  `[profile.go:ErrReplay]`.
- `Key`: Signing key record (`ID`, `Secret`, `Grant`, `DeviceID`)
  `[profile.go:Key]`.
- `Signer`, `NewSigner(baseURL string, key Key) (*Signer, error)`: Outbound
  request signer pinned to an HTTPS base URL `[client.go:Signer]`,
  `[client.go:NewSigner]`.
- `Signer.Sign(r *http.Request) error`,
  `Signer.Client(client *http.Client) (*http.Client, error)`: Signs individual
  requests and returns a redirect-disabled HTTPS `http.Client` wrapping
  `Transport` `[client.go:Signer.Sign]`, `[client.go:Signer.Client]`.
- `ClientFromEnvironment(baseURL string, client *http.Client) (*http.Client, error)`,
  `SignsFromEnvironment(baseURL string) bool`: Configures signing from
  `AGENTSVIEW_SIGNING_URL`, `AGENTSVIEW_SIGNING_KEY_ID`, and
  `AGENTSVIEW_SIGNING_KEY_FILE` `[client.go:ClientFromEnvironment]`,
  `[client.go:SignsFromEnvironment]`.
- `Policy`, `PolicyKey`,
  `ReadPolicy(file string) (Policy, map[string]Key, error)`: Loads and
  validates JSON signing policy files and referenced key secrets
  `[keys.go:Policy]`, `[keys.go:PolicyKey]`, `[keys.go:ReadPolicy]`.
- `ReadSecret(path string) ([]byte, error)`,
  `GenerateSecretFile(path string) error`: Reads private base64 secrets
  (`>= 64` decoded bytes, `<= 4096` encoded bytes) and exclusively creates
  64-byte random secret files via `secretref.EnsureFile`
  `[keys.go:ReadSecret]`, `[keys.go:GenerateSecretFile]`.
- `Replay`, `InitReplay(ctx context.Context, path string) error`,
  `OpenReplay(ctx context.Context, path string) (*Replay, error)`,
  `Replay.Admit(...) error`, `Replay.Close() error`: SQLite-backed nonce
  replay store with monotonic highwater enforcement `[replay.go:Replay]`,
  `[replay.go:InitReplay]`, `[replay.go:OpenReplay]`,
  `[replay.go:Replay.Admit]`, `[replay.go:Replay.Close]`.
- `VerifyConfig`, `Verifier`,
  `NewVerifier(cfg VerifyConfig) (*Verifier, error)`,
  `Verifier.Wrap(next http.Handler, authenticate func(http.Handler) http.Handler, authorize func(Key, *http.Request) bool) http.Handler`:
  Inbound signature, concurrency, body-digest, authorization, and
  replay-admission middleware `[verify.go:VerifyConfig]`,
  `[verify.go:Verifier]`, `[verify.go:NewVerifier]`,
  `[verify.go:Verifier.Wrap]`.

## Invariants

- `Signature-Input` must match the fixed `sig1` covered component list
  (`@method`, `@target-uri`, `content-digest`, `content-type`,
  `authorization`, `x-agentsview-device-id`, `upload-offset`,
  `x-agentsview-search-intent`), `alg="hmac-sha256"`, canonical integer
  timestamps (`expires - created <= 30s`, `created <= now + 5s`,
  `now < expires` at receipt, admission before `expires + 150s`), a 24-byte
  `base64.RawURLEncoding` nonce, and a `safeID` key ID
  `[profile.go:ErrInvalid]`, `[replay.go:Replay.Admit]`,
  `[verify.go:Verifier.Wrap]`.
- Base URLs must use `https` with a hostname and no userinfo, query, fragment,
  opaque data, or uncleaned `//` paths; targets reject `%`, `\`, `//`,
  uncleaned paths, `> 16 KiB` headers/URIs, `Trailer`/`Content-Encoding`
  headers, duplicate covered/signature headers, CR/LF in values, post-read
  trailers, and bodies `> 4 MiB` `[profile.go:MaxBodyBytes]`,
  `[profile.go:MaxHeaderBytes]`, `[client.go:Signer.Sign]`,
  `[verify.go:Verifier.Wrap]`.
- `Verifier.Wrap` requires loopback `RemoteAddr`, relative request targets
  matching the `ExternalURL` prefix, `RequestURI == URL.RequestURI()`, and
  re-verifies the key, grant, `DeviceID`, and `authorize` callback after
  reading the body and before `Replay.Admit` `[verify.go:Verifier.Wrap]`.
- `Signer.Client` rejects TLS `< 1.2` or `InsecureSkipVerify` transports and
  disables HTTP redirects (`http.ErrUseLastResponse`); `ClientFromEnvironment`
  requires all three `AGENTSVIEW_SIGNING_*` env vars together and rejects
  scheme downgrades or path mismatches `[client.go:Signer.Client]`,
  `[client.go:ClientFromEnvironment]`.
- `NewSigner` enforces `safeID.MatchString(key.ID)` and `>= 64`-byte secrets;
  `ReadSecret` requires `>= 64` decoded bytes and rejects encoded secrets
  exceeding `4096` bytes (`len(encoded) > 4096`); `ReadPolicy` rejects unknown
  JSON fields, trailing tokens, missing `ReplayDB`, `0` or `> 64` keys,
  duplicate IDs, unknown grants, and `"contributor"` keys without `DeviceID`
  `[client.go:NewSigner]`, `[keys.go:ReadSecret]`, `[keys.go:ReadPolicy]`.
- `OpenReplay` requires a private non-symlink regular file (`os.Lstat`,
  `info.Mode().IsRegular()`, `safefileio.ValidatePrivateCurrentUserFile`),
  whereas `ReadSecret` and `ReadPolicy` (via `readPrivate`) validate path
  whitespace with `checkPath`, enforce `Perm()&0o077 == 0` via
  `requireOwnerOnly` (`os.Stat`) on non-Windows hosts, and resolve the file
  with `secretref.Ref{File: path}.Resolve()` `[keys.go:readPrivate]`,
  `[keys.go:checkPath]`, `[keys.go:requireOwnerOnly]`, `[keys.go:ReadSecret]`,
  `[keys.go:ReadPolicy]`, `[replay.go:OpenReplay]`.
- `OpenReplay` verifies `PRAGMA application_id == 0x41565347` read-only before
  `rw` open, `signing_state` (`version=1`, 1 row, `highwater >= 0`),
  `signing_nonces <= 100000`, and `PRAGMA quick_check == "ok"`; `Replay.Admit`
  rejects `now.Unix() < highwater`, capacity `>= 100000`, or duplicate
  `(key_id, sha256(nonce))` `[replay.go:OpenReplay]`,
  `[replay.go:Replay.Admit]`.

## Side Effects

- Reads secret and policy files (`secretref.Ref.Resolve`), exclusively creates
  private secret files via `secretref.EnsureFile` and replay DB files via
  `safefileio.CreatePrivateFile`, and `fsync`s the replay parent directory on
  non-Windows (`syncReplayDirectory`) `[keys.go:GenerateSecretFile]`,
  `[keys.go:ReadPolicy]`, `[replay.go:InitReplay]`.
- Opens single-connection immediate-locking SQLite databases (`signing_state`,
  `signing_nonces`), runs `PRAGMA quick_check`, deletes expired nonces,
  inserts `sha256(nonce)` rows, and advances `highwater`
  `[replay.go:OpenReplay]`, `[replay.go:Replay.Admit]`.
- Reads `AGENTSVIEW_SIGNING_*` environment variables and `crypto/rand` entropy
  `[client.go:ClientFromEnvironment]`, `[client.go:Signer.Sign]`,
  `[keys.go:GenerateSecretFile]`.
- Mutates HTTP requests/headers, buffers bodies up to 4 MiB, sets/clears
  connection read deadlines (`2m`), gates concurrency via bounded channel
  slots (`32` handlers, `8` streams, `8` verifications, `8` body reads), and
  writes HTTP error responses (`401`, `403`, `408`, `409`, `413`, `503`)
  `[client.go:Signer.Sign]`, `[verify.go:Verifier.Wrap]`.

## Verification

- Run: `go test -tags fts5 ./internal/requestsign`
