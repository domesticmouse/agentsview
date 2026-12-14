# Frontend Utilities (`frontend/src/lib/utils`)

## Overview

Shared pure and browser-side utility modules supporting agent metadata, CLI
resume command construction, markdown/content parsing, sanitized snippet
highlighting, Shiki syntax highlighting (with Web Worker fallback), tool
parameter/summary/image formatting, focused transcript filtering, analytics CSV
export, chart/color styling, keyboard shortcuts, telemetry/visibility health
checks, and async coordination (`LatestRead`, `LiveQuery`, `LRUCache`).

## Interface

- Content, Markdown & Highlighting: `[markdown.ts:assetImageSource]`,
  `[markdown.ts:loadAssetImages]`, `[markdown.ts:MarkdownRenderOptions]`,
  `[markdown.ts:renderMarkdown]`, `[file-links.ts:replaceFileLinks]`,
  `[content-parser.ts:SegmentType]` (includes `"xml-fold"`),
  `[content-parser.ts:ContentSegment]`,
  `[content-parser.ts:parseSkillInvocation]`,
  `[content-parser.ts:clearContentCaches]`, `[content-parser.ts:isToolOnly]`,
  `[content-parser.ts:parseContent]`,
  `[content-parser.ts:parseMessageContent]`,
  `[content-parser.ts:enrichSegments]`,
  `[content-parser.ts:hasVisibleSegments]`, `[messages.ts:HOOK_SUBTYPES]`,
  `[messages.ts:SKILL_INVOCATION_SUBTYPE]`, `[messages.ts:delegationSubtype]`,
  `[messages.ts:isSkillInvocationMessage]`,
  `[messages.ts:systemBoundarySubtype]`, `[messages.ts:isHookSuccessMessage]`,
  `[messages.ts:isSystemMessage]`, `[messages.ts:MessagePreview]`,
  `[messages.ts:previewMessage]`, `[messages.ts:isPromptMessage]`,
  `[messages.ts:normalizeMessagePreview]`,
  `[copy-message.ts:formatMessageForCopy]`,
  `[syntax-highlight.ts:HIGHLIGHT_MAX_BYTES]` (`50_000`),
  `[syntax-highlight.ts:HIGHLIGHT_MAX_LINES]` (`800`),
  `[syntax-highlight.ts:HighlightOptions]`,
  `[syntax-highlight.ts:highlightInline]`,
  `[syntax-highlight.ts:highlightToHtml]`, `[syntax-highlight.worker.ts]`
  (Worker message handler, no exports),
  `[highlight-fences.ts:HighlightCodeFencesParams]`,
  `[highlight-fences.ts:highlightCodeFences]`
- Transcript, Display & Tool Formatting: `[display-items.ts:MessageItem]`,
  `[display-items.ts:ToolGroupItem]`, `[display-items.ts:EmptyGroupItem]`,
  `[display-items.ts:DisplayItem]`, `[display-items.ts:primaryOrdinal]`,
  `[display-items.ts:BuildDisplayItemsOptions]`,
  `[display-items.ts:isEmptyMessage]`, `[display-items.ts:buildDisplayItems]`,
  `[display-items.ts:findUserPromptOrdinal]`,
  `[transcript-mode.ts:filterDisplayItemsByTranscriptMode]`,
  `[transcript-mode.ts:shouldAutoSwitchTranscriptModeToNormal]`,
  `[message-layout.ts:resolveMessageLayout]`,
  `[toolGroupVisibility.ts:TOOL_GROUP_PAGE_CALLS]` (`8`),
  `[toolGroupVisibility.ts:messageToolCount]`,
  `[toolGroupVisibility.ts:visibleToolGroupMessages]`,
  `[toolGroupVisibility.ts:savedShownCalls]`, `[tool-params.ts:MetaTag]`,
  `[tool-params.ts:isAbsolutePath]`, `[tool-params.ts:pathDisplayValue]`,
  `[tool-params.ts:truncate]`, `[tool-params.ts:bashCommandText]`,
  `[tool-params.ts:extractToolParamMeta]`,
  `[tool-params.ts:generateFallbackContent]`, `[tool-params.ts:toolCopyText]`,
  `[tool-summary.ts:summarizeToolCallPath]`,
  `[tool-summary.ts:summarizeToolCall]`,
  `[tool-summary.ts:summarizeToolInputPreview]`,
  `[toolDisplay.ts:displayToolName]`, `[toolDisplay.ts:displayToolResult]`,
  `[toolDisplay.ts:displayFormattedToolResult]`,
  `[toolDisplay.ts:displayToolResultPreview]`,
  `[toolDisplay.ts:toolResultImageSources]`,
  `[tool-call-fingerprint.ts:toolCallFingerprint]`,
  `[tool-outcomes.ts:ToolOutcome]`, `[tool-outcomes.ts:TOOL_OUTCOMES]`,
  `[tool-outcomes.ts:OUTCOME_TONES]`, `[tool-outcomes.ts:outcomeLabel]`,
  `[test-messages.ts:msg]`
