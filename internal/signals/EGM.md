# signals

## Overview

Computes session health scores, tool-call failure/retry/edit-churn/sequence
signals, heuristic prompt/loop signals, context compaction/pressure metrics,
session outcome classifications, and incremental per-session signal state
updates.

## Interface

- `[context.go:ContextTokenRow]`
  `type ContextTokenRow struct { ContextTokens int; HasContextTokens bool }` —
  Per-message context token sample.
- `[context.go:ToolCallOrdinal]`
  `type ToolCallOrdinal struct { MessageOrdinal int; ToolName string }` —
  Chronological tool-call position and name for compaction overlap checks.
- `[context.go:ContextPressureResult]`
  `type ContextPressureResult struct { CompactionCount int; PressureMax *float64 }`
  — Computed compaction count and peak context pressure ratio.
- `[context.go:CountMidTaskCompactions]`
  `func CountMidTaskCompactions(boundaryOrdinals []int, toolCalls []ToolCallOrdinal) int`
  — Counts compaction boundaries with overlapping tool names before and
  after the boundary.
- `[context.go:ComputeContextPressure]`
  `func ComputeContextPressure(tokens []ContextTokenRow, peakContextTokens int, model string) ContextPressureResult`
  — Computes compaction drops and peak context pressure against known model
  windows.
- `[heuristics.go:HeuristicMessage]`
  `type HeuristicMessage struct { SourceSubtype string; Role string; Content string; IsSystem bool; Ordinal int; Timestamp string }`
  — Input message projection for prompt heuristics.
- `[heuristics.go:HeuristicInput]`
  `type HeuristicInput struct { Messages []HeuristicMessage; ToolRows []ToolCallRow }`
  — Combined message and tool-call input for `AnalyzeHeuristics`.
- `[heuristics.go:HeuristicSignals]`
  `type HeuristicSignals struct { ShortPromptCount int; UnstructuredStart bool; MissingSuccessCriteriaCount int; MissingVerificationCount int; DuplicatePromptCount int; NoCodeContextCount int; RunawayToolLoopCount int }`
  — Aggregated heuristic flags and counts.
- `[heuristics.go:CodeFencePattern]` `const CodeFencePattern` — RE2 pattern
  matching fenced code blocks.
- `[heuristics.go:FrustrationPhrasePattern]` `const FrustrationPhrasePattern` —
  Case-insensitive RE2 pattern matching repeated punctuation and frustration
  phrases.
- `[heuristics.go:FrustrationMinBytes]` `const FrustrationMinBytes = 10` —
  Minimum normalized prompt byte length for frustration detection.
- `[heuristics.go:FrustrationCapsMinWords]` `const FrustrationCapsMinWords = 3`
  — Minimum word count for all-caps frustration detection.
- `[heuristics.go:FrustrationCapsRatio]` `const FrustrationCapsRatio = 0.4` —
  Minimum all-caps word ratio for frustration detection.
- `[heuristics.go:FrustrationMarkerVersion]`
  `const FrustrationMarkerVersion = 1` — Version counter for
  `IsFrustrationMarker` semantics.
- `[heuristics.go:AnalyzeHeuristics]`
  `func AnalyzeHeuristics(in HeuristicInput) HeuristicSignals` — Evaluates
  prompt-structure, context-tool, duplicate-prompt, and runaway-loop
  heuristics.
- `[heuristics.go:IsFrustrationMarker]`
  `func IsFrustrationMarker(content string) bool` — Reports whether a prompt
  exhibits frustration phrases or shouting caps.
- `[heuristics.go:IsContextToolCall]`
  `func IsContextToolCall(c ToolCallRow) bool` — Reports whether a tool call
  reads or searches codebase context.
- `[heuristics.go:RunawayToolLoopSpan]`
  `func RunawayToolLoopSpan(calls []ToolCallRow) (first, last CallPos, n int, ok bool)`
  — Locates the span of a runaway tool loop if present.
- `[heuristics.go:CommandText]` `func CommandText(inputJSON string) string` —
  Extracts command text from Bash tool input JSON.
- `[incremental.go:IncrementalStateCodecVersion]`
  `const IncrementalStateCodecVersion = 6` — Binary/JSON state codec version.
- `[incremental.go:TrailingFactCount]` `const TrailingFactCount = 35` — Number
  of trailing tool facts retained for incremental folding.
- `[incremental.go:ModifiedWindowSize]` `const ModifiedWindowSize = 12` —
  Trailing window size within which modified tool calls may be folded
  incrementally.
