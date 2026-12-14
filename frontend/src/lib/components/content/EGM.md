# content

## Overview

Provides the session transcript and vitals UI components (`MessageList`,
`MessageContent`, `ToolBlock`, `ParallelGroup`, `ToolCallGroup`,
`SessionVitals`, `CallRow`, `CallGroup`, `SubagentCalls`, `SubagentInline`,
`ActivityLane`, `RecallPanel`, `SignalPanel`, `ToolSequencesPanel`,
`ToolCallRow`, `ToolOutcomeDot`, `ToolResultImages`, `CodeBlock`,
`MermaidBlock`, `SkillBlock`, `ThinkingBlock`, `XmlFoldBlock`,
`CompactBoundaryDivider`, `EmptyMessagesRow`, `EmptyArchivePanel`,
`MessageLinkButton`, `DocbankMatches`, `DocbankStatus`), in-session find UI
(`SessionFindView`, `SessionFindBar`, `FindResultsList`, `FindOverviewRail`,
`SearchMatchCount`), and scroll utilities (`message-scroll`, `staged-scroll`).

## Interface

- `MessageList` (`[MessageList.svelte:scrollToOrdinal]`): exports
  `scrollToOrdinal(ordinal, call?)`, `scrollToLatest()`, `getDisplayItems()`,
  `getNormalDisplayItems()` `[MessageList.svelte:scrollToLatest]`,
  `[MessageList.svelte:getDisplayItems]`,
  `[MessageList.svelte:getNormalDisplayItems]`.
- `MessageContent` (`[MessageContent.svelte:Props]`): `$props()`
  `{ message: Message; skillMessage?: Message; session?: Session | null; isSubagentContext?: boolean = false; searchOrdinal?: number; compact?: boolean = false; allowMutations?: boolean = true; revealed?: boolean = false }`.
- `ToolBlock` (`[ToolBlock.svelte:Props]`): `$props()`
  `{ sessionId?: string = ""; ordinal?: number = 0; content: string; label?: string; toolCall?: ToolCall; searchScope?: ToolSearchScope; durationLabel?: string; isSlow?: boolean = false; isRunning?: boolean = false; inGroup?: boolean = false; headerActions?: Snippet }`.
- `ParallelGroup` (`[ParallelGroup.svelte:Props]`): `$props()`
  `{ sessionId?: string; ordinal?: number; toolCalls: ToolCall[]; callTimingByID?: Map<string, CallTiming>; isRunning?: boolean = false; searchOrdinal?: number; headerActions?: Snippet }`.
- `ToolCallGroup` (`[ToolCallGroup.svelte:Props]`): `$props()`
  `{ messages: Message[]; timestamp: string; searchable?: boolean = false; sortNewestFirst?: boolean = false; divider?: { ordinal: number; label: string }; shownCalls?: number ($bindable(TOOL_GROUP_PAGE_CALLS)); revealLatest?: boolean = false }`.
- `SessionVitals` (`[SessionVitals.svelte:Props]`): `$props()`
  `{ sessionId: string; session: Session | undefined; onFilterLabel?: (label: string) => void }`.
- `CallRow` (`[CallRow.svelte:Props]`): `$props()`
  `{ call: CallTiming; barWidthPct: number; isSlow?: boolean = false; isLive?: boolean = false; liveDurationMs?: number; isSubagentExpanded?: boolean = false; expandable?: boolean = true; dimmed?: boolean = false; showTiming?: boolean = true; onClick?: () => void; onChevronClick?: () => void }`.
- `CallGroup` (`[CallGroup.svelte:Props]`): `$props()`
  `{ calls: CallTiming[]; barScalePct: (call: CallTiming) => number; onCallClick: (call: CallTiming) => void; onSubagentExpand: (call: CallTiming) => void; expandedSubagentIds: Set<string>; isLive?: boolean = false; liveDurationMs?: number; isSlow?: (call: CallTiming) => boolean; expandable?: boolean = true; dimmed?: boolean = false; showTiming?: boolean = true }`.
