# Shared

## Overview

Provides shared UI primitives, localized wrappers over `@kenn-io/kit-ui`,
SVG/chart helpers, and date-range selection utilities reused across analytics,
usage, recall, settings, and library pages (`BranchPicker`, `FilterChip`,
`GranularityPicker`, `LibraryPageHeader`, `LoadError`, `LoadingState`,
`RangePicker`, `RefreshControl`, `SearchByMeaningControl`, `GithubIcon`,
`InlineCode`, `LargeChartFrame`, `SeriesPatternDefs`, `StateNotice`,
`dateRangeSelector.ts`, `rangeSelection.ts`).

## Interface

- `[BranchPicker.svelte:Props]` - Exports `BranchPickerSearchParams` and
  `BranchPickerSearchResponse`; accepts
  `{ mode: "single" | "multi"; selected: string[]; projects: string[]; search: (params: BranchPickerSearchParams) => Promise<BranchPickerSearchResponse>; label: string; allLabel: string; idleLabel?: string; selectedLabel?: string; scopeKey?: string; resultLimit?: number; placeholder: string; clearSearchLabel: string; loadingLabel: string; emptyLabel: string; refineLabel: string; noBranchLabel?: string; onChange: (values: string[]) => void }`.
- `[FilterChip.svelte:Props]` - `{ active?: boolean; children: Snippet }`.
- `[GithubIcon.svelte:Props]` -
  `{ size?: number | string; "aria-hidden"?: "true" }`.
- `[GranularityPicker.svelte:Props]` -
  `{ value: Granularity; onChange: (value: Granularity) => void; disabled?: boolean }`.
- `[InlineCode.svelte:children]` - `{ children: Snippet }`.
- `[LargeChartFrame.svelte:Props]` -
  `{ children: Snippet; xTicks?: Ticks; yTicks?: Ticks; formatX?: Formatter; formatY?: Formatter; labelGap?: number }`
  (with `Ticks` and `Formatter`).
- `[LibraryPageHeader.svelte:Props]` -
  `{ title: string; description?: string; trailing?: Snippet; actions?: Snippet }`.
- `[LoadError.svelte:Props]` -
  `{ message: string; label?: string; onRetry?: () => void; telemetry?: ErrorKind; class?: string }`.
- `[LoadingState.svelte:Props]` -
  `{ label: string; align?: "top" | "center"; class?: string }`.
- `[RangePicker.svelte:Props]` -
  `{ selection: RangeSelection; onSelect: (selection: RangeSelection) => void; busy?: boolean; earliestSession?: string | null; align?: "left" | "right"; maxDate?: string | null; block?: boolean }`.
- `[RefreshControl.svelte:Props]` - Extends `KitRefreshControl` props (omitting
  `formatAge`, `locale`, `ageWidthSamples`, `ageTooltip`) with
  `{ status?: string; statusWidthSamples?: readonly string[]; queryDurationMs?: number | null; querySteps?: readonly QueryStep[]; liveQuery?: LiveQuery }`.
- `[SearchByMeaningControl.svelte:status]` -
  `{ status: VectorBuildStatus | null; hint?: boolean; onchange?: () => void }`.
- `[SeriesPatternDefs.svelte:Props]` -
  `{ scope: string; styles: Iterable<Pick<SeriesStyle, "color" | "fill">> }`.
- `[StateNotice.svelte:Props]` -
  `{ title?: string; description?: string; icon?: Snippet; children?: Snippet; role?: "status" | "note" | "alert"; class?: string }`.
- `[dateRangeSelector.ts]` - Exports `DateRange`, `DateRangePreset`, `daysAgo`,
  `localDateStr`, `todayStr`, `allFromDate`, `presetRange`, `isPresetActive`,
  `activePresetDays`.
- `[rangeSelection.ts]` - Exports `RangeMode`, `CalendarUnit`,
  `RelativeSelection`, `CalendarSelection`, `CustomSelection`,
  `RangeSelection`, `RelativePreset`, `DateRange`, `RELATIVE_PRESETS`,
  `periodBounds`, `resolveRange`, `selectionFromWindow`, `selectionFromRange`.

## Invariants

- `[BranchPicker.svelte:load]` & `[BranchPicker.svelte:rows]` - Maps `""` branch
  entries to `NO_BRANCH_FILTER_TOKEN`, pins `noBranchLabel` (when non-empty)
  and selected rows above deduplicated results capped at `resultLimit`
  (`100`), debounces search by `250` ms (`queueSearch`) with `requestVersion`
  stale-response guards, reloads open pickers on `projects`/`scopeKey`
  changes, keeps `"All"` checked only when
  `normalizedSelected.length === 0 && !selectedLabel`, and refocuses moved
  rows in `"multi"` mode after `tick()` (`refocusRow`).
