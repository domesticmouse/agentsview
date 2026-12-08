# Quality

## Overview
Implements the Quality analytics view (`QualityPage.svelte`), view-model builders (`qualityPatterns.ts`), pattern cards (`QualityPatternCard.svelte`), and drill-down session evidence state and drawer (`signalEvidence.svelte.ts`, `QualityEvidencePanel.svelte`). Together they compute health-score summaries, four severity-graded quality patterns (`prompt_maturity`, `context_health`, `workflow_hygiene`, `tool_reliability`), rule-based recommendations, and live signal-calibrated session examples.

## Interface
- `[QualityPage.svelte:QualityPage]` - Default Svelte 5 page component (no `$props()`); coordinates URL date params, `yokedDates`, `sessions.filters` sync, summary cards, pattern grid, and evidence panel.
- `[QualityPatternCard.svelte:Props]` - Default Svelte component accepting required props `{ pattern: QualityPatternView, calibration: Record<string, SignalCalibration> | undefined, selectedSignalId: string | null, onselectsignal: (signal: string) => void }`.
- `[QualityEvidencePanel.svelte:Props]` - Default Svelte component accepting required props `{ evidence: SignalEvidence, label: string }`.
- `[signalEvidence.svelte.ts:SignalEvidence]` - Exported reactive class with `$state` fields (`selectedSignalId`, `examples`, `loading`, `error`), `open(signal: string): Promise<void>`, and `close(): void`.
- `[qualityPatterns.ts:QUALITY_PATTERN_SEVERITY_THRESHOLDS]` - Exported constant `{ warningRatio: 0.18, criticalRatio: 0.35 }`.
- `[qualityPatterns.ts:QualityPatternSeverity]`, `[qualityPatterns.ts:QualityPatternDriver]`, `[qualityPatterns.ts:QualityPatternExample]`, `[qualityPatterns.ts:QualityPatternView]`, `[qualityPatterns.ts:QualitySummaryView]`, `[qualityPatterns.ts:RuleBasedRecommendation]` - Exported view-model types/interfaces.
- `[qualityPatterns.ts:buildQualitySummary]`, `[qualityPatterns.ts:buildQualityPatterns]`, `[qualityPatterns.ts:buildRuleBasedRecommendations]`, `[qualityPatterns.ts:formatQualityDate]` - Exported view-model builders and local-midnight date formatter.

## Invariants
- `[QualityPage.svelte:parseQualityWindowDays]` - Accepts `window_days` URL values only when they parse as positive integers whose canonical `String(n)` matches the raw parameter string; `[QualityPage.svelte:QUALITY_DATE_PARAM_KEYS]` scopes URL date state to `["window_days", "date_from", "date_to"]`.
- `[QualityPage.svelte:seedQualityYoke]` & `[QualityPage.svelte:qualityDateIntentEstablished]` - Resolves initial date range in order: valid URL params -> early exit if invalid URL date params exist -> `yokedDates.seedForPanel()` -> `analyticsPageDates.restoreWithIntent("quality")`; URL write-back requires explicit date intent (`qualityDateIntentEstablished`).
- `[QualityPage.svelte:$effect]` - Syncs `sessions.filters` into `analytics` only when `!sessions.machineFilterPending` and either a tracked filter changed or `initialFetchPending` is true, clamping `minUserMessages` at `>= 0` and mapping `automatedScope` (`"all"` vs `"human"`).
- `[QualityPage.svelte:hasData]` & `[QualityPage.svelte:maxGradeCount]` - Branches empty/loading/error views before rendering metrics, clamps `maxGradeCount` to `>= 1` to avoid division by zero, and ignores non-primary or modified clicks in `[QualityPage.svelte:openFrictionLog]`.
- `[signalEvidence.svelte.ts:SignalEvidence.constructor]` - Must run during component initialization so its `$effect`s bind to component teardown (`this.read.cancel()`); auto-reloads only when `selectedSignalId` is non-null and canonical `[signalEvidence.svelte.ts:signalEvidenceKey]` changes.
- `[signalEvidence.svelte.ts:SignalEvidence.open]` - Hardcodes `limit: 8`, guards state writes with both monotonic `request` counter and `LatestRead` (`isCurrent`/`finish`) plus `selectedSignalId`/`filterKey` checks, and ignores `isAbortError(err)`.
- `[QualityEvidencePanel.svelte:openEvidenceListSession]` & `[QualityEvidencePanel.svelte:openEvidenceSession]` - Click delegation relies on 1:1 DOM order between `a.evidence-row` elements and `evidence.examples`, calls `router.navigateToSession` before `ui.scrollToOrdinal` (only when `message_ordinal != null`), and `[QualityEvidencePanel.svelte:qualityBadge]` falls back `health_grade` -> `health_score` -> `m.insights_page_unscored()`.
- `[QualityPatternCard.svelte:maxTrend]` & `[QualityPatternCard.svelte:pct]` - Lower-bounds trend maxima at `1`, clamps sparkline bar height to `>= 8px` across `pattern.trend.slice(-16)`, and resolves `[QualityPatternCard.svelte:calibrationLabel]` in fixed order (`outcome_` prefix -> missing calibration -> `affected_sessions === 0` -> `incomplete_lift == null` -> numeric lift).
- `[qualityPatterns.ts:buildQualityPatterns]` - Returns `[]` on `null` input or 4 fixed patterns (`prompt_maturity`, `context_health`, `workflow_hygiene`, `tool_reliability`); `[qualityPatterns.ts:severityFromRatio]` classifies ratios (`<= 0` total -> `"unavailable"`, `0` -> `"clear"`, `>= 0.35` -> `"critical"`, `>= 0.18` -> `"warning"`, else `"watch"`); `[qualityPatterns.ts:buildRuleBasedRecommendations]` drops `"clear"`/`"unavailable"` and caps at 4 items.
- `[qualityPatterns.ts:formatQualityDate]` - Appends `"T00:00:00"` to parse calendar dates in local time rather than UTC.

## Side Effects
- `[QualityPage.svelte:fetchQualitySignals]`, `[QualityPage.svelte:onMount]`, `[QualityPage.svelte:onDestroy]` - Calls `analytics.fetchSignalsForQuality()`, `sessions.refreshFilterOptions()`, `analytics.cancelInFlightReads()`, subscribes/unsubscribes via `events.subscribeDebounced(refreshAfterEvent)`, mutates `analytics` filters/ranges, updates `yokedDates` / `analyticsPageDates.retain`, updates URL via `router.replaceParams` / `router.navigate("friction")`, and attaches `overlayScrollbars({ axis: "y" })`.
- `[signalEvidence.svelte.ts:SignalEvidence.open]` - Issues `AnalyticsService.getApiV1AnalyticsSignalSessions({ ...params, signal, limit: 8 }, { signal })` with `LatestRead` cancellation on `close()`, filter change, or teardown.
- `[QualityEvidencePanel.svelte:delegateEvidenceClicks]` - Attaches/detaches a `"click"` listener on `.evidence-list`, calls `event.preventDefault()`, mutates URL via `router.navigateToSession`, mutates `ui.scrollToOrdinal`, and invokes `evidence.close()` / `evidence.open(...)`.
- `[QualityPatternCard.svelte]` and `[qualityPatterns.ts]` have no side effects (`QualityPatternCard` only invokes `onselectsignal`).

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