- `[incremental.go:CallPos]`
  `type CallPos struct { MessageOrdinal int; CallIndex int }` — Unique
  `(MessageOrdinal, CallIndex)` position of a tool call.
- `[incremental.go:ToolFact]`
  `type ToolFact struct { Sequence ToolSequenceFact; CallPos; Failure bool; ExactSignature string; CommandClass string }`
  — Precomputed per-call fact for incremental folding.
- `[incremental.go:EditChurnState]`
  `type EditChurnState struct { Last1 int; Last2 int; HasLast1 bool; HasLast2 bool; Counted bool }`
  — Per-file edit churn tracking state.
- `[incremental.go:PendingBoundary]`
  `type PendingBoundary struct { Ordinal int; BeforeNames []string; AfterNames []string }`
  — Partially observed compaction boundary awaiting trailing calls.
- `[incremental.go:IncrementalState]` `type IncrementalState struct` — Versioned
  per-session incremental state for tool health, sequences, boundaries, and
  message aggregates.
- `[incremental.go:ToolHealthRow]`
  `type ToolHealthRow struct { FailureCount int; RetryCount int; EditChurnCount int }`
  — Persisted partial tool-health counters.
- `[incremental.go:ToolHealthResult]`
  `type ToolHealthResult struct { FailureCount int; ConsecutiveFailureMax int; RetryCount int; EditChurnCount int; RunawayToolLoopCount int; FinalFailureStreak int; MidTaskCompactions int }`
  — Updated tool-health metrics after folding.
- `[incremental.go:SeedIncrementalState]`
  `func SeedIncrementalState(calls []ToolCallRow, boundaries []int, lastRole, lastContent string, modelCounts, modelFirstSeen map[string]int, msgIndex int, lastValidTokens, lastValidTokensOrdinal int) IncrementalState`
  — Builds initial incremental state from full session history.
- `[incremental.go:ExactToolSignature]`
  `func ExactToolSignature(c ToolCallRow) string` — Computes exact signature
  used for runaway exact-run detection.
- `[incremental.go:CommandClass]` `func CommandClass(c ToolCallRow) string` —
  Classifies tool/command category for runaway window detection.
- `[incremental.go:IncrementalState.FoldToolHealth]`
  `func (s *IncrementalState) FoldToolHealth(appended []ToolCallRow, modified map[CallPos]ToolFact, row ToolHealthRow) (IncrementalState, ToolHealthResult, bool)`
  — Incrementally updates tool health for appended and trailing modified
  calls.
- `[incremental.go:IncrementalState.MarshalBinary]`
  `func (s *IncrementalState) MarshalBinary() ([]byte, error)` — Serializes
  `IncrementalState`.
- `[incremental.go:IncrementalState.UnmarshalBinary]`
  `func (s *IncrementalState) UnmarshalBinary(data []byte) error` —
  Deserializes `IncrementalState`.
- `[outcome.go:RecencyWindow]` `const RecencyWindow = 10 * time.Minute` — Window
  within which open/API-error sessions are treated as active/recent.
- `[outcome.go:OutcomeInput]`
  `type OutcomeInput struct { IsAutomated bool; MessageCount int; EndedWithRole string; FinalFailureStreak int; LastAssistantText string; LastActivity time.Time }`
  — Input for session outcome classification.
- `[outcome.go:OutcomeResult]`
  `type OutcomeResult struct { Outcome string; Confidence string; IsRecent bool }`
  — Classified outcome, confidence, and recency flag.
- `[outcome.go:ClassifyOutcome]`
  `func ClassifyOutcome(in OutcomeInput) OutcomeResult` — Classifies session
  outcome using `time.Now()`.
- `[outcome.go:ClassifyOutcomeAt]`
  `func ClassifyOutcomeAt(in OutcomeInput, now time.Time) OutcomeResult` —
  Classifies session outcome at explicit timestamp `now`.
- `[plain_prompt.go:PlainPromptSymbols]`
  `var PlainPromptSymbols *unicode.RangeTable` — Non-ASCII
  symbol/punctuation/format/private-use range table aligned with ClickHouse
  RE2.
- `[plain_prompt.go:NonPlainRunePattern]` `func NonPlainRunePattern() string` —
  Builds negated RE2 character class matching `PlainPromptSymbols`.
- `[plain_prompt.go:PlainPromptSymbolRunes]`
  `func PlainPromptSymbolRunes() []rune` — Enumerates runes in
  `PlainPromptSymbols`.
- `[score.go:HighContextPressure]` `const HighContextPressure = 0.9` — Pressure
  threshold triggering context pressure penalty.
