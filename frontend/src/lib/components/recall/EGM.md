# Recall

## Overview

Implements the Recall workspace (`RecallPage.svelte`) combining two views: the
Recall Corpus manager (`RecallCorpusPanel.svelte`) for
browsing/filtering/reviewing extracted knowledge entries and managing extraction
generations and progress, and the Generated Insights tab
(`GeneratedInsightsPanel.svelte`) with structured tool-effectiveness reports
(`ToolEffectivenessReport.svelte`) and markdown insight archives.

## Interface

- `[RecallPage.svelte]` - Default Svelte 5 page component (no `$props()` or
  exports); switches between `"corpus"` and `"generated"` tabs via
  `SegmentedControl`.
- `[RecallCorpusPanel.svelte]` - Default Svelte 5 component (no `$props()` or
  exports); manages recall entries, extraction status, generation
  activation/retirement, progress table, and entry review actions.
- `[GeneratedInsightsPanel.svelte]` - Default Svelte 5 component (no `$props()`
  or exports); provides the LLM insight generation form and saved/task archive
  master-detail view.
- `[ToolEffectivenessReport.svelte:Props]` - Default Svelte 5 component
  accepting required prop `{ insight: DbInsight }`.

## Invariants

- `[RecallPage.svelte:backendKnown]` & `[RecallPage.svelte:corpusAvailable]` -
  Corpus tab is available only when
  `backendKnown && !sync.readOnly && !settings.readOnly`;
  `[RecallPage.svelte:selectedTab]` forces `"generated"` whenever
  `router.params` has `"insight"` or `tab === "generated"` or corpus is
  unavailable.
- `[RecallCorpusPanel.svelte:entriesRead]`,
  `[RecallCorpusPanel.svelte:statusRead]`,
  `[RecallCorpusPanel.svelte:progressRead]` - Use `LatestRead` to abort stale
  reads and ignore `isAbortError`; `[RecallCorpusPanel.svelte:loadEntries]`
  requests `limit: 200` and auto-reloads from `""` when appending fails with
  HTTP `409`; `[RecallCorpusPanel.svelte:loadProgress]` requests `limit: 50`
  and runs only while `progressExpanded` is true.
- `[RecallCorpusPanel.svelte:refreshRecall]` &
  `[RecallCorpusPanel.svelte:lastUpdatedAt]` - Publishes
  `queryDurationMs`/`querySteps` only when both `entriesLoad` and `statusLoad`
  succeed without being superseded; `lastUpdatedAt` is
  `Math.min(entriesUpdatedAt, statusUpdatedAt)` only when both are non-null.
- `[RecallCorpusPanel.svelte:ENTRY_TYPES]` &
  `[RecallCorpusPanel.svelte:REVIEW_STATES]` - Enforce fixed filter
  vocabularies (`fact`, `decision`, `procedure`, `debugging_method`,
  `warning`, `preference`, `open_question`; `human_reviewed`,
  `human_rejected`, `unreviewed_auto`, `calibrated_auto`, `eval_raw`) and map
  `reviewState === "human_rejected"` to `status: "archived"`.
- `[RecallCorpusPanel.svelte:isReviewable]` &
  `[RecallCorpusPanel.svelte:confirmGenerationAction]` - Only `"accepted"` +
  `"unreviewed_auto"` entries can be reviewed; approving requires
  `entry.provenance_ok`; generation modals lock dismissal while
  `generationActionLoading` / `reviewingEntryIds` are active.
- `[GeneratedInsightsPanel.svelte:insightGenerationAvailable]` &
  `[GeneratedInsightsPanel.svelte:generationUnavailable]` - Disables
  generation when `sync.serverVersion === null` or
  `!insightGenerationAvailable` (`handleGenerate` returns early);
  `[GeneratedInsightsPanel.svelte:selectedInsightFromRoute]` accepts only
  positive safe integers and syncs selection only if present in
  `insights.items`.
- `[GeneratedInsightsPanel.svelte:focus-field]` &
  `[GeneratedInsightsPanel.svelte:cannedKindLabel]` - Caps focus prompt
  textarea at `maxlength="1200"`, restricts scope to
  `"human" | "all" | "automated"`, truncates `aggregate_hash` to 12 chars, and
  renders `<ToolEffectivenessReport>` only when `type === "tool_effectiveness"`.
- `[ToolEffectivenessReport.svelte:factsRead]` &
  `[ToolEffectivenessReport.svelte:$effect]` - Resets state and cancels reads
  when `sessionId` is empty or `sessionId`/`insight.id`/`factsAttempt`
  changes; sequences `getApiV1SessionsByIdToolSequences` before
  `getApiV1SessionsById` + `getApiV1SessionsByIdTiming`; treats HTTP `501` as
  non-retryable `factsUnavailable`; enforces
  `[ToolEffectivenessReport.svelte:staleText]` precedence across call count,
  sequence revision, session revision, and termination status; deduplicates
  `[ToolEffectivenessReport.svelte:citationsOf]` by ordinal.

## Side Effects

- `[RecallPage.svelte:selectTab]` - Mutates `router.params` (`tab`, deleting
  `insight`) via `router.replaceParams`; `LoadError` `onRetry` calls
  `settings.load()`.
- `[RecallCorpusPanel.svelte]` - Calls `RecallService` endpoints
  (`getApiV1RecallEntries`, `getApiV1RecallExtractionStatus`,
  `getApiV1RecallExtractionProgress`, `postApiV1RecallExtractionActivate`,
  `postApiV1RecallExtractionGenerationsByFingerprintRetire`,
  `postApiV1RecallEntriesByIdReview`), navigates via
  `router.navigate("settings", { panel: "recall" })` from the
  unconfigured-state setup button when `!status?.configured && !sync.readOnly`
  `[RecallCorpusPanel.svelte:635-644]`, mutates `ui.scrollToOrdinal` /
  `router.navigateToSession`, updates `liveQuery` timing, and manages a `250`
  ms search debounce timer.
- `[GeneratedInsightsPanel.svelte]` - Calls `sessions.refreshFilterOptions()`,
  `insights.load()`, `insights.cancelInFlightReads()`,
  `downloadInsightExport(...)`, mutates `insights` and `ui` (`publishTarget`,
  `activeModal`), updates `router.replaceParams`, copies deep links via
  `copyToClipboard` with a `1500` ms `setTimeout`, attaches `errorTelemetry`,
  and runs `use:loadAssetImages`.
- `[ToolEffectivenessReport.svelte]` - Calls
  `SessionsService.getApiV1SessionsByIdToolSequences`, `getApiV1SessionsById`,
  and `getApiV1SessionsByIdTiming` via `LatestRead`; navigates via
  `router.navigateToSession` on unmodified primary click; renders fallback
  markdown with `use:loadAssetImages`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
