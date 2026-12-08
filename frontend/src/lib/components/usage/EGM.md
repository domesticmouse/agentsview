# Usage

## Overview
Implements the Usage analytics workspace (`UsagePage.svelte`) and its supporting visualizations, pickers, and URL helpers (`UsageModePicker.svelte`, `usageMode.ts`, `TokenTypePicker.svelte`, `FilterDropdown.svelte`, `UsageSummaryCards.svelte`, `CostTimeSeriesChart.svelte`, `AttributionPanel.svelte`, `Treemap.svelte`, `treemapScale.ts`, `CacheEfficiencyPanel.svelte`, `TopSessionsTable.svelte`, `UsagePairwiseComparisonPanel.svelte`). Together they provide cost-mode and token-mode reporting across KPI summary cards, interactive daily stacked charts, zoomable project/model/agent attribution treemaps and ranked lists, cache efficiency breakdowns, top sessions, and pairwise comparisons.

## Interface
- `[UsagePage.svelte]` - Default Svelte 5 page component (no `$props()`).
- `[UsageModePicker.svelte:Props]` - `{ value: UsageMode; onChange: (mode: UsageMode) => void }`.
- `[usageMode.ts:usageModeFromParams]` & `[usageMode.ts:withUsageMode]` - Exported URL `view=tokens` encoder/decoder functions.
- `[TokenTypePicker.svelte:Props]` - `{ value: readonly UsageTokenType[]; onChange: (selected: UsageTokenType[]) => void }`.
- `[FilterDropdown.svelte:Props]` - `{ label: string; selectedLabel?: string; items: FilterItem[]; excludedCsv: string; onToggle: (id: string) => void; onSelectAll?: () => void; onDeselectAll?: () => void; color?: (name: string) => string; mode?: "exclude" | "include"; unlistedExcludedCount?: number }`.
- `[UsageSummaryCards.svelte]`, `[CacheEfficiencyPanel.svelte]`, `[TopSessionsTable.svelte]`, `[UsagePairwiseComparisonPanel.svelte]` - Default Svelte 5 components with no `$props()`.
- `[CostTimeSeriesChart.svelte:Props]` - `{ styleMap: ReadonlyMap<string, SeriesStyle> }`.
- `[AttributionPanel.svelte:Props]` - `{ styleMap: ReadonlyMap<string, SeriesStyle> }`.
- `[Treemap.svelte:Props]` - `{ items: TreemapItem[]; height?: number; onSelect?: (id: string) => void; onOpen?: (id: string) => void; formatValue?: (value: number) => string; scale?: TreemapScale }` (plus `TreemapItem`).
- `[treemapScale.ts]` - Exports `TreemapScale`, `TREEMAP_SCALES`, `isTreemapScale`, `treemapAreas`, `treemapLabelSize`.

## Invariants
- `[UsagePage.svelte:refreshReady]` & `[UsagePage.svelte:$effect]` - Redirects `"token-usage"` route to `"usage"` with `view=tokens`; defers refreshes until `visible && urlInitRan && urlWritebackReady && !sessions.machineFilterPending`; throttles `hasNewData` auto-refreshes by `60_000` ms from `lastFetchStartedAt`; passes `{}` project counts while `isTimeRangeSummaryProvisional` is true; preserves `SESSION_LABEL_PARAM` and `SESSION_PR_PARAM` across URL hydration.
- `[usageMode.ts:usageModeFromParams]` & `[TokenTypePicker.svelte:items]` - Maps `params.view === "tokens"` to `"token"` (omitting `view` for `"cost"`); `TokenTypePicker` disables the last remaining selected token type and canonicalizes selections via `canonicalTokenTypes`.
- `[FilterDropdown.svelte:dropdownItems]` - Adapts `"exclude"` and `"include"` modes onto `kit-ui`'s `FilterDropdown` (prepending synthetic `"__all__"` in `"include"` mode) and clamps unlisted counts at `>= 0`.
- `[UsageSummaryCards.svelte:cards]` & `[UsageSummaryCards.svelte:hideValues]` - Renders 10 cards in token mode or 10 base + conditional Copilot AI Credits card in cost mode, counts only `cacheReadTokens` as cached, prevents division by zero when prior total `<= 0`, and keeps saved KPI values visible while `usage.catchingUp` is true.
- `[CostTimeSeriesChart.svelte:buildSeries]` & `[CostTimeSeriesChart.svelte:selectRange]` - Fills missing calendar days, caps visible series at `MAX_SERIES = 10` (`>= 0.5%` share) plus `"__other__"`, forces bars for 1-day series, clears tooltip on data/view changes, clamps tooltips to `window.innerWidth`, and ignores single-day drags (`from === to`).
- `[AttributionPanel.svelte:rowItems]` & `[AttributionPanel.svelte:handleBackKey]` - Disambiguates zoomed session/group labels, detects `planOnly` models, ignores `detail >= 2` clicks on project rows to let double-click zoom in, enables `Escape`/`Backspace` zoom-out only when focus is inside the panel and outside editable inputs, and restores focus to the prior row after `tick()`.
- `[Treemap.svelte:tilePaint]` & `[treemapScale.ts:treemapAreas]` - Re-evaluates CSS colors on `ui.theme`/`ui.highContrast`, darkens fills until `WCAG_AA_TEXT` contrast against `#ffffff`, prevents `onSelect` on double-click when `onOpen` is set, maps non-positive values to `0`, and clamps label sizes to `[11, 18]` capped by `tileHeight - 31`.
- `[CacheEfficiencyPanel.svelte:savings]` - Hides bars when all token buckets sum to `0` and suppresses the savings callout while `usage.isTimeRangeSummaryProvisional` is true.
- `[TopSessionsTable.svelte:template]` & `[UsagePairwiseComparisonPanel.svelte:rows]` - Truncates session titles to `100` chars; disables pairwise value pickers until summary/options exist and returns `null` ratios/per-session metrics when denominators are `<= 0`.

## Side Effects
- `[UsagePage.svelte]` - Calls `usage.fetchAll`, `usage.fetchTopSessions`, `usage.cancelInFlightReads`, `sessions.loadAgents`, `sessions.refreshFilterOptions`; mutates `usage`, `sessions`, and `yokedDates` stores; updates URL via `router.replace`/`router.replaceParams`; subscribes to `events` and `document` `"visibilitychange"`; runs `setTimeout` throttle timers and `overlayScrollbars`.
- `[UsageSummaryCards.svelte]`, `[TopSessionsTable.svelte]`, `[UsagePairwiseComparisonPanel.svelte]` - Retry via `usage.fetchAll` / `usage.fetchTopSessions`, navigate via `router.navigateToSession`, mutate pairwise selection via `usage.setPairwiseSide`, and attach `overlayScrollbars`.
- `[CostTimeSeriesChart.svelte]` & `[AttributionPanel.svelte]` - Mutate `usage` range/view/group-by/selection/zoom state; attach `ResizeObserver` and `<svelte:window>` pointer/key listeners; measure DOM rects and manage `.focus()` (plus `overlayScrollbars`).
- `[UsageModePicker.svelte]`, `[usageMode.ts]`, `[TokenTypePicker.svelte]`, `[FilterDropdown.svelte]`, `[Treemap.svelte]`, `[treemapScale.ts]`, `[CacheEfficiencyPanel.svelte]` - Explicit side effects: `None` (callbacks/bindings only).

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
