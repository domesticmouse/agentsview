# Internationalization (`frontend/src/lib/i18n`)

## Overview
Paraglide JS localization facade providing locale normalization, persistent user preference storage, browser-language detection, runtime locale switching, and locale-aware date and date-range formatting.

## Interface
- `[index.ts:m]` — re-exported Paraglide message catalog
- `[index.ts:getLocale]` — re-exported Paraglide active-locale getter
- `[index.ts:DEFAULT_LOCALE]` — `"en"`
- `[index.ts:LOCALE_STORAGE_KEY]` — `"agentsview-locale"`
- `[index.ts:SUPPORTED_LOCALES]` — `["en", "zh-CN", "zh-TW", "ko", "fr", "ja", "az", "es"] as const`
- `[index.ts:SupportedLocale]` — union of `SUPPORTED_LOCALES`
- `[index.ts:normalizeLocale]` — `(locale: string | null | undefined) => SupportedLocale`
- `[index.ts:chooseInitialLocale]` — `() => SupportedLocale`
- `[index.ts:setLocale]` — `(value: SupportedLocale) => void`
- `[index.ts:formatDateTime]` — `(value: Date | number | string, options?: Intl.DateTimeFormatOptions) => string`
- `[index.ts:formatDayRange]` — `(from: string, to: string, collapseSingleDay?: boolean) => string`
- `[index.ts:initI18n]` — `() => void`

## Invariants
- `[index.ts:normalizeLocale]` / `[index.ts:matchingLocale]`: Maps trimmed lowercase tags/prefixes (`zh-cn`, `zh-hans*` -> `"zh-CN"`; `zh-tw*`, `zh-hant*` -> `"zh-TW"`; `en*`, `ko*`, `fr*`, `ja*`, `az*`, `es*`) and falls back to `DEFAULT_LOCALE` (`"en"`).
- `[index.ts:storedLocale]`: Accepts persisted values only when present in `SUPPORTED_LOCALES` and swallows `localStorage` access errors.
- `[index.ts:browserLocales]`: Guards against `typeof navigator === "undefined"` and filters non-empty strings.
- `[index.ts:chooseInitialLocale]`: Resolves locale in strict priority: `storedLocale()` -> first matching entry of `browserLocales()` -> `DEFAULT_LOCALE`.
- `[index.ts:formatDayRange]`: Returns a single formatted date when `collapseSingleDay` is true and `from === to`; otherwise delegates to `m.data_workspace_activity_range({ first, last })`.

## Side Effects
- `[index.ts:setLocale]`: Updates Paraglide's active locale via `setParaglideLocale` and persists `LOCALE_STORAGE_KEY` to `localStorage` (ignoring storage errors).
- `[index.ts:initI18n]`: Calls `setLocale(chooseInitialLocale())`, reading `localStorage` and `navigator`, mutating Paraglide locale state, and writing `localStorage`.
- `[index.ts:chooseInitialLocale]`: Reads `localStorage` and `navigator.languages` / `navigator.language`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
