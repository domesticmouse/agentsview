# analytics

## Overview

Provides the `/sessions` Analytics dashboard (`AnalyticsPage`), shared
primitives (`PanelStatus`, `StatCard`, `heatmapRamp`), and visual panels
(`ActiveFilters`, `SummaryCards`, `ActivityTimeline`, `Heatmap`,
`HourOfWeekHeatmap`, `ProjectBreakdown`, `TopSessions`, `AgentComparison`,
`VelocityMetrics`, `SessionShape`, `ToolUsage`, `TopSkills`, `SkillTrend`,
`OutcomeTotals`, `SessionHealthSection`, `GradeDistribution`,
`OutcomeDistribution`, `HealthTrend`) backed by `analytics`, `outcomeTotals`,
`sessions`, and `yokedDates` stores.

## Interface

- `AnalyticsPage` (`[AnalyticsPage.svelte:Props]`): `$props()`
  `{ suppressSessionDateRestore?: boolean = false; suppressSessionDateRefresh?: boolean = false; onSessionDateRestoreSuppressed?: () => void }`;
  coordinates URL/yoked/retained date syncing, filter syncing, CSV export,
  and panel loading `[AnalyticsPage.svelte:refreshAnalytics]`.
- `PanelStatus` (`[PanelStatus.svelte:Props]`): `$props()`
  `{ hasData: boolean; pending: boolean; error: string | null; onRetry: () => void; loadingLabel?: string = m.usage_loading() }`.
- `StatCard` (`[StatCard.svelte:Tier]`): `$props()`
  `{ value: string; label: string; sub?: string = ""; tier?: Tier = "standard"; featured?: boolean = false; subLines?: 1 | 2 = 1; error?: boolean = false; class?: string = ""; note?: { prefix?: string; action: string; title?: string; onAction: () => void } }`.
- `ActivityTimeline` (`[ActivityTimeline.svelte:Props]`): `$props()`
  `{ deferInitialFetch?: boolean = false; onRangeSelect?: (from: string, to: string) => void; onRangeClear?: () => void }`.
- `GradeDistribution` (`[GradeDistribution.svelte:Props]`): `$props()`
  `{ distribution: Record<string, number> }`.
- `HealthTrend` (`[HealthTrend.svelte:Props]`): `$props()`
  `{ trend: SignalsTrendBucket[] }`.
- `OutcomeDistribution` (`[OutcomeDistribution.svelte:5-9]`): `$props()`
  `{ distribution: Record<string, number> }`.
- `OutcomeTotals` (`[OutcomeTotals.svelte:8-31]`): `$props()`
  `{ stats: DbStatsOutcomeStats | null; loading: boolean; unavailable?: boolean = false; backendAvailable: boolean | undefined; githubConfigured: boolean; error: string | null; includePullRequests: boolean; onIncludePullRequests: () => void; onRetry: () => void }`.
- Store-bound components taking no `$props()`: `ActiveFilters`
  (`[ActiveFilters.svelte]`), `AgentComparison` (`[AgentComparison.svelte]`),
  `Heatmap` (`[Heatmap.svelte]`), `HourOfWeekHeatmap`
  (`[HourOfWeekHeatmap.svelte]`), `ProjectBreakdown`
  (`[ProjectBreakdown.svelte]`), `SessionHealthSection`
  (`[SessionHealthSection.svelte]`), `SessionShape` (`[SessionShape.svelte]`),
  `SkillTrend` (`[SkillTrend.svelte]`), `SummaryCards`
  (`[SummaryCards.svelte]`), `ToolUsage` (`[ToolUsage.svelte]`), `TopSessions`
  (`[TopSessions.svelte]`), `TopSkills` (`[TopSkills.svelte]`),
  `VelocityMetrics` (`[VelocityMetrics.svelte]`).
- `heatmapRamp` (`[heatmapRamp.ts:heatmapLevelColor]`): exports
  `HEATMAP_LEVEL_COLORS`, `heatmapLevelColor(level)`, `HeatmapThresholds`,
  `quartileThresholds(values)`, and `heatmapLevel(value, t)`
  `[heatmapRamp.ts:quartileThresholds]`, `[heatmapRamp.ts:heatmapLevel]`.

## Invariants

- `AnalyticsPage` accepts `window_days` only for canonical positive integers
  (`String(n) === raw`), defers initial load up to
  `INITIAL_LOAD_CEILING_MS = 2000` while `sessions.loading` is true, syncs
  `sessions.filters.branch` (alongside project, machine, agent, termination,
  recentlyActive, minUserMessages, includeOneShot, and includeAutomated) to
  `analytics` `[AnalyticsPage.svelte:429-520]`, and resets `outcomeTotals`
  whenever `outcomeWindow` is null or `outcomeFiltersUnsupported` (including
  `analytics.branch`) is true
  `[AnalyticsPage.svelte:parseSessionAnalyticsWindowDays]`,
  `[AnalyticsPage.svelte:outcomeWindow]`,
  `[AnalyticsPage.svelte:outcomeFiltersUnsupported]`.
- `ActivityTimeline` disables `"day"` granularity when
  `dayRangeCount > MAX_DAY_RANGE` (`120`), automatically switches `"day"` to
  `"week"`, fills zero-count gap buckets with full-height `columnRange`, and
  clamps brush/keyboard ranges to `[analytics.from, analytics.to]`
  `[ActivityTimeline.svelte:dayViewDisabled]`,
  `[ActivityTimeline.svelte:chart]`, `[ActivityTimeline.svelte:handleBrushEnd]`.
