# debug

## Overview
Provides the in-app performance diagnostics overlay (`PerfDebugPanel`) that reads recorded client and API timing samples from the shared `perf` store and renders the slowest operations alongside a scrollable recent sample table.

## Interface
- `PerfDebugPanel` (`[PerfDebugPanel.svelte]`): Svelte component taking no `$props()`, exporting no symbols, and emitting no callbacks.
- Store dependencies: reads `perf.panelOpen` `[PerfDebugPanel.svelte:panelEl]` / `[PerfDebugPanel.svelte:35]` and `perf.entries` `[PerfDebugPanel.svelte:entries]` / `[PerfDebugPanel.svelte:slowest]` from `../../stores/perf.svelte.js`.

## Invariants
- The panel mounts only when `perf.panelOpen` is truthy `[PerfDebugPanel.svelte:35]`, and `.slow-strip` renders only when `slowest.length > 0` `[PerfDebugPanel.svelte:65]`.
- `entries` slices `perf.entries` to at most the first 80 items `[PerfDebugPanel.svelte:entries]`, and `slowest` sorts a shallow copy of `perf.entries` descending by `durationMs` and slices to at most 3 items `[PerfDebugPanel.svelte:slowest]`.
- Clear button is disabled when `perf.entries.length === 0` `[PerfDebugPanel.svelte:50]`.
- `formatMs` renders durations `>= 1000` in seconds with 2 decimals and `< 1000` as rounded milliseconds, and `.slow` is applied when `entry.durationMs >= 1000` `[PerfDebugPanel.svelte:formatMs]`.
- `formatBytes` returns `""` when `sizeBytes === undefined` and scales across `B`, `KB`, and `MB` `[PerfDebugPanel.svelte:formatBytes]`.
- `overlayScrollbars` is bound to `.entry-table` with `{ axis: "both", host: panelEl, insetTop: headingEl }` `[PerfDebugPanel.svelte:panelEl]`, `[PerfDebugPanel.svelte:headingEl]`.

## Side Effects
- Clear button click invokes `perf.clear()` on `../../stores/perf.svelte.js` `[PerfDebugPanel.svelte:49]`.
- Close button click mutates `perf.panelOpen = false` on `../../stores/perf.svelte.js` `[PerfDebugPanel.svelte:56]`.
- Attaches `overlayScrollbars` DOM scrollbars to `.entry-table` `[PerfDebugPanel.svelte:79]`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
