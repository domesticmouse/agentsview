# internal/friction

## Overview

Package `friction` provides pure in-memory session-review friction detection
(`correction`, `error`, `workaround`, `deferral`, `pattern`, `frustration`,
`interruption`), signal/dimension modeling, seat glob compilation, deterministic
title/fingerprint generation, Markdown and canonical summary JSON rendering, and
scale-preserving USD arithmetic `[review.go:Review]`,
`[input.go:BuildSessionInput]`, `[title.go:Signal.Fingerprint]`,
`[render_md.go:RenderMarkdown]`.

## Interface

- Subdirectories:
    - `./filing/EGM.md` — Files Friction Log patterns to Kata, manages local
      pattern-to-issue links, runs automatic filing/retry reconciliation passes,
      redacts sensitive signal text, and reopens closed-done linked issues on
      recurrence.
    - `./review/EGM.md` — Builds dated Friction Log digests from stored session
      findings and optional diagnostic signals, persists snapshots/renders, and
      runs catch-up and hourly poller jobs.
- Core Types, Constants & Rules:
    - `RulesVersion` (`"friction-v3"`), `SkippedRulesVersion`,
      `RulesVersionCurrent(version string) bool`, `ErrorGroupKeyPrefix`
      (`"fg1:"`), `SummarySchemaVersion` (`1`), `TruncatedMarker`
      `[signal.go:RulesVersion]`, `[signal.go:RulesVersionCurrent]`,
      `[error_group.go:ErrorGroupKeyPrefix]`,
      `[render_json.go:SummarySchemaVersion]`, `[format.go:TruncatedMarker]`
    - `Kind` (`KindCorrection`, `KindError`, `KindWorkaround`, `KindDeferral`,
      `KindPattern`, `KindFrustration`, `KindInterruption`, `KindDiagnostic`),
      `FileableKinds`, `Fileable(k Kind) bool`,
      `PatternDetector(patternKind string) string` `[signal.go:Kind]`,
      `[signal.go:Fileable]`
    - `SubjectSession`, `SubjectDiagnostic`, `SourceSubtypeInterrupted`, detector
      & pattern constants, length/threshold constants (`MinCorrectionLength`,
      `MaxCorrectionLength`, `P0DistinctSessionThreshold`,
      `IterationRunawayMinToolCalls`, `MaxErrorMessageLength`)
      `[signal.go:SubjectSession]`, `[input.go:SourceSubtypeInterrupted]`
    - `Dims`, `Signal`, `Message`, `PatternInput`, `RawMessage`, `RawToolCall`
      (includes `LastEventSource`), `BuildOptions`, `SessionInput`,
      `DigestSnapshot`, `DiagnosticGroup`, `SeatPattern`, `USD`
      `[signal.go:Signal]`, `[input.go:RawToolCall]`, `[input.go:SessionInput]`,
      `[render_md.go:DigestSnapshot]`, `[seat.go:SeatPattern]`, `[usd.go:USD]`
- Input Mapping, Detectors & Orchestration:
    - `NoiseToolName`, `BuildSessionInput`, `AssistantText`, `Review`
      `[input.go:BuildSessionInput]`, `[assistant_text.go:AssistantText]`,
      `[review.go:Review]`
    - `DetectCorrections`, `DetectCorrectionsChat`, `DetectErrors`,
      `DetectWorkarounds`, `DetectDeferrals`, `DetectPatterns`,
      `DetectFrustration`, `DetectInterruptions`, `DetectP0Alerts`
      `[detect_corrections.go:DetectCorrections]`,
      `[detect_errors.go:DetectErrors]`, `[detect_text.go:DetectWorkarounds]`,
      `[patterns.go:DetectPatterns]`, `[frustration.go:DetectFrustration]`,
      `[interruptions.go:DetectInterruptions]`, `[p0.go:DetectP0Alerts]`
    - `textParts` (`newTextPart`, `index`, `remove`, `String`)
      `[text_parts.go:textParts]`
- Titles, Rendering, Links, Formatting & USD:
    - `(s Signal) Title() string`, `(s Signal) Fingerprint() string`,
      `FingerprintTitle(title string) string`,
      `ErrorGroupKey(agent, tool, source, text string) string`
      `[title.go:Signal.Title]`, `[title.go:FingerprintTitle]`,
      `[error_group.go:ErrorGroupKey]`
    - `RenderMarkdown`, `GroupDiagnostics`, `RenderSummaryJSON`,
      `CanonicalSummaryJSON` `[render_md.go:RenderMarkdown]`,
      `[render_json.go:RenderSummaryJSON]`,
      `[summary_canon.go:CanonicalSummaryJSON]`
    - `CompileSeatPatterns`, `SeatFromPath`, `ParseUSD`, `USDFromMicros`,
      `(u USD) Add`, `(u USD) String`, `FormatUSD`, `TruncateRunes`,
      `TruncateWithMarker`, `CutByDetector`, `PythonRepr`, `SanitizeDisplay`,
      `SessionURL`, `DigestURL` `[seat.go:CompileSeatPatterns]`,
      `[usd.go:ParseUSD]`, `[format.go:CutByDetector]`, `[links.go:SessionURL]`

