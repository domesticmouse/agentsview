# frontend

## Overview
Embedded Svelte 5 web frontend workspace for AgentsView, configuring Vite+, Svelte preprocessing, Paraglide JS i18n compilation, and Playwright E2E test execution, and grouping the Chrome Manifest V3 browser-sync extension, OpenAPI client generation scripts, and the main web application under `./src/EGM.md`.

## Interface
- `[package.json:scripts]` - Defines `dev` (`vp dev`), `build` (`vp build`), `i18n:compile`, `generate:api`, `check:api`, `check:api:if-available`, `check` (`svelte-check`), `check:kit-ui`, `fmt` (`vp fmt`), `check:vp` (`vp check`), `test` (`vp test run`), and `e2e` (`playwright test`).
- `[vite.config.ts:default]` - Vite+ configuration enabling `svelte()`, `paraglideVitePlugin` (`localStorageKey: "agentsview-locale"`), `hold-first-paint` HTML transform, `chrome-extension` asset copy on build, `/api` loopback dev proxy, and Vitest `jsdom` test runner (`setupFiles: ["./src/vitest-setup.ts"]`).
- `[svelte.config.js:default]` - Configures `@sveltejs/vite-plugin-svelte` `vitePreprocess()`.
- `[playwright.config.ts:default]` - Configures headless Chromium and WebKit E2E runs against `bash ../scripts/e2e-server.sh` on `AGENTSVIEW_E2E_PORT` (default `8090`).
- `[index.html]` - HTML shell containing `<div id="app"></div>` and `<script type="module" src="./src/main.ts"></script>`.
- `./chrome-extension/EGM.md` - Manifest V3 extension (`AgentsView Browser Sync`) relaying credentialed fetches to `io.kenn.agentsview`.
- `./scripts/EGM.md` - OpenAPI schema and Go/TypeScript API client generator (`generate-api-client.mjs`).
- `./src/EGM.md` - Svelte 5 application entry point, root `App.svelte` shell, and `./src/lib/EGM.md` modules.

## Invariants
- `[vite.config.ts:223-237]` - `hold-first-paint` requires `<meta charset="UTF-8" />` to appear exactly once in `index.html` and injects `src/hold-first-paint.js` verbatim so its SHA-256 matches `holdFirstPaintScriptHash` in `internal/server`.
- `[vite.config.ts:101-110]` - TypeScript/Svelte type-aware lint rules disallow `any` and unsafe operations (`typescript/no-explicit-any`, `no-unsafe-*`) across non-exempt `.ts` and `.svelte` files.
- `[vite.config.ts:210-217]` - Keeps `syntax-highlight.worker` and `live.worker` asset URLs relative so deployments under a non-root server base path load workers cleanly.
- `[playwright.config.ts:7-25]` - Validates `AGENTSVIEW_E2E_PORT` as an integer in `[1, 65535]` (default `8090`).

## Side Effects
- `[vite.config.ts:8-16]` - Executes `git rev-parse --short HEAD` at config evaluation time to define `import.meta.env.VITE_BUILD_COMMIT`.
- `[vite.config.ts:241-256]` - `chrome-extension` build plugin copies `chrome-extension/` (excluding `*.test.ts` and `tsconfig.json`) and `../internal/importer/browser_requests/` into `dist/chrome-extension/`.
- `[vite.config.ts:276-295]` - Dev server proxies `/api` requests to `VITE_API_TARGET` (default `http://127.0.0.1:8080`) and rewrites loopback `Origin` headers.
- `[playwright.config.ts:64-73]` - Spawns `bash ../scripts/e2e-server.sh` with `AGENTSVIEW_E2E_AUTH_PORT` and `AGENTSVIEW_E2E_AUTH_TOKEN` when running Playwright E2E tests.

## Verification
- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