- `[score.go:ScoreInput]` `type ScoreInput struct` — Aggregated tool, context,
  outcome, and heuristic inputs for health scoring.
- `[score.go:ScoreResult]`
  `type ScoreResult struct { Score *int; Grade string; Basis []string; Penalties map[string]int }`
  — Health score, letter grade, scoring basis, and penalty breakdown.
- `[score.go:ComputeHealthScore]`
  `func ComputeHealthScore(in ScoreInput) ScoreResult` — Computes bounded
  0..100 session health score and grade.
- `[tool_result_evidence.go:ResultContentEvidence]`
  `type ResultContentEvidence struct { AgentID string; Content string }` —
  Subagent/event tool result content sample.
- `[tool_result_evidence.go:ToolResultContentUnknown]`
  `func ToolResultContentUnknown(summary string, eventCount int, events []ResultContentEvidence) bool`
  — Determines whether tool result content is unknown/non-textual across
  summary and events.
- `[tool_result_evidence.go:IsUnknownResultContent]`
  `func IsUnknownResultContent(content string) bool` — Detects staged or
  image-only tool result payloads.
- `[toolcall_fingerprint.go:ToolCallRow.Fingerprint]`
  `func (c ToolCallRow) Fingerprint() string` — Computes 8-char lowercase hex
  32-bit FNV-1a fingerprint matching the frontend.
- `[toolhealth.go:ToolCallRow]` `type ToolCallRow struct` — Normalized tool call
  and result evidence row.
- `[toolhealth.go:ToolHealthSignals]`
  `type ToolHealthSignals struct { FailureSignalCount int; RetryCount int; EditChurnCount int; ConsecutiveFailureMax int }`
  — Full-session tool health counters.
- `[toolhealth.go:ComputeToolHealth]`
  `func ComputeToolHealth(calls []ToolCallRow) ToolHealthSignals` — Computes
  tool failure, retry, edit churn, and streak signals.
- `[toolhealth.go:IsFailure]` `func IsFailure(c ToolCallRow) bool` — Evaluates
  whether a `ToolCallRow` represents a failure.
- `[toolhealth.go:ToolRun]`
  `type ToolRun struct { ToolName string; Count int; First CallPos; Last CallPos }`
  — Contiguous retry run metadata.
- `[toolhealth.go:RetryRuns]` `func RetryRuns(calls []ToolCallRow) []ToolRun` —
  Identifies retry runs of identical tool calls.
- `[toolhealth.go:EditChurn]`
  `type EditChurn struct { FilePath string; Count int; First CallPos; Last CallPos }`
  — File-level edit churn cluster metadata.
- `[toolhealth.go:EditChurnFiles]`
  `func EditChurnFiles(calls []ToolCallRow) []EditChurn` — Identifies files
  with >= 3 edits within 10 ordinals.
- `[toolsequences.go:ToolOutcome]` `type ToolOutcome string` — Constants
  `ToolOutcomeErrored`, `ToolOutcomeEmpty`, `ToolOutcomeContent`,
  `ToolOutcomeUnknown`.
- `[toolsequences.go:ToolRepeat]` `type ToolRepeat string` — Constants
  `ToolRepeatNone`, `ToolRepeatIdentical`, `ToolRepeatNearIdentical`.
- `[toolsequences.go:ToolSequenceEnding]` `type ToolSequenceEnding string` —
  Constants `ToolSequenceEndingRecovered`, `ToolSequenceEndingAbandoned`,
  `ToolSequenceEndingOpen`, `ToolSequenceEndingUnknown`.
- `[toolsequences.go:ToolCallOutcome]` `type ToolCallOutcome struct` — Per-call
  outcome, repeat classification, and tool-change marker.
- `[toolsequences.go:ToolSequence]` `type ToolSequence struct` — Contiguous
  recovery/failure sequence span (`Calls[Start:End]`).
- `[toolsequences.go:ToolSequences]`
  `type ToolSequences struct { Calls []ToolCallOutcome; Sequences []ToolSequence }`
  — Full call outcomes and sequence spans.
- `[toolsequences.go:ExtractToolSequences]`
  `func ExtractToolSequences(calls []ToolCallRow, complete bool) ToolSequences`
  — Extracts call outcomes and recovery sequences from chronological tool
  calls.
- `[toolsequences.go:ToolSequenceFact]` `type ToolSequenceFact struct` — Compact
  hash/outcome representation of a tool call.
- `[toolsequences.go:ToolSequenceProgress]` `type ToolSequenceProgress struct` —
  Active sequence tracking state.
