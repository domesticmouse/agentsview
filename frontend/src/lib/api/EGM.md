# API Client & Live Runtime (`frontend/src/lib/api`)

## Overview

Hand-written API transport, streaming, and cross-tab live-update layer wrapping
the generated OpenAPI services. It manages server URL and bearer-token
configuration, typed HTTP error/timing extraction, SSE stream consumption (sync,
insights, activity reports, browser imports), Tauri desktop auth-relay IPC, and
multiplexed live EventSource sharing across tabs via `SharedWorker` (`LiveHub`)
with a `BroadcastChannel` + Web Locks fallback (`LiveBroadcast`).

## Interface

- Subdirectory contracts: [API Domain Types](./types/EGM.md)
  (`[types.ts:./types/index.js]` re-exports `./types/index.js`)
- Generated client boundary: `generated/` contains the Orval-generated
  TypeScript API client artifact produced from `openapi.yaml`
  (`[activity-report.ts:./generated/index]`,
  `[client.ts:./generated/index.js]`,
  `[liveHub.ts:./generated/sessions/sessions.js]`); it uses `orvalFetch` and
  `orvalRequest` from `runtime.ts` as its transport mutators
- `[runtime.ts:SERVER_URL_KEY]` (`"agentsview-server-url"`),
  `[runtime.ts:SERVER_URL_CHANGE_EVENT]`,
  `[runtime.ts:AUTH_TOKEN_CHANGE_EVENT]`, `[runtime.ts:getGeneratedBase]`,
  `[runtime.ts:getServerUrl]`, `[runtime.ts:setServerUrl]`,
  `[runtime.ts:getAuthToken]`, `[runtime.ts:setAuthToken]`,
  `[runtime.ts:isRemoteConnection]`, `[runtime.ts:isLoopbackHostname]`,
  `[runtime.ts:ApiError]`, `[runtime.ts:TransportError]`,
  `[runtime.ts:FailureCode]`, `[runtime.ts:failureCode]`,
  `[runtime.ts:generatedErrorMessage]`, `[runtime.ts:stringField]`,
  `[runtime.ts:parseContractJson]`, `[runtime.ts:ApiRequestOptions]`,
  `[runtime.ts:orvalRequest]`, `[runtime.ts:ResponseTiming]`,
  `[runtime.ts:attachResponseTiming]`, `[runtime.ts:responseTimingOf]`,
  `[runtime.ts:orvalFetch]`, `[runtime.ts:isNotFoundError]`,
  `[runtime.ts:isAbortError]`, `[runtime.ts:isTransient]`
- `[client.ts:SyncHandle]`, `[client.ts:BranchSearchParams]`,
  `[client.ts:BranchSearchResponse]`, `[client.ts:searchBranches]`,
  `[client.ts:consumeEvents]`, `[client.ts:triggerSync]`,
  `[client.ts:triggerResync]`, `[client.ts:DataChangedEvent]`,
  `[client.ts:LiveSource]`, `[client.ts:watchSession]`,
  `[client.ts:WatchEventsOptions]`, `[client.ts:watchEvents]`,
  `[client.ts:getExportUrl]`, `[client.ts:getMarkdownExportUrl]`,
  `[client.ts:downloadExport]`, `[client.ts:downloadInsightExport]`,
  `[client.ts:downloadFrictionDigestMarkdown]`,
  `[client.ts:GenerateInsightHandle]`, `[client.ts:InsightLogEvent]`,
  `[client.ts:generateInsight]`, `[client.ts:ImportCallbacks]`,
  `[client.ts:BrowserSyncPlatform]`, `[client.ts:relayHost]`,
  `[client.ts:connectClaudeAI]`, `[client.ts:syncBrowser]`,
  `[client.ts:importClaudeAI]`, `[client.ts:importChatGPT]`
- `[activity-report.ts:ActivityReportProgress]`,
  `[activity-report.ts:ActivitySessionSort]`,
  `[activity-report.ts:ActivityBucketRange]`,
  `[activity-report.ts:ActivitySessionPageOptions]`,
  `[activity-report.ts:fetchActivityReport]`,
  `[activity-report.ts:fetchActivitySessions]`
- `[browserHost.ts:BrowserHost]`, `[browserHost.ts:getBrowserHost]`
- `[remoteVersion.ts:LIVE_SESSION_API_VERSION]` (`28`),
  `[remoteVersion.ts:supportsLiveSessionUpdates]`
