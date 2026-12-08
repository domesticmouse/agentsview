# internal/pricingrefresh

## Overview
Package `pricingrefresh` orchestrates SQLite and `Store` model-pricing lifecycle operations: seeding embedded GenAI and LiteLLM fallback pricing, reconciling fetched upstream catalogs with OpenRouter ownership tracking, enforcing fetch cooldown timestamps, and serializing per-database refreshes.

## Interface
- `[refresh.go:RefreshCooldown]`: Constant (`time.Hour`) defining the minimum interval between upstream catalog fetch attempts.
- `[refresh.go:Store]`: Persistence interface requiring `GetPricingMetaContext`, `SetPricingMetaContext`, `ListModelPricing`, `ReconcileModelPricingContext`, `UpsertGenAIPricing`, `InsertMissingGenAIPricing`, and `InsertMissingModelPricing` (with optional `ReconcilePricingCatalog(context.Context, pricing.Catalog) error` fast path).
- `[refresh.go:RefreshStore]`: Refreshes pricing against a `Store` using `seedHostedFallback` and unlocked DB operations.
- `[refresh.go:SeedFallback]`, `[refresh.go:SeedFallbackContext]`: Seeds embedded GenAI pricing and, on `_fallback_version` or `_pricing_storage_version` mismatch, replaces fallback `ModelPricing` rows and deletes `pricing.DateAliasedModels()`.
- `[refresh.go:RefreshIfStale]`: Checks `_litellm_last_attempt` against `cooldown` and invokes `refreshAt` when missing, unparseable, or expired.
- `[refresh.go:Ensure]`: Seeds embedded fallback (`SeedFallbackContext` online, or unconditionally stores fallback in `offline` mode) and refreshes if stale when online.
- `[refresh.go:EnsureCurrent]`, `[refresh.go:RefreshCurrent]`: Serialize online refreshes per `*db.DB` using `pricing.FetchCatalogContext` (`EnsureCurrent` blocks on the gate; `RefreshCurrent` skips if already running and wraps DB read/write phases in `withWriteLock`).
- `[refresh.go:PlanCatalog]`: Computes reconciled `[]db.ModelPricing`, retired model patterns, and updated `db.PricingMeta` (`pricing.OpenRouterModelsMetaKey`).

## Invariants
- `[refresh.go:retainRefreshGate]`, `[refresh.go:releaseRefreshGateReference]`, `[refresh.go:runCurrent]`: `currentRefreshGates` maintains one reference-counted 1-token semaphore per `*db.DB`; `RefreshCurrent` (`force=true`) returns `nil` immediately if a refresh is active, while `EnsureCurrent` (`force=false`) waits for the token or `ctx.Done()`.
- `[refresh.go:refreshAtWithWriteLock]`: `withWriteLock` wraps only pre-fetch metadata/seeding and post-fetch catalog storage; `fetch(ctx)` always executes outside `withWriteLock` so network I/O never blocks DB writers.
- `[refresh.go:refreshAtWithWriteLock]`, `[refresh.go:refreshIfStale]`: Records `_litellm_last_attempt` before fetching (so failed fetches observe `RefreshCooldown`) and re-records it after storage; restores `previousAttempt` via a detached 5s timeout (`cancelRestoreTimeout`) on cancellation unless usable partial catalog data (`GenAI != nil || len(LiteLLM) > 0`) was obtained.
- `[refresh.go:seedHostedFallback]`, `[refresh.go:SeedFallbackContext]`: Always runs `InsertMissingGenAIPricing` before version-short-circuit checks; `seedHostedFallback` rejects `_pricing_storage_version` values outside `""`, `"1"`, and `"2"`.
- `[refresh.go:storeCatalog]`: Skips `ModelPricing` reconciliation when both `catalog.LiteLLM` and `catalog.OpenRouter` are empty.

## Side Effects
- `[refresh.go:EnsureCurrent]`, `[refresh.go:RefreshCurrent]`: Perform outbound HTTPS catalog fetches via `pricing.FetchCatalogContext`.
- `[refresh.go:seedHostedFallback]`, `[refresh.go:SeedFallbackContext]`, `[refresh.go:refreshIfStale]`, `[refresh.go:refreshAtWithWriteLock]`, `[refresh.go:storeCatalog]`, `[refresh.go:storeFallbackContext]`: Read and mutate pricing metadata (`_fallback_version`, `_litellm_last_attempt`, `_pricing_storage_version`, `pricing.OpenRouterModelsMetaKey`), `ModelPricing` rows, and `GenAIPricingDocument` rows in SQLite / `Store`.
- `[refresh.go:retainRefreshGate]`, `[refresh.go:releaseRefreshGateReference]`, `[refresh.go:runCurrent]`: Acquire package-global `currentRefreshGates.Mutex` and per-DB channel semaphores, and create a 5-second timeout context on cancellation rollback.

## Verification
- Run: `go test -tags fts5 ./internal/pricingrefresh`