- `[toolsequences.go:ToolSequenceContinuation]`
  `type ToolSequenceContinuation struct { Active *ToolSequenceProgress; Previous ToolSequenceFact }`
  — Incremental sequence state machine.
- `[toolsequences.go:SequenceFactFor]`
  `func SequenceFactFor(call ToolCallRow) ToolSequenceFact` — Builds
  `ToolSequenceFact` from a `ToolCallRow`.
- `[toolsequences.go:ToolSequenceContinuation.Step]`
  `func (s *ToolSequenceContinuation) Step(call ToolSequenceFact) (ToolCallOutcome, *ToolSequenceProgress)`
  — Advances the sequence state machine by one fact.
- `[toolsequences.go:ToolSequenceContinuation.Ending]`
  `func (s *ToolSequenceContinuation) Ending(complete bool) ToolSequenceEnding`
  — Resolves the ending of the active trailing sequence.
- `[toolsequences.go:ClassifyToolOutcome]`
  `func ClassifyToolOutcome(call ToolCallRow) ToolOutcome` — Classifies a tool
  call outcome (`errored`, `empty`, `content`, or `unknown`).
- `[toolsequences.go:IsCompletedToolStatus]`
  `func IsCompletedToolStatus(status string) bool` — Reports whether an event
  status indicates completion.
- `[toolsequences_incremental.go:ToolObservationChange]`
  `type ToolObservationChange struct { Position CallPos; Call *ToolCallOutcome; Ending *ToolSequenceEnding }`
  — Differential observation update emitted by incremental sequence folding.
- `[toolsequences_incremental.go:IncrementalState.FoldToolSequences]`
  `func (s *IncrementalState) FoldToolSequences(appended []ToolCallRow, modified map[CallPos]ToolFact, complete bool) (ToolSequenceContinuation, []ToolObservationChange)`
  — Incrementally recomputes trailing sequence outcomes and changes.

## Invariants

- `[context.go:CountMidTaskCompactions]` Requires `boundaryOrdinals` sorted
  ascending and `toolCalls` chronological; counts a boundary when >= 2
  (`midTaskOverlapThreshold`) distinct tool names overlap between the last 10
  (`midTaskWindowBefore`) calls strictly before and first 5
  (`midTaskWindowAfter`) calls strictly after the boundary ordinal.
- `[context.go:sortedPrefixes]` `[context.go:lookupWindowSize]` Model prefixes
  are sorted longest-first during `init` (breaking length ties
  lexicographically via `sortedPrefixes[i] < sortedPrefixes[j]`); lookup
  matches exact model keys first, then prefixes only when followed by
  end-of-string, `'-'`, or `'.'` (`model[len(prefix)] == '.'`).
- `[context.go:countCompactions]` Counts drops strictly below 70%
  (`< float64(prevTokens)*0.7`) between consecutive rows with
  `HasContextTokens == true` and `prevTokens > 0`;
  `[context.go:computePressure]` returns nil `PressureMax` when
  `peakContextTokens <= 0`, `model == ""`, or window size is 0.
- `[heuristics.go:AnalyzeHeuristics]` Pure computation; `UnstructuredStart`,
  `MissingSuccessCriteriaCount`, `MissingVerificationCount`, and
  `NoCodeContextCount` are flagged only when `isCodeTask(prompts)` is true.
- `[heuristics.go:FrustrationMarkerVersion]` Must be bumped whenever
  `[heuristics.go:IsFrustrationMarker]` classification results change;
  `[heuristics.go:FrustrationPhrasePattern]` RE2 alternatives must each have a
  literal in `frustrationPhraseLowercase` checked by `frustrationPhraseStart`;
  prompts under `FrustrationMinBytes` (10) never match.
- `[heuristics.go:RunawayToolLoopSpan]` Matches `hasRunawayToolLoop`; requires
  `len(calls) >= 12`; exact-signature path (`>= 5` consecutive calls with
  `>= 3` failures) takes precedence over first 12-call window with `>= 6`
  failures or `>= 3` failures and dominant `commandClass >= 10`. Calls with
  empty `InputJSON` get position-unique keys so they never match across calls.
- `[incremental.go:TrailingFactCount]` Window size (35) exceeds
  `ModifiedWindowSize` (12) + 11 so retained trailing facts cover every
  12-call runaway window reachable by a late-modified call.
- `[incremental.go:FoldToolHealth]` Rejects folding (`ok=false`) when
  `s.CodecVersion != IncrementalStateCodecVersion` (6) or any modified
  `CallPos` is absent from `s.Trailing` or precedes the trailing
  `ModifiedWindowSize` (12) positions; `[incremental.go:UnmarshalBinary]`
  rejects mismatched `CodecVersion` and initializes nil maps.
