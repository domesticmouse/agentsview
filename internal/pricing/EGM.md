# internal/pricing

## Overview

Package `pricing` provides the runtime pricing catalog facade, embedded offline
GenAI and LiteLLM snapshots, deterministic model-name normalization and
resolution, alias mappings, billing-policy adjustments, and multi-source catalog
reconciliation, delegating upstream catalog fetching/parsing to
`./catalog/EGM.md` and snapshot tooling to `./cmd/EGM.md`.

## Interface

- `[billing.go:BillingPolicy]`, `[billing.go:PositAssistantProviderID]`,
  `[billing.go:PositAssistantService]`, `[billing.go:PositAssistantVersion]`,
  `[billing.go:PositAssistantSourceURL]`,
  `[billing.go:OpenAIPriorityProviderID]`, `[billing.go:BillingPolicyFor]`,
  `[billing.go:BillingPolicyVersion]`: Provider billing-policy identifiers and
  rational multiplier adjustments.
- `[fallback.go:FallbackVersion]`, `[fallback.go:SeedVersion]`,
  `[fallback.go:FallbackSourceRef]`, `[fallback.go:FallbackPricing]`: Embedded
  LiteLLM snapshot loader combined with curated supplemental rows.
- `[genai.go:GenAIPrices]`, `[genai.go:GenAIDocument]`,
  `[genai.go:NewGenAIDocument]`, `[genai.go:ParseGenAIDocument]`,
  `[genai.go:GenAIDocument.RawJSON]`, `[genai.go:FetchGenAIPricesContext]`,
  `[genai.go:FetchGenAIPricesAtRef]`, `[genai.go:ParseGenAIPrices]`,
  `[genai_fallback.go:EmbeddedGenAIDocument]`,
  `[genai_stored.go:CachedGenAIDocument]`,
  `[genai_stored.go:ParseStoredGenAIDocument]`: GenAI Prices v2 facade,
  embedded snapshot loader, and SHA-256-keyed single-entry stored document
  cache.
- `[litellm.go:ModelPricing]`, `[litellm.go:PricingBand]`,
  `[litellm.go:FetchLiteLLMPricingContext]`,
  `[litellm.go:ParseLiteLLMPricing]`: LiteLLM pricing type aliases and
  fetch/parse wrappers.
- `[normalize.go:Match]`, `[normalize.go:NormalizeModelName]`,
  `[normalize.go:Resolve]`, `[normalize.go:ResolveMatch]`,
  `[normalize.go:EffortTierBaseModel]`, `[normalize.go:DisplayNameModelID]`,
  `[normalize.go:OllamaCloudBaseModel]`: Deterministic model name
  normalization and lookup ladder.
- `[openrouter.go:OpenRouterModelsMetaKey]`, `[openrouter.go:Catalog]`,
  `[openrouter.go:Catalog.Reconcile]`,
  `[openrouter.go:FetchOpenRouterPricingContext]`,
  `[openrouter.go:ParseOpenRouterPricing]`,
  `[openrouter.go:FetchCatalogContext]`, `[openrouter.go:CoveredPatterns]`,
  `[openrouter.go:ShadowedPatterns]`, `[openrouter.go:EncodeOpenRouterModels]`,
  `[openrouter.go:DecodeOpenRouterModels]`: Combined catalog fetching and
  OpenRouter ownership reconciliation.
- `[supplemental.go:KimiK26Canonical]`, `[supplemental.go:KimiK3Canonical]`,
  `[supplemental.go:GPT56LunaCanonical]`,
  `[supplemental.go:BedrockGPT54Canonical]`,
  `[supplemental.go:BedrockGPT56LunaCanonical]`,
  `[supplemental.go:BedrockGPT56TerraCanonical]`,
  `[supplemental.go:GPT6AstraCanonical]`,
  `[supplemental.go:GPTReserveModelName]`,
  `[supplemental.go:CodexAutoReviewModelName]`,
  `[supplemental.go:CodexGPT54ModelName]`,
  `[supplemental.go:CodexGPT56LunaModelName]`,
  `[supplemental.go:CodexGPT56TerraModelName]`,
  `[supplemental.go:CodexAstraModelName]`,
  `[supplemental.go:FixedPricingAlias]`, `[supplemental.go:KimiModelEraCutoff]`,
  `[supplemental.go:DateAliasedModels]`,
  `[supplemental.go:SetConfiguredAliases]`,
  `[supplemental.go:ConfiguredAliasTarget]`,
  `[supplemental.go:ConfiguredAliasesDigest]`,
  `[supplemental.go:FixedPricingAliases]`, `[supplemental.go:KimiK26Aliases]`,
  `[supplemental.go:FixedCanonicalModel]`,
  `[supplemental.go:CanonicalModelForDate]`,
  `[supplemental.go:CanonicalModelForTimestamp]`,
  `[supplemental.go:SupplementalPricing]`: Canonical/runtime model-name
  constants, curated supplemental rates, date-era Kimi aliases, fixed aliases,
  and operator `price_as` alias configuration.
