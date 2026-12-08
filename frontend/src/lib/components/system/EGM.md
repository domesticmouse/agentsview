# System

## Overview
Provides `SystemBoundaryCard.svelte`, a transcript card component that renders a system boundary marker with a localized subtype label, optional formatted timestamp, and an optional collapsible raw-content `<Disclosure>` integrated with in-session search expansion state.

## Interface
- `[SystemBoundaryCard.svelte:Props]` - Default Svelte 5 component export accepting `{ subtype: string, content: string, timestamp: string, ordinal?: number }`.

## Invariants
- `[SystemBoundaryCard.svelte:searchKey]` - Computes `blockKey(ordinal, "system", 0)` only when `subtype === "peer_message" && ordinal !== undefined`; otherwise `undefined`.
- `[SystemBoundaryCard.svelte:collapsed]` - Initializes `[SystemBoundaryCard.svelte:userCollapsed]` to `true` and `[SystemBoundaryCard.svelte:overrideSeq]` to `-1`, deriving effective collapse state via `searchCollapsed(userCollapsed, inSessionSearch.isCurrentBlock(searchKey), inSessionSearch.navigationRevision, overrideSeq)`.
- `[SystemBoundaryCard.svelte:LABELS]` - Maps known boundary subtypes (`continuation`, `resume`, `interrupted`, `task_notification`, `stop_hook`, `peer_message`, `stop_hook_summary`, `hook_cancelled`, `hook_success`, `hook_additional_context`) to localized strings, falling back to the raw `subtype` string.
- `[SystemBoundaryCard.svelte:preview]` - Trims `content ?? ""`, extracts the first `\n`-delimited line, truncates at 140 characters with `"…"`, and renders `<Disclosure>` only when `preview` is non-empty; `.timestamp` renders only when `timestamp` is truthy.

## Side Effects
- `[SystemBoundaryCard.svelte:searchBlock]` & `[SystemBoundaryCard.svelte:overlayScrollbars]` - Attaches `searchBlock(searchKey)` and `overlayScrollbars({ axis: "x" })` to `<pre>`.
- `[SystemBoundaryCard.svelte:userCollapsed]` / `[SystemBoundaryCard.svelte:overrideSeq]` - `Disclosure` `summaryAttributes.onclick` calls `event.preventDefault()` to override native toggle behavior and updates local `userCollapsed` and `overrideSeq` state.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
