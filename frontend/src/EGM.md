# frontend/src

## Overview

Application entry point, root Svelte 5 shell (`App.svelte`), global CSS design
tokens and self-hosted fonts (`app.css`, `fonts.css`), first-paint opacity guard
(`hold-first-paint.js`), Vitest jsdom setup (`vitest-setup.ts`), and ambient
Vite environment types (`vite-env.d.ts`), orchestrating routing, deep-linking,
store initialization, keyboard shortcuts, telemetry, and modal overlays on top
of `./lib/EGM.md`.

## Interface

- `[main.ts]` - Entry script importing `@kenn-io/kit-ui` stylesheets,
  `./fonts.css`, `./app.css`, and `./lib/stores/messageColors.svelte.js`,
  calling `installPerfFetchInstrumentation()` and `initI18n()`, marking
  `data-kit-host=""` when a host theme choice store is present, and mounting
  `App` onto `#app`.
- `[app.css]` - Global stylesheet declaring CSS cascade layers (`kit.tokens`,
  `kit.app`, `kit.host`), `--agentsview-zoom-compensation` rules on overlay
  panels, custom accent/foreground/ink tokens (`--accent-*`,
  `--accent-*-foreground`, `--accent-*-ink`), chart series, role surface/bar
  tokens, reading-column width rules, and unlayered theme/contrast overrides.
- `[fonts.css]` - `@font-face` declarations for self-hosted `Inter` (`400 700`)
  and `JetBrains Mono` (`400 500`) `.woff2` subsets under `./assets/fonts/`
  (with licenses in `./assets/fonts/licenses/`).
- `[App.svelte]` - Root Svelte 5 component rendering the global authentication
  gate, `AppHeader`, `FlashBanner`, route views (`usage`/`token-usage`,
  `activity`, `recall`, `quality`, `friction`, `pinned`, `trash`,
  `recent-edits`, `data`, `settings`, and `ThreeColumnLayout` for `sessions`),
  `StatusBar`, `PerfDebugPanel`, modal dialogs, and the undo-delete toast.
- `[hold-first-paint.js]` - Self-invoking `<head>` script hiding
  `document.documentElement` (`opacity: 0 !important`) until non-alternate
  stylesheets and `document.fonts` resolve or a 3000ms timeout expires.
- `[vitest-setup.ts:installFallbackResizeObserver]` /
  `[vitest-setup.ts:installFallbackPointerCapture]` /
  `[vitest-setup.ts:installFallbackMatchMedia]` - Test harness polyfills for
  jsdom, `@testing-library/svelte/vitest` cleanup registration, `localStorage`
  binding, and `initI18n()`.
- `[vite-env.d.ts:ImportMetaEnv]` / `[vite-env.d.ts:ImportMeta]` - Type
  declarations for `VITE_BUILD_COMMIT` and optional
  `VITE_PROJECT_MAPPING_WORKSPACE`.
- `./lib/EGM.md` - Core library layer (API runtime, stores, search, i18n, utils,
  virtualizer, and feature components).

## Invariants

- `[main.ts:15-31]` - Throws
  `"Root element 'app' not found. Cannot mount application."` if `#app` is
  absent; calls `installPerfFetchInstrumentation()` and `initI18n()`, and sets
  `data-kit-host=""` on `document.documentElement` when
  `typeof globalThis.__KIT_UI_HOST_THEME_CHOICE__?.subscribe === "function"`,
  before `mount(App, { target })`.
- `[app.css:1-40]` - Declares `@layer kit.tokens, kit.app, kit.host;` so
  `@layer kit.app` retuning yields to `@layer kit.host` while unlayered rules
  (`data-kit-theme`, `.high-contrast`, `data-reading-width`,
  `data-message-role-patterns`) override layered base tokens.
- `[hold-first-paint.js:1-22]` - Keeps inline hash synchronized with
  `holdFirstPaintScriptHash` in `internal/server` CSP and guarantees reveal
  within 3000ms.
- `[App.svelte:110-263]` - Route and deep-link effects track URL/session state
  via `untrack` to prevent reactive loops, cancel
  route/message/activity/timing/pin reads when leaving `"sessions"`, and
  auto-enable `"normal"` transcript mode or `"thinking"` visibility when a
  linked ordinal is hidden solely by those filters.
- `[App.svelte:408-518]` - Root path (`/`) landing resets session filters
  without overwriting localStorage-saved filters, restores saved filters on
  direct `/sessions` entry, and preserves rolling `window_days` params when
  applying yoked/retained date state.
- `[App.svelte:578-628]` - Telemetry effects require URL agreement
  (`routedId === activeId`) before emitting `session_viewed` (`578-600`), emit
  `screen_viewed` (`602-610`, skipping when
  `settings.needsAuth && router.route !== "settings"` and mapping
  `"token-usage"` to `"usage"`), and emit `analytics_viewed` (`613-628`,
  mapping `"usage"`/`"token-usage"` to `"usage"` alongside `"activity"` and
  `"quality"`).
- `[App.svelte:824-859]` - Gates the workspace behind the global auth card
  whenever `settings.needsAuth && router.route !== "settings"`.
- `[vitest-setup.ts:65-70]` - Replaces Node's shadowed `localStorage` getter
  with `jsdom.window.localStorage` so `StorageEvent.storageArea` matches.

## Side Effects

- `[main.ts:21-33]` - Instruments `globalThis.fetch`
  (`installPerfFetchInstrumentation`), reads/sets locale (`initI18n`), applies
  saved message colors to CSS variables, optionally sets `data-kit-host=""` on
  `document.documentElement`, and mounts the Svelte component tree into
  `#app`.
- `[hold-first-paint.js:14-47]` - Mutates `document.documentElement.style`
  opacity, attaches stylesheet `load`/`error` and `DOMContentLoaded`
  listeners, awaits `document.fonts`, and schedules a 3000ms `setTimeout`.
- `[App.svelte:573]` / `[App.svelte:792-818]` -
  `onMount(setupTelemetryReporting)` (`573`) initializes telemetry reporting;
  main `onMount` (`792-818`) reads `getAuthToken()`, calls `settings.load()`,
  `starred.load()`, `sync.loadStatus()`, `sync.loadStats()`,
  `sync.loadVersion()`, `sync.checkForUpdate()`, and `sync.startPolling()`,
  and registers visibility health checks, global keyboard shortcuts, and the
  `show-about` listener.
- `[App.svelte:78-85]` / `[App.svelte:849-854]` - `handleGlobalAuth` (`78-85`)
  calls `setAuthToken(token)` and `window.location.reload()` on global auth
  submission; the disconnect/reset button (`849-854`) calls
  `setAuthToken("")`, `setServerUrl("")`, and reloads settings.
- `[vitest-setup.ts:6-74]` - Mutates `globalThis.ResizeObserver`,
  `Element.prototype` pointer-capture methods, `window.matchMedia`, and
  `globalThis.localStorage`, and initializes i18n.

## Verification

- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
