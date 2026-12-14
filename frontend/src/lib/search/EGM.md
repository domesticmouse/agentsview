# In-Session Transcript Search (`frontend/src/lib/search`)

## Overview

Client-side in-session transcript search, indexing, highlighting, navigation,
overview geometry, and scroll/disclosure reveal subsystem. Aligns transcript
projection and text extraction (`session-scope.ts`, `block-text.ts`,
`tool-input.ts`, `dom-text.ts`, `session-index.ts`) with DOM range mapping, CSS
Custom Highlight API painting, `<details>` disclosure tracking, IME composition
protection, and nested-container/virtualized reveal (`search-block.svelte.ts`,
`session-block.svelte.ts`, `highlight-registry.ts`, `details-reveal.ts`,
`scroll-geometry.ts`, `reveal.ts`, `navigation.ts`, `results.ts`, `overview.ts`,
`find-input.ts`, `component-state.ts`, `search.css`).

## Interface

- `[block-text.ts:resolveToolInputText]` (re-exported),
  `[block-text.ts:SearchBlockKind]`, `[block-text.ts:SearchBlock]`,
  `[block-text.ts:blockKey]`, `[block-text.ts:collectSearchBlocks]`
- `[component-state.ts:ToolSearchScope]`, `[component-state.ts:toolSearchKey]`,
  `[component-state.ts:searchCollapsed]`
- `[details-reveal.ts:rangeIsDisclosed]`,
  `[details-reveal.ts:createDetailsReveal]`
- `[dom-text.ts:TextOccurrence]`, `[dom-text.ts:PreparedSearchText]`,
  `[dom-text.ts:domText]`, `[dom-text.ts:prepareSearchText]`,
  `[dom-text.ts:createOccurrenceMatcher]`, `[dom-text.ts:findOccurrences]`
- `[find-input.ts:FindCompositionState]`, `[find-input.ts:isComposingKey]`,
  `[find-input.ts:ignoreShortcut]`, `[find-input.ts:protectFindInput]`
- `[highlight-registry.ts:FIND_HIGHLIGHT]` (`"av-find"`),
  `[highlight-registry.ts:CURRENT_HIGHLIGHT]` (`"av-find-current"`),
  `[highlight-registry.ts:HighlightHost]`,
  `[highlight-registry.ts:createHighlightRegistry]`,
  `[highlight-registry.ts:highlightRegistry]`
- `[navigation.ts:SearchCursor]`, `[navigation.ts:sameCursor]`,
  `[navigation.ts:cursorFor]`, `[navigation.ts:matchesInDisplayOrder]`,
  `[navigation.ts:resolveSearchMatch]`, `[navigation.ts:stepSearchMatch]`
- `[overview.ts:OverviewRow]`, `[overview.ts:OverviewLocation]`,
  `[overview.ts:OverviewTick]`, `[overview.ts:overviewLocations]`,
  `[overview.ts:overviewY]`, `[overview.ts:overviewTicks]`,
  `[overview.ts:nearestOverviewMatch]`
- `[results.ts:MatchSnippet]`, `[results.ts:FindResultEntry]`,
  `[results.ts:FindResultGroup]`, `[results.ts:FindResultRow]`,
  `[results.ts:matchSnippet]`, `[results.ts:groupFindResults]`,
  `[results.ts:resultRows]`
- `[reveal.ts:RevealOptions]`, `[reveal.ts:findSearchBlock]`,
  `[reveal.ts:revealMatch]`
- `[scroll-geometry.ts:SearchRect]`, `[scroll-geometry.ts:isRectWithin]`,
  `[scroll-geometry.ts:centeredOffset]`,
  `[scroll-geometry.ts:isRectVisibleIn]`,
  `[scroll-geometry.ts:revealInContainer]`,
  `[scroll-geometry.ts:scrollNestedContainers]`
- `[search-block.svelte.ts:SearchBlockState]`,
  `[search-block.svelte.ts:currentRangeForBlock]`,
  `[search-block.svelte.ts:mapOccurrences]`,
  `[search-block.svelte.ts:searchBlock]`
- `[session-block.svelte.ts:searchBlock]`
- `[session-index.ts:Match]`, `[session-index.ts:SessionIndex]`,
  `[session-index.ts:buildSessionIndex]`