- `[GithubIcon.svelte:ariaHidden]` - Omits `role="img"` when
  `aria-hidden="true"` is passed.
- `[GranularityPicker.svelte:options]` - Fixes granularity choices to
  `["day", "week", "month"]`.
- `[LargeChartFrame.svelte:Grid]` & `[LargeChartFrame.svelte:Axis]` - Disables
  vertical gridlines (`x={false}`), tick marks, and axis rules, binding
  `tickLength={labelGap}`.
- `[LibraryPageHeader.svelte:PageHeader]` & `[LoadingState.svelte:EmptyState]` -
  Always render `PageHeader` with `level={1}` / `size="large"`, and
  `EmptyState` with `role="status"` and `Spinner` `size={20}`.
- `[LoadError.svelte:Notice]` - Suppresses duplicate `message` when
  `message === label`, and renders retry action only when `onRetry` is
  provided.
- `[RangePicker.svelte:lastDaysLabel]` - Replaces `"0"` in
  `m.shared_range_last_days({ count: 0 })` with `"{days}"` for template
  interpolation.
- `[RefreshControl.svelte:refreshWhenVisible]` &
  `[RefreshControl.svelte:LIVE_TICK_MS]` - Defers refreshes while
  `document.hidden` (`overdue = true`), polls `now` at `100` ms only while
  `liveStartedAt !== null`, snapshots `ageWidthSamples` via `untrack` at
  mount, clamps durations at `>= 0`, aligns `TRACK_PX = 200` with CSS grid
  width, and suppresses `lastUpdatedAt` when `status !== undefined`.
- `[SearchByMeaningControl.svelte:rowState]` &
  `[SearchByMeaningControl.svelte:activate]` - Resolves state precedence
  `downloading > indexing > off > downloaded > ollama > on`, gates activation
  on `setup?.action === "turn-on"`, approves `missing_bytes` only for
  `"built-in"` provider, and swallows HTTP `409` while still invoking
  `onchange()`.
- `[SeriesPatternDefs.svelte:patterns]` - Deduplicates patterns by
  `seriesPatternId(scope, style)`, negates rotation angles (`-base`) to align
  SVG patterns with CSS gradients, and renders `<defs>` only when
  `patterns.length > 0`.
- `[StateNotice.svelte:icon]` - Marks the icon wrapper `aria-hidden="true"`.
- `[dateRangeSelector.ts:allFromDate]` &
  `[dateRangeSelector.ts:activePresetDays]` - Falls back to `daysAgo(365)`
  when `earliestSession` is missing/short; prefers `rollingDays` when
  `!isPinned && rollingDays != null`, and prefers `days === 0` ("All") on tie.
- `[rangeSelection.ts:isValidLocalDate]` &
  `[rangeSelection.ts:selectionFromWindow]` - Enforces strict `YYYY-MM-DD`
  round-trip validation, Monday–Sunday weeks (`(d.getDay() + 6) % 7`), and
  precedence `!isPinned` -> `presetRange(0)` -> calendar period -> `custom`.
- `[FilterChip.svelte]` & `[InlineCode.svelte]` - Explicit script/template
  invariants: `None`.

## Side Effects

- `[BranchPicker.svelte:onPanelKeydown]` & `[BranchPicker.svelte:$effect]` -
  Calls `search(params)`, manages `setTimeout` debounce timers, repositions
  via `autoReposition`/`floatingPopoverStyle`, attaches/cleans up a capture
  `document` `"click"` outside-close listener, and manages `.focus()` on
  trigger/input/option rows.
- `[LoadError.svelte:errorTelemetry]` - Attaches
  `{@attach errorTelemetry(telemetry, message)}` on the root container.
- `[RefreshControl.svelte:onMount]` & `[RefreshControl.svelte:$effect]` -
  Registers/cleans up `document` `"visibilitychange"` listener (firing
  `onRefresh("auto")` when returning visible while `overdue`) and runs a `100`
  ms `setInterval` while a live query is active.
- `[SearchByMeaningControl.svelte:activate]` - Calls
  `EmbeddingsService.postApiV1EmbeddingsSetup({ approved_bytes })`, mutates
  local `error` state, and invokes `onchange()`.
- `[FilterChip.svelte]`, `[GithubIcon.svelte]`, `[GranularityPicker.svelte]`,
  `[InlineCode.svelte]`, `[LargeChartFrame.svelte]`,
  `[LibraryPageHeader.svelte]`, `[LoadingState.svelte]`,
  `[RangePicker.svelte]`, `[SeriesPatternDefs.svelte]`, `[StateNotice.svelte]`,
  `[dateRangeSelector.ts]`, `[rangeSelection.ts]` - Explicit side effects:
  `None`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
