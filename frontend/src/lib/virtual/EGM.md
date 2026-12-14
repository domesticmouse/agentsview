# Virtualizer Wrappers (`frontend/src/lib/virtual`)

## Overview

Svelte 5 reactive adapter over `@tanstack/virtual-core` (`Virtualizer`)
providing element-scrolled and window-scrolled virtualizers with
`measureCacheKey`-scoped size-cache invalidation and scroll reconciliation,
alongside two Svelte test-harness components used by `*.test.ts`.

## Interface

- `[createVirtualizer.svelte.ts:cancelScrollReconcile]` —
  `(v: Virtualizer<HTMLElement, HTMLElement> | undefined): void` canceling an
  active TanStack scroll animation
- `[createVirtualizer.svelte.ts:createVirtualizer]` —
  `(getOptions: () => Options) => { get instance() }` for scrollable DOM
  containers
- `[createVirtualizer.svelte.ts:createWindowVirtualizer]` —
  `(getOptions: () => Options) => { get instance() }` for window-scrolled
  virtualizers
- `[VirtualizerTest.svelte:Props]`, `[VirtualizerTest.svelte:getVirtualizer]`,
  `[VirtualizerTest.svelte:setOptions]` — test-harness component for unit
  tests
- `[CacheTestWrapper.svelte:Props]` — test-harness wrapper driving reactive
  `updateOptions` in cache tests

## Invariants

- `[createVirtualizer.svelte.ts:createBaseVirtualizer]`: On initial mount, uses
  `opts.initialOffset` (`scrollEl?.scrollTop ?? 0` in `createVirtualizer`, `0`
  in `createWindowVirtualizer`, ignoring caller-supplied `initialOffset`); on
  subsequent updates, resets `initialOffset` to `0` when `measureCacheKey`
  changed and otherwise preserves
  `instance?.scrollOffset ?? opts.initialOffset`.
- `[createVirtualizer.svelte.ts:createBaseVirtualizer]`: Replaces
  `instance.itemSizeCache` with a fresh `new Map()` whenever
  `opts.measureCacheKey !== lastMeasureCacheKey` on an existing instance.
- `[createVirtualizer.svelte.ts:createBaseVirtualizer]`: Coalesces synchronous
  `onChange(..., sync=true)` notifications via `notifyPending` +
  `setTimeout(..., 0)` (`bumpVersion`), and increments `_version` via
  `untrack` after `setOptions`/`_willUpdate` (and when `getItemKey` order
  changes at constant `count`).
- `[createVirtualizer.svelte.ts:createVirtualizer]`: In `postUpdate`, cancels
  scroll reconciliation and resets `scrollEl.scrollTop = 0` on
  `measureCacheKey` changes; otherwise avoids interrupting an active
  `scrollToIndex` loop
  (`scrollReconcileState(instance).scrollState?.index != null`) before syncing
  `instance.scrollToOffset(scrollEl.scrollTop)` when `scrollEl.scrollTop > 0`.
- `[VirtualizerTest.svelte:virtualizer]` /
  `[CacheTestWrapper.svelte:controller]`: Capture `type` and
  `controller.initialOptions` once at mount.

## Side Effects

- `[createVirtualizer.svelte.ts:createBaseVirtualizer]`: Registers Svelte
  `$effect` managing `Virtualizer` lifecycle (`_willUpdate()` on mount,
  update, and teardown), replaces `instance.itemSizeCache`, mutates `$state`
  `_version`, and schedules `setTimeout(..., 0)` via `bumpVersion`.
- `[createVirtualizer.svelte.ts:cancelScrollReconcile]` /
  `[createVirtualizer.svelte.ts:createVirtualizer]`: Invokes
  `v?.cancelScroll()`, writes `scrollEl.scrollTop = 0`, or calls
  `instance.scrollToOffset(scrollEl.scrollTop)`.
- `[VirtualizerTest.svelte:$effect]` / `[CacheTestWrapper.svelte:controller]`:
  Invoke `onInstanceChange` and attach `controller.updateOptions` mutation
  callbacks.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
