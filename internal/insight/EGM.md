# internal/insight

## Overview

Package `insight` builds prompts and runs AI insight generation across supported
local agent CLIs (`claude`, `codex`, `copilot`, `gemini`, `kiro`) or
OpenAI-compatible HTTP endpoints, including date/range activity summaries,
fixed-template canned recommendation contracts (`llm_canned`), Friction Log
canned review inputs, and validated single-session `tool_effectiveness` reports
`[generate.go:GenerateStreamWithOptions]`, `[prompt.go:BuildPrompt]`,
`[canned.go:BuildCannedPrompt]`,
`[tool_effectiveness.go:BuildToolEffectivenessPrompt]`.

## Interface

- Prompt & Summary Generation:
    - `GenerateRequest`,
      `BuildPrompt(ctx context.Context, database db.Store, req GenerateRequest) (string, error)`
      `[prompt.go:BuildPrompt]`
    - `RangeSummary`, `KeyMinutes`,
      `SummarizeReport(r activity.Report, topN int) RangeSummary`,
      `(s RangeSummary) WriteTo(b *strings.Builder)`
      `[summary.go:SummarizeReport]`
- Agent & Endpoint Execution:
    - `Result`, `ValidTypes`, `ValidAgentNames`, `ValidAgents`, `GenerateFunc`,
      `LogEvent`, `LogFunc`, `GenerateStreamFunc`, `AgentConfig`,
      `GenerateOptions`, `EndpointConfig`
      `[generate.go:GenerateStreamWithOptions]`, `[endpoint.go:EndpointConfig]`
    - `GenerateStreamWithOptions(ctx, agent, prompt, onLog, opts) (Result, error)`,
      `PromptArgLimit(agent string, opts GenerateOptions) int`
      `[generate.go:GenerateStreamWithOptions]`, `[generate.go:PromptArgLimit]`
- Canned Insight Templates (`llm_canned` / `llm_insight.v1`):
    - `CannedType`, `CannedSchemaVersion`, `MaxCannedFocusRunes`, `CannedKind`,
      `ValidCannedKinds` (`CannedPromptMaturityReview`,
      `CannedContextSetupReview`, `CannedWorkflowHygieneReview`,
      `CannedToolReliabilityReview`, `CannedModelCostReview`,
      `CannedInstructionOpportunityReview`, `CannedFrictionReview`)
      `[canned.go:ValidCannedKinds]`
    - `CannedAggregatePayload`, `CannedSessionFilters`, `CannedUsageSummary`,
      `CannedModelBreakdown`, `CannedEvidenceRef`, `CannedCoachSummary`,
      `CannedCoachSpecDriven`, `CannedCoachPromptMaturity`,
      `CannedCoachPromptSample`, `CannedCoachWorkflowCluster`,
      `CannedRecommendationEnvelope`, `CannedRecommendation`, `CannedRisk`,
      `CannedProvenance` `[canned.go:CannedAggregatePayload]`,
      `[canned.go:CannedRecommendationEnvelope]`
    - `CannedTemplate`, `CannedAggregateHash`, `CannedCacheKey`,
      `BuildCannedPrompt`, `ParseCannedEnvelope`, `ValidateCannedEnvelope`,
      `RenderCannedMarkdown`, `NewCannedProvenance`, `BuildCannedCoachSummary`,
      `CannedEvidenceRefs` `[canned.go:ValidateCannedEnvelope]`
    - `MaxCannedFrictionPatterns`, `MaxCannedFrictionDiagnostics`,
      `CannedFrictionReviewInput`, `CannedFrictionPattern`, `CannedFrictionP0`,
      `CannedFrictionOccurrence`, `CannedFrictionPatternRef`,
      `RankCannedFrictionPatterns`, `CannedFrictionP0Alerts`,
      `CannedFrictionEvidenceRefs`
      `[canned_friction.go:RankCannedFrictionPatterns]`
- Tool Effectiveness Workflow (`tool_effectiveness.v1`):
    - `ToolEffectivenessType`, `ToolEffectivenessSchemaVersion`,
      `AssessmentHelped`, `AssessmentDidNotHelp`, `AssessmentUnknown`,
      `OmissionBudget`, `OmissionUnretained`, `OmissionNoResult`,
      `OmissionPreviews`, `ErrNoCitableMessages`, `ErrPromptTooLarge`
      `[tool_effectiveness.go:ToolEffectivenessType]`,
      `[tool_effectiveness.go:ErrPromptTooLarge]`
    - `ToolEvidenceOmission`, `ToolEffectivenessEvidence`,
      `ToolEffectivenessCallRef`, `ToolEffectivenessConclusion`,
      `ToolEffectivenessReport`, `ToolEffectivenessCitedCall`,
      `ToolEffectivenessStructured`
      `[tool_effectiveness.go:ToolEffectivenessStructured]`
    - `BuildToolEffectivenessPrompt`, `ToolEffectivenessCorrectionPrompt`,
      `ParseToolEffectivenessReport`, `ValidateToolEffectivenessReport`,
      `ToolEffectivenessStructuredJSON`, `RenderToolEffectivenessMarkdown`
      `[tool_effectiveness.go:BuildToolEffectivenessPrompt]`,
      `[tool_effectiveness.go:ValidateToolEffectivenessReport]`

