# API Client Generator Scripts (`frontend/scripts`)

## Overview

Code-generation CLI script that exports the backend OpenAPI specification
(`openapi.yaml`), generates the Go client (`internal/apiclient/client.gen.go`)
and Orval TypeScript fetch client (`frontend/src/lib/api/generated`), formats
generated TypeScript files, and optionally verifies generated artifacts are up
to date.

## Interface

- `[generate-api-client.mjs]` — executable Node script (no module exports)
- `[generate-api-client.mjs:--check]` — CLI flag that fails if regenerated files
  differ from prior on-disk contents
- `[generate-api-client.mjs:--check-if-go-available]` — CLI flag enabling
  `--check` when `go` is on `PATH`, or warning and exiting `0` if `go` is
  unavailable (`ENOENT`)

## Invariants

- `[generate-api-client.mjs:run]`: Fails immediately if any child process errors
  or exits non-zero.
- `[generate-api-client.mjs:replaceCounted]`: Requires exact regex match counts
  when patching generated Go types (`4` required tags and `4` validator checks
  on `SessionToolSequenceCall`, `1` `SessionToolSequenceCall` struct block).
- `[generate-api-client.mjs:operationName]`: Throws
  `"Every API operation must have an operationId"` if any OpenAPI path
  operation lacks `operationId`.
- `[generate-api-client.mjs:dropBinaryContentEncoding]`: Strips
  `contentEncoding === "binary"` recursively so Orval emits `Blob | File`
  rather than `string`.
- `[generate-api-client.mjs:rawResponseMediaTypes]`: Operations producing
  `text/event-stream`, `text/html`, `text/markdown`,
  `application/octet-stream`, or `application/x-tar` use the `orvalRequest`
  mutator returning raw `Response`; all other operations use `orvalFetch`.
- `[generate-api-client.mjs:maxFormatArgsLength]`: Chunks `vp fmt` arguments
  under `30_000` characters to stay within Windows command-line limits.
- `[generate-api-client.mjs:--check]` /
  `[generate-api-client.mjs:--check-if-go-available]`: Throws if
  `openapi.yaml`, any `.ts` file in `frontend/src/lib/api/generated`, or
  `internal/apiclient/client.gen.go` changes across regeneration.

## Side Effects

- `[generate-api-client.mjs:run]` /
  `[generate-api-client.mjs:--check-if-go-available]`: Spawns `go version`,
  `go run ./internal/pricing/cmd/litellm-snapshot -restore` (restoring
  `litellm_snapshot.json.gz`), `go run ./cmd/agentsview openapi --yaml`,
  `go tool oapi-codegen`, `go run ./cmd/agentsview openapi`, and `vp fmt`.
- `[generate-api-client.mjs:writeIndex]` / `[generate-api-client.mjs]`: Deletes
  `frontend/src/lib/api/generated` (`rmSync`), writes `openapi.yaml`,
  `internal/apiclient/client.gen.go`, Orval-generated TypeScript modules, and
  `frontend/src/lib/api/generated/index.ts`, and formats generated `.ts` files
  in place.
- `[generate-api-client.mjs:--check-if-go-available]`: Logs via `console.warn`
  and calls `process.exit(0)` when `go` is absent.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