- `heatmapRamp` returns default `{ l2: 2, l3: 3, l4: 4 }` when no positive
  values exist and buckets values into levels `0..4`
  `[heatmapRamp.ts:quartileThresholds]`, `[heatmapRamp.ts:heatmapLevel]`.
- `Heatmap` groups cells into Sunday-starting week columns with click gating
  `cell.value > 0 || analytics.selectedDate === cell.date`
  `[Heatmap.svelte:grid]`; `HourOfWeekHeatmap` renders a 7x24 `role="grid"`
  ordered `Sun (6)` through `Sat (5)` with roving `tabindex` and `isDimmed`
  axis matching `[HourOfWeekHeatmap.svelte:DAYS]`,
  `[HourOfWeekHeatmap.svelte:isDimmed]`.
- `AgentComparison` stays non-ready until `summary`, `velocity`, and `tools` are
  all non-null `[AgentComparison.svelte:ready]`; `ProjectBreakdown` caps at
  `MAX_PROJECTS = 15` plus non-clickable `Other (N)`
  `[ProjectBreakdown.svelte:rows]`; `SessionShape` only allows click-to-filter
  navigation on non-zero `"length"` buckets
  `[SessionShape.svelte:handleBucketClick]`.
- `ToolUsage` uses `LatestRead` (`evidenceRead`) and `evidenceKeyFor` to discard
  stale signal-session responses and clears `selectedRate` when the backing
  tool/category disappears `[ToolUsage.svelte:loadEvidence]`,
  `[ToolUsage.svelte:evidenceKeyFor]`.
- `SkillTrend` hides stale `skills` data while
  `analytics.requestedSkillsGranularity !== analytics.skillsGranularity`
  `[SkillTrend.svelte:skills]`, whereas `TopSkills` keeps rendering
  `analytics.skills?.by_skill ?? []` and only suppresses `error` when
  `analytics.skills !== null && analytics.requestedSkillsGranularity !== analytics.skillsGranularity`
  `[TopSkills.svelte:error]`; `SkillTrend` computes `colorMap` from all
  series before `hiddenKeys` filtering and caps named series at
  `MAX_SERIES = 6` `[SkillTrend.svelte:colorMap]`,
  `[SkillTrend.svelte:allSeries]`.
- `TopSessions` promotes `sessions.filters.includeOneShot` / `includeAutomated`
  before navigating when analytics includes one-shot or automated sessions
  `[TopSessions.svelte:handleSessionClick]`.
- `SessionHealthSection` hides itself when both `scored_sessions` and
  `unscored_sessions` are `0` unless `analytics.errors.signals` is set
  `[SessionHealthSection.svelte:visible]`; `OutcomeTotals` renders
  `"Include PRs"` only when
  `canLoad && githubConfigured && !includePullRequests`, and when
  `canLoad && !githubConfigured` exposes an inline `GithubTokenForm` add-token
  flow (`addingToken`/`tokenSaved`) that swaps to a focused status line
  (`savedLine`) and invokes `onIncludePullRequests()` on save when `canLoad`
  `[OutcomeTotals.svelte:canLoad]`, `[OutcomeTotals.svelte:addingToken]`,
  `[OutcomeTotals.svelte:tokenSaved]`.

## Side Effects

- `AnalyticsPage` mutates `analytics`, `outcomeTotals`, `sessions`,
  `yokedDates`, and `analyticsPageDates` stores, updates URL params via
  `router.navigateToSessions`/`router.replaceParams`, subscribes to `events`,
  schedules `initialLoadTimer` timeouts, exports CSV via `exportAnalyticsCSV`,
  and attaches `overlayScrollbars`
  `[AnalyticsPage.svelte:writeSessionDateParams]`,
  `[AnalyticsPage.svelte:handleExportCSV]`.
- `ToolUsage` calls `AnalyticsService.getApiV1AnalyticsSignalSessions`
  `[ToolUsage.svelte:loadEvidence]`, navigates via `router.navigateToSession`
  / `ui.scrollToOrdinal`, and attaches `overlayScrollbars`.
- `AgentComparison`, `SessionShape`, and `TopSessions` mutate
  `analytics`/`sessions` filter state and navigate via
  `router.navigateToSessions` / `router.navigateToSession`
  `[AgentComparison.svelte:136]`, `[SessionShape.svelte:handleBucketClick]`,
  `[TopSessions.svelte:handleSessionClick]`.
- `ActiveFilters`, `ActivityTimeline`, `Heatmap`, `HourOfWeekHeatmap`,
  `ProjectBreakdown`, `SessionHealthSection`, `SkillTrend`, `SummaryCards`,
  `TopSkills`, and `VelocityMetrics` mutate/fetch via `analytics` store
  methods (`ActiveFilters` renders removable branch filter chips via
  `analytics.removeBranch` `[ActiveFilters.svelte:selectedBranches]`);
  `ActivityTimeline` and `HourOfWeekHeatmap` also move SVG focus via
  `querySelector(...).focus()` `[ActivityTimeline.svelte:focusBar]`,
  `[HourOfWeekHeatmap.svelte:focusCell]`.
- `OutcomeTotals` embeds `GithubTokenForm`
  (`../settings/GithubTokenForm.svelte`) and invokes `onIncludePullRequests()`
  on token save when `canLoad` `[OutcomeTotals.svelte:118-124]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
