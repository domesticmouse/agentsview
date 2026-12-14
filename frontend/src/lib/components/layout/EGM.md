# layout

## Overview

Provides the application shell and session header/chrome components
(`ThreeColumnLayout`, `AppHeader`, `StatusBar`, `SessionBreadcrumb`,
`SessionOpenMenu`, `SessionUsageStats`, `SessionSignalPanels`,
`SessionPromptPicker`, `TranscriptControls`, `TranscriptViewMenu`,
`ProjectTypeahead`, `SidebarToggleButton`) along with reactive controllers
(`SessionOpeners`, `SessionUsage`) and layout/DOM helpers (`breadcrumbLayout`,
`prompt-picker`, `sidebar-width`).

## Interface

- `ThreeColumnLayout` (`[ThreeColumnLayout.svelte:Props]`): `$props()`
  `{ sidebar: Snippet; content: Snippet; vitals?: Snippet }`.
- `AppHeader` (`[AppHeader.svelte:tabs]`): no `$props()`; renders `TopBar`,
  tabs, `ProjectTypeahead`, overflow menu, and `ImportModal`.
- `StatusBar` (`[StatusBar.svelte:failedRemoteHosts]`): no `$props()`; renders
  archive counts, Codex Cloud/backend notices, zoom controls, remote failure
  popover, and sync progress.
- `SessionBreadcrumb` (`[SessionBreadcrumb.svelte:Props]`): `$props()`
  `{ session: Session | undefined; onBack: () => void }`.
- `SessionOpenMenu` (`[SessionOpenMenu.svelte:Props]`): `$props()`
  `{ openers: SessionOpeners }`; `SessionUsageStats`
  (`[SessionUsageStats.svelte:Props]`): `$props()` `{ usage: SessionUsage }`.
- `SessionSignalPanels` (`[SessionSignalPanels.svelte:Props]`): `$props()`
  `{ session: Session; onclose: () => void }`.
- `SessionPromptPicker` (`[SessionPromptPicker.svelte:readPrompts]`): no
  `$props()`; `TranscriptControls` (`[TranscriptControls.svelte]`): no
  `$props()`; `TranscriptViewMenu` (`[TranscriptViewMenu.svelte:preview]`): no
  `$props()`.
- `ProjectTypeahead` (`[ProjectTypeahead.svelte:Props]`): `$props()`
  `{ projects: ProjectInfo[]; value: string; onselect: (value: string) => void; onquery?: (query: string) => void; includeAll?: boolean = true; allowCustom?: boolean = false; customLabel?: string; placeholder?: string; title?: string; emptyLabel?: string; disabled?: boolean = false; triggerPrefix?: string = ""; allLabel?: string }`.
- `SidebarToggleButton` (`[SidebarToggleButton.svelte:Props]`): `$props()`
  `{ placement: "sidebar" | "content" }`.
- `SessionOpeners` (`[sessionOpeners.svelte.ts:SessionOpeners]`): reactive class
  `(getSession: () => Session | undefined)` exposing `menuOpen`, `openers`,
  `feedback`, `feedbackKind`, `sessionDir`, derived flags (`isLocal`,
  `canLaunch`, `canCopyCommand`, `showDropdown`, grouped openers), and
  `resumeIn`/`resumeDefault`/`copyResumeCommand`/`copyFilePath`/`openIn`.
- `SessionUsage` (`[sessionUsage.svelte.ts:SessionUsage]`): exports
  `SessionUsageBreakdownEntry` and reactive class `SessionUsage`
  `(getSession: () => Session | undefined)` exposing `cost`, `costIsRollup`,
  `rollupSubagentCount`, `breakdownCount`, `breakdown`, `planUsage`,
  `captureCoverage`, `loaded`, `rootTitle`, `breakdownOpen`,
  `breakdownLoading`, `planUsageOpen`, `rootId`, and derived display getters
  `[sessionUsage.svelte.ts:SessionUsageBreakdownEntry]`.
