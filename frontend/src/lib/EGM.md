# frontend/src/lib

## Overview
Core library layer for the Svelte 5 web UI, combining shared branch-filter formatting, feature flags, Lucide icon re-exports, and microdollar money helpers with child packages for API transport, internationalization, in-session search, reactive stores, utilities, virtualization, and UI components.

## Interface
- `[branchFilters.ts:branchFilterToken]` / `[branchFilters.ts:branchLabel]` / `[branchFilters.ts:branchTokenLabel]` - Encodes and formats `project + "\u001f" + branch` composite branch filter tokens.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Boolean build-time flag derived from `import.meta.env.VITE_PROJECT_MAPPING_WORKSPACE` (`"1"` or `"true"`).
- `[icons.ts]` - Centralized re-export barrel of `@lucide/svelte/icons/*` icon components (`ActivityIcon` through `XIcon`).
- `[money.ts:Money]` / `[money.ts:ZERO_MONEY]` / `[money.ts:moneyFromMicrodollars]` / `[money.ts:divideMoney]` / `[money.ts:compareMoney]` / `[money.ts:formatMoney]` / `[money.ts:formatSignedMoney]` - Exact integer microdollar representation (`MoneyMoney`) and locale-aware USD formatting.
- `./api/EGM.md` - Hand-written API runtime, SSE/Worker live hub, domain types (`./api/types/EGM.md`), and Orval-generated OpenAPI client boundary.
- `./components/EGM.md` - Feature-organized Svelte 5 UI components, page views, and modals.
- `./i18n/EGM.md` - Paraglide JS localization wrapper, locale persistence, and date-range formatting.
- `./search/EGM.md` - Client-side in-session search, CSS Custom Highlight painting, and scroll/disclosure reveal.
- `./stores/EGM.md` - Svelte 5 reactive state stores and pure state/filter helpers.
- `./utils/EGM.md` - Pure and browser-side utilities (markdown, Shiki worker, tool display/fingerprints, shortcuts, telemetry, health).
- `./virtual/EGM.md` - Svelte 5 reactive wrapper over `@tanstack/virtual-core`.

## Invariants
- `[branchFilters.ts:BRANCH_TOKEN_SEP]` - Uses ASCII Unit Separator (`"\u001f"`) matching `internal/db` branch token encoding; tokens lacking `"\u001f"` decode with an empty `project` segment.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Evaluates strictly to `true` only for `"1"` or `"true"`.
- `[money.ts:ZERO_MONEY]` - Frozen `{ microdollars: 0 }` constant; `[money.ts:divideMoney]` returns `ZERO_MONEY` when `divisor === 0` and rounds half-integers via `Math.round`.
- `[money.ts:formatMoney]` - Formats non-zero amounts below `10_000` microdollars (`$0.01`) as `<$0.01` (or `>-$0.01` when negative) and omits cents at `>= 100_000_000` microdollars (`$100`).

## Side Effects
- `[money.ts:formatMoney]` / `[money.ts:formatSignedMoney]` - Reads active locale from `[i18n/index.ts:getLocale]` to construct `Intl.NumberFormat`.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Reads `import.meta.env.VITE_PROJECT_MAPPING_WORKSPACE` at build/runtime.

## Verification
- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