## Invariants

- Agent & transport routing: `GenerateStreamWithOptions` rejects agents outside
  `ValidAgents`, routes to `generateEndpoint` whenever `opts.Endpoint != nil`
  (enforcing `config.ValidateExtractTransport`, blocking redirects, and
  capping responses at `2_000_000` bytes), and requires `Sandbox` or
  `AllowUnsafe` for Gemini; `PromptArgLimit` computes the Copilot CLI argument
  limit (`30 KiB` windows / `896 KiB` darwin / `120 KiB` default, or `0` for
  stdin/HTTP) for callers to supply as `GenerateRequest.MaxPromptBytes` (not
  called or enforced by `GenerateStreamWithOptions` itself)
  `[generate.go:GenerateStreamWithOptions]`, `[generate.go:PromptArgLimit]`,
  `[endpoint.go:generateEndpoint]`.
- Prompt sizing & privacy: `BuildPrompt` caps session lists at `50`
  (`maxSessions`) and enforces `GenerateRequest.MaxPromptBytes` via
  `promptArgSize` (returning `ErrPromptTooLarge`);
  `BuildToolEffectivenessPrompt` excludes `IsSystem` messages, shrinks its
  `256 KiB` evidence budget iteratively to fit `GenerateRequest.MaxPromptBytes`
  while reserving `2 KiB` (`toolEffectivenessCorrectionReserve`) for
  retries, and returns `ErrNoCitableMessages` or `ErrPromptTooLarge` when
  unsatisfiable `[prompt.go:BuildPrompt]`, `[prompt.go:buildPrompt]`,
  `[tool_effectiveness.go:BuildToolEffectivenessPrompt]`.
- Canned contract & friction privacy: `ParseCannedEnvelope` rejects unknown JSON
  fields; `ValidateCannedEnvelope` enforces `1..5` recommendations, `<= 4`
  risks, `<= 1200` runes per text field, and closed `EvidenceRefs`;
  `RankCannedFrictionPatterns` clears `Title` for `friction.KindFrustration`
  so transcript text never enters `CannedFrictionReviewInput`
  `[canned.go:ParseCannedEnvelope]`, `[canned.go:ValidateCannedEnvelope]`,
  `[canned_friction.go:RankCannedFrictionPatterns]`.
- Tool-effectiveness validation: `ValidateToolEffectivenessReport` requires
  `>= 1` conclusion, valid assessments (`AssessmentUnknown` forced when
  `CallCount == 0 || ev.allResultsUnknown`), valid `ev.sentOrdinals` and
  `ev.sentCalls` citations, and explicit `Calls` refs whenever a cited ordinal
  has `> 1` tool call
  `[tool_effectiveness.go:ValidateToolEffectivenessReport]`.

## Side Effects

- Subprocess & environment interaction: `generate.go` resolves binaries via
  `exec.LookPath`, reads `os.Environ()` / `os.TempDir()`, spawns agent CLI
  subprocesses via `consolewindow.CommandContext` with pipe I/O and stderr
  streaming goroutines (`collectStreamLines`), and invokes `onLog` callbacks
  `[generate.go:resolveAgentBinary]`, `[generate.go:collectStreamLines]`.
- Network I/O: `generateEndpoint` executes outbound `POST .../chat/completions`
  HTTP requests `[endpoint.go:generateEndpoint]`.
- Database reads: `prompt.go` and `tool_effectiveness.go` read sessions,
  messages, timings, and usage from `db.Store` (using `db.ReadSessionChecked`
  for transcript-revision verification) `[prompt.go:loadSessionPromptInput]`,
  `[tool_effectiveness.go:loadCheckedSessionPromptInput]`.
- In-memory mutations: `RangeSummary.WriteTo` writes to `*strings.Builder`;
  `ParseToolEffectivenessReport` sorts/compacts decoded slices in place
  `[summary.go:RangeSummary.WriteTo]`,
  `[tool_effectiveness.go:ParseToolEffectivenessReport]`.

## Verification

- Run: `go test -tags fts5 ./internal/insight`
