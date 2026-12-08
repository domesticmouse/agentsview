# friction

## Overview
Provides the Friction analysis page (`FrictionPage`), digest sections (`FrictionSummaryStrip`, `FrictionHeadline`, `FrictionReviewSummaryPanel`, `FrictionSignalSection`, `FrictionFinding`, `FrictionSessionRef`, `FrictionIssueControl`, `FrictionMarkdownPanel`), per-session findings panel (`SessionFrictionFindings`), and pure view-model/constant modules (`frictionView`, `frictionReviewSummary`, `sessionFindings`).

## Interface
- `FrictionPage` (`[FrictionPage.svelte:refresh]`): top-level Friction page taking no `$props()`, coordinating `friction`, `router`, `sync`, and `settings` stores `[FrictionPage.svelte:turnOn]`.
- `FrictionSummaryStrip` (`[FrictionSummaryStrip.svelte:Props]`): `$props()` `{ sections: SignalSection[] }`.
- `FrictionHeadline` (`[FrictionHeadline.svelte:Props]`): `$props()` `{ date: string; p0Alerts: FrictionP0Alert[] | null | undefined; signals: FrictionSignal[]; patterns: FrictionPatternItem[]; sessions: FrictionSessions | null | undefined; canFile?: boolean = false; autoFile?: boolean = false }`.
- `FrictionReviewSummaryPanel` (`[FrictionReviewSummaryPanel.svelte:$props]`): `$props()` `{ date: string; revision: number }`.
- `FrictionSignalSection` (`[FrictionSignalSection.svelte:Props]`): `$props()` `{ section: SignalSection; sessions: FrictionSessions | null | undefined; issues?: Record<string, FrictionIssueItem> = {}; diagnostics?: FrictionDiagnosticGroup[] = [] }`.
- `FrictionFinding` (`[FrictionFinding.svelte:Props]`): `$props()` `{ finding: Finding; subjectId?: string = ""; count?: number = 1; showCount?: boolean = true }`.
- `FrictionSessionRef` (`[FrictionSessionRef.svelte:Props]`): `$props()` `{ subjectId: string; sessions: FrictionSessions | null | undefined; diagnostic?: boolean = false; ordinal?: number | null = null; dims?: string[] = [] }`.
- `FrictionIssueControl` (`[FrictionIssueControl.svelte:Props]`): `$props()` `{ fingerprint: string; kind: string; issue?: FrictionIssueItem | null = null; filing?: FrictionFilingItem | null = null; canFile: boolean; autoFile?: boolean = false }`.
- `FrictionMarkdownPanel` (`[FrictionMarkdownPanel.svelte:Props]`): `$props()` `{ date: string }`.
- `SessionFrictionFindings` (`[SessionFrictionFindings.svelte:Props]`): `$props()` `{ sessionId: string }`.
- `frictionReviewSummary` (`[frictionReviewSummary.ts:pickFrictionReviewInsight]`): exports `FRICTION_REVIEW_KIND`, `pickFrictionReviewInsight(list, date, revision)`, `frictionReviewRequest(date, agent, forceRefresh)` `[frictionReviewSummary.ts:frictionReviewRequest]`.
- `frictionView` (`[frictionView.ts:FRICTION_KINDS]`): exports `FRICTION_KINDS`, `FrictionKind`, `fileableKind`, `isDiagnosticSubject`, `SignalSection`, `groupSignals`, `InterruptionRow`, `interruptionRows`, `sessionLinkParams`, `signalDims`, `FrictionSessions`, `sessionLabel`, `TextSegment`, `codeSegments`, `withoutSubjectPrefix`, `HeadlinePattern`, `headlinePatterns`, `sortedP0` `[frictionView.ts:groupSignals]`, `[frictionView.ts:headlinePatterns]`, `[frictionView.ts:sortedP0]`.
- `sessionFindings` (`[sessionFindings.ts:SESSION_FINDINGS_LIMIT]`): exports `SESSION_FINDINGS_LIMIT = 500` and `SESSION_FINDINGS_REFRESH_MS = 60_000` `[sessionFindings.ts:SESSION_FINDINGS_REFRESH_MS]`.

