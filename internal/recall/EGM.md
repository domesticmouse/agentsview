# recall

## Overview

Provides the core recall domain model, review-state validation, deterministic
lexical/entity/phrase/temporal ranking (`Rank`), prompt-injection bait
sanitization, and byte-bounded context rendering (`BuildContext`) for surfaced
memory entries.

## Interface

- Subpackage: [./extract/EGM.md](./extract/EGM.md) — transcript segmentation,
  LLM extraction client, generation manager, and retraction reconciler.
- Domain & Taxonomy (`types.go`): Entry types (`TypeFact`, `TypeDecision`,
  `TypeProcedure`, `TypeDebuggingMethod`, `TypeWarning`, `TypePreference`,
  `TypeOpenQuestion`), scopes (`ScopeGlobal`, `ScopeProject`,
  `ScopeRepository`, `ScopeBranch`, `ScopeFile`, `ScopeTool`, `ScopeAgent`),
  statuses (`StatusAccepted`, `StatusArchived`), `LexicalScorePolicyVersion`,
  review states (`ReviewStateHumanReviewed`, `ReviewStateHumanRejected`,
  `ReviewStateUnreviewedAuto`, `ReviewStateCalibratedAuto`,
  `ReviewStateEvalRaw`), `NormalizeReviewState`, `Entry`, `Evidence`, `Query`,
  `Result`, `ScoreBreakdown`, `ContextOptions`, `ContextBlock`
  `[types.go:NormalizeReviewState]`, `[types.go:Entry]`, `[types.go:Query]`,
  `[types.go:Result]`, `[types.go:ContextBlock]`.
- Ranking & Query Sanitization (`rank.go`): `MaxScoringQueryTerms` (`12`),
  `Rank`, `LexicalQueryText`, `ScoringQueryTerms`, `QueryUsesTemporalSignals`,
  `ContainsPromptInjectionBait`, `PromptInjectionBaitReasons`, `HasToken`
  `[rank.go:MaxScoringQueryTerms]`, `[rank.go:Rank]`,
  `[rank.go:LexicalQueryText]`, `[rank.go:ScoringQueryTerms]`,
  `[rank.go:QueryUsesTemporalSignals]`, `[rank.go:ContainsPromptInjectionBait]`,
  `[rank.go:PromptInjectionBaitReasons]`, `[rank.go:HasToken]`.
- Context Rendering (`context.go`):
  `BuildContext(results []Result, opts ContextOptions) ContextBlock`
  `[context.go:BuildContext]`.

## Invariants

- `NormalizeReviewState` trims whitespace, maps empty input to
  `(ReviewStateUnreviewedAuto, true)`, and rejects unknown review states with
  `("", false)` `[types.go:NormalizeReviewState]`.
- `ScoringQueryTerms` strips prompt-injection bait via `LexicalQueryText`,
  excludes stopwords, requires token length `>= 3` (or short allowlisted
  tokens `go`, `js`, `ts`, `py`, `rs`, `id`), prioritizes quoted segments,
  deduplicates, and caps terms at `MaxScoringQueryTerms` (12)
  `[rank.go:ScoringQueryTerms]`, `[rank.go:MaxScoringQueryTerms]`.
- `Rank` filters by status (defaulting empty to `StatusAccepted`) and non-empty
  context fields (splitting `Query.Agent` as exact comma-separated agent
  values with no implicit aliasing), requires a positive match signal when
  `len(queryTokens) > 0` (while `len(queryTokens) == 0`—including non-empty
  queries consisting solely of stopwords or non-tokenizable terms—falls into
  the `emptyQueryBaseScore` `0.1` path), clamps `ConfidenceBonus` to
  `[0, 0.1]`, drops `Total <= 0`, stably sorts descending by `Score` with
  `Entry.ID` ascending tie-breaking, and truncates to `q.Limit` when positive
  `[rank.go:Rank]`.
- Temporal ranking restricts calendar year tokens to `[1970, 2100]`, relative
  `"N <unit> ago"` numbers to `1..10`, anchors relative windows to the newest
  entry timestamp (`UpdatedAt` preferred over `CreatedAt`), and treats month
  intervals as half-open UTC ranges `[rank.go:Rank]`,
  `[rank.go:QueryUsesTemporalSignals]`.
- `BuildContext` enforces `opts.MaxBytes` (reserving footer bytes) and
  `opts.MaxEntryBytes` without splitting UTF-8 code points, neutralizes
  embedded recall-context headers/footers, deduplicates source/injection
  provenance slices, and omits default `StatusAccepted` /
  `ReviewStateHumanReviewed` attributes `[context.go:BuildContext]`.

## Side Effects

- None (pure in-memory types, ranking, string matching, and context formatting).

## Verification

- Run: `go test -tags fts5 ./internal/recall/...`