## Invariants

- `Review` returns `nil` when `in.Excluded` is true, switches between
  `DetectCorrectionsChat` and `DetectCorrections` based on
  `in.Dims.Persona != ""`, clears `Channel` when `Persona == ""`, and stamps
  `Dims`, `SubjectKind = SubjectSession`, and sequential 0-based `Seq` on
  every emitted signal `[review.go:Review]`.
- `BuildSessionInput` clones and stably sorts `msgs` and `calls` without
  mutating caller slices, excludes non-interruption system and `tool_result`
  rows from `Messages`, routes `IsCompactBoundary` rows to `Patterns`,
  overrides `Failed` via `isCodexPatchOutput`/`codexPatchFailed` when
  `EventStatus == "completed"` for Codex `apply_patch`
  (`custom_tool_call_output`), and computes `PressureAt` only when
  `opts.PressureMax != nil` `[input.go:BuildSessionInput]`,
  `[error_group.go:isCodexPatchOutput]`, `[error_group.go:codexPatchFailed]`.
- `DetectErrors` excludes `bash` noise matching empty text or bare timeout
  (`isExpectedNoise`); `DetectPatterns` exempts sub-agents from
  `iteration_runaway` (`>= 150` consecutive tool calls without an intervening
  user turn); `DetectFrustration` truncates `Text` to `frustrationTextRunes`
  (`200`) runes; `DetectInterruptions` leaves `Text` empty; `textParts` splits
  message pieces on block removal, checks boundary-spanning matches, and
  prefers removing the preceding `"\n"`; `DetectP0Alerts` requires `>= 3`
  distinct non-diagnostic, non-sub-agent error sessions
  `[detect_errors.go:DetectErrors]`, `[noise.go:isExpectedNoise]`,
  `[iteration.go:detectIterationRunaway]`,
  `[frustration.go:frustrationTextRunes]`,
  `[interruptions.go:DetectInterruptions]`, `[text_parts.go:textParts]`,
  `[p0.go:DetectP0Alerts]`.
- `Signal.Title` truncates context to 80 runes (`titleContextRunes`) and
  `FingerprintTitle` produces `"fl1:"` + 64-char lowercase SHA-256 hex;
  `ErrorGroupKey` returns `""` on blank tool/text, invalid UTF-8,
  `TruncatedMarker`, `"[agentsview: persisted tool result truncated at "`, or
  empty `codex.apply_patch` body, and otherwise normalizes Codex `apply_patch`
  envelopes and TypeScript diagnostics into `"fg1:"` + 64-char lowercase
  SHA-256 hex `[title.go:Signal.Title]`, `[title.go:FingerprintTitle]`,
  `[error_group.go:ErrorGroupKey]`.
- `CompileSeatPatterns` requires exactly one `{seat}` whole-segment capture and
  valid `path.Match` segments; `ParseUSD` enforces `<= 28` decimal places and
  `|coeff| <= 2^96 - 1` without rounding `[seat.go:compileSeatPattern]`,
  `[usd.go:ParseUSD]`.
- `RenderMarkdown` and `RenderSummaryJSON` omit diagnostics keys/sections when
  diagnostic count is `0`; `CanonicalSummaryJSON` formats via
  `serdejson.Pretty` with trailing newline `[render_md.go:RenderMarkdown]`,
  `[render_json.go:RenderSummaryJSON]`,
  `[summary_canon.go:CanonicalSummaryJSON]`.

## Side Effects

- Package initialization compiles detector/noise/error-group regexes
  (`regexp.MustCompile`, including `tsColonDiagnostic`, `tsParenDiagnostic`,
  `codexPatchEnvelope`) and `maxUSDCoeff` (`*big.Int`)
  `[detect_corrections.go:chatCorrectionPatterns]`,
  `[detect_text.go:workaroundPatterns]`, `[noise.go:bareTimeoutRe]`,
  `[error_group.go:tsColonDiagnostic]`, `[error_group.go:tsParenDiagnostic]`,
  `[error_group.go:codexPatchEnvelope]`, `[usd.go:maxUSDCoeff]`.
- `RenderSummaryJSON` panics if `serdejson.Pretty` returns an error
  `[render_json.go:RenderSummaryJSON]`.
- No disk, database, network, process, lock, goroutine, or environment side
  effects occur in this package `[signal.go:Kind]`.

## Verification

- Run: `go test -tags fts5 ./internal/friction/...`