- Agents, Sessions, Models, Resume & PR/Plan Formatting:
  `[agent-glyph.ts:agentGlyph]`, `[agents.ts:AgentMeta]`,
  `[agents.ts:KNOWN_AGENTS]`, `[agents.ts:agentColor]`,
  `[agents.ts:agentInk]`, `[agents.ts:agentForeground]`,
  `[agents.ts:agentLabel]`, `[agents.ts:entrypointBadge]`,
  `[claude.ts:claudeCodeLink]`, `[codex.ts:codexDesktopLink]`,
  `[codexCloudStatus.ts:CodexCloudStatusLine]`,
  `[codexCloudStatus.ts:codexCloudStatusLine]`, `[resume.ts:codexThreadId]`,
  `[resume.ts:ClaudeResumeFlags]`, `[resume.ts:ResumeCommandResponse]`,
  `[resume.ts:stripIdPrefix]`, `[resume.ts:supportsResume]`,
  `[resume.ts:canResumeSession]`, `[resume.ts:buildResumeCommand]`,
  `[resume.ts:formatResumeResponseCommand]`, `[model.ts:groupModelName]`,
  `[model.ts:computeMainModel]`, `[model.ts:ModelEffort]`,
  `[model.ts:computeMainModelInfo]`, `[model.ts:formatModelEffort]`,
  `[model-groups.ts:groupedModelCsv]`, `[model-groups.ts:toggleGroupedModel]`,
  `[model-groups.ts:modelPickerItems]`,
  `[model-groups.ts:excludedModelGroups]`, `[planUsage.ts:formatPlanNumber]`,
  `[planUsage.ts:formatPlanCredits]`, `[planUsage.ts:PlanUsageGroupRow]`,
  `[planUsage.ts:PlanUsageDisplay]`, `[planUsage.ts:describePlanUsage]`,
  `[planUsage.ts:describeCaptureCoverage]`, `[prLinks.ts:safeExternalHref]`,
  `[prLinks.ts:prLinkLabel]`, `[prLinks.ts:DisplayPRLink]`,
  `[prLinks.ts:displayPRLinks]`, `[go-to-session.ts:SessionId]`,
  `[go-to-session.ts:SessionIdResolution]`, `[go-to-session.ts:UUID_PATTERN]`,
  `[go-to-session.ts:resolveSessionId]`,
  `[go-to-session.ts:sessionLookupPartial]`,
  `[go-to-session.ts:isRawLookupInput]`, `[go-to-session.ts:resolveRawLookup]`,
  `[session-ancestry.ts:sessionAncestryMatcher]`,
  `[session-ancestry.ts:sessionAncestryMatches]`,
  `[sessionDisplayId.ts:sessionDisplayId]`,
  `[sessionStatus.ts:sessionStatusLabel]`, `[session-title.ts:TitleRun]`,
  `[session-title.ts:isCutPreview]`, `[session-title.ts:titleRunsText]`,
  `[session-title.ts:parseSessionTitle]`, `[shortId.ts:shortenId]`,
  `[machines.ts:sessionMachineDisplay]`,
  `[categoryAttribution.ts:CallAttributionInput]`,
  `[categoryAttribution.ts:TurnAttributionInput]`,
  `[categoryAttribution.ts:TurnAttribution]`,
  `[categoryAttribution.ts:attributeTurn]`, `[grade.ts:GradeStyle]`,
  `[grade.ts:getGradeStyle]`, `[grade.ts:getGradeLabel]`,
  `[grade.ts:getOutcomeColor]`, `[grade.ts:getOutcomeLabel]`,
  `[grade.ts:getPenaltyLabel]`, `[grade.ts:getBasisLabel]`,
  `[grade.ts:scoreToGrade]`, `[timing.ts:turnHasCategory]`,
  `[timing.ts:callsHaveTiming]`
