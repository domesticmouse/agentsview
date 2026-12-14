# frontend

## Overview

Embedded Svelte 5 web frontend workspace for AgentsView, configuring Vite+,
Svelte preprocessing, Paraglide JS i18n compilation, and Playwright E2E test
execution, and grouping the Chrome Manifest V3 browser-sync extension, OpenAPI
client generation scripts, Playwright E2E suite, Paraglide message catalogues,
static public assets, and the main web application under `./src/EGM.md`.

## Interface

- `[package.json:scripts]` - Defines `dev` (`vp dev`), `build` (`vp build`),
  `i18n:compile`, `generate:api`, `check:api`, `check:api:if-available`,
  `preview` (`vp preview`), `precheck`
  (`npm run i18n:compile && npm run check:api:if-available`), `check`
  (`svelte-check --tsconfig ./tsconfig.json`), `check:kit-ui`, `fmt`
  (`vp fmt`), `precheck:vp` (`npm run i18n:compile`), `check:vp` (`vp check`),
  `test` (`vp test run`), and `e2e` (`playwright test`).
- `[vite.config.ts:default]` - Vite+ configuration enabling `svelte()`,
  `paraglideVitePlugin` (`localStorageKey: "agentsview-locale"`),
  `hold-first-paint` HTML transform, `chrome-extension` asset copy on build,
  `optimizeDeps.exclude: ["@kenn-io/kit-ui"]`,
  `build.chunkSizeWarningLimit: 1200`, `build.assetsInlineLimit` (inlining
  `.woff2` files), `/api` loopback dev proxy, and Vitest `jsdom` test runner
  (`setupFiles: ["./src/vitest-setup.ts"]`).
- `[tsconfig.json]` - TypeScript configuration extending
  `@tsconfig/svelte/tsconfig.json` with `strict`, `noUncheckedIndexedAccess`,
  `noImplicitOverride`, `verbatimModuleSyntax`, and `noEmit`, including
  `src/**/*.ts`, `src/**/*.svelte`, `e2e/**/*.ts`, and `*.ts`.
- `[svelte.config.js:default]` - Configures `@sveltejs/vite-plugin-svelte`
  `vitePreprocess()`.
- `[playwright.config.ts:default]` - Configures headless Chromium and WebKit E2E
  runs against `bash ../scripts/e2e-server.sh` on `AGENTSVIEW_E2E_PORT`
  (default `8090`).
- `[index.html]` - HTML shell containing `<div id="app"></div>` and
  `<script type="module" src="./src/main.ts"></script>`.
- `[project.inlang/settings.json]` - Inlang/Paraglide project configuration
  declaring `baseLocale: "en"`, the 8 supported `locales` (`en`, `zh-CN`,
  `zh-TW`, `ko`, `fr`, `ja`, `az`, `es`), and message format `pathPattern`
  (`./messages/find/{locale}.json` and `./messages/{locale}.json`).
- `e2e/` - Playwright end-to-end test suite (`*.spec.ts`, `hooks.fixture.ts`),
  `e2e/helpers/`, `e2e/pages/`, and `e2e/fixtures/`.
- `messages/` - Paraglide JS locale message JSON catalogues
  (`messages/{locale}.json` and `messages/find/{locale}.json`) for the 8
  configured locales.
- `public/` - Static public assets served at the web root and copied to `dist/`,
  containing `favicon.svg`.
- `./chrome-extension/EGM.md` - Manifest V3 extension
  (`AgentsView Browser Sync`) relaying credentialed fetches to
  `io.kenn.agentsview`.
- `./scripts/EGM.md` - OpenAPI schema and Go/TypeScript API client generator
  (`generate-api-client.mjs`).
- `./src/EGM.md` - Svelte 5 application entry point, root `App.svelte` shell,
  and `./src/lib/EGM.md` modules.

## Invariants

- `[vite.config.ts:223-237]` - `hold-first-paint` requires
  `<meta charset="UTF-8" />` to appear exactly once in `index.html` and
  injects `src/hold-first-paint.js` verbatim so its SHA-256 matches
  `holdFirstPaintScriptHash` in `internal/server`.
- `[vite.config.ts:101-110]` - TypeScript/Svelte type-aware lint rules disallow
  `any` and unsafe operations (`typescript/no-explicit-any`, `no-unsafe-*`)
  across non-exempt `.ts` and `.svelte` files.
- `[vite.config.ts:210-217]` - Keeps `syntax-highlight.worker` and `live.worker`
  asset URLs relative so deployments under a non-root server base path load
  workers cleanly.
- `[vite.config.ts:219-221]` / `[vite.config.ts:304-307]` - Excludes
  `"@kenn-io/kit-ui"` from `optimizeDeps`, sets `chunkSizeWarningLimit: 1200`
  for the embedded local SPA bundle, and inlines `.woff2` assets via
  `assetsInlineLimit` so text first paints in its final typeface.
- `[playwright.config.ts:7-25]` - Validates `AGENTSVIEW_E2E_PORT` as an integer
  in `[1, 65535]` (default `8090`).

## Side Effects

- `[vite.config.ts:8-16]` - Executes `git rev-parse --short HEAD` at config
  evaluation time to define `import.meta.env.VITE_BUILD_COMMIT`.
- `[vite.config.ts:241-256]` - `chrome-extension` build plugin copies
  `chrome-extension/` (excluding `*.test.ts` and `tsconfig.json`) into
  `dist/chrome-extension/` and copies `../internal/importer/browser_requests/`
  into `dist/chrome-extension/requests/`.
- `[vite.config.ts:276-295]` - Dev server proxies `/api` requests to
  `VITE_API_TARGET` (default `http://127.0.0.1:8080`) and rewrites loopback
  `Origin` headers.
- `[playwright.config.ts:64-73]` - Spawns `bash ../scripts/e2e-server.sh` with
  `AGENTSVIEW_E2E_AUTH_PORT` and `AGENTSVIEW_E2E_AUTH_TOKEN` when running
  Playwright E2E tests.

## Verification

- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
