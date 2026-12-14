# Reactive Frontend Stores (`frontend/src/lib/stores`)

## Overview

Svelte 5 reactive state stores and pure state helpers driving every primary view
and background coordinator in AgentsView: sessions sidebar/navigation/CRUD,
transcript message pagination, activity reports, analytics/quality panels, usage
metrics/preferences/yoked dates, workspace data/rules, friction digests, insight
generation, live SSE/polling sync, pins/starred/read-progress, in-session/global
search, URL routing, UI layout/zoom/theme, settings/daemon restart, and fetch
performance telemetry.

## Interface

- Activity & Analytics: `[activity.svelte.ts:localDateStr]`,
  `[activity.svelte.ts:Automation]`,
  `[activity.svelte.ts:ActivityQueryParams]`, `[activity.svelte.ts:activity]`,
  `[analytics.svelte.ts:ANALYTICS_DEFAULT_WINDOW_DAYS]` (`365`),
  `[analytics.svelte.ts:Granularity]`, `[analytics.svelte.ts:HeatmapMetric]`,
  `[analytics.svelte.ts:TopSessionsMetric]`,
  `[analytics.svelte.ts:analytics]`,
  `[analyticsPageDates.ts:AnalyticsDatePage]`,
  `[analyticsPageDates.ts:RetainedAnalyticsPageDate]`,
  `[analyticsPageDates.ts:analyticsPageDates]`
- Sessions, Messages & Lifecycle:
  `[sessions.svelte.ts:RecentlyDeletedSessions]`,
  `[sessions.svelte.ts:createSessionsStore]`, `[sessions.svelte.ts:sessions]`,
  `[sessionFilters.ts:Filters]`, `[sessionFilters.ts:defaultFilters]`,
  `[sessionFilters.ts:loadSavedFilters]`, `[sessionFilters.ts:saveFilters]`,
  `[sessionFilters.ts:filtersToParams]`, `[sessionFilters.ts:hasDateFilters]`,
  `[sessionFilters.ts:splitExcludeProjectParam]`,
  `[sessionFilters.ts:parseFiltersFromParams]`,
  `[sessionGroups.ts:SessionGroupInput]`, `[sessionGroups.ts:SessionGroup]`,
  `[sessionGroups.ts:buildSessionGroups]`, `[sessionGroups.ts:groupSessions]`,
  `[sessionGroups.ts:statusTiers]`, `[sessionGroups.ts:orderSessionGroups]`,
  `[sessionRouteParams.ts:SESSION_ANALYTICS_WINDOW_PARAM]`,
  `[sessionRouteParams.ts:SESSION_LABEL_PARAM]`,
  `[sessionRouteParams.ts:SESSION_PR_PARAM]`,
  `[sessionRouteParams.ts:normalizeLabelFilters]`,
  `[sessionRouteParams.ts:joinLabelFilterParam]`,
  `[sessionRouteParams.ts:splitLabelFilterParam]`,
  `[sessionRouteParams.ts:routeParamsFromSearch]`,
  `[sessionRouteParams.ts:searchFromRouteParams]`,
  `[sessionRouteParams.ts:SESSION_FILTER_KEYS]`,
  `[sessionRouteParams.ts:hasFilterParams]`,
  `[sessionRouteParams.ts:hasSessionDateIntent]`,
  `[sessionRouteParams.ts:hasSessionRouteDateIntent]`,
  `[sessionRouteParams.ts:sessionDateIntentCleared]`,
  `[sessionRouteParams.ts:parseWindowDaysParam]`,
  `[sessionRouteParams.ts:sessionRouteParamsForFilters]`,
  `[sessionRouteParams.ts:sessionRouteParamsForDetailExit]`,
  `[sessionRouteParams.ts:filterParamsEqual]`,
  `[sessionRows.ts:sidebarIndexRowToSession]`, `[sessionRows.ts:indexFields]`,
  `[sessionRows.ts:sameSessionFields]`, `[sessionRows.ts:sameField]`,
  `[sessionActivity.svelte.ts:findActiveBucketIndex]`,
  `[sessionActivity.svelte.ts:sessionActivity]`,
  `[sessionStatus.svelte.ts:SessionStatusInput]`,
  `[sessionStatus.svelte.ts:recencyKey]`,
  `[sessionStatus.svelte.ts:SessionStatus]`,
  `[sessionStatus.svelte.ts:getSessionStatus]`,
  `[sessionTiming.svelte.ts:sessionTiming]`,
  `[messages.svelte.ts:MessagesStore]`, `[messages.svelte.ts:messages]`
