# activity

## Overview

Provides the Activity view components (`ActivityPage`, `SummaryCards`,
`ConcurrencyTimeline`, `SessionsTable`, `Breakdowns`, and `ActivityInsight`) for
analyzing agent concurrency, active/idle durations, cost, and session breakdowns
across selectable date ranges and filters.

## Interface

- `ActivityPage` (`[ActivityPage.svelte]`): Top-level page container taking no
  `$props()`, coordinating `activity`, `sync`, `sessions`, `router`, and
  `yokedDates` stores `[ActivityPage.svelte:onMount]`.
- `SummaryCards` (`[SummaryCards.svelte:$props]`): `$props()`
  `{ report: Report }`; renders 7 `StatCard` summaries (`lead`, `context`,
  `standard`) `[SummaryCards.svelte:cards]`.
- `ConcurrencyTimeline` (`[ConcurrencyTimeline.svelte:$props]`): `$props()`
  `{ report: Report; selectedRange?: { start: number; end: number } | null = null; onSelectRange?: (sel: { start: number; end: number; label: string } | null) => void }`;
  interactive LayerChart timeline with bar-range selection
  `[ConcurrencyTimeline.svelte:selectRange]`.
- `SessionsTable` (`[SessionsTable.svelte:$props]`): `$props()`
  `{ report: Report; filterActive?: boolean = false; filterLabel?: string = ""; loading?: boolean = false; error?: string | null = null; sortKey?: ActivitySessionSort = "agent_minutes"; sortDir?: "asc" | "desc" = "desc"; listVersion?: number = 0; onClearFilter?: () => void; onSort?: (sort: ActivitySessionSort, direction: "asc" | "desc") => void; onLoadMore?: (cursor: string) => void; onRetry?: () => void }`.
- `Breakdowns` (`[Breakdowns.svelte:Props]`): `$props()`
  `{ report: Report; projectWorkspaceEnabled?: boolean = PROJECT_MAPPING_WORKSPACE_ENABLED }`;
  renders Project, Model, Agent, and Branch (`byBranch`, capped at
  `BRANCH_ROW_LIMIT = 40` with an `OTHER_BRANCHES_KEY` overflow row) stacked
  breakdown lists `[Breakdowns.svelte:panels]`,
  `[Breakdowns.svelte:byBranch]`.
- `ActivityInsight` (`[ActivityInsight.svelte:$props]`): `$props()`
  `{ dateFrom: string; dateTo: string; timezone?: string = "" }`;
  loads/generates the global `daily_activity` insight for the active report
  window `[ActivityInsight.svelte:handleGenerate]`.

## Invariants

- `ActivityPage` derives `insightTo` from
  `new Date(report.range_end).getTime() - 1` because `range_end` is exclusive
  `[ActivityPage.svelte:insightTo]`, and resets transient `rangeFilter`
  whenever `activity.reportGeneration` changes
  `[ActivityPage.svelte:selectRange]`.
- `ActivityPage` `selectRange` commits `rangeFilter` only if
  `activity.loadSessionPage` resolves while `activity.reportGeneration` is
  still unchanged, and preserves explicit URL date params over `yokedDates`
  seeding `[ActivityPage.svelte:seedActivityYoke]`.
- `ConcurrencyTimeline` merges `minute` buckets through
  `DISPLAY_STEPS_SECONDS = [600, 900, 1800, 3600]` when bars drop below
  `MIN_BAR_PX = 5` `[ConcurrencyTimeline.svelte:displayStepSeconds]`,
  `[ConcurrencyTimeline.svelte:mergeBuckets]`; `liveBars` excludes buckets
  starting at or after `futureStartMs`
  `[ConcurrencyTimeline.svelte:liveBars]`.
- `ConcurrencyTimeline` `activeRange` shows `dragStart`..`dragEnd` while
  dragging and `selectedRange` otherwise
  `[ConcurrencyTimeline.svelte:activeRange]`, and `$effect.pre` clears
  `keyboardAnchorIndex` and active drags when `buckets` or `displayStepSeconds`
  changes `[ConcurrencyTimeline.svelte:buckets]`.
- `SessionsTable` resets `scrollEl.scrollTop = 0` on `listVersion` changes
  before running `loadMoreIfNearEnd` on `rows.length` changes, and guards
  infinite scroll (`LOAD_AHEAD_ROWS = 15`) when `!cursor || loading || error`
  `[SessionsTable.svelte:loadMoreIfNearEnd]`.
- `SessionsTable` toggles direction on the active `sortKey` and defaults new
  columns to `"desc"` for `agent_minutes`/`cost`/`first_active` and `"asc"`
  otherwise `[SessionsTable.svelte:setSort]`.
- `Breakdowns` drops rows with `rowValue(r) <= 0`, sorts descending
  `[Breakdowns.svelte:rankedRows]`, aggregates ranked `byBranch` rows past
  `BRANCH_ROW_LIMIT = 40` into an `OTHER_BRANCHES_KEY` overflow row
  `[Breakdowns.svelte:byBranch]`, and intercepts only unmodified primary
  clicks on project links `[Breakdowns.svelte:openInData]`.
- `ActivityInsight` checks `fetchVersion` and
  `insightListRead.isCurrent(signal)` before committing fetched global
  insights (`!i.project && i.date_from === from && i.date_to === to`), and
  tracks `genVersion` to ignore stale or aborted `generateInsight` settlements
  `[ActivityInsight.svelte:handleGenerate]`,
  `[ActivityInsight.svelte:abortGeneration]`.

## Side Effects

- `ActivityPage` attaches `activity.attach()`, calls
  `activity.loadFilterOptions()` and `activity.load()`, schedules a midnight
  rollover `setTimeout` (`scheduleTodayRollover`), mutates
  `yokedDates.updateFromPanel`, and attaches `overlayScrollbars`
  `[ActivityPage.svelte:onMount]`,
  `[ActivityPage.svelte:scheduleTodayRollover]`.
- `ConcurrencyTimeline` observes `containerEl` via `ResizeObserver`, attaches
  `<svelte:window>` `pointerup`/`pointercancel` listeners, reads DOM bounding
  rects for tooltips/drag, and focuses bucket elements via `queueMicrotask` on
  arrow navigation `[ConcurrencyTimeline.svelte:onSlotKey]`,
  `[ConcurrencyTimeline.svelte:moveRangeDrag]`.
- `SessionsTable` mutates `scrollEl.scrollTop`, attaches `overlayScrollbars` and
  `errorTelemetry("analytics")`, and calls `router.navigateToSession` on
  unmodified primary clicks `[SessionsTable.svelte:loadMoreIfNearEnd]`.
- `Breakdowns` calls `router.navigate("data", { project_key })` on project
  clicks and reads `getBoundingClientRect()` on hover
  `[Breakdowns.svelte:openInData]`, `[Breakdowns.svelte:showTip]`.
- `ActivityInsight` calls `InsightsService.getApiV1Insights` and
  `generateInsight`, mutates `insights` and `router` stores, and attaches
  `highlightCodeFences`, `loadAssetImages`, and `errorTelemetry("insight")`
  `[ActivityInsight.svelte:handleGenerate]`,
  `[ActivityInsight.svelte:openGeneratedInsights]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