- Dates, Formatting, Colors & Export: `[dates.ts:localDateStr]`,
  `[dates.ts:daysAgo]`, `[dates.ts:today]`, `[dates.ts:rollingRange]`,
  `[dates.ts:parseLocalDate]`, `[dates.ts:addDays]`,
  `[dates.ts:startOfIsoWeek]`, `[dates.ts:startOfMonth]`,
  `[dates.ts:endOfMonth]`, `[duration.ts:formatDuration]`,
  `[format.ts:formatCost]`, `[format.ts:formatNumber]`,
  `[format.ts:truncate]`, `[format.ts:formatCount]`,
  `[format.ts:formatFullCount]`, `[format.ts:formatRelativeTime]`,
  `[format.ts:formatTimestamp]`, `[format.ts:formatAgentName]`,
  `[format.ts:formatTokenUsage]`, `[format.ts:_resetNonceCounter]`,
  `[format.ts:HighlightSegment]`, `[format.ts:highlightTerms]`,
  `[format.ts:sanitizeSnippet]`, `[documentTitle.ts:documentTitle]`,
  `[failure.ts:failureMessage]`, `[is-record.ts:isRecord]`,
  `[lists.ts:toggleListValue]`, `[settings.ts:oneOf]`,
  `[settings.ts:flagCodec]`, `[activityToken.ts:ActivityKind]`,
  `[activityToken.ts:activityToken]`, `[categoryToken.ts:categoryToken]`,
  `[calmSeriesColor.ts:CALM_CHROMA_SCALE]`,
  `[calmSeriesColor.ts:calmSeriesColor]`,
  `[calmSeriesColor.ts:resolveRootColor]`, `[chartPalette.ts:ChartPalette]`,
  `[chartPalette.ts:DEFAULT_CHART_PALETTE]`, `[chartPalette.ts:isChartPalette]`,
  `[chartPalette.ts:chartSeriesStyleMap]`,
  `[chartPalette.ts:chartSeriesColorMap]`,
  `[chartPalette.ts:orderedChartSeriesStyleMap]`,
  `[chartPalette.ts:orderedChartSeriesColorMap]`,
  `[messageColors.ts:MessageRole]`, `[messageColors.ts:MESSAGE_ROLES]`,
  `[messageColors.ts:MessageColors]`, `[messageColors.ts:MessageColorPreset]`,
  `[messageColors.ts:COLORBLIND_COLORS]`, `[messageColors.ts:ContrastMode]`,
  `[messageColors.ts:CONTRAST_MODES]`, `[messageColors.ts:defaultRoleColor]`,
  `[messageColors.ts:ColorIssueKind]`, `[messageColors.ts:ColorIssue]`,
  `[messageColors.ts:colorIssues]`, `[messageColors.ts:roleColorProperties]`,
  `[messageColors.ts:roleColorPropertyNames]`,
  `[messageColors.ts:parseStoredColors]`, `[projectColor.ts:PROJECT_PALETTE]`,
  `[projectColor.ts:projectColor]`, `[seriesPaint.ts:seriesPatternId]`,
  `[seriesPaint.ts:seriesPaint]`, `[usageChartStyles.ts:UsageChartStyleMaps]`,
  `[usageChartStyles.ts:UsageChartColorOptions]`,
  `[usageChartStyles.ts:usageChartStyleMaps]`,
  `[usageSavings.ts:SavingsState]`, `[usageSavings.ts:savingsState]`,
  `[csv-export.ts:AnalyticsData]`, `[csv-export.ts:generateAnalyticsCSV]`,
  `[csv-export.ts:exportAnalyticsCSV]`