- Usage & Yoked Dates: `[usage.svelte.ts:UsagePairwiseSide]`,
  `[usage.svelte.ts:UsagePairwiseSideSelection]`,
  `[usage.svelte.ts:UsagePairwiseSelection]`,
  `[usage.svelte.ts:UsageProjectFilterItem]`, `[usage.svelte.ts:UsageMode]`,
  `[usage.svelte.ts:usage]`, `[usagePreferences.ts:GroupBy]`,
  `[usagePreferences.ts:TimeSeriesView]`,
  `[usagePreferences.ts:AttributionView]`, `[usagePreferences.ts:Toggles]`,
  `[usagePreferences.ts:loadToggles]`, `[usagePreferences.ts:saveToggles]`,
  `[usagePreferences.ts:UsageFilterState]`,
  `[usagePreferences.ts:loadUsageFilters]`,
  `[usagePreferences.ts:saveUsageFilters]`,
  `[usageRangeSummary.ts:summaryForDateRange]`,
  `[usageTokenTypes.ts:ALL_TOKEN_TYPES]`,
  `[usageTokenTypes.ts:UsageTokenType]`, `[usageTokenTypes.ts:TokenBreakdown]`,
  `[usageTokenTypes.ts:canonicalTokenTypes]`,
  `[usageTokenTypes.ts:selectedTokenTypesFromParams]`,
  `[usageTokenTypes.ts:withSelectedTokenTypes]`,
  `[usageTokenTypes.ts:sumSelectedTokens]`,
  `[usageUrl.ts:DEFAULT_WINDOW_DAYS]` (`30`), `[usageUrl.ts:joinCsvParts]`,
  `[usageUrl.ts:UsageUrlState]`, `[usageUrl.ts:parseWindowDays]`,
  `[usageUrl.ts:buildUsageUrlParams]`,
  `[usageUrl.ts:mergeUsageAndSessionUrlParams]`,
  `[yokedDates.svelte.ts:YokedDateMode]`,
  `[yokedDates.svelte.ts:PanelDateState]`,
  `[yokedDates.svelte.ts:YokedDateRange]`,
  `[yokedDates.svelte.ts:StoredYokedDates]`,
  `[yokedDates.svelte.ts:YOKED_DATES_STORAGE_KEY]`,
  `[yokedDates.svelte.ts:panelDateState]`,
  `[yokedDates.svelte.ts:panelStateToRange]`,
  `[yokedDates.svelte.ts:rangeToPanelDate]`,
  `[yokedDates.svelte.ts:sessionParamsToPanelDate]`,
  `[yokedDates.svelte.ts:rangeToSessionParams]`,
  `[yokedDates.svelte.ts:panelDateToSessionFilterParams]`,
  `[yokedDates.svelte.ts:rangeToActivityParams]`,
  `[yokedDates.svelte.ts:rangeToInsightParams]`,
  `[yokedDates.svelte.ts:YokedDatesStore]`,
  `[yokedDates.svelte.ts:yokedDates]`
