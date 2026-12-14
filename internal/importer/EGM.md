# internal/importer

## Overview

Package `importer` imports AI conversation archives from Claude.ai, ChatGPT, and
Gemini Apps Takeout exports (including zip extraction and ChatGPT asset
resolution), and runs browser-relay syncs across Claude.ai, ChatGPT, Gemini
Apps, and Grok Web with history preservation, explicit replacement, and lazy FTS
rebuilds `[importer.go:ImportClaudeAIWithOptions]`,
`[importer.go:ImportChatGPTWithOptions]`, `[gemini_apps.go:ImportGeminiApps]`,
`[browser_sync.go:BrowserPlatforms]`, `[replace.go:ImportOptions]`.

## Interface

- Archive Import & Stats:
    - `ImportStats`, `RefusalReason` (`RefusalDiverged`, `RefusalShorterExport`,
      `RefusalTrashed`, `RefusalTransient`), `ImportRefusal`, `ImportCallbacks`
      `[importer.go:ImportStats]`, `[importer.go:ImportRefusal]`
    - `ImportOptions` (`Replace []string`) `[replace.go:ImportOptions]`
    - `WithCleanupOwner(ctx, owner context.Context) context.Context`
      `[importer.go:WithCleanupOwner]`
    - `ImportClaudeAI(ctx, store, r, cb, machine...) (ImportStats, error)`,
      `ImportClaudeAIWithOptions(...)` `[replace.go:ImportClaudeAI]`,
      `[importer.go:ImportClaudeAIWithOptions]`
    - `ImportChatGPT(ctx, store, dir, assetsDir, cb, machine...) (ImportStats, error)`,
      `ImportChatGPTWithOptions(...)` `[replace.go:ImportChatGPT]`,
      `[importer.go:ImportChatGPTWithOptions]`
    - `ImportGeminiApps(ctx, store, root, cb, machine...) (ImportStats, error)`
      `[gemini_apps.go:ImportGeminiApps]`
- Assets & Zip Extraction:
    - `AssetIndex`, `BuildAssetIndex(exportDir string) AssetIndex`,
      `(idx AssetIndex) Resolve(pointer string) (string, bool)`
      `[assets.go:BuildAssetIndex]`, `[assets.go:AssetIndex.Resolve]`
    - `ExtractZip(zipPath string) (string, func(), error)` `[zip.go:ExtractZip]`
- Browser Sync Registry & Platforms (`browser_sync.go`, `chatgpt_sync.go`,
  `claude_ai_sync.go`, `gemini_apps_sync.go`, `grok_web_sync.go`):
    - `BrowserResponseLimit = 32 << 20`, `ErrBrowserAuthRequired`,
      `ErrBrowserResponseTooLarge`, `ErrBrowserFormat`
      `[browser_sync.go:BrowserResponseLimit]`,
      `[browser_sync.go:ErrBrowserAuthRequired]`
    - `BrowserResponse`, `BrowserFetch`, `BrowserSyncStore`, `BrowserSyncOptions`,
      `BrowserPlatform` `[browser_sync.go:BrowserPlatform]`
    - `BrowserPlatforms() []BrowserPlatform`,
      `LookupBrowserPlatform(name string) (BrowserPlatform, bool)`
      `[browser_sync.go:BrowserPlatforms]`,
      `[browser_sync.go:LookupBrowserPlatform]`
    - Platform sync drivers & pacing/markers: `syncChatGPT`
      (`chatGPTUpdateSkew = 5s`, `chatGPTQuietAge = 24h`,
      `chatGPTDetailGap = 3s`, `canCacheChatGPTDetail`, `syncChatGPTProjectPages`,
      `keepChatGPTImages`) `[chatgpt_sync.go:syncChatGPT]`,
      `[chatgpt_sync.go:chatGPTUpdateSkew]`,
      `[chatgpt_sync.go:chatGPTQuietAge]`, `[chatgpt_sync.go:chatGPTDetailGap]`,
      `[chatgpt_sync.go:canCacheChatGPTDetail]`; `syncClaudeAI`
      (`claudeAIAuthRequired`, `claudeAICountsMarker`)
      `[claude_ai_sync.go:syncClaudeAI]`,
      `[claude_ai_sync.go:claudeAIAuthRequired]`,
      `[claude_ai_sync.go:claudeAICountsMarker]`; `syncGeminiApps`
      (`geminiRPCPayload`, `fetchGeminiConversation`, `geminiDetailGap = 3s`)
      `[gemini_apps_sync.go:syncGeminiApps]`,
      `[gemini_apps_sync.go:geminiRPCPayload]`,
      `[gemini_apps_sync.go:geminiDetailGap]`; `syncGrokWeb`
      (`fetchGrokConversation`, `grokDetailGap = 3s`)
      `[grok_web_sync.go:syncGrokWeb]`, `[grok_web_sync.go:grokDetailGap]`

