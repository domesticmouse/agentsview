# filters

## Overview

Provides session and usage filtering UI components (`SessionFilterControl` and
`SessionActiveFilters`) that read and update shared `sessions`, `starred`, and
`router` filter state across agent, machine, branch, project, label, pull
request, prompt-count, and visibility dimensions.

## Interface

- `SessionActiveFilters` (`[SessionActiveFilters.svelte:Props]`): `$props()`
  `{ projectFilters?: string[] = []; modelFilters?: string[] = []; onRemoveProject?: (project: string) => void; onClearProjects?: () => void; onRemoveModel?: (model: string) => void }`.
- `SessionFilterControl` (`[SessionFilterControl.svelte:Props]`): `$props()`
  `{ groupMode?: GroupMode = "none"; showDisplay?: boolean = true; showStarred?: boolean = true; showLabelFilters?: boolean = true; align?: "left" | "right" = "right"; onToggleGroupByAgent?: () => void; onToggleGroupByProject?: () => void; onClearGroupMode?: () => void; extraActive?: boolean = false; onClearExtra?: () => void; extraSections?: Snippet }`.

## Invariants

- `SessionActiveFilters` renders only when `hasFilters` is true and
  intentionally excludes `sessions.filters.labels` and `sessions.filters.pr`
  from both `hasFilters` and chip rendering
  `[SessionActiveFilters.svelte:hasFilters]`.
- `SessionActiveFilters` `removeMachine` branches on
  `machine === sessions.filters.machine` (`setMachineFilter`) versus secondary
  selected machines (`toggleMachineFilter`)
  `[SessionActiveFilters.svelte:removeMachine]`; `clearAll` resets
  `sessions.filters.project = ""`, preserves labels/PR
  (`preserveLabelsAndPR: true`), and clears date yoke only when
  `hasSessionRouteDateIntent(router.route, router.params)` is true
  `[SessionActiveFilters.svelte:clearAll]`.
- `SessionFilterControl` resets `agentSearch`, `machineSearch`, `labelDraft`,
  and `prDraft` and calls `sessions.refreshFilterOptions()` inside `untrack`
  whenever `open` becomes true `[SessionFilterControl.svelte:sortedAgents]`.
- `SessionFilterControl` submits `labelDraft` / `prDraft` only on `Enter` when
  `!event.isComposing` and trimmed input is non-empty
  `[SessionFilterControl.svelte:onLabelKeydown]`,
  `[SessionFilterControl.svelte:onPRKeydown]`.
- `SessionFilterControl` `clearFilters` clears `starred.filterOnly` only when
  `showStarred` is true and passes `preserveLabelsAndPR: !showLabelFilters`
  and `clearDateYoke` to `sessions.clearSessionFilters`
  `[SessionFilterControl.svelte:clearFilters]`.
- `SessionFilterControl` displays search inputs only when
  `sessions.agents.length > 5` or `sessions.machines.length > 5`, disables
  machine rows when `sessions.machineRowsDisabled` is true
  `[SessionFilterControl.svelte:sortedMachines]`, and wires multi-select
  `BranchPicker` updates through `reconcileBranchFilterValues` to
  `sessions.setBranchFilters` `[SessionFilterControl.svelte:updateBranches]`.

## Side Effects

- Both components mutate `sessions` store state and trigger `sessions.load()` /
  `sessions.clearSessionFilters()` / `sessions.set*Filter()` /
  `sessions.toggle*Filter()` methods (including `selectedBranches` chips
  calling `sessions.toggleBranchFilter`
  `[SessionActiveFilters.svelte:selectedBranches]`,
  `[SessionActiveFilters.svelte:removeBranch]`, and `BranchPicker` calling
  `sessions.setBranchFilters` `[SessionFilterControl.svelte:updateBranches]`)
  `[SessionActiveFilters.svelte:clearProject]`,
  `[SessionFilterControl.svelte:toggleStarredOnly]`.
- `SessionFilterControl` mutates `starred.filterOnly`
  `[SessionFilterControl.svelte:toggleStarredOnly]`, calls `searchBranches`
  (`../../api/client.js`, with `scope: "roots"`) via `searchSessionBranches`
  `[SessionFilterControl.svelte:searchSessionBranches]`, registers a
  capture-phase `document` `"click"` listener while `open` is true to close on
  outside clicks, and attaches `overlayScrollbars` to `.filter-dropdown` and
  both `.agent-select-list` containers
  `[SessionFilterControl.svelte:clearFilters]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