- Concurrency, Navigation, Keyboard, Clipboard & Telemetry:
  `[cache.ts:LRUCache]`, `[latest-read.ts:LatestRead]` (exposes `pending`
  getter), `[limit.ts:createLimiter]`, `[limit.ts:panelReads]`,
  `[liveQuery.svelte.ts:LiveQuery]`, `[poll.ts:sameValueZero]`,
  `[poll.ts:waitForStableValue]`, `[refresh.ts:DEFAULT_REFRESH_INTERVAL_MS]`
  (`300_000`), `[refresh.ts:refreshScopeKey]`,
  `[refresh.ts:formatRefreshAge]`, `[refresh.ts:refreshAgeWidthSamples]`,
  `[refresh.ts:QueryPhase]`, `[refresh.ts:QuerySegment]`,
  `[refresh.ts:QueryStep]`, `[refresh.ts:querySegmentsFrom]`,
  `[refresh.ts:queryStepFrom]`, `[refresh.ts:formatQueryPhaseLabel]`,
  `[refresh.ts:queryAxisTicks]`, `[refresh.ts:formatQueryTick]`,
  `[refresh.ts:formatQueryStepLabel]`, `[refresh.ts:formatQueryDuration]`,
  `[refresh.ts:queryDurationWidthSamples]`, `[refresh.ts:formatRefreshStatus]`,
  `[refresh.ts:formatRefreshProgress]`,
  `[refresh.ts:refreshStatusWidthSamples]`,
  `[refresh.ts:createRefreshScheduler]`, `[arrow-target.ts:ArrowTarget]`,
  `[arrow-target.ts:ArrowInteractionTarget]`,
  `[arrow-target.ts:registerSessionList]`,
  `[arrow-target.ts:navigateRegisteredSessionList]`,
  `[arrow-target.ts:resolveArrowTarget]`,
  `[arrow-target.ts:getSessionListElement]`,
  `[sidebar-toggle.ts:toggleSidebarWithFocus]`,
  `[keyboard.ts:registerShortcuts]`, `[clipboard.ts:copyToClipboard]`,
  `[health.ts:setupVisibilityHealthCheck]`,
  `[telemetry.ts:setupTelemetryReporting]`, `[telemetry.ts:TelemetryEvent]`,
  `[telemetry.ts:reportTelemetry]`, `[telemetry.ts:ErrorKind]`,
  `[telemetry.ts:SyncFailureReason]`, `[telemetry.ts:reportErrorShown]`,
  `[telemetry.ts:reportSyncFailed]`, `[error-telemetry.ts:errorTelemetry]`,
  `[visit-ended.ts:setupVisitEndedReporting]`

## Invariants

- **Sanitization & URL/CSV safety**: `[markdown.ts:renderMarkdown]`
  (`markdown.ts:995`) trims trailing whitespace, passes HTML through
  `showFileLinksAsText` (`[file-links.ts:replaceFileLinks]`) before
  `DOMPurify.sanitize` when `fileLinksAsText` is true, and sanitizes HTML via
  `DOMPurify.sanitize`; `[markdown.ts:cache]` (`6000`) keys a 4-slot tuple by
  `text`, `renderUnknownXmlBlocksAsPreformatted`, and `fileLinksAsText`;
  `[markdown.ts:assetImageSource]` rewrites only `"asset://"` URLs;
  `[format.ts:sanitizeSnippet]` preserves only `<mark>`/`</mark>` using an
  absent nonce and HTML-escapes other `<`/`>`; `[prLinks.ts:safeExternalHref]`
  allows only `http:` and `https:` URLs; `[csv-export.ts:escapeCSV]` prefixes
  `=`, `+`, `-`, `@`, `\t`, `\r`, `\n` with `"'"` to prevent CSV formula
  injection.
- **Content parsing, caching & transcript mode**: `[cache.ts:LRUCache]` requires
  integer `capacity >= 1`; `[content-parser.ts:parseContent]` accepts
  `foldHarness = false` (enabled by `[content-parser.ts:parseMessageContent]`
  for `role === "user"`, folding T3 Code/Muse envelopes into `"xml-fold"`
  segments), bounds `toolOnlyCache`/`segmentCache` to `500` entries, keys
  `segmentCache` with
  `${hasToolUse ? "t" : "n"}${foldHarness ? "f" : ""}:${messageId}:${contentLength ?? text.length}`,
  ignores markers inside inline code spans, and enforces balanced backtick
  fences; `[messages.ts:isSystemMessage]` and `[messages.ts:previewMessage]`
  strip only well-formed leading `<system-reminder>` blocks;
  `[display-items.ts:buildDisplayItems]` pairs `skill_invocation` only with
  the immediately preceding ordinal of the same session;
  `[transcript-mode.ts:filterDisplayItemsByTranscriptMode]` drops `tool-group`
  and mid-turn system rows in `"focused"` mode while preserving turn
  boundaries; `[toolGroupVisibility.ts:visibleToolGroupMessages]` /
  `[toolGroupVisibility.ts:savedShownCalls]` page tool groups in increments of
  `TOOL_GROUP_PAGE_CALLS` (`8`) without splitting a message's calls.