- `[liveHub.ts:LiveRequest]`, `[liveHub.ts:LiveFrame]`, `[liveHub.ts:LiveAck]`,
  `[liveHub.ts:LivePort]`, `[liveHub.ts:LiveHub]`
- `[liveBroadcast.ts:LiveBroadcast]`
- `[live.worker.ts]` — `SharedWorker` entrypoint binding `connect` to a
  module-level `LiveHub` instance (no exports)

## Invariants

- `[runtime.ts:getGeneratedBase]`: Resolves base URL in priority order:
  `getServerUrl()` > `<base href>` pathname (stripped of trailing `/`) > `""`.
- `[runtime.ts:getAuthToken]` / `[runtime.ts:setAuthToken]`: Scopes token
  storage keys as `agentsview-auth-token::<server>` when `server` is
  non-empty, else `agentsview-auth-token`; `[runtime.ts:setServerUrl]`
  dispatches `SERVER_URL_CHANGE_EVENT` only when `url !== previous`.
- `[runtime.ts:isLoopbackHostname]`: Accepts only `"localhost"`,
  `"tauri.localhost"`, `"::1"`, and valid `127.0.0.0/8` IPv4 literals after
  normalization.
- `[runtime.ts:orvalRequest]` / `[runtime.ts:orvalFetch]`: Auto-injects
  `Authorization` only when `baseUrl === undefined` and the header is absent;
  converts non-abort `TypeError` to `TransportError`; parses non-negative
  `Retry-After` headers into `ApiError.retryAfterMs`; returns `undefined` for
  HTTP `204`/`205`/`304` or empty body; attaches `ResponseTiming` only to
  non-null `object` JSON payloads.
- `[runtime.ts:isNotFoundError]` / `[runtime.ts:isTransient]` /
  `[runtime.ts:failureCode]`: `isNotFoundError` requires `ApiError` with
  `status === 404`; `isTransient` matches `TransportError` or `ApiError` with
  `500 <= status < 600`; `failureCode` returns `error.status` for `ApiError`,
  `"network"` for `TransportError`, else `null`.
- `[client.ts:searchBranches]`: Queries `MetadataService.getApiV1BranchNames`,
  defaulting `limit` to `100` and omitting empty `projectKey`,
  `excludeProjects`, `excludeProjectKey`, and `search` values.
- `[remoteVersion.ts:supportsLiveSessionUpdates]`: Returns `true` iff
  `Number.isInteger(apiVersion) && apiVersion >= 28`
  (`LIVE_SESSION_API_VERSION`).
- `[browserHost.ts:getBrowserHost]`: Returns `undefined` unless
  `window.__TAURI__` is defined.
- `[activity-report.ts:fetchActivityReport]`: Requests
  `Accept: text/event-stream, application/json`; when the response
  `Content-Type` includes `"text/event-stream"`, consumes SSE events requiring
  a `"report"` event (failing on `"error"` events or early EOF), and otherwise
  falls back to `(await res.json()) as Report`.
- `[client.ts:consumeEvents]`: Requires non-null `response.body`, flushes
  trailing decoder buffer on EOF, stops once `dispatch` returns
  non-`undefined`, throws `Error(missingResult)` if `result === undefined`,
  and always releases the stream reader lock.
- `[client.ts:triggerSync]` / `[client.ts:triggerResync]` /
  `[client.ts:generateInsight]` / `[client.ts:importClaudeAI]` /
  `[client.ts:importChatGPT]`: SSE streams require a `"done"` event and reject
  on `"error"` events (`generateInsight` emits `"insight_generated"` telemetry
  only when `cache_status !== "hit"`).
- `[client.ts:downloadExport]` / `[client.ts:downloadInsightExport]` /
  `[client.ts:downloadFrictionDigestMarkdown]`: Unauthenticated downloads open
  `_blank`; authenticated downloads fetch with `Authorization` header (keeping
  tokens out of URLs) and throw `ApiError` on `!res.ok`.
- `[client.ts:relayHost]` / `[client.ts:connectClaudeAI]` /
  `[client.ts:syncBrowser]`: `relayHost` returns `BrowserHost` only for
  `"claude-ai"`; `browserSyncOwner` serializes shared browser window ownership
  before any `await`, pins `baseUrl` and `Authorization` at start, aborts
  `controller` in `finally`, and releases `browserSyncOwner` only after
  `host.close().catch(() => {})` settles (without blocking `syncBrowser`'s
  return on `host.close()`).
