# frontend/src

## Overview
Application entry point, root Svelte 5 shell (`App.svelte`), first-paint opacity guard (`hold-first-paint.js`), Vitest jsdom setup (`vitest-setup.ts`), and ambient Vite environment types (`vite-env.d.ts`), orchestrating routing, deep-linking, store initialization, keyboard shortcuts, telemetry, and modal overlays on top of `./lib/EGM.md`.

## Interface
- `[main.ts]` - Entry script importing `@kenn-io/kit-ui` stylesheets, `./fonts.css`, `./app.css`, and `./lib/stores/messageColors.svelte.js`, calling `installPerfFetchInstrumentation()` and `initI18n()`, and mounting `App` onto `#app`.
- `[App.svelte]` - Root Svelte 5 component rendering the global authentication gate, `AppHeader`, `FlashBanner`, route views (`usage`/`token-usage`, `activity`, `recall`, `quality`, `friction`, `pinned`, `trash`, `recent-edits`, `data`, `settings`, and `ThreeColumnLayout` for `sessions`), `StatusBar`, `PerfDebugPanel`, modal dialogs, and the undo-delete toast.
- `[hold-first-paint.js]` - Self-invoking `<head>` script hiding `document.documentElement` (`opacity: 0 !important`) until non-alternate stylesheets and `document.fonts` resolve or a 3000ms timeout expires.
- `[vitest-setup.ts:installFallbackResizeObserver]` / `[vitest-setup.ts:installFallbackPointerCapture]` / `[vitest-setup.ts:installFallbackMatchMedia]` - Test harness polyfills for jsdom, `@testing-library/svelte/vitest` cleanup registration, `localStorage` binding, and `initI18n()`.
- `[vite-env.d.ts:ImportMetaEnv]` / `[vite-env.d.ts:ImportMeta]` - Type declarations for `VITE_BUILD_COMMIT` and optional `VITE_PROJECT_MAPPING_WORKSPACE`.
- `./lib/EGM.md` - Core library layer (API runtime, stores, search, i18n, utils, virtualizer, and feature components).

## Invariants
- `[main.ts:15-19]` - Throws `"Root element 'app' not found. Cannot mount application."` if `#app` is absent; calls `installPerfFetchInstrumentation()` and `initI18n()` before `mount(App, { target })`.
- `[hold-first-paint.js:1-22]` - Keeps inline hash synchronized with `holdFirstPaintScriptHash` in `internal/server` CSP and guarantees reveal within 3000ms.
- `[App.svelte:109-267]` - Route and deep-link effects track URL/session state via `untrack` to prevent reactive loops, cancel route/message/activity/timing/pin reads when leaving `"sessions"`, auto-enable `"normal"` transcript mode or `"thinking"` visibility when a linked ordinal is hidden solely by those filters, and require URL agreement (`routedId === activeId`) before emitting `session_viewed`.
- `[App.svelte:412-522]` - Root path (`/`) landing resets session filters without overwriting localStorage-saved filters, restores saved filters on direct `/sessions` entry, and preserves rolling `window_days` params when applying yoked/retained date state.
- `[App.svelte:828-863]` - Gates the workspace behind the global auth card whenever `settings.needsAuth && router.route !== "settings"`.
- `[vitest-setup.ts:65-70]` - Replaces Node's shadowed `localStorage` getter with `jsdom.window.localStorage` so `StorageEvent.storageArea` matches.

## Side Effects
- `[main.ts:21-24]` - Instruments `globalThis.fetch` (`installPerfFetchInstrumentation`), reads/sets locale (`initI18n`), applies saved message colors to CSS variables, and mounts the Svelte component tree into `#app`.
- `[hold-first-paint.js:14-47]` - Mutates `document.documentElement.style` opacity, attaches stylesheet `load`/`error` and `DOMContentLoaded` listeners, awaits `document.fonts`, and schedules a 3000ms `setTimeout`.
- `[App.svelte:796-822]` - Calls `settings.load()`, `starred.load()`, `sync.loadStatus()`, `sync.loadStats()`, `sync.loadVersion()`, `sync.checkForUpdate()`, and `sync.startPolling()`; sets up visibility health checks, telemetry reporting, global keyboard shortcuts, and `show-about` listener; writes `authToken`/`serverUrl` and calls `window.location.reload()` on global auth submission.
- `[vitest-setup.ts:6-74]` - Mutates `globalThis.ResizeObserver`, `Element.prototype` pointer-capture methods, `window.matchMedia`, and `globalThis.localStorage`, and initializes i18n.

## Verification
- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
