# import

## Overview

Provides the archive import and live browser-sync modal (`ImportModal`)
supporting Claude.ai and ChatGPT file uploads/drag-and-drop alongside Chrome
extension / desktop relay sync and ChatGPT saved-project scope selection.

## Interface

- `ImportModal` (`[ImportModal.svelte:Props]`): `$props()`
  `{ open: boolean ($bindable); onclose: () => void; onimported: () => void; initialProvider?: BrowserSyncPlatform | null = null ($bindable) }`.
- Consumes `browserSync`, `browserSyncPlatforms`
  (`../../stores/browserSync.svelte.js`), `sync`
  (`../../stores/sync.svelte.js`), and `getBrowserHost()`
  (`[ImportModal.svelte:activeHost]`, `[ImportModal.svelte:canSync]`).

## Invariants

- `syncProvider` tracks `browserSync.provider` whenever `browserSync.running`,
  `browserSync.error`, or `browserSync.flag === "browser_sync_auth_required"`,
  falling back to local `provider` otherwise (including
  `"chrome_host_update_required"`) `[ImportModal.svelte:syncProvider]`.
- `dismissOutcome()` calls `browserSync.dismiss()` only when
  `!browserSync.running && browserSync.flag !== "chrome_host_update_required"`,
  preserving `"chrome_host_update_required"` across modal close,
  `initialProvider` opening, and provider switches (only `handleReset` calls
  `browserSync.dismiss()` unconditionally)
  `[ImportModal.svelte:dismissOutcome]`, `[ImportModal.svelte:handleReset]`.
- `canSync` requires
  `open && !isRemoteConnection() && !syncState.readOnly && !chromeRefused`
  `[ImportModal.svelte:canSync]`; `403`/`501` `ApiError` responses from Chrome
  status or ChatGPT project endpoints set `chromeRefused = true` without
  surfacing `projectError` `[ImportModal.svelte:loadProjects]`,
  `[ImportModal.svelte:refreshChrome]`.
- File imports (`importing`) lock modal dismissal (`handleClose`, `closable`,
  `closeOnOverlayClick`, cancel button), whereas `browserSync.running` allows
  closing `[ImportModal.svelte:handleClose]`, `[ImportModal.svelte:busy]`.
- `accepted` restricts file extensions to `.json,.zip` for `"claude-ai"` and
  `.zip` for `"chatgpt"` (`handleDrop` validates the same set);
  `handleDragEnter`/`handleDragLeave` reference-count nested drag events via
  `dragCount` clamped at `0` `[ImportModal.svelte:accepted]`,
  `[ImportModal.svelte:handleDrop]`, `[ImportModal.svelte:handleDragEnter]`,
  `[ImportModal.svelte:handleDragLeave]`.
- `saveSelection` updates `selectedScopes` optimistically, serializes concurrent
  scope updates with `queuedSelection` so only the latest selection is
  written, and reverts to `savedSelection` on failure
  `[ImportModal.svelte:saveSelection]`.
- `loadProjects` uses `LatestRead` (`projectsRead`) and `refreshChrome` uses
  `LatestRead` (`chromeRead`) to discard stale responses
  `[ImportModal.svelte:loadProjects]`, `[ImportModal.svelte:refreshChrome]`.
- Provider-change `$effect` reads `fileInput` inside `untrack` so swapping to
  the result view does not clear `result` `[ImportModal.svelte:shownResult]`.

## Side Effects

- Calls `ImportService` APIs (`getApiV1ImportChatgptProjects`,
  `putApiV1ImportChatgptProjectsSelection` with `keepalive: true`,
  `postApiV1ImportChatgptProjects`, `deleteApiV1ImportChatgptProjectsById`,
  `getApiV1ImportClaudeAiChrome`, `postApiV1ImportClaudeAiChrome` in
  `setUpChrome`), `connectClaudeAI`, `importChatGPT`, and `importClaudeAI`
  `[ImportModal.svelte:handleImport]`, `[ImportModal.svelte:connect]`,
  `[ImportModal.svelte:setUpChrome]`.
- Calls `browserSync.start`, `browserSync.stop`, and `browserSync.dismiss`
  `[ImportModal.svelte:sync]`, `[ImportModal.svelte:handleReset]`.
- Registers a `2000ms` `setInterval` (`refreshChrome`, gated on
  `!document.hidden`) plus `document` `"visibilitychange"` and `window`
  `"focus"` listeners while `canSync && !activeHost && !browserSync.running`
  `[ImportModal.svelte:refreshChrome]`.
- Opens external sign-in URLs via
  `window.open(platform.signInURL, "_blank", "noopener,noreferrer")`
  `[ImportModal.svelte:connect]` and mutates DOM `fileInput.value` and
  `fileInput.click()` `[ImportModal.svelte:clearFile]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