- `[client.ts:watchSession]` / `[client.ts:watchEvents]`: Track `readyState`
  (`0` connecting, `1` ready, `2` closed/failed), ignore frames after
  `disposed`, fall back from `SharedWorker` to `LiveBroadcast` if unavailable
  or on early worker error, and coerce unknown `data_changed` scopes to
  `"sync"`.
- `[live.worker.ts]`: Assumes `event.ports[0]` exists; routes `"leave"` to
  `hub.leave`, objects with `"type"` to `hub.acknowledge`, and all other
  messages to `hub.update`.
- `[liveBroadcast.ts:LiveBroadcast]`: Enforces single-leader election
  (`ELECTION_DELAY_MS = 200`, `IDLE_RELEASE_MS = 1000`,
  `HEARTBEAT_INTERVAL_MS = 1000`, `PEER_TTL_MS = 4000`) via Web Locks
  (`agentsview-live:${base}`) or lexicographically smallest active `id`
  fallback, skipping `hub.update` when serialized request matches existing
  state.
- `[liveHub.ts:LiveHub]`: Re-entrant `batch()` defers `schedule()` until
  outermost batch exits; debounces `reconcile()` by 250ms unless
  `!this.source` or newest credentials changed; strips `Last-Event-ID`, sets
  `Authorization: Bearer`, closes and broadcasts `"closed"` if the stream had
  opened or `"permanent_failure"` otherwise once `errors >= 5`; routes session
  frames only to matching `request.session` ports, archive frames only to
  sessionless ports, suppresses duplicate `events_ready`/`session_ready`
  markers, and commits `state.marker` only on matching `acknowledge` receipt.

## Side Effects

- `[runtime.ts:getGeneratedBase]`, `[runtime.ts:getServerUrl]`,
  `[runtime.ts:setServerUrl]`, `[runtime.ts:getAuthToken]`,
  `[runtime.ts:setAuthToken]`: Read DOM `<base href>`, read/write
  `localStorage`, and dispatch `SERVER_URL_CHANGE_EVENT` /
  `AUTH_TOKEN_CHANGE_EVENT` on `window`.
- `[runtime.ts:orvalRequest]`, `[runtime.ts:orvalFetch]`,
  `[activity-report.ts:fetchActivityReport]`,
  `[activity-report.ts:fetchActivitySessions]`: Issue HTTP `fetch` calls;
  `orvalFetch` reads `performance.now()` and writes to module-level `WeakMap`
  `responseTimings`.
- `[browserHost.ts:getBrowserHost]`: Invokes Tauri IPC commands
  (`claude_auth_connect`, `claude_auth_fetch`, `claude_auth_close`).
- `[client.ts:searchBranches]`, `[client.ts:consumeEvents]`,
  `[client.ts:triggerSync]`, `[client.ts:triggerResync]`,
  `[client.ts:generateInsight]`, `[client.ts:importClaudeAI]`,
  `[client.ts:importChatGPT]`, `[client.ts:syncBrowser]`: Queries
  `MetadataService.getApiV1BranchNames` (`searchBranches`); manages
  `AbortController`, reads `ReadableStream`, mutates `browserSyncOwner`,
  issues HTTP fetches and Tauri IPC calls, and emits telemetry (`export_run`,
  `insight_generated`).
- `[client.ts:downloadExport]`, `[client.ts:downloadInsightExport]`,
  `[client.ts:downloadFrictionDigestMarkdown]`: Call `window.open`,
  allocate/revoke `URL.createObjectURL`, and temporarily append/click/remove
  `<a>` elements on `document.body`.
- `[client.ts:watchSession]`, `[client.ts:watchEvents]`: Spawn `SharedWorker`
  (`./live.worker.ts`) or manage module-level `broadcasts` `Map`
  (`LiveBroadcast`), register/remove `window` listeners (`storage`,
  `AUTH_TOKEN_CHANGE_EVENT`, `pagehide`, `pageshow`), dispatch
  `MessageEvent`s, and log via `console.warn`.
- `[live.worker.ts]`, `[liveHub.ts:LiveHub]`,
  `[liveBroadcast.ts:LiveBroadcast]`: Open/close SSE `EventSource` streams
  (`getApiV1Events`), manage `BroadcastChannel`, `navigator.locks`,
  `setInterval`/`setTimeout`/`queueMicrotask`, `MessagePort.postMessage`, and
  `crypto.getRandomValues`.
- `[remoteVersion.ts]`, `[types.ts]`: None.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