- `SubagentCalls` (`[SubagentCalls.svelte:Props]`): `$props()`
  `{ timing: SessionTiming; barScalePct: (call: CallTiming) => number; categoryFilter?: string | null = null }`.
- `SubagentInline` (`[SubagentInline.svelte:Props]`): `$props()`
  `{ sessionId: string }`.
- `ActivityLane` (`[ActivityLane.svelte:Props]`): `$props()`
  `{ sessionId: string }`.
- `RecallPanel` (`[RecallPanel.svelte:Props]`): `$props()`
  `{ sessionId: string }`.
- `SignalPanel` (`[SignalPanel.svelte:Props]`): `$props()`
  `{ session: Session; headerActions?: Snippet }`.
- `ToolSequencesPanel` (`[ToolSequencesPanel.svelte:Props]`): `$props()`
  `{ data: SessionToolSequencesResponse | null; sessionId: string; loading: boolean; failed: boolean; unavailable?: boolean = false; errorTelemetryKind: ErrorKind; onretry?: () => void; embedded?: boolean = false; timing?: DbSessionTiming | null = null }`.
- `ToolCallRow` (`[ToolCallRow.svelte:Props]`): `$props()`
  `{ sessionId: string; ordinal: number; callIndex?: number; tool: string; input: string; inputTitle?: string; outcome?: ToolOutcome; message?: boolean = false; tag?: { label: string; title?: string } | null = null; resultBytes?: number | null; cut?: string; durationMs?: number | null; highlighted?: boolean = false; call?: ScrollCall; expanded?: boolean = false; detailId?: string; ontoggle?: () => void; children?: Snippet }`.
- `ToolOutcomeDot` (`[ToolOutcomeDot.svelte]`): `$props()`
  `{ outcome: ToolOutcome }`; `ToolResultImages`
  (`[ToolResultImages.svelte:Props]`): `$props()`
  `{ sources: string[]; alt: string }`.
- `CodeBlock` (`[CodeBlock.svelte:Props]`): `$props()`
  `{ content: string; language?: string; searchKey?: string }`; `MermaidBlock`
  (`[MermaidBlock.svelte:Props]`): `$props()`
  `{ content: string; mermaidOptions?: MarkdownMermaidOptions }`.
- `SkillBlock` (`[SkillBlock.svelte:Props]`): `$props()`
  `{ content: string; name?: string; searchKey?: string }`; `ThinkingBlock`
  (`[ThinkingBlock.svelte:Props]`): `$props()`
  `{ content: string; searchKey?: string }`; `XmlFoldBlock`
  (`[XmlFoldBlock.svelte:Props]`): `$props()`
  `{ tag: string; content: string }` (rendered by `MessageContent.svelte` for
  `"xml-fold"` segment runs `[MessageContent.svelte:foldRuns]`).
- `CompactBoundaryDivider` (`[CompactBoundaryDivider.svelte:Props]`): `$props()`
  `{ message: Message }`; `EmptyMessagesRow`
  (`[EmptyMessagesRow.svelte:Props]`): `$props()`
  `{ messages: Message[]; open: boolean; onToggle: (open: boolean) => void }`.
- `EmptyArchivePanel` (`[EmptyArchivePanel.svelte:AGENT_SETUP_PROMPT]`): exports
  `AGENT_SETUP_PROMPT`; `MessageLinkButton` (`[MessageLinkButton.svelte]`):
  `$props()` `{ sessionId: string; ordinal: number }`.
- `DocbankMatches` (`[DocbankMatches.svelte]`): `$props()`
  `{ sessionId?: string = ""; ordinal?: number = 0; toolUseId?: string | null = null; eventIndex?: number | null = null; callIndex?: number = 0 }`;
  `DocbankStatus` (`[DocbankStatus.svelte]`): no `$props()`.
- `SessionFindView` (`[SessionFindView.svelte:Props]`): `$props()`
  `{ children: Snippet; items: DisplayItem[]; totalSize: number; newestFirst: boolean; rowOffset: (index: number) => number; viewport?: HTMLDivElement ($bindable) }`;
  `SessionFindBar` (`[SessionFindBar.svelte]`) and `FindResultsList`
  (`[FindResultsList.svelte]`): no `$props()`.