- `breadcrumbLayout` (`[breadcrumbLayout.ts:keepInsidePane]`): exports
  `keepInsidePane(menu)` and `markWrappedGroups(header)`
  `[breadcrumbLayout.ts:markWrappedGroups]`.
- `prompt-picker` (`[prompt-picker.ts:setPromptPickerTrigger]`): exports
  `setPromptPickerTrigger(button)` and `openPromptPicker()`
  `[prompt-picker.ts:openPromptPicker]`.
- `sidebar-width` (`[sidebar-width.ts:clampSidebarWidthForLayout]`): exports
  `SIDEBAR_*` / `VITALS_*` / `SPLIT_HANDLE_SIZE` /
  `SIDEBAR_DESKTOP_BREAKPOINT` constants, `clampStoredSidebarWidth`,
  `clampStoredVitalsWidth`, `isDesktopSidebarLayout`,
  `clampSidebarWidthForLayout`, and `clampVitalsWidthForLayout`
  `[sidebar-width.ts:clampStoredSidebarWidth]`,
  `[sidebar-width.ts:clampVitalsWidthForLayout]`.

## Invariants

- `ThreeColumnLayout` mounts `vitals` and its `SplitResizeHandle` only when
  `Boolean(vitals) && isDesktop && ui.vitalsOpen && sessions.activeSessionId !== null`,
  and skips `ui.setSidebarWidth` / `ui.setVitalsWidth` when dragging does
  not alter the clamped display width
  `[ThreeColumnLayout.svelte:vitalsVisible]`,
  `[ThreeColumnLayout.svelte:handleResize]`.
- `sidebar-width` reserves at least `SIDEBAR_CONTENT_MIN = 480` for content
  while never clamping `layoutMaxWidth` below `minWidth` (`220` sidebar, `280`
  vitals) `[sidebar-width.ts:clampPaneWidthForLayout]`.
- `AppHeader` includes `"friction"` only when
  `sync.serverVersion?.friction_readable === true` and resets `activeTab` to
  `""` when the active route is not a visible tab
  `[AppHeader.svelte:frictionNavVisible]`, `[AppHeader.svelte:activeTab]`.
- `SessionBreadcrumb` cancels rename mode when switching sessions
  (`renameSessionId !== session?.id`), aligns DOM order with `641px`
  (`twoRowQuery`) and `1100px` (`wideQuery`) breakpoints plus
  `ui.isMobileViewport` (`controlsOnTitleRow` is
  `!twoRowQuery.current || wideQuery.current || ui.isMobileViewport`, and
  `SessionOpenMenu` + `sessionActions` move to `.phone-actions` when
  `!twoRowHeader`), and keeps `TranscriptControls` mounted when `session` is
  undefined `[SessionBreadcrumb.svelte:submitRename]`,
  `[SessionBreadcrumb.svelte:controlsOnTitleRow]`,
  `[SessionBreadcrumb.svelte:513-518]`.
- `breadcrumbLayout` clamps `.session-breadcrumb` menus within pane bounds (only
  when `position === "absolute"` and scaled by `cssZoom`) and throttles
  `data-wraps` / `metawrap` updates via `requestAnimationFrame`
  `[breadcrumbLayout.ts:keepInsidePane]`,
  `[breadcrumbLayout.ts:markWrappedGroups]`.
- `SessionPromptPicker` paginates `PAGE_SIZE = 1000` with `expected_revision`,
  retries up to `MAX_READS = 3` on `409`, displays at most `SHOWN = 100`
  items, and filters prompts to `promptsRevision === messages.loadedRevision`
  `[SessionPromptPicker.svelte:readPrompts]`,
  `[SessionPromptPicker.svelte:shown]`; `openPromptPicker` clicks `trigger`
  only when `aria-expanded !== "true"` `[prompt-picker.ts:openPromptPicker]`.
- `SessionSignalPanels` defers tool-sequence fetches while
  `messagesStore.loading && loadedRevision === null`, enforces
  `TOOL_SEQUENCES_MIN_INTERVAL_MS = 5_000` pacing, and retries `409` conflicts
  up to `TOOL_SEQUENCES_MAX_CONFLICTS = 3`
  `[SessionSignalPanels.svelte:readToolSequences]`.
