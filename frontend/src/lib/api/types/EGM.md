# API Domain Types (`frontend/src/lib/api/types`)

## Overview

Hand-written TypeScript type barrel that aliases generated OpenAPI schema models
into concise domain names, extends session/usage/recall contracts, and defines
and validates the `tool_effectiveness.v1` structured insight report schema.

## Interface

- `[index.ts]` — barrel re-exporting `export type *` from `core.ts`,
  `analytics.ts`, `activity.ts`, `insights.ts`, `usage.ts`, and `recall.ts`
- `[activity.ts:Report]`, `[activity.ts:Bucket]`, `[activity.ts:SessionRow]`,
  `[activity.ts:KeyMinutes]`, `[activity.ts:BranchKeyMinutes]` — activity
  report schema aliases
- `[analytics.ts:Granularity]`, `[analytics.ts:HeatmapMetric]`,
  `[analytics.ts:TopSessionsMetric]`, `[analytics.ts:AutomatedScope]` —
  analytics parameter union aliases
- `[core.ts:Session]` — interface extending `ServiceSessionDetail` with
  `is_teammate?: boolean` and `is_index_only?: boolean`
- `[recall.ts:RecallEvidence]`, `[recall.ts:RecallEntry]`,
  `[recall.ts:RecallEntriesResponse]`, `[recall.ts:RecallReviewAction]`,
  `[recall.ts:RecallExtractGeneration]`, `[recall.ts:RecallExtractionStatus]`,
  `[recall.ts:RecallExtractProgress]`,
  `[recall.ts:RecallExtractProgressState]`,
  `[recall.ts:RecallExtractProgressResponse]`,
  `[recall.ts:RecallExtractProgressStats]` — recall domain schema aliases
- `[usage.ts:UsagePairwiseDimension]` — type `"model" | "project"`
- `[insights.ts:InsightType]`, `[insights.ts:CannedInsightKind]`,
  `[insights.ts:AGENT_NAMES]`, `[insights.ts:AgentName]`,
  `[insights.ts:TOOL_EFFECTIVENESS_SCHEMA_VERSION]`
  (`"tool_effectiveness.v1"`), `[insights.ts:ToolEffectivenessAssessment]`,
  `[insights.ts:ToolEffectivenessCallRef]`,
  `[insights.ts:ToolEffectivenessConclusion]`,
  `[insights.ts:ToolEffectivenessOmission]`,
  `[insights.ts:ToolEffectivenessCitedCall]`,
  `[insights.ts:ToolEffectivenessReport]`,
  `[insights.ts:parseToolEffectivenessReport]`

## Invariants

- `[insights.ts:parseToolEffectivenessReport]`: Returns `null` unless
  `item.type === "tool_effectiveness"`,
  `item.schema_version === TOOL_EFFECTIVENESS_SCHEMA_VERSION`, and
  `item.structured_json` parses as a non-null object containing non-empty
  string `session_id`, integer `call_count`, validated `conclusions`
  (`assessment` in `{"helped","did_not_help","unknown"}`, string `text`,
  integer `ordinals`, valid `ToolEffectivenessCallRef` `calls`), validated
  `omissions` (`reason` in `{"budget","unretained","no_result","previews"}`,
  integer `count`, optional integer `kept_bytes`/`kept_chars`), and optional
  string `transcript_revision`/`termination_status`.
- `[insights.ts:parseToolEffectivenessReport]`: If `cited_calls` is present but
  fails `ToolEffectivenessCitedCall` validation (`outcome` in
  `{"errored","empty","content","unknown"}`, integer numeric fields),
  `cited_calls` is discarded rather than rejecting the report.

## Side Effects

- None (external/DOM/storage/network side effects are absent;
  `[insights.ts:parseToolEffectivenessReport]` mutates only its locally parsed
  `raw` object via `delete raw.cited_calls` when `cited_calls` is invalid).

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