## Invariants
- `FrictionPage` syncs `routeDate` and `friction.selectedDate` in two `$effect`s gated by `settled = friction.listLoads > listLoadsAtMount`, runs `friction.checkKata()` at most once per mount when `buildAllowed` becomes true, and resets `settings.frictionEnableServer = null` on save failure `[FrictionPage.svelte:turnOn]`, `[FrictionPage.svelte:settled]`.
- `FrictionReviewSummaryPanel` checks `fetchVersion`, `listRead.isCurrent`, `genVersion`, and `pickFrictionReviewInsight(..., date, revision)` so summaries match the displayed digest revision; `loadFailed` retries reads without triggering paid generation `[FrictionReviewSummaryPanel.svelte:start]`, `[frictionReviewSummary.ts:pickFrictionReviewInsight]`.
- `SessionFrictionFindings` fetches with `limit: SESSION_FINDINGS_LIMIT` using `LatestRead`, keeps existing findings visible during background interval refreshes, and skips polling when `document.visibilityState !== "visible"` `[SessionFrictionFindings.svelte:load]`.
- `FrictionSignalSection` collapses `"interruption"` rows per `subject_id` via `interruptionRows`, renders `"diagnostic"` via grouped `diagnostics`, and suppresses `FrictionFinding` when `finding.kind === "interruption"` in `SessionFrictionFindings` `[FrictionSignalSection.svelte:rows]`, `[SessionFrictionFindings.svelte:load]`.
- `FrictionIssueControl` clears `linking` and `ref` after `linkIssue` only when `!friction.issueErrors[fingerprint]` and renders the File button only when `fileableKind(kind)` is true `[FrictionIssueControl.svelte:link]`.
- `FrictionSessionRef` intercepts only unmodified primary left clicks (`open`) and jumps to `ordinal` when non-null `[FrictionSessionRef.svelte:open]`.
- `frictionView` groups signals in `FRICTION_KINDS` order (omitting empty `"diagnostic"`), drops unmatched backtick splits in `codeSegments`, truncates fallback `first_message` labels at `SESSION_LABEL_CHARS = 90`, and sorts `headlinePatterns` and `sortedP0` deterministically via `byteCompare` `[frictionView.ts:sessionLabel]`, `[frictionView.ts:codeSegments]`.

## Side Effects
- `FrictionPage` calls `friction.*`, `settings.save({ friction_enabled: true })`, `settings.restartDaemon`, `router.replaceParams`, reads `getServerUrl()`, registers `SERVER_URL_CHANGE_EVENT` and `"storage"` listeners on `window`, and attaches `overlayScrollbars` `[FrictionPage.svelte:turnOn]`, `[FrictionPage.svelte:selectDate]`.
- `FrictionReviewSummaryPanel` calls `InsightsService.getApiV1Insights` and `generateInsight` and mutates `insights.agent` via `insights.setAgent` `[FrictionReviewSummaryPanel.svelte:start]`; `SessionFrictionFindings` calls `FrictionService.getApiV1FrictionFindings`, calls `ui.scrollToOrdinal`, and runs a `60_000ms` `setInterval` `[SessionFrictionFindings.svelte:load]`.
- `FrictionIssueControl` calls `friction.linkIssue`, `friction.unlinkIssue`, and `friction.fileIssue` `[FrictionIssueControl.svelte:link]`.
- `FrictionMarkdownPanel` calls `friction.loadMarkdown`, `downloadFrictionDigestMarkdown`, `copyToClipboard` with a `1500ms` timer, and attaches `overlayScrollbars` `[FrictionMarkdownPanel.svelte:handleCopy]`, `[FrictionMarkdownPanel.svelte:handleDownload]`.
- `FrictionSessionRef` navigates via `router.navigateToSession` and calls `ui.scrollToOrdinal` `[FrictionSessionRef.svelte:open]`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