- `./catalog/EGM.md`: Upstream GenAI Prices v2, LiteLLM, and OpenRouter HTTP
  fetchers, parsers, and band normalizers.
- `./cmd/EGM.md`: Snapshot generator, validator, and restore CLI tools targeting
  `snapshot/`.

## Invariants

- `[billing.go:BillingPolicyFor]`: Returns a policy (`11/10`) only for exact
  `PositAssistantProviderID` (`"positai"`); all other provider IDs return
  `false`.
- `[fallback.go:decodeFallbackSnapshotFromFS]`,
  `[genai_fallback.go:decodeGenAISnapshotFromFS]`: Embedded snapshots must
  satisfy compressed (`<= 1 MiB` LiteLLM / `<= 2 MiB` GenAI) and decompressed
  (`<= 8 MiB`) caps, 40-char lowercase SHA-1 `SourceRef`, non-empty `Version`,
  valid `catalog.NormalizePricingBands`, and deterministic `ModelPattern`
  sorting; `SeedVersion` combines snapshot and supplemental versions.
- `[genai_stored.go:CachedGenAIDocument]`,
  `[genai_stored.go:ParseStoredGenAIDocument]`: Stored GenAI cache hits
  require exact equality of raw-byte SHA-256 `sum`, `version`, and
  `sourceRef`.
- `[normalize.go:ResolveMatch]`, `[normalize.go:EffortTierBaseModel]`,
  `[normalize.go:OllamaCloudBaseModel]`: Evaluates exact, dot-to-dash,
  case-insensitive, canonical alphanumeric (stripping trailing group/date
  only), and effort-tier-stripped lookups; rejects provider mismatches and
  ambiguous multi-key ties at the winning rank; preserves bare `-fast` and
  non-cloud Ollama tags.
- `[openrouter.go:fetchCatalog]`, `[openrouter.go:Catalog.Reconcile]`: Preserves
  partial `GenAI`/`LiteLLM` results when `OpenRouter` fails (skipping
  OpenRouter if LiteLLM fails); drops OpenRouter candidates covered by LiteLLM
  or non-OpenRouter stored rows, retires shadowed patterns, and retains
  delisted owned patterns.
- `[supplemental.go:SetConfiguredAliases]`,
  `[supplemental.go:CanonicalModelForDate]`: Keys containing `"/"` match exact
  only and sort ahead of bare prefix aliases; ambiguous Kimi date aliases map
  `< KimiModelEraCutoff` to `KimiK26Canonical` and `>= cutoff` (or
  zero/unparseable timestamps) to `KimiK3Canonical`.

## Side Effects

- `[fallback.go:init]`, `[genai_fallback.go:EmbeddedGenAIDocument]`: Read and
  gunzip embedded `snapshot/litellm_snapshot.json.gz` (at `init()` via
  `sync.Once`, panicking on failure) and `snapshot/genai_prices.json.gz`
  (lazily via `sync.Once`, panicking on failure).
- `[genai_stored.go:storedGenAIDocument]`, `[supplemental.go:configured]`:
  Maintain a `sync.Mutex`-guarded single-entry GenAI document cache and a
  `sync/atomic.Pointer` storing active configured aliases.
- `[genai.go]`, `[litellm.go]`, `[openrouter.go]`: Delegate outbound HTTPS
  catalog fetches to `internal/pricing/catalog`.

## Verification

- Run: `go test -tags fts5 ./internal/pricing/...`