- Sync, Events, Workspace, Insights & Friction:
  `[sync.svelte.ts:commitsDisagree]`, `[sync.svelte.ts:sync]`,
  `[events.svelte.ts:EVENTS_STORE_HEAL_INTERVAL_MS]` (`60_000`),
  `[events.svelte.ts:events]`, `[browserSync.svelte.ts:BrowserSyncPlatform]`,
  `[browserSync.svelte.ts:browserSyncPlatforms]`,
  `[browserSync.svelte.ts:browserSync]`,
  `[codexCloud.svelte.ts:codexCloudStatus]`, `[data.svelte.ts:DataView]`,
  `[data.svelte.ts:data]`, `[file-references.svelte.ts:MIN_REFRESH_INTERVAL_MS]`
  (`15_000`), `[file-references.svelte.ts:FileReferencesStore]`,
  `[file-references.svelte.ts:fileReferences]`,
  `[friction.svelte.ts:friction]`, `[insights.svelte.ts:InsightTask]`,
  `[insights.svelte.ts:insights]`, `[liveTick.svelte.ts:liveTick]`,
  `[modelAliases.svelte.ts:modelAliases]`,
  `[outcomeTotals.svelte.ts:OutcomeWindow]`,
  `[outcomeTotals.svelte.ts:OutcomeTotalsStore]`,
  `[outcomeTotals.svelte.ts:outcomeTotals]`
- Search, Bookmarks, Routing, Settings & UI: `[search.svelte.ts:SearchMode]`,
  `[search.svelte.ts:SearchSort]`, `[search.svelte.ts:SnippetFormat]`,
  `[search.svelte.ts:PaletteSearchResult]`,
  `[search.svelte.ts:RetainedSearch]`, `[search.svelte.ts:SearchFailure]`,
  `[search.svelte.ts:SEARCH_MODE_STORAGE_KEY]`,
  `[search.svelte.ts:SearchStore]`, `[search.svelte.ts:createSearchStore]`,
  `[search.svelte.ts:searchStore]`,
  `[inSessionSearch.svelte.ts:SearchCursor]`,
  `[inSessionSearch.svelte.ts:SearchMessageSource]`,
  `[inSessionSearch.svelte.ts:SearchView]`,
  `[inSessionSearch.svelte.ts:linkedOrdinal]`,
  `[inSessionSearch.svelte.ts:InSessionSearchStore]`,
  `[inSessionSearch.svelte.ts:inSessionSearch]`,
  `[pins.svelte.ts:createPinsStore]`, `[pins.svelte.ts:pins]`,
  `[starred.svelte.ts:createStarredStore]`, `[starred.svelte.ts:starred]`,
  `[read-progress.svelte.ts:ReadProgressMarker]`,
  `[read-progress.svelte.ts:buildReadProgressToken]`,
  `[read-progress.svelte.ts:ReadProgressStore]`,
  `[read-progress.svelte.ts:readProgress]`, `[router.svelte.ts:Route]`,
  `[router.svelte.ts:getBasePath]`, `[router.svelte.ts:decodePathSegment]`,
  `[router.svelte.ts:parsePath]`, `[router.svelte.ts:RouterStore]`,
  `[router.svelte.ts:router]`, `[settings.svelte.ts:ArchiveContentPolicy]`,
  `[settings.svelte.ts:ToolResultImagesPolicy]`,
  `[settings.svelte.ts:RecallExtractSettings]`,
  `[settings.svelte.ts:RecallExtractSave]`,
  `[settings.svelte.ts:SessionProvider]`, `[settings.svelte.ts:settings]`,
  `[ui.svelte.ts:MessageLayout]`, `[ui.svelte.ts:ReadingWidth]`,
  `[ui.svelte.ts:TranscriptMode]`, `[ui.svelte.ts:PublishTarget]`,
  `[ui.svelte.ts:ScrollCall]`, `[ui.svelte.ts:scrollCallParams]`,
  `[ui.svelte.ts:parseScrollCall]`, `[ui.svelte.ts:BlockType]`,
  `[ui.svelte.ts:ALL_BLOCK_TYPES]`, `[ui.svelte.ts:parseBlockFilters]`,
  `[ui.svelte.ts:serializeBlockFilters]`, `[ui.svelte.ts:ZOOM_STEPS]`,
  `[ui.svelte.ts:READING_WIDTHS]`, `[ui.svelte.ts:ui]`,
  `[messageColors.svelte.ts:messageColors]`, `[perf.svelte.ts:PerfEntryKind]`,
  `[perf.svelte.ts:PerfEntryStatus]`, `[perf.svelte.ts:PerfEntry]`,
  `[perf.svelte.ts:installPerfFetchInstrumentation]`,
  `[perf.svelte.ts:createPerfStore]`, `[perf.svelte.ts:perf]`