- `[session-scope.ts:SessionScopeInput]`, `[session-scope.ts:SessionScope]`,
  `[session-scope.ts:keepsAnswerBeforeTrailingTools]`,
  `[session-scope.ts:projectSessionScope]`
- `[tool-input.ts:ToolInput]`, `[tool-input.ts:ParsedToolInput]`,
  `[tool-input.ts:parseToolInput]`, `[tool-input.ts:toolMetaTags]`,
  `[tool-input.ts:resolveToolInput]`, `[tool-input.ts:resolveToolInputText]`
- `[search.css:av-find]`, `[search.css:av-find-current]`,
  `[search.css:data-search-current]` — CSS highlight and active-block
  selectors

## Invariants

- `[block-text.ts:blockKey]` / `[block-text.ts:collectSearchBlocks]`: Keys are
  `${ordinal}:${kind}:${index}` independent of query or visibility; skips
  compact boundaries and non-`peer_message` system messages, parses messages
  with `parseMessageContent(message)` (so user-turn harness envelopes fold to
  `"xml-fold"`), omits empty text and skips `"tool"` and `"xml-fold"` segments
  (`block-text.ts:94`), renders `"text"`/`"skill"` blocks via `renderedText`
  (`block-text.ts:48`) passing `fileLinksAsText: true` to `renderMarkdown`,
  emits segments before tools, and caches per `Message` identity keyed
  separately by `renderUnknownXmlBlocksAsPreformatted`.
- `[component-state.ts:toolSearchKey]` / `[component-state.ts:searchCollapsed]`:
  `toolSearchKey` returns `undefined` without `scope`; `searchCollapsed`
  respects `userCollapsed` when `overrideSeq === navigationRevision`, else
  auto-expands when `current` is true.
- `[details-reveal.ts:detailsForRange]` / `[details-reveal.ts:rangeIsDisclosed]`
  / `[details-reveal.ts:createDetailsReveal]`: Excludes `<details>` whose
  first `<summary>` contains the entire range; considers ranges undisclosed if
  collapsed, outside `root`, inside closed `<details>`, or hidden via
  `display: none` / `visibility: hidden|collapse`; tracks user-toggled
  elements in `manual` so search never re-opens them; ignores calls after
  `disposed`.
- `[dom-text.ts:domText]` / `[dom-text.ts:prepareSearchText]` /
  `[dom-text.ts:findFoldedOffsets]`: Emits text nodes plus `\n` for `<br>`
  without synthetic separators; preserves UTF-16 surrogate pair boundaries;
  enforces `[\p{L}\p{M}\p{N}\p{Pc}]` word boundaries when `wholeWord` is true;
  drops overlapping matches (`start < previousEnd`) and empty queries.
- `[find-input.ts:isComposingKey]` / `[find-input.ts:ignoreShortcut]`: Treats
  `event.isComposing || event.keyCode === 229` as active IME composition and
  suppresses shortcuts when `defaultPrevented` or composing.
- `[highlight-registry.ts:createHighlightRegistry]`: Requires
  `typeof host.Highlight === "function"` and `host.CSS?.highlights`; sets
  `CURRENT_HIGHLIGHT` `priority = 1`; deletes global CSS highlight keys only
  when `owners.size === 0` and the registered `Highlight` equals this
  instance.
- `[navigation.ts:matchesInDisplayOrder]` / `[navigation.ts:resolveSearchMatch]`
  / `[navigation.ts:stepSearchMatch]`: Reverses message ordinal groups only
  while preserving intra-message match order; resolves exact cursor first,
  else first match at/past anchor in display direction, else
  `ordered[0] ?? null`; steps modularly unless `freshQuery` keeps the resolved
  match.
- `[overview.ts:overviewLocations]` / `[overview.ts:overviewY]` /
  `[overview.ts:overviewTicks]` / `[overview.ts:nearestOverviewMatch]`: Clamps
  `match.start` to `block.text.length`, sorts ascending by `offset`, caps tick
  height at `Math.min(2, height)` with `TICK_GAP = 1`, deduplicates floored
  pixels above 1,000 entries, and uses binary search preferring left on ties.
- `[results.ts:matchSnippet]` / `[results.ts:groupFindResults]`: Adjusts snippet
  slice bounds across UTF-16 low surrogates (`0xdc00..0xdfff`); drops
  unmatched blocks; sorts groups ascending by `ordinal` before reversing group
  order for `newestFirst`.