## Invariants

- History preservation & refusals: `upsertConversation` refuses exports shorter
  than `existing.MessageCount` with `RefusalShorterExport`;
  `upsertChatGPTConversation` refuses agent mismatches or prefix divergences
  with `RefusalDiverged`, skips `UsageOnly()` archives, and refreshes only
  `session_name` when unchanged `[importer.go:upsertConversation]`,
  `[importer.go:upsertChatGPTConversation]`.
- Replacement eligibility: `ImportOptions.Replace` overrides only
  `RefusalDiverged` and `RefusalShorterExport` (never `RefusalTrashed` or
  `RefusalTransient`) when `store` implements `sessionReplacer`
  `[replace.go:replaceable]`,
  `[replace.go:conversationImport.importConversation]`.
- Lazy FTS cleanup: `lazyFTS` drops FTS only if `HasFTS(ctx)` is true and
  restores via `cleanupContext(ctx)` (detached from caller cancellation unless
  bound via `WithCleanupOwner`), joining restore errors onto `retErr`
  `[importer.go:newLazyFTS]`, `[importer.go:lazyFTS.restore]`.
- Zip & asset bounds: `extractZipFile` rejects path traversal outside `destDir`;
  `BuildAssetIndex` indexes only `dalle-generations/`, `user-*/`, and root
  `file-`/`file_` files; `AssetIndex.Resolve` accepts only `file-service://`
  and `sediment://` URIs `[zip.go:extractZipFile]`,
  `[assets.go:BuildAssetIndex]`, `[assets.go:AssetIndex.Resolve]`.
- Browser sync bounds: `fetchBrowser` caps responses at `32 MiB`
  (`BrowserResponseLimit`), retries up to 5 times on `429`/`>=500`, aborts
  immediately on `ErrBrowserAuthRequired` or rate limits when
  `StopOnRateLimit` is set, and aborts after `5` consecutive per-conversation
  failures (`browserFailureLimit`); embedded `browser_requests/*.txt`
  templates must exist at init `[browser_sync.go:fetchBrowser]`,
  `[browser_sync.go:browserRequests]`, `[browser_sync.go:browserFailureLimit]`.
- Freshness & sync write strategies: `browserFreshness` hashes marker and
  session metadata with FNV-1a and updates `UpsertProviderStatHash` only when
  not in the `24h` `pendingWindow` and detail/result match;
  `syncKeepingHistory` preserves message IDs/pins only on monotonic prefix
  extensions `[browser_sync.go:browserFreshness]`,
  `[browser_sync.go:browserSync.conversation]`,
  `[browser_sync_write.go:syncKeepingHistory]`.