- **Tool display, params & fingerprinting**: `[tool-params.ts:INTERNAL_PARAMS]`
  excludes `"agent__intent"` and `"_i"`, and `[tool-params.ts:MAX_DIFF_LINES]`
  caps fallback lines at `200`; `[tool-summary.ts:MAX]` caps summaries at
  `100` chars; `[toolDisplay.ts:toolResultImageSources]` extracts `string[]`
  (`[]` on malformed JSON or non-arrays) from base64 inline data URIs
  (`png`/`jpeg`/`webp`/`gif` with length `% 4 === 0`) and `"asset://"`
  `image_ref` on `agentsview_image` blocks (without checking `version`), while
  `[toolDisplay.ts:displayToolResult]`,
  `[toolDisplay.ts:displayFormattedToolResult]`, and
  `[toolDisplay.ts:displayToolResultPreview]` check `version === 1` on
  `agentsview_image` blocks and fall back to raw text on malformed or
  unrecognized arrays; `[tool-call-fingerprint.ts:toolCallFingerprint]` and
  `[documentTitle.ts:documentTitle]` use 32-bit FNV-1a (`0x811c9dc5`,
  `0x01000193`) matching backend `ToolCallRow.Fingerprint` and avoiding raw
  `sessionId` in document titles.
- **Syntax highlighting**: `[syntax-highlight.ts:highlightToHtml]` rejects
  unlisted languages and inputs over `HIGHLIGHT_MAX_BYTES` (`50_000`) or
  `HIGHLIGHT_MAX_LINES` (`800`) with `null`, and falls back permanently to
  `highlightInline` on Worker error;
  `[highlight-fences.ts:highlightCodeFences]` cancels stale per-element
  updates before mutating `innerHTML`.
- **Model, resume & ancestry rules**: `[model-groups.ts]` and `[model.ts]` use
  `Object.hasOwn` for alias lookup; `[model.ts:computeMainModel]` ignores
  `"<synthetic>"`; `[resume.ts:buildResumeCommand]` returns `null` for
  `SERVER_ONLY_RESUME` (`"antigravity-cli"`, `"cursor"`, `"pi"` at
  `resume.ts:40`), unknown agents, or `"_alt-"` IDs, while
  `[resume.ts:canResumeSession]` requires `cwd` and non-`"implicit-"` IDs for
  `"antigravity-cli"`; `[codex.ts:codexDesktopLink]` rejects remote sessions
  (`~`); `[session-ancestry.ts:ancestryMatcher]` breaks cycles with `visited`;
  `[session-title.ts:parseSessionTitle]` / `[session-title.ts:isCutPreview]`
  parse first-prompt previews into plain `TitleRun[]` without HTML and detect
  server-cut 300-rune previews; `[go-to-session.ts:resolveSessionId]` resolves
  exact/UUID suffix matches cleanly to `"resolved"`, `"ambiguous"`, or
  `"unknown"`, while `[go-to-session.ts:isRawLookupInput]` /
  `[go-to-session.ts:resolveRawLookup]` restrict server raw-suffix lookup to
  UUIDs, `://` links, and `thread:` IDs.
- **UI colors, charts, shortcuts & concurrency**:
  `[messageColors.ts:colorIssues]` validates WCAG AA text/non-text contrast
  across all 4 `CONTRAST_MODES`; `[chartPalette.ts:chartSeriesStyleMap]` keeps
  `""` and `"__other__"` muted; `[usageChartStyles.ts:usageChartStyleMaps]`
  (`UsageChartStyleMaps`) produces calmed style maps across `project`,
  `model`, `agent`, and `branch`; `[usageSavings.ts:savingsState]` treats
  `< 5_000` microdollars as `"none"`; `[keyboard.ts:registerShortcuts]`
  respects `ignoreShortcut`, modal/input focus, route/session state, and
  `sync.isDesktop` zoom gating; `[limit.ts:createLimiter]` /
  `[limit.ts:panelReads]` bound concurrency (`max = 3`), prioritize
  `{ front: true }` tasks, and drop aborted queued tasks;
  `[latest-read.ts:LatestRead]` enforces single active `AbortController`;
  `[liveQuery.svelte.ts:LiveQuery]` reads `startedAt`/`steps` inside
  `untrack`; `[health.ts:setupVisibilityHealthCheck]` debounces at `5_000` ms
  with a `3_000` ms timeout and reloads only on non-abort, non-`ApiError`
  errors; `[telemetry.ts:setupTelemetryReporting]` enforces single reporter,
  10,000 ms timeout, and `1_800_000` ms hidden-visit cutoff in
  `[visit-ended.ts:setupVisitEndedReporting]`.

