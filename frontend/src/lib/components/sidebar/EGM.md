# Sidebar

## Overview

Implements the virtualized sidebar session tree and list (`SessionList.svelte`),
individual session row and overlay actions (`SessionItem.svelte`), and pure
grouping/layout/keyboard-navigation utilities (`session-list-utils.ts`).
Supports flat, agent-grouped, and project-grouped views, collapsible
continuation/subagent/teammate hierarchies, visible index-only hydration,
infinite-scroll pagination, batch multi-select deletion, inline renaming,
context menus, and manual project assignment.

## Interface

- `[SessionList.svelte]` - Default Svelte 5 container component (no `$props()`
  or exports; passes internal `[SessionList.svelte:statusFilterSection]`
  snippet to `SessionFilterControl`).
- `[SessionItem.svelte:Props]` - Default Svelte 5 row component accepting
  `{ session: SessionGroupInput, continuationCount?: number, groupSessionIds?: string[], groupSessions?: SessionGroupInput[], sectionAgent?: string, hideProject?: boolean, compact?: boolean, expanded?: boolean, onToggleExpand?: () => void, depth?: number, isLastChild?: boolean, hasSubagents?: boolean, hasTeammates?: boolean, selectMode?: boolean, selected?: boolean }`.
- `[session-list-utils.ts]` - Exports constants `ITEM_HEIGHT` (`42`),
  `HEADER_HEIGHT` (`28`), `OVERSCAN` (`10`), `STORAGE_KEY_GROUP`
  (`"agentsview-group-mode"`); types `GroupMode`, `GroupSection`,
  `AgentSection`, `DisplayItem`; and functions `getLegacyGroupMode`,
  `selectPrimaryId`, `groupPrimary`, `buildGroupSections`,
  `subagentDescendantMatcher`, `buildDisplayItems`,
  `adjacentVisibleSessionId`, `computeTotalSize`, `findStart`.

## Invariants

- `[session-list-utils.ts:getLegacyGroupMode]` - Reads the legacy
  `"agentsview-group-by-agent"` flag via
  `new Setting(STORAGE_KEY, false, flagCodec)` returning `"agent"` or `"none"`
  as fallback for `SessionList.svelte`'s `groupSetting`
  (`new Setting<GroupMode>(STORAGE_KEY_GROUP, getLegacyGroupMode(), oneOf(["none", "agent", "project"]))`).
- `[session-list-utils.ts:selectPrimaryId]` &
  `[session-list-utils.ts:buildGroupSections]` - Prefers `id === groupKey`
  when subagents exist or latest timestamp otherwise; resolves each group's
  primary session via `groupPrimary` and sorts grouped sections descending by
  group count (`[]` when `mode === "none"`).
- `[session-list-utils.ts:buildDisplayItems]` - Deduplicates subagents, breaks
  ancestor cycles (`parentOf`), classifies ancestry against
  `g.allSessions ?? g.sessions` in order (`subagentDescendantMatcher` ->
  teammate -> continuation), sorts children descending by timestamp, and emits
  heights (`42`/`56` root, `34`/`50` child, `28` header).
- `[session-list-utils.ts:adjacentVisibleSessionId]` &
  `[session-list-utils.ts:findStart]` - Resolves keyboard navigation across
  visible sessions, sub-group headers, collapsed groups, and section headers;
  binary-searches virtual window start with `OVERSCAN * ITEM_HEIGHT` padding.
- `[SessionList.svelte:collapseAll]` & `[SessionList.svelte:toggleChainExpand]`
  \- Initializes grouped sections collapsed (`groupSetting.value !== "none"`),
  couples `subagent:` and `team:` subgroup expansion when toggling a parent
  key, and under `starred.filterOnly` preserves `allSessions` for ancestry
  walks and recomputes primary IDs.
- `[SessionList.svelte:visibleItems]` & `[SessionList.svelte:prevRevealedId]` -
  Hydrates only visible `"session"` rows with
  `is_index_only && !details && !display_name`, triggers `loadMore()` within
  `ITEM_HEIGHT * 30` of bottom, clamps `scrollTop`, restricts batch
  selection/deletion to visible `displayItems`, and auto-expands collapsed
  groups/chains to reveal newly active sessions.
- `[SessionItem.svelte:isActive]` & `[SessionItem.svelte:hasUnread]` -
  Highlights collapsed parents for active/unread children but restricts
  expanded parents to their own session ID; detects orphaned teammates when
  `depth === 0 && isTeamSession`; gates "Change project" on `!sync.readOnly`
  and inline `.star-btn` on `!compact && !renaming`.
- `[SessionItem.svelte:submitRename]`, `[SessionItem.svelte:keepInViewport]`,
  `[SessionItem.svelte:handleMenuKeydown]` - Re-opens rename input with error
  on rejection, clamps context menu and project editor inside viewport edges
  (`MENU_EDGE_GAP = 4`), traps `Escape` via `e.preventDefault()`, and
  preserves modified/non-primary link clicks (`handleSessionClick`).

## Side Effects

- `[session-list-utils.ts:getLegacyGroupMode]` & `[SessionList.svelte:$effect]`
  \- Reads legacy flag and reads/writes `localStorage` (`STORAGE_KEY_GROUP`)
  via `Setting`.
- `[SessionList.svelte]` - Calls `sessions.attachSidebar()`,
  `registerSessionList(...)`, `sessions.hydrateVisibleSessions`,
  `sessions.loadMore`, `sessions.batchDeleteSessions`,
  `sessions.selectSession`, `sessions.toggleSelectMode`, `sessions.selectAll`,
  `sessions.clearSelection`, `sessions.setTerminationFilter`,
  `sessions.toggleTerminationStatus`, and `sessions.retrySidebar`; attaches
  `ResizeObserver`, `requestAnimationFrame` scroll throttling,
  `overlayScrollbars`, and writes `containerRef.scrollTop`.
- `[SessionItem.svelte]` - Calls `starred.toggle`, `sessions.loadProjects`,
  `sessions.assignSessionProject`, `sessions.clearSessionProjectAssignment`,
  `sessions.renameSession`, `sessions.deleteSession`,
  `sessions.toggleSelection`, `sessions.selectSession`, and `showFlash`;
  mounts/removes overlays on `document.body`; registers deferred
  `click`/`contextmenu`/`keydown` listeners on `document`; opens tabs via
  `window.open`; and manages element `.focus()`/`.select()`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
