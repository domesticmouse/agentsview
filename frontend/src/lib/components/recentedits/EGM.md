# RecentEdits

## Overview

Implements the Recent Edits library page (`RecentEditsPage.svelte`) and its
column-width persistence helper (`columnWidths.ts`). Displays a paginated,
project-filtered, debounced-searchable virtualized table of recently edited
files with expandable per-edit rows that navigate to the corresponding session
and message ordinal, adapting columns across `MEDIA.compact` and persisting
user-resized wide-layout widths in `localStorage`.

## Interface

- `[RecentEditsPage.svelte]` - Default Svelte 5 component export (no `$props()`,
  exported functions, or constants).
- `[columnWidths.ts:COLUMN_WIDTHS_STORAGE_KEY]` - Exported constant
  `"agentsview-recent-edits-columns"`.
- `[columnWidths.ts:ColumnWidths]` - Exported type `Record<string, number>`.
- `[columnWidths.ts:loadColumnWidths]` - Exported function `(): ColumnWidths`.
- `[columnWidths.ts:saveColumnWidths]` - Exported function
  `(widths: ColumnWidths): void`.

## Invariants

- `[RecentEditsPage.svelte:PAGE]` & `[RecentEditsPage.svelte:load]` - Paginates
  in chunks of `50`, requesting `offset: 0` when `reset` is true and
  `files.length` otherwise so failed pages never skip unfetched groups; resets
  `files` to `[]` only on `reset === true`.
- `[RecentEditsPage.svelte:requestSeq]` & `[RecentEditsPage.svelte:pageRead]` -
  Uses monotonic `requestSeq` plus `LatestRead` (`isCurrent`/`finish`) to
  discard aborted (`isAbortError`) or superseded responses and preserve
  existing `files` on paginated errors.
- `[RecentEditsPage.svelte:stacked]` & `[RecentEditsPage.svelte:columnWidth]` -
  Switches between compact columns `["file", "edits", "time"]` and wide
  columns `["project", "file", "edits", "time"]`, remounts `VirtualTable`
  across breakpoints (`{#key stacked.current}`), clamps non-compact `project`
  width to `[100, 220]`, and ignores/skips width persistence
  (`[RecentEditsPage.svelte:keepWidth]`) in compact mode.
- `[RecentEditsPage.svelte:key]` & `[RecentEditsPage.svelte:rows]` - Encodes row
  keys via `JSON.stringify([f.project, f.file_path])`, prefixes virtualized
  keys with `file:` / `edits:`, and emits `{ kind: "edits", file }`
  immediately after expanded file rows.
- `[RecentEditsPage.svelte:projectTail]` & `[RecentEditsPage.svelte:shortPath]`
  \- Returns the trailing 8 Unicode code points only when `chars.length > 16`;
  `shortPath` splits on `/([\\/])/` when
  `isAbsolutePath(p) && !p.startsWith("/")` (Windows paths) or `/(\/)/`
  otherwise and joins `.slice(-3)` (keeping the last two segments and their
  separator).
- `[columnWidths.ts:loadColumnWidths]` & `[columnWidths.ts:saveColumnWidths]` -
  Delegates persistence to `@kenn-io/kit-ui`'s `Setting<ColumnWidths>`
  (`new Setting(COLUMN_WIDTHS_STORAGE_KEY, {}, widthsCodec)`) via
  `Setting.sync` in `loadColumnWidths` and `setting.set` in
  `saveColumnWidths`; `widthsCodec` validates parsed JSON as a non-null object
  with finite positive numeric widths rounded via `Math.round`, returning
  `undefined` (falling back to `{}`) on invalid JSON.

## Side Effects

- `[RecentEditsPage.svelte:load]` - Calls
  `RecentEditsService.getApiV1RecentEdits` with an `AbortSignal` from
  `pageRead`.
- `[RecentEditsPage.svelte:jump]` & `ProjectTypeahead` - Mutates
  `ui.scrollToOrdinal(e.ordinal, e.session_id)`,
  `router.navigateToSession(e.session_id)`, and
  `sessions.setProjectFilter(v)`.
- `[RecentEditsPage.svelte:scheduleSearch]` - Debounces reloads with a `250` ms
  `setTimeout`; cleanup cancels `searchTimer` and `pageRead.cancel()`.
- `[RecentEditsPage.svelte:stacked]` & `listWidth` - Subscribes to
  `new MediaQuery(MEDIA.compact)` and binds toolbar `clientWidth`.
- `[columnWidths.ts:loadColumnWidths]` & `[columnWidths.ts:saveColumnWidths]` -
  Reads and writes persisted column widths under `COLUMN_WIDTHS_STORAGE_KEY`
  via `@kenn-io/kit-ui`'s `Setting` (`Setting.sync` and `setting.set`).

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
