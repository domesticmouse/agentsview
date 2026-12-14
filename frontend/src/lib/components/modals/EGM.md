# Modals

## Overview

Provides 7 self-contained Svelte 5 modal dialog components built on
`@kenn-io/kit-ui` (`Modal`, `Button`, `TextInput`, `Spinner`, `CopyValue` in
`PublishModal.svelte`, and `ShortcutSheet` in `ShortcutsModal.svelte` rather
than `Modal`) and localized via `m`. None of the modal components declare
`$props()`, bindables, or exported functions; instead, they coordinate
visibility, active targets, and actions through shared Svelte stores (`ui`,
`sessions`, `sync`, `router`) and generated API services (`ConfigService`,
`InsightsService`, `SessionsService`).

## Interface

- `[AboutModal.svelte:AboutModal]` - Default Svelte component displaying
  application version, commit, and UTC build date from `sync.serverVersion`.
- `[ConfirmDeleteModal.svelte:ConfirmDeleteModal]` - Default Svelte component
  confirming deletion of `sessions.activeSessionId`.
- `[GoToSessionModal.svelte:GoToSessionModal]` - Default Svelte component
  resolving partial or full session IDs and navigating to the matched session.
- `[PublishModal.svelte:PublishModal]` - Default Svelte component publishing a
  session or insight to a GitHub Gist, including GitHub token setup when
  unconfigured.
- `[ResyncModal.svelte:ResyncModal]` - Default Svelte component triggering full
  or incremental archive resyncs and showing live progress.
- `[ShortcutsModal.svelte:ShortcutsModal]` - Default Svelte component displaying
  keyboard shortcut groups, adapting modifier keys for macOS and including
  zoom shortcuts when running in desktop mode.
- `[UpdateModal.svelte:UpdateModal]` - Default Svelte component displaying
  update availability and upgrade instructions from `sync.updateAvailable` and
  `sync.latestVersion`.

## Invariants

- `[AboutModal.svelte:buildDate]` - Returns `null` when
  `sync.serverVersion?.build_date` is falsy; formats dates in UTC
  (`timeZone: "UTC"`) and falls back to the raw string if formatting throws;
  version/commit/date rows render only when `sync.serverVersion` is truthy.
- `[ConfirmDeleteModal.svelte:sessionName]` - Truncates the resolved label to 60
  characters (`truncate(raw, 60)`), falling back across `display_name`,
  non-empty `normalizeMessagePreview(first_message)`, `project`, and
  `m.confirm_delete_this_session()`.
- `[ConfirmDeleteModal.svelte:confirmDelete]` - Guards against missing
  `sessions.activeSessionId` or concurrent execution (`!id || deleting`),
  disables the delete action while `deleting` is true, and resets
  `deleting = false` in `finally`.
- `[ConfirmDeleteModal.svelte:focusDeleteButton]` - Defers `.focus()` on
  `.confirm-delete-action` until after `tick()` so it runs after `Modal`'s
  focus trap acquires initial focus.
- `[GoToSessionModal.svelte:SESSION_ID_LIMIT]` - Caps resolution queries at
  `1000` IDs and passes `response.ids.length >= SESSION_ID_LIMIT` to
  `resolveSessionId`.
- `[GoToSessionModal.svelte:isOpen]` - Requires
  `!closed && ui.activeModal === "goToSession"`; `submit`, `setError`,
  `$effect`, and post-await resolution checks abort state updates if closed or
  if `!lookup.isCurrent(signal)`.
- `[GoToSessionModal.svelte:submit]` - Rejects empty trimmed input locally
  (`errorKind = "empty"`), falls back to a second `getApiV1SessionIdsResolve`
  call (`raw_suffix: true, limit: 2`) and `resolveRawLookup(raw.ids)` when
  `resolution.kind === "unknown" && isRawLookupInput(value)`, ignores
  `isAbortError(error)`, and maps other failures to `errorKind = "failed"`
  (attaching `[GoToSessionModal.svelte:errorTelemetry]` for `"session"` only
  when `errorKind === "failed"`).
- `[GoToSessionModal.svelte:handleKeydown]` - Ignores IME composition and
  shortcut-ignored events
  (`composition.composing || isComposingKey(event) || ignoreShortcut(event)`
  paired with `use:protectFindInput`), submitting on `Enter` and closing on
  `Escape`.
