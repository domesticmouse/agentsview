# Chrome Extension (`frontend/chrome-extension`)

## Overview
Chrome Manifest V3 extension ("AgentsView Browser Sync") that maintains a native messaging connection to `io.kenn.agentsview` and executes allowlisted, credentialed HTTP fetches inside isolated worlds of matching AI chat tabs (`claude.ai`, `chatgpt.com`, `gemini.google.com`, `grok.com`).

## Interface
- `[manifest.json:manifest_version]` (`3`), `[manifest.json:name]` (`"AgentsView Browser Sync"`), `[manifest.json:version]` (`"0.1.0"`), `[manifest.json:minimum_chrome_version]` (`"105"`), `[manifest.json:permissions]` (`["scripting", "nativeMessaging"]`), `[manifest.json:host_permissions]` (`https://claude.ai/*`, `https://chatgpt.com/*`, `https://gemini.google.com/*`, `https://grok.com/*`), `[manifest.json:background]` (`worker.js` module service worker), `[manifest.json:key]`
- `[tsconfig.json:extends]` (`"../tsconfig.json"`), `[tsconfig.json:compilerOptions]`, `[tsconfig.json:include]`
- `[platforms.js:platforms]` — platform registry mapping `"claude-ai"`, `"chatgpt"`, `"gemini-apps"`, and `"grok-web"` to origin, new-tab URL, injected script list, fetch entrypoint, placeholder regexes, and optional request headers
- `[paths.js:allowedPath]` — `async function allowedPath(platform, path)` validating request paths against `requests/${platform}.txt` templates and `platforms` parameter patterns
- `[page_fetch.js:pageFetch]` — `globalThis.pageFetch(url, headers, requestBody)` injected helper for credentialed `fetch`
- `[chatgpt_fetch.js:jwtExpiryMs]`, `[chatgpt_fetch.js:chatgptToken]`, `[chatgpt_fetch.js:chatgptFetch]` — injected ChatGPT session-token and fetch helpers
- `[gemini_fetch.js:geminiArguments]`, `[gemini_fetch.js:geminiPageValue]`, `[gemini_fetch.js:geminiSession]`, `[gemini_fetch.js:geminiFetch]` — injected Gemini page-token and `batchexecute` helpers
- `[worker.js:version]`, `[worker.js:loadedTab]`, `[worker.js:request]`, `[worker.js:connect]` — internal service-worker native messaging handlers (no module exports)

## Invariants
- `[worker.js:version]`: Protocol version `2` is stamped on every native reply (`{ id, version, ... }`) and must stay aligned with the native messaging host.
- `[worker.js:connect]`: Maintains at most one active native port (`if (connection) return`).
- `[worker.js:request]`: Unknown `platform` replies `{ id, version, status: 0, unsupported: true }` without dropping the port; disallowed `path` throws `"Unsupported browser fetch path"`; missing numeric `reply?.result?.status` throws `"The page changed during Sync; try Sync again"`; JSON-serialized replies exceeding `64 * 1024 * 1024` bytes are replaced with `{ id, version, status: 413 }`.
- `[worker.js:loadedTab]`: Waits for `tab.status === "complete"`, rejecting with `"Browser tab closed"` on removal or `"Browser tab did not load"` after 45,000 ms.
- `[paths.js:allowedPath]` / `[paths.js:shapePattern]`: Rejects non-string `path` or unknown `platform` via `Object.hasOwn`, throws on unknown `{placeholder}` names or non-OK shape file fetches, and compiles `^...$` anchored patterns from `platforms[platform].params`.
- `[page_fetch.js:pageFetch]`: Uses `GET` when `requestBody === undefined` and `POST` otherwise; enforces `credentials: "include"`, `redirect: "error"`, a 45,000 ms abort timeout, and a `32 * 1024 * 1024` byte response cap returning `{ status: 413, body: "" }`; returns `{ status: 0, body: "", error: String(error) }` on thrown errors.
- `[chatgpt_fetch.js:chatgptToken]` / `[chatgpt_fetch.js:chatgptFetch]`: Caches access token until `jwtExpiryMs(accessToken) - 60000`, returns `{ status: 401, body: "" }` if missing/empty, and retries once with `refresh = true` on HTTP 401 when a cached token was used.
- `[gemini_fetch.js:geminiArguments]` / `[gemini_fetch.js:geminiFetch]`: Allows only `rpcids` `"MaZiqc"` and `"hNvQHb"` (`{ status: 0, body: "", error: "Unsupported Gemini request" }` otherwise); avoids top-level `const`/`let` so repeated `executeScript` injections into the same isolated world do not throw `SyntaxError`; requires non-empty `SNlM0e` token (`{ status: 401, body: "" }` if missing); retries once with `refresh = true` on HTTP 400 or 401.

## Side Effects
- `[worker.js:connect]`: Connects to native host `io.kenn.agentsview` on load, startup, and install; registers `port.onMessage`, `port.onDisconnect` (5,000 ms reconnect timer), `chrome.runtime.onStartup`, and `chrome.runtime.onInstalled`.
- `[worker.js:request]` / `[worker.js:loadedTab]`: Queries/creates background Chrome tabs, registers/removes `chrome.tabs.onUpdated`/`onRemoved` listeners with a 45,000 ms timer, executes scripts in `ISOLATED` world via `chrome.scripting.executeScript`, and posts responses via `port.postMessage`.
- `[paths.js:shapesFor]`: Mutates module-level `requestShapes` `Map` cache and fetches `chrome.runtime.getURL("requests/${platform}.txt")`.
- `[page_fetch.js:pageFetch]`: Sets `globalThis.pageFetch`, executes `fetch` with `AbortController` and 45,000 ms `setTimeout`, and reads/cancels `response.body`.
- `[chatgpt_fetch.js:chatgptToken]` / `[chatgpt_fetch.js:chatgptFetch]`: Reads/mutates `globalThis.__agentsviewChatGPTToken` and `globalThis.__agentsviewChatGPTTokenUntil`; fetches `https://chatgpt.com/api/auth/session` and target URL via `globalThis.pageFetch`.
- `[gemini_fetch.js:geminiSession]` / `[gemini_fetch.js:geminiFetch]`: Reads `document.documentElement.innerHTML`, `location.origin`, and `location.pathname`; mutates `globalThis.__agentsviewGemini`; fetches `${location.origin}${account}/app` and POSTs `batchexecute` via `globalThis.pageFetch`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