## Invariants

- **Monotonic version & LatestRead cancellation**: All async read stores gate
  commits and `loading` cleanup on monotonic version counters and `LatestRead`
  signals (`[activity.svelte.ts:ActivityStore.load]`,
  `[analytics.svelte.ts:AnalyticsStore.executeFetch]`,
  `[data.svelte.ts:DataStore.load]`,
  `[file-references.svelte.ts:FileReferencesStore.accept]`,
  `[friction.svelte.ts:FrictionStore.load]`,
  `[insights.svelte.ts:InsightsStore.load]`,
  `[outcomeTotals.svelte.ts:OutcomeTotalsStore.read]`,
  `[pins.svelte.ts:PinsStore.loadAll]`,
  `[search.svelte.ts:SearchStore.executeSearch]`,
  `[sessionActivity.svelte.ts:SessionActivityStore.load]`,
  `[sessionTiming.svelte.ts:SessionTimingStore.load]`,
  `[sessions.svelte.ts:SessionsStore.loadSidebarPage]`,
  `[settings.svelte.ts:SettingsStore.load]`,
  `[starred.svelte.ts:StarredStore.doLoad]`,
  `[sync.svelte.ts:SyncStore.loadStats]`,
  `[usage.svelte.ts:UsageStore.fetchAllSteps]`).
- **Session & message pagination consistency**:
  `[messages.svelte.ts:MESSAGE_PAGE_SIZE]` (`1000`) /
  `[messages.svelte.ts:FULL_SESSION_MESSAGE_THRESHOLD]` (`3000`) switch
  between full ascending load and progressive descending tail load;
  `[messages.svelte.ts:acceptWindow]` and
  `[messages.svelte.ts:pageJoinsWindow]` never mix rows across differing
  `loadedRevision` values; `[messages.svelte.ts:MAX_LOAD_ATTEMPTS]` (`3`) caps
  409 revision-change and transient reload retries;
  `[sessions.svelte.ts:SESSION_PAGE_SIZE]` (`500`) bounds sidebar paging,
  `[sessions.svelte.ts:hydrateVisibleSessions]` (`sessions.svelte.ts:494-548`)
  schedules visible row fetches through the shared `panelReads` limiter
  (`../utils/limit.js`, max `3`, `{ front: true }`),
  `[sessions.svelte.ts:navigateToSession]` gates its 404 fallback on
  `isRawLookupInput(id)` and resolves via `resolveRawLookup(ids)`, and
  `[sessions.svelte.ts:SessionsStore.view]` keeps index fields authoritative
  over cached detail rows.
- **Session grouping, status & machine filtering**:
  `[sessionGroups.ts:groupSessions]` resolves single-parent chains and
  multi-parent `parent_session_ids` via `findPublicRoots` with cycle
  protection, adopts orphan teammates in two passes within the same project,
  and derives `primarySessionId`; `[sessionStatus.svelte.ts:getSessionStatus]`
  evaluates `awaiting_user && age < RECENTLY_ACTIVE_MS` (`< 10m`) ->
  `"waiting"` (falling back to `"quiet"` at `>= 10m` when non-flagged), `< 1m`
  -> `"working"`, `< 10m` -> `"idle"`, non-pending/non-truncated -> `"quiet"`,
  `< 60m` -> `"stale"`, else `"unclean"`;
  `[sessions.svelte.ts:SessionsStore.machineRowsDisabled]` (driven by
  `[sessions.svelte.ts:SessionsStore.loadMachines]`) disables per-machine
  toggles when `filters.machine` is non-empty and status is `"pending"`,
  `"unavailable"`, or `machineResolution?.selector !== filters.machine`
  (leaving toggles enabled when `status === "invalid"` for the current
  selector).