- `[PublishModal.svelte:target]` - Snapshots `ui.publishTarget` (falling back to
  `sessions.activeSessionId`) and `[PublishModal.svelte:publishSecret]` once
  at initialization; `[PublishModal.svelte:isClosed]`
  (`closed || ui.activeModal !== "publish"`) and
  `configRead.isCurrent(signal)` guard async updates.
- `[PublishModal.svelte:doPublish]` - Sets `view = "error"` with
  `m.publish_no_session_selected()` when `!target`, branches between
  `InsightsService` (`"insight"`) and `SessionsService` (`"session"`), hides
  `Modal` `footer` during `view === "progress"`, and attaches
  `[PublishModal.svelte:errorTelemetry]` (`"export"`) when `view === "error"`.
- `[PublishModal.svelte:handleSaveToken]` - Trims `tokenInput` and refuses empty
  submissions.
- `[ResyncModal.svelte:startResync]` - Rejects immediately when `sync.readOnly`
  is true (`m.resync_error_read_only()`); maps
  `sync.triggerResync(...) === false` with empty error to
  `m.resync_error_in_progress()`.
- `[ResyncModal.svelte:handleClose]` - Blocks dismissal (`closable`,
  `closeOnOverlayClick`, footer hidden) while `view === "progress"`.
- `[ResyncModal.svelte:progressPct]` - Returns `0` when `!sync.progress` or
  `sync.progress.sessions_total <= 0` to prevent division by zero.
- `[ShortcutsModal.svelte:isMac]` - Evaluated once at initialization from
  `navigator.platform` to select modifier labels (`mod`, `escapeKey`,
  `deleteKey`); `[ShortcutsModal.svelte:groups]` includes zoom shortcuts only
  when `sync.isDesktop` is truthy.
- `[UpdateModal.svelte:sync.updateAvailable]` - Update instructions render only
  when both `sync.updateAvailable` and `sync.latestVersion` are truthy;
  current version falls back to `m.update_unknown()`.

## Side Effects

- Store modal dismissal: `[AboutModal.svelte:ui.activeModal]`,
  `[ConfirmDeleteModal.svelte:close]`, `[GoToSessionModal.svelte:closeModal]`,
  `[PublishModal.svelte:closeModal]`, `[ResyncModal.svelte:close]`,
  `[ShortcutsModal.svelte:ui.activeModal]`, and `[UpdateModal.svelte:close]`
  set `ui.activeModal = null`.
- `[ConfirmDeleteModal.svelte:sessions.deleteSession]` - Calls
  `sessions.deleteSession(id)` and calls `.focus()` on
  `.confirm-delete-action` after `tick()`.
- `[GoToSessionModal.svelte:SessionsService.getApiV1SessionIdsResolve]` -
  Queries session ID resolution (and a `raw_suffix: true, limit: 2` fallback
  when `resolution.kind === "unknown" && isRawLookupInput(value)`) with a
  `LatestRead` `AbortSignal` (cancelled on close/destroy), then calls
  `[GoToSessionModal.svelte:sessions.navigateToSession]` and
  `[GoToSessionModal.svelte:router.navigateToSession]`; focuses `inputEl` via
  `$effect` when open.
- `[PublishModal.svelte:init]` - Calls
  `ConfigService.getApiV1ConfigGithub({ signal })` on initialization
  (cancelled via `configRead.cancel()` on `onDestroy`).
- `[PublishModal.svelte:ConfigService.postApiV1ConfigGithub]`,
  `[PublishModal.svelte:InsightsService.postApiV1InsightsByIdPublish]`,
  `[PublishModal.svelte:SessionsService.postApiV1SessionsByIdPublish]` - Saves
  GitHub token and publishes gists; fires
  `[PublishModal.svelte:reportTelemetry]` (`"export_run"`),
  `[PublishModal.svelte:window.open]` (`"_blank"`), and delegates gist URL
  copying to `<CopyValue>` `[PublishModal.svelte:210-217]`.
- `[ResyncModal.svelte:sync.triggerResync]` - Starts archive resync and updates
  `view` and `errorMessage` via callbacks.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
