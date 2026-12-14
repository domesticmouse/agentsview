# frontend/src/lib

## Overview

Core library layer for the Svelte 5 web UI, combining shared branch-filter
formatting, feature flags, Lucide icon re-exports, and microdollar money helpers
with child packages for API transport, internationalization, in-session search,
reactive stores, utilities, virtualization, and UI components.

## Interface

- `[branchFilters.ts:BRANCH_TOKEN_SEP]` (`"\u001f"`) /
  `[branchFilters.ts:BRANCH_LIST_SEP]` (`"\u001e"`) /
  `[branchFilters.ts:NO_BRANCH_FILTER_TOKEN]` (`"\u001dno_branch"`) /
  `[branchFilters.ts:branchFilterToken]` /
  `[branchFilters.ts:splitBranchFilterToken]` /
  `[branchFilters.ts:branchLabel]` / `[branchFilters.ts:branchTokenLabel]` /
  `[branchFilters.ts:branchFilterValue]` /
  `[branchFilters.ts:branchPickerValues]` /
  `[branchFilters.ts:branchNameList]` /
  `[branchFilters.ts:reconcileBranchFilterValues]` - Encodes, splits,
  normalizes, reconciles, and formats `project + "\u001f" + branch` composite
  tokens and `"\u001e"`-separated branch filter lists.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Boolean build-time
  flag derived from `import.meta.env.VITE_PROJECT_MAPPING_WORKSPACE` (`"1"` or
  `"true"`).
- `[icons.ts]` - Centralized re-export barrel of `@lucide/svelte/icons/*` icon
  components (`ActivityIcon` through `XIcon`).
- `[money.ts:Money]` / `[money.ts:ZERO_MONEY]` /
  `[money.ts:moneyFromMicrodollars]` / `[money.ts:divideMoney]` /
  `[money.ts:compareMoney]` / `[money.ts:formatMoney]` /
  `[money.ts:formatSignedMoney]` - Exact integer microdollar representation
  (alias of `MoneyMoney`) and locale-aware USD formatting.
- `./api/EGM.md` - Hand-written API runtime, SSE/Worker live hub, domain types
  (`./api/types/EGM.md`), and Orval-generated OpenAPI client boundary.
- `./components/EGM.md` - Feature-organized Svelte 5 UI components, page views,
  and modals.
- `./i18n/EGM.md` - Paraglide JS localization wrapper, locale persistence, and
  date-range formatting.
- `./search/EGM.md` - Client-side in-session search, CSS Custom Highlight
  painting, and scroll/disclosure reveal.
- `./stores/EGM.md` - Svelte 5 reactive state stores and pure state/filter
  helpers.
- `./utils/EGM.md` - Pure and browser-side utilities (markdown, Shiki worker,
  tool display/fingerprints, shortcuts, telemetry, health).
- `./virtual/EGM.md` - Svelte 5 reactive wrapper over `@tanstack/virtual-core`.
- `./test/` (`frames.ts`, `media.ts`, `money.ts`, `virtualizer.ts`) - Shared
  test helpers for animation-frame stepping (`controlFrames`), `matchMedia`
  width stubbing (`matchesWidth`, `stubMatchMediaWidth`), `testMoney` fixture
  construction, and real `@tanstack/virtual-core` virtualizer harnesses
  (`realVirtualizer`).
- `./test-support/` (`analytics.ts`, `request-url.ts`) - Test fixture builders
  for analytics API responses (`makeSignals` through `makeTopSessions`) and
  fetch URL extraction (`requestUrl`).

## Invariants

- `[branchFilters.ts:BRANCH_TOKEN_SEP]` / `[branchFilters.ts:branchTokenLabel]`
  / `[branchFilters.ts:reconcileBranchFilterValues]` - Uses ASCII Unit
  Separator (`"\u001f"`), Record Separator (`"\u001e"`), and Group Separator
  empty-branch sentinel (`"\u001dno_branch"`) matching `internal/db`;
  `splitBranchFilterToken` decodes tokens lacking `"\u001f"` with an empty
  `project` segment; `branchTokenLabel` special-cases `NO_BRANCH_FILTER_TOKEN`
  to return `noBranchLabel`; `reconcileBranchFilterValues` preserves existing
  qualified selections matching selected picker branch names without
  duplication.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Evaluates strictly to
  `true` only for `"1"` or `"true"`.
- `[money.ts:ZERO_MONEY]` - Frozen `{ microdollars: 0 }` constant;
  `[money.ts:divideMoney]` returns `ZERO_MONEY` when `divisor === 0` and
  rounds half-integers via `Math.round`.
- `[money.ts:formatMoney]` - Accepts `options: { exactCents?: boolean } = {}`;
  formats non-zero amounts below `10_000` microdollars (`$0.01`) as `<$0.01`
  (or `>-$0.01` when negative), and omits cents at `>= 100_000_000`
  microdollars (`$100`) unless `options.exactCents` is truthy.

## Side Effects

- `[money.ts:formatMoney]` / `[money.ts:formatSignedMoney]` - Reads active
  locale from `[i18n/index.ts:getLocale]` to construct `Intl.NumberFormat`.
- `[feature-flags.ts:PROJECT_MAPPING_WORKSPACE_ENABLED]` - Reads
  `import.meta.env.VITE_PROJECT_MAPPING_WORKSPACE` at build/runtime.

## Verification

- Run: `npm --prefix frontend run test`
- Run: `npm --prefix frontend run check`