- **Activity, Analytics, Data & Usage scoping**:
  `[activity.svelte.ts:parseWindowDays]` and `[usageUrl.ts:parseWindowDays]`
  require canonical integer strings;
  `[activity.svelte.ts:ActivityStore.loadSessionPage]` refreshes the whole
  report on invalid report ID/cursor errors;
  `[analytics.svelte.ts:AnalyticsStore.fetchSignalsForQuality]` omits the
  `model` filter; `[data.svelte.ts:DataStore]` tracks `dateSelection` /
  `dateParams` / `setDateSelection` and subscribes to `events` (`"sessions"` /
  `"sync"`) with `DATA_REFRESH_DEBOUNCE_MS` (`300`) and
  `SAFETY_NET_REFRESH_MS` (`5 * 60 * 1000`); branch filtering (`branch` /
  `git_branch` / `selectedGitBranch` / `focusedBranch` / `branchBreakdowns` /
  `summaryHasBranchBreakdowns`) spans `sessions.svelte.ts`,
  `activity.svelte.ts`, `usage.svelte.ts`, `usagePreferences.ts`,
  `usageRangeSummary.ts`, and `usageUrl.ts`; `[usage.svelte.ts:UsageStore]`
  tracks `hiddenCost` / `countHiddenSessions` / `hideHiddenSessions`,
  schedules panel reads through `panelReads` (`panelStep`), and
  `[usage.svelte.ts:UsageStore.fetchSummary]` executes two-phase
  `partial: true` -> `partial: false` fetches when `catchingUp` is returned,
  recovers once from `unknown_project_key`, and rolls back provisional brushed
  summaries on error; `[usageRangeSummary.ts:summaryForDateRange]` and
  `[usageTokenTypes.ts:canonicalTokenTypes]` enforce deterministic ordering.
- **Local persistence & URL round-tripping**:
  `[sessionFilters.ts:SESSION_FILTERS_VERSION]` (`2`),
  `[read-progress.svelte.ts:STORAGE_VERSION]` (`2`, capped at `500` entries
  with monotonic `ordinal`), and `[yokedDates.svelte.ts:YokedDatesStore]`
  (`version === 2`) validate schemas on read and rewrite/fallback on mismatch;
  `[router.svelte.ts:RouterStore]` preserves `"desktop"` in `STICKY_PARAMS`
  and carries `SESSION_FILTER_KEYS` only on `"sessions"`;
  `[sessionRouteParams.ts:sessionRouteParamsForFilters]` preserves
  `window_days` when dates match the rolling range, when neither `nextParams`
  nor `currentParams` has fixed date params, or when
  `fixedSessionDateParamsEqual(nextParams, currentParams)` holds;
  `[ui.svelte.ts:syncDesktopZoom]` serializes Tauri native zoom updates behind
  a monotonic counter.
- **Sync, Events & Daemon Restart**: `[events.svelte.ts:EventsStore]`
  deduplicates subscribers by `Symbol()` and only opens SSE streams when
  available, visible, and not permanently failed; `[sync.svelte.ts:SyncStore]`
  distinguishes `readOnly`, `archiveOnly`, `remoteLiveAllowed`,
  `remoteUnreachable`, and `backendDegraded`, and gates `watchSession`
  acknowledgement on connection identity and generation;
  `[settings.svelte.ts:SettingsStore.waitForReplacement]` polls `getApiPing`
  every `1_000` ms up to `30_000` ms requiring a changed non-empty
  `instance_id`; `[browserSync.svelte.ts:BrowserSyncStore.start]` prevents
  concurrent browser syncs.
- **Search, Pins, Starred & Telemetry**:
  `[inSessionSearch.svelte.ts:InSessionSearchStore]` requires `isOpen` and
  non-blank `debouncedQuery` and blocks `goTo` during composition or query
  mismatch; `[search.svelte.ts:SearchStore]` limits palette content results to
  `30` (`120` fetched) and retries transient fulltext errors once;
  `[pins.svelte.ts:PinsStore]` guards per-message mutations in `#inflight`;
  `[starred.svelte.ts:StarredStore]` serializes per-session queues and caps
  retries at `3`; `[perf.svelte.ts:PerfStore]` caps entries at `maxEntries`
  (`200`) and `[perf.svelte.ts:installPerfFetchInstrumentation]` records only
  `/api/` paths.

## Side Effects

