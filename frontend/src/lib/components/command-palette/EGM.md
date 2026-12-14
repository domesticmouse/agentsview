# command-palette

## Overview

Provides the modal command palette (`CommandPalette`), inline semantic search
setup/build assistant (`SemanticSetupHelp`), and a shared module-level build
retry ledger (`semanticSetupRetries`) for searching recent and indexed sessions
via fulltext, semantic, or hybrid search.

## Interface

- `CommandPalette` (`[CommandPalette.svelte]`): Modal combobox/grid launcher
  component taking no `$props()`, reading/mutating `ui`, `sessions`,
  `searchStore`, and `router` stores `[CommandPalette.svelte:restored]`,
  `[CommandPalette.svelte:onDestroy]`.
- `SemanticSetupHelp` (`[SemanticSetupHelp.svelte:Props]`): `$props()`
  `{ onResolved: () => void; searchDetail?: string | null = null }`; probes
  embedding setup/build status and triggers `onResolved` on completion
  `[SemanticSetupHelp.svelte:probe]`, `[SemanticSetupHelp.svelte:poll]`.
- `resolvedBuildIds` (`[semanticSetupRetries.ts:resolvedBuildIds]`):
  `export const resolvedBuildIds: Set<string>`.
- `resolvedBuildKey` (`[semanticSetupRetries.ts:resolvedBuildKey]`):
  `export function resolvedBuildKey(status: { build_id?: number; started_at?: string }): string`.
- `__resetResolvedBuildIds`
  (`[semanticSetupRetries.ts:__resetResolvedBuildIds]`):
  `export function __resetResolvedBuildIds(): void` (test-reset helper
  clearing `resolvedBuildIds`).

## Invariants

- `CommandPalette` gates server search with `isServerSearchQuery`: CJK queries
  (`CJK_TEXT`) require `>= 2` Unicode code points, while all other queries
  require `>= 3` characters `[CommandPalette.svelte:isServerSearchQuery]`.
- `CommandPalette` `recentSessions` filters `sessions.sessions` client-side
  (capped at 10) only when `!isServerSearchQuery(inputValue)` and returns `[]`
  during server search `[CommandPalette.svelte:recentSessions]`.
- `CommandPalette` `$effect.pre` clamps `selectedIndex` to
  `Math.max(totalItems - 1, 0)`, and `activeColumn` is `1` only for valid
  server search rows `[CommandPalette.svelte:activeColumn]`.
- `CommandPalette` keeps focus in the combobox input by preventing `mousedown`
  default on grid cells and sort buttons, closes on backdrop click only when
  both `mousedown` and `mouseup` target `.palette-overlay`, and preserves
  `searchStore` selection across navigation via `retainOnClose` in `onDestroy`
  (calling `searchStore.clear()`, `searchStore.resetSort()`, and
  `searchStore.resetRange()` otherwise)
  `[CommandPalette.svelte:handleKeydown]`, `[CommandPalette.svelte:onDestroy]`.
- `SemanticSetupHelp` tracks `setupStatus` and a `phase` state machine
  (`"probing" | "unconfigured" | "disabled" | "ready" | "building" | "failed"`),
  renders `SearchByMeaningControl` whenever `setupStatus?.setup` is present,
  branches `probe()` into `"unconfigured"` on `status.setup` (when
  `!status.running && (status.setup.action === "turn-on" || !status.setup.enabled || status.setup.busy || status.setup.installing || status.setup.error)`,
  polling while `status.setup.busy || status.setup.installing`), delegates
  `poll()` back to `probe()` while setup is incomplete/active, guards against
  unmount via `disposed`, treats `409` on `postApiV1EmbeddingsBuild` as
  already building, and checks `resolvedBuildIds` (`resolvedBuildKey`) to
  prevent infinite auto-retry loops `[SemanticSetupHelp.svelte:probe]`,
  `[SemanticSetupHelp.svelte:startBuild]`, `[SemanticSetupHelp.svelte:poll]`.
- `SemanticSetupHelp` distinguishes `GENERIC_SEARCH_UNAVAILABLE` and
  `GENERIC_UNAVAILABLE` from specific 501 details when classifying
  `"disabled"` vs `"unconfigured"`
  `[SemanticSetupHelp.svelte:specificSearchDetail]`.

## Side Effects

- `CommandPalette` calls `EmbeddingsService.getApiV1EmbeddingsStatus` (including
  fetching `hintStatus` when `searchStore.mode === "fulltext"` for the
  embedded `SearchByMeaningControl` hint `[CommandPalette.svelte:41-52]`,
  `[CommandPalette.svelte:615-617]`), embeds `RangePicker`
  (`searchStore.setRange` and `searchStore.resetRange()` on destroy
  `[CommandPalette.svelte:412-420]`, `[CommandPalette.svelte:onDestroy]`),
  mutates `searchStore`, `ui`, and `router`, focuses/selects `inputRef`,
  scrolls `.palette-item.selected` into view, attaches `trapFocus` and
  `overlayScrollbars`, binds `<svelte:window onkeydown={handleEscape}>`, and
  delegates session ID copying to `<CopyValue>` from `@kenn-io/kit-ui`
  `[CommandPalette.svelte:selectSearchResult]`,
  `[CommandPalette.svelte:569-575]`.
- `SemanticSetupHelp` calls `EmbeddingsService.getApiV1EmbeddingsStatus` and
  `EmbeddingsService.postApiV1EmbeddingsBuild`, mutates `resolvedBuildIds`,
  schedules `2000ms` (`BUILD_POLL_MS`) timeouts, reads `document.hidden`, and
  renders `<CodeBlock>` and `<CopyCommand>` from `@kenn-io/kit-ui` for
  config/command copying `[SemanticSetupHelp.svelte:schedulePoll]`,
  `[SemanticSetupHelp.svelte:192-205]`.
- `semanticSetupRetries` mutates module-level `resolvedBuildIds` via
  `__resetResolvedBuildIds()`
  `[semanticSetupRetries.ts:__resetResolvedBuildIds]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
