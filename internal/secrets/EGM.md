# secrets

## Overview

Provides pure-Go secret detection, verification, and redaction across plain
text, sliding windows, JSON documents, and JSONL streams. Defines 16 anchored
and heuristic detection rules, false-positive filters, ruleset version hashing,
and an optional startup-enabled fixture hash deny-list.

## Interface

- `ConfidenceDefinite`, `ConfidenceCandidate`: Confidence level constants
  (`"definite"`, `"candidate"`) `[secrets.go:ConfidenceDefinite]`,
  `[secrets.go:ConfidenceCandidate]`.
- `Match`: Secret finding struct (`Rule`, `Confidence`, `Start`, `End`, `Index`,
  `Redacted`) `[secrets.go:Match]`.
- `Scan(text string) []Match`: Runs all rules, suppresses candidate matches
  overlapping definite matches or strictly contained in longer candidates,
  applies the optional fixture deny-list, sorts, and indexes findings
  `[secrets.go:Scan]`.
- `ScanDefinite(text string) []Match`: Runs only definite rules, applies the
  optional fixture deny-list, sorts, and indexes findings
  `[secrets.go:ScanDefinite]`.
- `Redact(text string) string`: Masks all raw and whitespace-unescaped secret
  spans in `text` while preserving `asset://<64-hex>` paths
  `[secrets.go:Redact]`.
- `RedactWindow(full string, lo, hi int) string`: Clamps `[lo, hi)`, widens
  bounds to avoid splitting secret spans at window edges, and masks
  `full[lo:hi]` `[secrets.go:RedactWindow]`.
- `RedactJSON(text string) string`: Decodes JSON strings (recursing into
  embedded JSON objects/arrays), masks secret spans inside changed string
  values, and falls back to `Redact` on malformed/truncated JSON
  `[json.go:RedactJSON]`.
- `RedactJSONLines(text string) string`: Redacts complete single-value JSON
  lines independently via `RedactJSON`, or falls back to `RedactJSON` /
  `Redact` across the whole payload `[json.go:RedactJSONLines]`.
- `Verify(ruleName, source string, start, end int) bool`: Verifies bounds and
  confirms `Scan(source)` emits the exact matching rule and byte offsets
  `[rules.go:Verify]`.
- `RulesVersion() string`: Returns SHA-256 hex digest of
  `rulesAlgorithmVersion`, `"full"` scope, all rules, and sorted fixture
  hashes `[rules.go:RulesVersion]`.
- `DefiniteRulesVersion() string`: Returns SHA-256 hex digest of
  `rulesAlgorithmVersion`, `"definite"` scope, definite rules, and sorted
  fixture hashes `[rules.go:DefiniteRulesVersion]`.
- `ActiveRulesVersions() []string`: Returns deduplicated active ruleset hashes
  (`RulesVersion()`, `DefiniteRulesVersion()`)
  `[rules.go:ActiveRulesVersions]`.
- `ReplaceableRulesVersions() []string`: Returns `DefiniteRulesVersion()` plus
  historical shipped scan hashes (`supersededRulesVersions` for `v5`, `v6`,
  `v7`) whose findings a full scan may replace
  `[rules.go:ReplaceableRulesVersions]`.
- `EnableFixtureDeny()`: Enables suppression of SHA-256 matches in the built-in
  test-fixture deny-list during `Scan` and `ScanDefinite`
  `[test_fixtures.go:EnableFixtureDeny]`.

## Invariants

- Raw scan output is ordered by `Start` ascending, then `End` descending; `Scan`
  and `ScanDefinite` assign contiguous `0..n-1` `Index` values
  `[secrets.go:Scan]`, `[secrets.go:ScanDefinite]`.
- `Scan` suppresses `ConfidenceCandidate` matches overlapping any
  `ConfidenceDefinite` match or strictly contained in a longer
  `ConfidenceCandidate`; `ConfidenceDefinite` matches are never suppressed
  `[secrets.go:Scan]`.
- `Redact` and `RedactWindow` mask all raw matches (without candidate
  suppression) plus 1:1 offset-preserving unescaped-whitespace (`\n`, `\r`,
  `\t`) shadow matches, while excluding `asset://` + 64 lowercase hex
  character paths `[secrets.go:Redact]`, `[secrets.go:RedactWindow]`.
- `RedactWindow` clamps `lo`/`hi` to `[0, len(full)]`, returns `""` when
  `lo >= hi`, and widens bounds iteratively to a fixpoint so no secret span
  straddles an edge `[secrets.go:RedactWindow]`.
- `Verify` returns `false` if `start < 0 || end > len(source) || start >= end`
  `[rules.go:Verify]`.
- `RedactJSON` configures JSON tokenization with `AllowDuplicateNames(true)` and
  `AllowInvalidUTF8(true)` `[json.go:RedactJSON]`.
- Heuristic and vendor validators enforce minimum Shannon entropy (`>= 3.5` on
  `>= 20` non-`=` bytes), PEM body thresholds (`>= 48` non-whitespace bytes,
  `>= 99%` base64), and repeating-block / monotone-run / placeholder
  rejections `[rules.go:rules]`.
- `RulesVersion` and `DefiniteRulesVersion` include explicit `"full"` vs
  `"definite"` scope tags in their SHA-256 inputs to prevent digest
  collisions; `ReplaceableRulesVersions` combines `DefiniteRulesVersion()`
  with `supersededRulesVersions` (`v5`, `v6`, `v7` full and definite stamps)
  so full-scan backfills only replace findings from known replaceable scans
  rather than newer binaries `[rules.go:RulesVersion]`,
  `[rules.go:DefiniteRulesVersion]`, `[rules.go:ReplaceableRulesVersions]`.

## Side Effects

- Spawns one goroutine per rule via `sync.WaitGroup.Go` when scanning inputs of
  at least `1 << 20` bytes `[secrets.go:Scan]`.
- `EnableFixtureDeny` mutates process-wide `atomic.Bool` state affecting
  subsequent `Scan` and `ScanDefinite` calls
  `[test_fixtures.go:EnableFixtureDeny]`.
- Panics in OpenAI key masking if invoked on a match lacking an `sk-svcacct-`,
  `sk-admin-`, or `sk-proj-` prefix `[rules.go:rules]`.

## Verification

- Run: `go test -tags fts5 ./internal/secrets`