- **HTTP API & SSE streams**: Stores issue generated service and streaming
  requests via `SessionsService`, `AnalyticsService`, `UsageService`,
  `DataService`, `MetadataService`, `SearchService`, `PinsService`,
  `StarredService`, `SettingsService`, `FrictionService`, `InsightsService`,
  `KataService`, `CodexCloudService`, `SyncService`, `HealthService`,
  `DaemonService`, `fetchActivityReport`, `fetchActivitySessions`,
  `watchEvents`, `watchSession`, `syncBrowser`, `triggerSync`,
  `triggerResync`, `generateInsight`, `getApiV1SessionsByIdFileReferences`,
  `getApiV1SessionsByIdTiming` (`[sessionTiming.svelte.ts:sessionTiming]`),
  and `getApiV1SessionIdsResolve` (`[sessions.svelte.ts:sessions]`).
- **`localStorage` persistence**: Read/written directly by
  `[read-progress.svelte.ts:readProgress]`, `[settings.svelte.ts:settings]`
  (auth token via `setAuthToken`), and `[starred.svelte.ts:starred]`;
  persisted via `@kenn-io/kit-ui` `Setting` by
  `[messageColors.svelte.ts:messageColors]`, `[search.svelte.ts:searchStore]`,
  `[sessionFilters.ts:loadSavedFilters]` / `[sessionFilters.ts:saveFilters]`,
  `[ui.svelte.ts:ui]` (which also runs `migrateHighContrastKey` and
  `initTheme({ storageKey: "theme" })`), `[usagePreferences.ts:loadToggles]` /
  `[usagePreferences.ts:saveToggles]` / `[usagePreferences.ts:loadUsageFilters]`
  / `[usagePreferences.ts:saveUsageFilters]`, and
  `[yokedDates.svelte.ts:yokedDates]`.
- **DOM, History & CSS mutations**: `[router.svelte.ts:router]` calls
  `history.pushState`/`replaceState` and listens to `window` `popstate`;
  `[activity.svelte.ts:ActivityStore.attach]` and
  `[data.svelte.ts:DataStore.attach]` attach `popstate` listeners;
  `[events.svelte.ts:events]` and `[sync.svelte.ts:sync]` listen to `document`
  `visibilitychange` (while `[sessions.svelte.ts:sessions]` reads
  `document.hidden` inside `safetyNetTimer` and calls `showFlash` on delete
  errors); `[messageColors.svelte.ts:messageColors]` mutates
  `document.documentElement.style` and `data-message-role-patterns`;
  `[ui.svelte.ts:ui]` mutates `document.documentElement` zoom/reading-width,
  listens to `matchMedia` and `window` `"message"`, and invokes Tauri
  `webview.setZoom`; `[settings.svelte.ts:SettingsStore]` calls
  `window.location.reload()` after daemon restart;
  `[perf.svelte.ts:installPerfFetchInstrumentation]` wraps `globalThis.fetch`.
- **Timers, `$effect.root` & telemetry**: `setTimeout`/`setInterval` timers run
  in `[browserSync.svelte.ts:browserSync]`, `[data.svelte.ts:data]`,
  `[events.svelte.ts:events]`, `[file-references.svelte.ts:fileReferences]`,
  `[inSessionSearch.svelte.ts:inSessionSearch]`,
  `[liveTick.svelte.ts:liveTick]`, `[messages.svelte.ts:messages]`,
  `[search.svelte.ts:searchStore]`, `[sessionStatus.svelte.ts:now]`,
  `[sessions.svelte.ts:sessions]`, `[settings.svelte.ts:settings]`,
  `[starred.svelte.ts:starred]`, and `[sync.svelte.ts:sync]`; telemetry and
  perf entries are emitted via `reportTelemetry`, `reportErrorShown`,
  `reportSyncFailed`, and `perf.recordPanel`.
- **Pure modules (no external side effects)**: `[sessionGroups.ts]`,
  `[sessionRouteParams.ts]`, `[sessionRows.ts]`, `[usageRangeSummary.ts]`,
  `[usageTokenTypes.ts]`, `[usageUrl.ts]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
