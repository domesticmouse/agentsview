# cmd/benchgate

## Overview
Standalone CLI regression gate (`package main`) that compares baseline and candidate `go test -bench` output files (`-old` vs `-new`), tidies units (`ns/op` to `sec/op`, `MB/s` to `B/s`) via `golang.org/x/perf/benchfmt`, computes median summaries and Mann-Whitney U significance via `benchmath.AssumeNothing`, and exits non-zero when regressions or candidate capture/configuration issues occur.

## Interface
- `[main.go:main]` Entrypoint parsing flags, loading both benchmark files, comparing gated metrics, and exiting with status `0`, `1`, or `2`.
- `[main.go:parseFlags]` CLI flags:
  - `-old` (`string`, required): baseline `go test -bench` output file path.
  - `-new` (`string`, required): candidate `go test -bench` output file path.
  - `-max-time-ratio` (`float64`, default `2.0`): maximum ratio for significant `sec/op` median regressions.
  - `-max-alloc-ratio` (`float64`, default `1.25`): maximum ratio for worst-run `allocs/op` regressions.
  - `-max-bytes-ratio` (`float64`, default `1.35`): maximum ratio for significant `B/op` median regressions.
  - `-time-floor-ns` (`float64`, default `100_000`): baseline nanosecond floor below which `sec/op` is not gated (converted to `floor / 1e9` seconds).
  - `-alloc-floor` (`float64`, default `64`): baseline floor below which `allocs/op` is not gated.
  - `-bytes-floor` (`float64`, default `16_384`): baseline floor below which `B/op` is not gated.
- `[main.go:minSignificanceSamples]` Constant (`5`): minimum sample count required per side for significance-gated metrics (`sec/op`, `B/op`).
- `[main.go:benchSamples]`, `[main.go:gate]`, `[main.go:violation]`, `[main.go:configIssue]`, `[main.go:results]`, `[main.go:flags]` Internal types modeling parsed benchmark samples, per-unit gate definitions, violations, and comparison output.
- `[main.go:parseFile]`, `[main.go:parseBench]`, `[main.go:compare]`, `[main.go:compareUnits]`, `[main.go:evalGate]`, `[main.go:gateDetail]`, `[main.go:render]`, `[main.go:renderSyntax]` Parsing, statistical evaluation, and report rendering helpers.

## Invariants
- `[main.go:parseFlags]` Requires both `-old` and `-new` to be non-empty; otherwise writes usage to stderr and exits `2`.
- `[main.go:parseBench]` Keys benchmarks by `<pkg>.<Full>` when `res.GetConfig("pkg")` is non-empty so identically named benchmarks from different packages do not collide.
- `[main.go:parseBench]`, `[main.go:renderSyntax]` Accumulates `*benchfmt.SyntaxError` lines instead of aborting mid-file; candidate syntax errors (`newSyntax`) force exit `2`, while baseline syntax errors (`oldSyntax`) emit partial-baseline warnings without forcing exit `2`.
- `[main.go:compare]`, `[main.go:compareUnits]` Benchmarks present on only one side, gated units missing from baseline, and ungated candidate units (`b.ReportMetric`) are reported in sorted order without failing; a gated unit present in baseline but missing from candidate records a `configIssue` (exit `2`).
- `[main.go:evalGate]`, `[main.go:gateDetail]` Skips gating when `oldCenter <= 0` or `oldCenter < g.floor`. For `allocs/op` (`worstCase: true`), compares candidate max sample (`newSample.Values[len-1]`) against baseline median without significance testing; for `sec/op` and `B/op` (`needSignificance: true`), requires `len(newVals) >= minSignificanceSamples` (otherwise appends `configIssue`), skips if `len(oldVals) < minSignificanceSamples`, and flags a violation iff `ratio > g.maxRatio` and `cmp.P < cmp.Alpha`.
- `[main.go:render]` Always prints full comparison reports, violations, syntax warnings, and config issues before exiting `2` (`len(newSyntax) > 0 || len(issues) > 0 || newCount == 0`), `1` (`len(violations) > 0`), or `0`.

## Side Effects
- `[main.go:parseFile]` Opens and reads the `-old` and `-new` files from disk via `os.Open`.
- `[main.go:main]`, `[main.go:parseFlags]` Writes comparison reports, violations, syntax warnings, and configuration issues to stdout, writes usage/file-open errors to stderr, and terminates the process via `os.Exit` (`0`, `1`, or `2`).

## Verification
- Run: `go test -tags fts5 ./cmd/benchgate`
