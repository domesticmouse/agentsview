# Trash

## Overview
Implements the Trash library page (`TrashPage.svelte`) for viewing soft-deleted sessions and restoring individual sessions, permanently deleting individual sessions, or emptying the entire trash archive.

## Interface
- `[TrashPage.svelte]` - Default Svelte 5 page component (declares no `$props()`, callbacks, or `<script module>` exports).
- Consumes `[TrashPage.svelte:sessions]` store methods (`clearRecentlyDeleted`, `invalidateFilterCaches`, `load`) and `SessionsService` endpoints.

## Invariants
- `[TrashPage.svelte:trashRead]` & `[TrashPage.svelte:loadTrash]` - Uses `LatestRead` (`isCurrent`/`finish`) so aborted (`isAbortError`) or superseded reads never overwrite state or prematurely clear `loading`.
- `[TrashPage.svelte:trashedSessions]` / `[TrashPage.svelte:emptying]` - Header count (`.trash-count`) and Empty Trash action (`.empty-all-btn`, disabled while `emptying` is true) render only when `!loading && trashedSessions.length > 0`.
- `[TrashPage.svelte:loadError]` / `[TrashPage.svelte:loading]` - View state precedence: `loadError && length === 0` (`LoadError`) -> `loading && length === 0` (`LoadingState`) -> `length === 0` (`EmptyState`) -> list (with optional `LoadError` banner).
- `[TrashPage.svelte:displayName]` - Resolves `display_name ?? normalizeMessagePreview(first_message)` truncated to 70 characters, falling back to `session.project`; `.trash-deleted` renders only when `session.deleted_at` is truthy.

## Side Effects
- `[TrashPage.svelte:onMount]` & `[TrashPage.svelte:onDestroy]` - Loads trash on mount via `loadTrash()` and cancels in-flight reads via `trashRead.cancel()`.
- `[TrashPage.svelte:loadTrash]`, `[TrashPage.svelte:restoreSession]`, `[TrashPage.svelte:permanentDelete]`, `[TrashPage.svelte:emptyAll]` - Call `SessionsService.getApiV1Trash`, `postApiV1SessionsByIdRestore`, `deleteApiV1SessionsByIdPermanent`, and `deleteApiV1Trash`; update `sessions` store (`clearRecentlyDeleted`, `invalidateFilterCaches`, `load`); and display errors via `showFlash(..., { tone: "danger" })`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