- `FindOverviewRail` (`[FindOverviewRail.svelte:Props]`): `$props()`
  `{ items: DisplayItem[]; totalSize: number; newestFirst: boolean; rowOffset: (index: number) => number }`;
  `SearchMatchCount` (`[SearchMatchCount.svelte]`): `$props()`
  `{ searchKey?: string; count?: number }`.
- `message-scroll` (`[message-scroll.ts:getLatestDisplayIndex]`): exports
  `ScrollMetrics`, `ScrollAlign`,
  `getLatestDisplayIndex(displayCount, newestFirst)`,
  `isAtLatestEdge(metrics, newestFirst)` `[message-scroll.ts:isAtLatestEdge]`.
- `staged-scroll` (`[staged-scroll.ts:settleVirtualScroll]`): exports
  `StagedScrollOptions`, `settleVirtualScroll(options)`.

## Invariants

- `MessageList` enforces single-owner scroll arbitration via `lastScrollRequest`
  and `requestIsCurrent`, cancels scroll ownership and disables
  `ui.followLatest` on manual scroll intent, validates `targetHolds()` against
  `loadedRevision`, `tool_use_id`, and `toolCallFingerprint` during ordinal
  jumps, and triggers `messages.loadOlder()` within 30 rows of the oldest edge
  `[MessageList.svelte:requestIsCurrent]`,
  `[MessageList.svelte:scrollToOrdinalInternal]`.
- `MessageList` keeps `overflow-anchor: none` on `.message-list-scroll` and
  `.virtual-row`, requires both boundary and latest ordinals before marking
  sessions read in newest-first mode (counting visible `.group-more` footers
  in `visibleToolGroupOrdinals` for hidden tool-group member ordinals), and
  clears `openEmptyOrdinals` and `toolGroupShownCalls` on `messages.sessionId`
  changes `[MessageList.svelte:recordVisibleProgress]`,
  `[MessageList.svelte:visibleToolGroupOrdinals]`,
  `[MessageList.svelte:toolGroupShownCalls]`,
  `[MessageList.svelte:readProgressDivider]`.
- `ToolCallGroup` paginates calls with `TOOL_GROUP_PAGE_CALLS`, reveals all
  hidden calls when `inSessionSearch.isActive` or down to
  `ui.selectedOrdinal`, auto-expands `shownCalls` to `totalCalls` when
  `revealLatest` is true, and resets `shownCalls = TOOL_GROUP_PAGE_CALLS` in
  `showFewer()` while calling `ui.setFollowLatest(false)` (if `revealLatest`)
  and clearing `ui.selectedOrdinal` if the selected call lies past the first
  page `[ToolCallGroup.svelte:visibleMessages]`,
  `[ToolCallGroup.svelte:showFewer]`.
- `staged-scroll` aborts when `!options.isCurrent()`, caps pre-layout waits at
  `waitFrames < 5`, and retries `scrollToIndex` up to `scrollRetries` (`15`)
  across double-RAF ticks `[staged-scroll.ts:settleVirtualScroll]`.
- `SessionFindBar` forces `aria-live="off"` on all `.kit-find-bar [aria-live]`
  descendants via `MutationObserver` (`ownAnnouncements`) so only
  `.search-announcement` speaks `[SessionFindBar.svelte:ownAnnouncements]`;
  `FindResultsList` syncs `activeIndex` to `inSessionSearch.resolvedCurrent`
  inside `untrack` `[FindResultsList.svelte:groups]`.
- `ToolBlock` preserves raw indices in `resultEvents` before filtering empty
  non-errored `tool_execution` rows so `historyKeys` align with search keys,
  truncates inputs at `CONTENT_PREVIEW_LINES = 20`, ignores header clicks when
  text is selected, and switches output to raw text when `sourceTextForSearch`
  is active `[ToolBlock.svelte:resultEvents]`,
  `[ToolBlock.svelte:displayContent]`.