- `SessionOpeners` requires `sync.hostSessionActionsAvailable` and detects
  remote sessions via `id.includes("~")`
  `[sessionOpeners.svelte.ts:SessionOpeners]`; `SessionUsage` invalidates on
  `usageFetchKey` changes and clamps `503 data_preparing` retries to
  `[1000, 30000]` ms `[sessionUsage.svelte.ts:usageFetchKey]`.
- `ProjectTypeahead` filters out `p.name === ""` so it does not collide with
  `allOption` (`name: ""`) `[ProjectTypeahead.svelte:options]`;
  `TranscriptViewMenu` keeps "Show all" mounted
  (`disabled={!ui.hasBlockFilters}`) `[TranscriptViewMenu.svelte:triggerText]`.
- `StatusBar` bounds desktop zoom buttons to `[67, 200]`, clears
  `openRemoteHost` when no longer in `failedRemoteHosts`, and ignores version
  clicks while `ui.activeModal === "resync" && sync.syncing`
  `[StatusBar.svelte:failedRemoteHosts]`.

## Side Effects

- `AppHeader`, `SessionBreadcrumb`, and `SessionOpeners` invoke
  `downloadExport`, `copyToClipboard`, `OpenersService`, and `SessionsService`
  resume/open/rename/delete endpoints, mutating `router`, `ui`, `sessions`,
  and `insights` `[AppHeader.svelte:handleExport]`,
  `[SessionBreadcrumb.svelte:copySessionLink]`,
  `[sessionOpeners.svelte.ts:SessionOpeners]`.
- `AppHeader` checks `document.documentElement.hasAttribute("data-kit-host")` to
  hide `.header-home` (`[AppHeader.svelte:hosted]`, `[AppHeader.svelte:247]`),
  reads `window.__EMBED_HOST_LOCAL_ORIGIN__` in `handleCopyMarkdownExportLink`
  `[AppHeader.svelte:handleCopyMarkdownExportLink]`, collapses
  Home/Theme/Settings/Shortcuts/running-import status into the overflow menu
  under `MediaQuery(MEDIA.compact)` (`[AppHeader.svelte:phone]`), and hands
  keyboard focus to replacement controls in `$effect.pre` across
  `phone.current` and `searchStage` transitions via `tick()`
  `[AppHeader.svelte:73-88]`.
- `SessionBreadcrumb` `copySessionLink()` resolves `hostSessionLink()`, reading
  `window.__KIT_UI_HOST_APP_LINK_BASE__` when `!isRemoteConnection()`
  `[SessionBreadcrumb.svelte:hostSessionLink]`,
  `[SessionBreadcrumb.svelte:copySessionLink]`.
- `StatusBar` runs two `10_000ms` `window.setInterval` timers (ticks and
  `codexCloudStatus.load()`), listens for `SERVER_URL_CHANGE_EVENT`, reloads
  `window.location` on version mismatch, calls `perf.togglePanel()`
  (`[StatusBar.svelte:192]`), `sync.retryStatus()` (`.remote-retry` and
  `.backend-warn`, `[StatusBar.svelte:208]`, `[StatusBar.svelte:216]`), and
  `sync.loadStats()` (`[StatusBar.svelte:226]`), and attaches `autoReposition`
  / `dismissable` `[StatusBar.svelte:openRemote]`.
- `ThreeColumnLayout` and `breadcrumbLayout` attach `ResizeObserver` /
  `MutationObserver` and `window` `"resize"` listeners, mutate `menu.style` /
  `data-wraps`, and dispatch `"metawrap"` events
  `[ThreeColumnLayout.svelte:measureLayoutWidth]`,
  `[breadcrumbLayout.ts:markWrappedGroups]`.
- `TranscriptControls`, `TranscriptViewMenu`, `SidebarToggleButton`, and
  `SessionUsageStats` mutate `ui` / `usage` state or navigate via
  `router.navigateToSession` `[TranscriptViewMenu.svelte:preview]`,
  `[SessionUsageStats.svelte:formatBreakdownContext]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