## Side Effects

- **DOM, styling & clipboard**: `[markdown.ts:loadAssetImages]` fetches
  `AssetsService.getApiV1AssetsByFilename`, creates/revokes
  `URL.createObjectURL`, and mutates `<img>` attributes;
  `[file-links.ts:replaceFileLinks]` queries `a[href]`, creates `<code>`
  elements, and mutates DOM nodes via `link.replaceWith`;
  `[highlight-fences.ts:highlightCodeFences]` calls `node.normalize()` and
  sets `codeEl.innerHTML`; `[arrow-target.ts]` mutates module
  `sessionListElement`/`sessionListNavigate` and reads `getComputedStyle`;
  `[calmSeriesColor.ts:resolveRootColor]` reads
  `getComputedStyle(document.documentElement)`;
  `[clipboard.ts:copyToClipboard]` re-exports
  `@kenn-io/kit-ui/utils/clipboard` (writing to `navigator.clipboard`/DOM);
  `[csv-export.ts:downloadCSV]` creates/clicks an `<a>` blob download and
  revokes object URLs on a `100` ms timer, while
  `[csv-export.ts:exportAnalyticsCSV]` reports `"export_run"` telemetry;
  `[sidebar-toggle.ts:toggleSidebarWithFocus]` toggles `ui` store, awaits
  `tick()`, and calls `.focus()`; `[keyboard.ts:registerShortcuts]` attaches
  `document`/`window` listeners, mutates stores, opens exports, calls
  `SessionsService.postApiV1SessionsByIdResume`, copies to clipboard, and
  navigates.
- **Workers, dynamic imports & caches**: `[syntax-highlight.ts]` /
  `[syntax-highlight.worker.ts]` dynamically import Shiki grammars and
  spawn/message/terminate a module `Worker`; `[content-parser.ts]`,
  `[markdown.ts]`, `[session-ancestry.ts]`, `[format.ts:formatFullCount]`
  (`fullCountFormats` `Intl.NumberFormat` cache), and
  `[format.ts:sanitizeSnippet]` mutate module/closure caches and
  `nonceCounter`.
- **Network, timers & telemetry**: `[health.ts:setupVisibilityHealthCheck]`
  listens to `document` `visibilitychange`, polls
  `MetadataService.getApiV1Version`, and calls `window.location.reload()`;
  `[telemetry.ts]` / `[visit-ended.ts]` / `[error-telemetry.ts]` manage
  `localStorage` (`agentsview.telemetry:${route}`), `window`/`document`
  listeners, `setTimeout`, `AbortController`, and POSTs to
  `/api/v1/telemetry/events`; `[poll.ts:waitForStableValue]` and
  `[refresh.ts:createRefreshScheduler]` manage `setTimeout` timers;
  `[limit.ts:panelReads]` (`max = 3`), `[latest-read.ts:LatestRead]`, and
  `[liveQuery.svelte.ts:LiveQuery]` mutate queue/abort/reactive query state.
- **Pure modules (no external side effects)**: `activityToken.ts`,
  `agent-glyph.ts`, `agents.ts`, `categoryAttribution.ts`, `categoryToken.ts`,
  `chartPalette.ts`, `claude.ts`, `codex.ts`, `codexCloudStatus.ts`,
  `copy-message.ts`, `display-items.ts`, `documentTitle.ts`, `duration.ts`,
  `failure.ts`, `go-to-session.ts`, `grade.ts`, `is-record.ts`, `lists.ts`,
  `machines.ts`, `message-layout.ts`, `messageColors.ts`, `messages.ts`,
  `model-groups.ts`, `model.ts`, `prLinks.ts`, `projectColor.ts`,
  `seriesPaint.ts`, `session-title.ts`, `sessionDisplayId.ts`,
  `sessionStatus.ts`, `settings.ts`, `shortId.ts`, `test-messages.ts`,
  `timing.ts`, `tool-call-fingerprint.ts`, `tool-outcomes.ts`,
  `tool-params.ts`, `tool-summary.ts`, `toolDisplay.ts`,
  `toolGroupVisibility.ts`, `transcript-mode.ts`, `usageSavings.ts`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