- Platform-specific browser sync rules:
    - ChatGPT (`chatgpt_sync.go`): `canCacheChatGPTDetail` allows caching detail
      results when `|detailUpdatedAt - listUpdatedAt| <= chatGPTUpdateSkew`
      (`5s`) or when `detailUpdatedAt > listUpdatedAt` and
      `detailUpdatedAt <= syncStartedAt - chatGPTQuietAge` (`24h`) (requiring
      both timestamps non-zero), paces detail calls by `chatGPTDetailGap`
      (`3s`), isolates `403`/`404` errors per ChatGPT Project, and preserves
      archived models/tool calls/uploaded images
      `[chatgpt_sync.go:canCacheChatGPTDetail]`,
      `[chatgpt_sync.go:chatGPTUpdateSkew]`,
      `[chatgpt_sync.go:chatGPTQuietAge]`, `[chatgpt_sync.go:chatGPTDetailGap]`,
      `[chatgpt_sync.go:syncChatGPT]`, `[chatgpt_sync.go:keepChatGPTImages]`.
    - Claude.ai (`claude_ai_sync.go`): filters orgs with `"chat"` capability (and
      optional `ClaudeAIOrganizations`), treats HTTP `401` or
      `error.details.error_code == "account_session_invalid"` as auth required,
      skips null/`00000000-0000-4000-8000-000000000000` leaves, and prepends
      `"selected-branch-counts\x00"` to freshness hashes for `UsageOnly()`
      stores `[claude_ai_sync.go:claudeAIAuthRequired]`,
      `[claude_ai_sync.go:claudeAICountsMarker]`,
      `[claude_ai_sync.go:syncClaudeAI]`.
    - Gemini Apps (`gemini_apps_sync.go`): decodes `)]}'` batchexecute `wrb.fr`
      payloads for `MaZiqc`/`hNvQHb`, treats null payloads as
      `errGeminiRejected`, enforces `BrowserResponseLimit` across paginated
      turns with `geminiDetailGap` (`3s`), and aborts on repeated list/turn
      cursors `[gemini_apps_sync.go:geminiRPCPayload]`,
      `[gemini_apps_sync.go:fetchGeminiConversation]`,
      `[gemini_apps_sync.go:geminiDetailGap]`,
      `[gemini_apps_sync.go:syncGeminiApps]`.
    - Grok Web (`grok_web_sync.go`): treats `401`/`403` as auth required,
      validates `NextPageToken` via `parser.ValidGrokWebID`, aborts on repeated
      page tokens, and paces conversation fetches by `grokDetailGap` (`3s`)
      `[grok_web_sync.go:grokWebPlatform]`, `[grok_web_sync.go:syncGrokWeb]`,
      `[grok_web_sync.go:grokDetailGap]`.

## Side Effects

- Database reads/writes: reads/writes sessions, messages, provider stat hashes,
  FTS indexes (`DropFTS`/`RebuildFTS`), session names, and trashed replacement
  copies via `db.Store` / `BrowserSyncStore` / `*db.DB`
  `[importer.go:lazyFTS.suspend]`, `[importer.go:upsertChatGPTConversation]`,
  `[browser_sync_write.go:replaceSyncedConversation]`.
- Filesystem I/O: extracts zip archives to `os.MkdirTemp` and deletes them in
  cleanup, reads ChatGPT/Gemini export files, indexes assets, and copies
  assets into `assetsDir` `[zip.go:ExtractZip]`,
  `[assets.go:BuildAssetIndex]`, `[importer.go:assetResolverAdapter.Copy]`.
- Browser relay network calls, timers & PRNG: executes `BrowserFetch` calls with
  `backoff.Retry` and jittered pacing timers (`time.NewTimer`, `rand.Int64N`)
  `[browser_sync.go:fetchBrowser]`, `[browser_sync.go:waitBrowserDelay]`,
  `[browser_sync.go:jitteredBrowserGap]`.
- Logging & callbacks: calls `log.Printf` on skipped/refused sessions and
  invokes `OnProgress` (with `Refusals` cleared) and `OnIndexing` callbacks
  `[importer.go:ImportCallbacks.progress]`,
  `[importer.go:ImportStats.record]`.

## Verification

- Run: `go test -tags fts5 ./internal/importer`
