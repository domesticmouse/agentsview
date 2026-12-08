# internal/pricing/catalog

## Overview
Package `catalog` downloads and parses upstream LLM pricing datasets (Pydantic GenAI Prices v2, LiteLLM `model_prices_and_context_window.json`, and OpenRouter `/api/v1/models`) into normalized microdollar-per-million-token (`money.Money`) structures, regex/clause matchers, and threshold-banded pricing tables.

## Interface
- `[client.go:Transport]`: Package-level `http.RoundTripper` used by catalog HTTP clients (`nil` defaults to `http.DefaultTransport`).
- `[genai.go:GenAIPricesURL]`: Upstream URL for GenAI Prices v2 `data.json`.
- `[genai.go:GenAIPrices]`: Parsed GenAI Prices v2 catalog with methods `[genai.go:GenAIPrices.Resolve]`, `[genai.go:GenAIPrices.ModelFingerprint]`, `[genai.go:GenAIPrices.PriceChanges]`, `[genai.go:GenAIPrices.RawJSON]`, and `[genai.go:GenAIPrices.Version]`.
- `[genai.go:FetchGenAIPricesContext]`, `[genai.go:FetchGenAIPricesAtRef]`, `[genai.go:ParseGenAIPrices]`: Fetch and parse GenAI Prices v2 documents.
- `[litellm.go:ModelPricing]`, `[litellm.go:PricingBand]`: Normalized per-MTok model pricing and input-token threshold band structs.
- `[litellm.go:PriorityPattern]`: Returns `pattern + "@priority"` for OpenAI priority pricing tiers.
- `[litellm.go:FetchLiteLLMPricingContext]`, `[litellm.go:FetchLiteLLMPricingAtRef]`, `[litellm.go:ParseLiteLLMPricing]`: Fetch and parse LiteLLM pricing JSON.
- `[litellm.go:NormalizePricingBands]`: Validates and sorts `[]PricingBand` thresholds for a model.
- `[openrouter.go:FetchOpenRouterPricingContext]`, `[openrouter.go:ParseOpenRouterPricing]`: Fetch and parse OpenRouter text-producing model pricing.

## Invariants
- `[client.go:newClient]`: Every HTTP client sets `Timeout: 30 * time.Second` and reads `[client.go:Transport]`.
- `[genai.go:fetchGenAIPrices]`, `[litellm.go:fetchLiteLLMPricing]`, `[openrouter.go:fetchOpenRouterPricing]`: Require HTTP `200 OK`.
- `[genai.go:readLimitedGenAIPrices]`, `[genai.go:ParseGenAIPrices]`: Reject empty GenAI documents, documents exceeding `8 << 20` bytes (`maxGenAIPricesBytes`), and documents with zero providers; derive version as `"genai-prices-" + hex(sha256(data))[:12]`.
- `[genai.go:parseGenAIProvider]`, `[genai.go:parseGenAIModel]`, `[genai.go:parseRequiredGenAIMatch]`, `[genai.go:parseGenAIConstraint]`: Provider and model IDs must be non-empty; match clauses must specify exactly one operation (`equals`, `starts_with`, `ends_with`, `contains`, `regex`, `or`, `and`), with `regex` compiled under `regexp2.RE2` and a 100ms timeout; conditional constraints must be empty, `start_date`, or both `start_time` and `end_time`.
- `[genai.go:GenAIPrices.Resolve]`, `[genai.go:GenAIPrices.ModelFingerprint]`, `[genai.go:GenAIPrices.PriceChanges]`, `[genai.go:GenAIPrices.RawJSON]`, `[genai.go:GenAIPrices.Version]`: Nil-receiver safe; `RawJSON` returns a defensive `slices.Clone`; `PriceChanges` returns sorted, deduplicated instants strictly between `from` and `to`.
- `[litellm.go:ParseLiteLLMPricing]`, `[litellm.go:parsePerTokenRate]`, `[litellm.go:parsePriorityPricing]`, `[litellm.go:NormalizePricingBands]`: Skips entries lacking both `input_cost_per_token` and `output_cost_per_token`; rejects negative or non-numeric present rates; emits `@priority` entries only for `litellm_provider == "openai"` with `input_cost_per_token_priority`; requires band `AboveInputTokens > 0`, unique thresholds, and ascending threshold order.
- `[openrouter.go:ParseOpenRouterPricing]`, `[openrouter.go:producesText]`: Retains only models whose `architecture.modality` is empty or contains `text` after `->` (`strings.Contains(output, "text")`), silently skipping entries missing both `prompt` and `completion` or carrying invalid/negative prices.

## Side Effects
- `[genai.go:FetchGenAIPricesContext]`, `[genai.go:FetchGenAIPricesAtRef]`, `[litellm.go:FetchLiteLLMPricingContext]`, `[litellm.go:FetchLiteLLMPricingAtRef]`, `[openrouter.go:FetchOpenRouterPricingContext]`: Perform outbound HTTP GET requests to GitHub Raw (`pydantic/genai-prices`, `BerriAI/litellm`) and `openrouter.ai`.
- `[genai.go:GenAIPrices.resolveModel]`, `[genai.go:GenAIPrices.ModelFingerprint]`: Populate per-instance `sync.Map` lookup caches (`resolved`, `fingerprints`).
- `[client.go:Transport]`: Exposes mutable package-level `http.RoundTripper` state read on each client creation.

## Verification
- Run: `go test -tags fts5 ./internal/pricing/catalog`