- `[incremental.go:FoldToolHealth]` `EditChurnCount` increments at most once per
  non-empty normalized file path (`Counted` latch) when 3 Edit/Write calls
  occur within `< 10` message ordinals; `RunawayToolLoopCount` is binary (`0`
  or `1`) and requires `next.TotalCalls >= 12`.
- `[outcome.go:ClassifyOutcomeAt]` Enforces strict precedence: `IsAutomated` ->
  `unknown/low`; assistant prefix `"api error:"` (trimmed, case-insensitive)
  -> `unknown/low` if recent else `errored/medium`; `MessageCount == 2` &
  assistant -> `completed/medium`; `MessageCount < 3` -> `unknown/low`; recent
  (`< RecencyWindow` 10m) -> `unknown/low`; user -> `abandoned`;
  `FinalFailureStreak >= 3` -> `errored/medium`; assistant -> `completed`
  (`low` if matching `giveUpPatterns` else `medium`); else `unknown/low`.
- `[plain_prompt.go:PlainPromptSymbols]` Contains only non-ASCII symbol,
  punctuation, format, and private-use ranges so ClickHouse RE2 matches Go
  word boundaries via `[plain_prompt.go:NonPlainRunePattern]`.
- `[score.go:ComputeHealthScore]` Starts at 100, subtracts capped penalties
  (`tool_failure_signals <= 30`, `tool_retries <= 25`, `edit_churn <= 20`,
  `consecutive_failures = 10` at `>= 3`, compactions `<= 15`,
  `mid_task_compactions <= 18`, `context_pressure_high = 10` above
  `HighContextPressure` 0.9, `stuck_repeated_prompts <= 4`), floors at 0, sets
  `Penalties = nil` when empty, and suppresses scoring (`Score == nil`) when
  `Outcome == "unknown"` & `OutcomeConfidence == "low"` & `len(basis) <= 1`.
- `[tool_result_evidence.go:ToolResultContentUnknown]` Uses `summary` when
  `eventCount == 0`, `events[0].Content` when `eventCount == 1`, and otherwise
  checks the latest non-whitespace event per trimmed `AgentID` in reverse
  order; `[tool_result_evidence.go:IsUnknownResultContent]` detects
  `"staged:<digits>"` and image-only payloads.
- `[toolcall_fingerprint.go:ToolCallRow.Fingerprint]` Emits 8-char lowercase hex
  32-bit FNV-1a over `ToolName + "\x00" + InputJSON`, kept aligned with the
  frontend.
- `[toolhealth.go:IsFailure]` Checks `EventStatus` (`"errored"`, `"cancelled"`,
  `"error"`, `"denied"`) -> `ContentFailureKnown || ContentFailure` ->
  `isContentFailure`; `[toolhealth.go:RetryRuns]` requires `>= 3` consecutive
  identical `ToolName` and non-empty `InputJSON`;
  `[toolhealth.go:EditChurnFiles]` requires `>= 3` Edit/Write calls on the
  same non-empty path within `< 10` ordinals.
- `[toolsequences.go:ToolSequenceContinuation.Step]` Repeat checks and recovery
  (`ToolOutcomeContent`) apply only when
  `call.MessageOrdinal > s.Previous.MessageOrdinal`; `Calls[Start:End]` uses
  exclusive `End`.
- `[toolsequences_incremental.go:IncrementalState.FoldToolSequences]` Replays
  `s.Trailing` merged with appended/modified facts from `s.SequencePrefix` and
  returns `ToolObservationChange` sorted ascending by
  `(Position.MessageOrdinal, Position.CallIndex)`.

## Side Effects

- `[context.go:init]` Populates and sorts package-level `sortedPrefixes` slice
  at package initialization.
- `[heuristics.go:codeFenceRe]` `[heuristics.go:fileRefRe]`
  `[heuristics.go:bulletRe]` `[heuristics.go:frustrationPhraseRe]`
  `[heuristics.go:frustrationPhraseByFirstByte]` Package-level initialization
  compiles regexes (`regexp.MustCompile`) and builds the first-byte/pair
  bitset lookup tables.
- `[outcome.go:ClassifyOutcome]` Reads system wall-clock time via `time.Now()`.
- `[incremental.go:UnmarshalBinary]` Mutates receiver `*IncrementalState` in
  place.
- `[toolsequences.go:ToolSequenceContinuation.Step]` Mutates pointer receiver
  fields `s.Active` and `s.Previous`.

## Verification

- Run: `go test -tags fts5 ./internal/signals`