- `[reveal.ts:revealMatch]`: Aborts on `!options.isCurrent()`, missing `root`,
  or container change; bounds mount-lookup retries to 4 and visibility-settle
  retries to 3 two-frame cycles; requires `rangeIsDisclosed(block, range)`.
- `[scroll-geometry.ts:centeredOffset]` /
  `[scroll-geometry.ts:revealInContainer]` /
  `[scroll-geometry.ts:scrollNestedContainers]`: Defaults
  non-positive/non-finite scale to `1`; scrolls only overflowing axes clamped
  to `[0, scrollSize - clientSize]`; requires `root.contains(block)` and
  scrolls scrollable ancestors strictly inside `root`.
- `[search-block.svelte.ts:searchBlock]` /
  `[session-block.svelte.ts:searchBlock]`: No-ops without `key` or after
  `disposed`; clears highlights/disclosures on empty query or zero matches;
  clears `dataset.searchBlock`/`dataset.searchCurrent` only if
  `dataset.searchBlock === key`; warns in `DEV` on occurrence-count mismatch;
  reads `navigationRevision` only when `current` is true.
- `[session-index.ts:buildSessionIndex]` / `[session-index.ts:preparedText]`:
  Returns empty index on blank query without mutating `messages`; validates
  `WeakMap` cache against `cached.source === block.text`.
- `[session-scope.ts:keepsAnswerBeforeTrailingTools]` /
  `[session-scope.ts:projectSessionScope]`: Strips `isSystemMessage` rows,
  preserves filtered `"code"` rows in transcript while excluding them from
  `allowsBlock`, splits skill/prompt pairs when one half is hidden, inserts
  `revealOrdinal` if hidden, deduplicates rows in order, and excludes
  `isSkillInvocationMessage` from `allowsBlock`.
- `[tool-input.ts:parseToolInput]` / `[tool-input.ts:resolveToolInput]`: Treats
  falsy, `null`, and `[]` JSON as empty `{ params: null, raw: null }`;
  non-array objects as `params`; primitives/arrays/invalid JSON as `raw`;
  resolves text via
  `taskPrompt || (fallbackContent ?? (segmentContent || rawInput || ""))`.

## Side Effects

- `[block-text.ts:messageBlocks]`, `[block-text.ts:markdownText]`,
  `[session-index.ts:preparedBlocks]`: Mutate module-level `WeakMap` and
  `LRUCache` caches and invoke `new DOMParser().parseFromString(...)`.
- `[details-reveal.ts:createDetailsReveal]`: Registers/removes capture `"click"`
  and `"toggle"` listeners on `root`, reads `getComputedStyle`, mutates
  `element.open` and `"name"` attributes on `<details>`, and schedules
  `queueMicrotask`.
- `[dom-text.ts:domText]`, `[search-block.svelte.ts:mapOccurrences]`: Walk DOM
  trees via `document.createTreeWalker`.
- `[find-input.ts:protectFindInput]`: Attaches/removes `"compositionstart"`,
  `"compositionend"`, and capture `"keydown"` listeners on `node`, mutates
  `state.composing`, and calls `event.stopPropagation()`.
- `[highlight-registry.ts:createHighlightRegistry]` /
  `[highlight-registry.ts:highlightRegistry]`: Reads `globalThis` at import
  and mutates `host.Highlight` and `host.CSS.highlights`.
- `[reveal.ts:revealMatch]` / `[scroll-geometry.ts:revealInContainer]` /
  `[scroll-geometry.ts:scrollNestedContainers]`: Invoke async callbacks
  (`ensureLoaded`, `mountMessage`, `afterUpdate`, `nextFrame`,
  `scrollToOffset`), read layout rects/styles, and mutate `element.scrollTop`
  / `element.scrollLeft`.
- `[search-block.svelte.ts:searchBlock]` /
  `[session-block.svelte.ts:searchBlock]` / `[search.css]`: Import
  `./search.css` globally, mutate module `WeakMap` `currentRanges`, mutate
  `element.dataset`, create `StaticRange`/`Range`, update `highlightRegistry`
  and `createDetailsReveal`, observe DOM mutations via `MutationObserver`,
  schedule/cancel `requestAnimationFrame`, and warn in `DEV` via
  `console.warn`.
- `[component-state.ts]`, `[navigation.ts]`, `[overview.ts]`, `[results.ts]`,
  `[session-scope.ts]`, `[tool-input.ts]`: None.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
