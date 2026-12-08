# internal/parsertest

## Overview
Package `parsertest` provides shared test-fixture helpers for temporarily registering stub `parser.AgentDef` entries in `internal/parser`, alongside SQLite schema fixtures in `./hermesfixture/EGM.md`.

## Interface
- `[parsertest.go:StubAgentDefs]`: Clones `parser.Registry`, appends the supplied `parser.AgentDef` values, and registers `tb.Cleanup` to restore the original registry slice.
- `./hermesfixture/EGM.md`: Synthetic SQLite state and usage-ledger schema fixtures (`CreateLedger`, `CreateWatcherSchema`, `OpenState`) mirroring the pinned Hermes schema.

## Invariants
- `[parsertest.go:StubAgentDefs]`: Calls `tb.Helper()`. Because `parser.Registry` is an unsynchronized package-level slice, callers must not invoke `StubAgentDefs` in parallel with tests that read `parser.Registry`.

## Side Effects
- `[parsertest.go:StubAgentDefs]`: Mutates the package-global `parser.Registry` slice for the duration of the test and restores the prior slice via `tb.Cleanup`.

## Verification
- Run: `go test -tags fts5 ./internal/parsertest/...`