- `SessionVitals` resets `categoryFilter = null` via `$effect.pre` and cancels
  all `LatestRead` subagent timing requests when `sessionId` changes or on
  destroy, while `ToolSequencesPanel` rejects timing durations whenever
  `(timed.tool_use_id ?? "") !== (call.tool_use_id ?? "")`
  `[SessionVitals.svelte:toggleSubagent]`,
  `[ToolSequencesPanel.svelte:durationOf]`.
- `SubagentInline` and `RecallPanel` guard async reads with `LatestRead` (while
  `DocbankMatches` derives `occurrences` synchronously from
  `fileReferences.forMessage`/`forTool`), and `ToolResultImages` clears
  `ui.activeModal = "toolImage"` on close or unmount
  `[SubagentInline.svelte:toggleExpand]`, `[RecallPanel.svelte:load]`,
  `[DocbankMatches.svelte:occurrences]`,
  `[ToolResultImages.svelte:onDestroy]`.
- `EmptyArchivePanel` renders onboarding only when `canImport`
  (`sync.serverVersion !== null && !sync.readOnly && !sync.archiveOnly`) and
  hides `AGENT_SETUP_PROMPT` on remote hosts (`isRemoteServer`)
  `[EmptyArchivePanel.svelte:canImport]`,
  `[EmptyArchivePanel.svelte:isRemoteServer]`.

## Side Effects

- `MessageList` calls `fileReferences.track`/`reset`,
  `messages.loadOlder`/`ensureOrdinalLoaded`/`retryLoad`,
  `sessions.retryActiveSession`, `readProgress.baseline`/`markRead`, mutates
  `sessionActivity.firstVisibleTimestamp` and
  `ui.followLatest`/`selectedOrdinal`, updates `containerRef.scrollTop`,
  attaches `overlayScrollbars` and manual scroll/key listeners, and runs
  RAF/100ms settle/5s jump timers
  `[MessageList.svelte:startFollowLatestSettle]`,
  `[MessageList.svelte:handleScroll]`.
- `SessionVitals`, `SubagentInline`, `RecallPanel`, and `ActivityLane` issue
  session timing/messages/recall/activity API fetches (`fetchSessionTiming`,
  `SessionsService`, `RecallService`, `sessionActivity.load`) and invoke
  `ui.scrollToOrdinal` or `router.navigateToSession`
  `[SessionVitals.svelte:toggleSubagent]`,
  `[SubagentInline.svelte:openAsSession]`,
  `[RecallPanel.svelte:jumpToEvidence]`,
  `[ActivityLane.svelte:handleBarClick]`.
- `MessageContent`, `ToolBlock`, `ToolCallGroup`, `CodeBlock`,
  `MessageLinkButton`, and `EmptyArchivePanel` write to the clipboard via
  `copyToClipboard` with 1500-2000ms feedback timers (`MessageLinkButton` uses
  a `1500ms` timer `[MessageLinkButton.svelte:copyLink]`); `MessageContent`
  also calls `pins.togglePin` and
  `SessionsService.postApiV1SessionsByIdResume`, and `ToolCallGroup.showFewer`
  mutates `ui.setFollowLatest(false)` and `ui.selectedOrdinal`
  `[MessageContent.svelte:handleForkFromHere]`, `[CodeBlock.svelte:handleCopy]`,
  `[ToolCallGroup.svelte:showFewer]`.
- `ToolResultImages` portals its modal wrapper onto `document.body`
  `[ToolResultImages.svelte:attachToBody]` and mutates `ui.activeModal`;
  `SessionFindBar` mutates focus/selection and observes DOM mutations;
  `FindOverviewRail` observes `ResizeObserver` and mutates `inSessionSearch`
  position `[SessionFindBar.svelte:ownAnnouncements]`,
  `[FindOverviewRail.svelte:selectAt]`.
- `EmptyArchivePanel` navigates via `router.navigate`, triggers
  `sync.triggerSync`, and opens import flows via `ui.openImport`
  `[EmptyArchivePanel.svelte:syncNow]`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
