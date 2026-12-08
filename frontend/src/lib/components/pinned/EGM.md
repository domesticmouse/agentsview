# Pinned

## Overview
Implements the Pinned Messages library page (`PinnedPage.svelte`) for browsing all pinned messages or pins scoped to the active `sessions.filters.project`, supporting truncated plain-text previews, full markdown expansion, clipboard copy, source session/ordinal navigation, and unpinning.

## Interface
- `[PinnedPage.svelte]` - Default Svelte 5 component export (declares no `$props()`, callbacks, or `<script module>` exports).
- Consumes shared stores: `[PinnedPage.svelte:pins.pins]`, `[PinnedPage.svelte:pins.loadAll]`, `[PinnedPage.svelte:pins.cancelAllPinsRead]`, `[PinnedPage.svelte:pins.removeReference]`, `[PinnedPage.svelte:pins.unpin]`, `[PinnedPage.svelte:sessions.filters.project]`, `[PinnedPage.svelte:sessions.byId]`, `[PinnedPage.svelte:sessions.view]`, `[PinnedPage.svelte:ui.scrollToOrdinal]`, `[PinnedPage.svelte:ui.renderUnknownXmlBlocksAsPreformatted]`, and `[PinnedPage.svelte:router.navigateToSession]`.

## Invariants
- `[PinnedPage.svelte:$effect]` - Triggers `pins.loadAll(sessions.filters.project || undefined)`, coercing an empty project string to `undefined`.
- `[PinnedPage.svelte:unpin]` - Branches on `pin.message_key`: calls `pins.removeReference(pin)` when truthy, otherwise `pins.unpin(pin.session_id, pin.message_id)`; scopes catch errors via `[PinnedPage.svelte:pinError]` and `[PinnedPage.svelte:failedPinId]` so `role="alert"` renders only on the failing card.
- `[PinnedPage.svelte:getSessionInfo]` - Resolves metadata from `pin.session_project`/`pin.session_agent`/`pin.session_display_name`/`normalizeMessagePreview(pin.session_first_message)` first, then `sessions.byId.get(pin.session_id)` via `sessions.view(row)`, and finally falls back to `"unknown"` and `pin.session_id.slice(0, 12) + "..."` (using `||` after `normalizeMessagePreview` because it can return `""`).
- `[PinnedPage.svelte:previewContent]` - Strips `<antThinking>...</antThinking>` and `[tool_use:...]` tags, trims, and truncates to 300 characters (`truncate(cleaned, 300)`). `[PinnedPage.svelte:hasMore]` enables expansion only when `(pin.content?.length ?? 0) > 300`; header session names truncate to 60 characters.
- `[PinnedPage.svelte:pins.pins]` - List rendering keys cards by `` `${pin.session_id}:${pin.message_key ?? pin.id}` ``, disables `.pin-card-meta` navigation when `pin.unresolved` is truthy, renders role `"U"` for `"user"` and `"A"` otherwise, and prioritizes view states as `pins.error && length === 0` (`LoadError`) -> `pins.loading && length === 0` (`LoadingState`) -> empty filtered/unfiltered (`EmptyState`) -> pin list (with optional `LoadError` banner).
- `[PinnedPage.svelte:handleCopy]` - Returns early without copying if `!content`.

## Side Effects
- Store / API reads & mutations: `[PinnedPage.svelte:$effect]` and `[PinnedPage.svelte:retryLoad]` call `pins.loadAll(...)`; `[PinnedPage.svelte:onDestroy]` calls `pins.cancelAllPinsRead()`; `[PinnedPage.svelte:unpin]` awaits `pins.removeReference` or `pins.unpin`.
- Navigation & UI scroll: `[PinnedPage.svelte:navigateToPin]` calls `ui.scrollToOrdinal(ordinal, sessionId)` and `router.navigateToSession(sessionId)`.
- Clipboard & timer: `[PinnedPage.svelte:handleCopy]` calls `copyToClipboard(content)` and schedules a `1500` ms `setTimeout` to clear `copiedId` if unchanged.
- `[PinnedPage.svelte:expanded]` - DOM injection & actions: expanded pin cards render `{@html renderMarkdown(...)}` and apply `use:highlightCodeFences`, `use:loadAssetImages`, and `{@attach overlayScrollbars({ axis: "y" })}`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
