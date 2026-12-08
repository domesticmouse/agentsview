# Settings

## Overview
Implements the Settings workspace (`SettingsPage.svelte`), panel registry (`settingsPanels.ts`), and 13 panel/sub-panel components covering appearance, general preferences (language, linked date ranges, terminal launcher), agent directories, sync intervals, tool-result image policy and archive cleanup, embeddings setup/polling, GitHub token configuration, remote access, and daemon restart recovery.

## Interface
- `[SettingsPage.svelte]` - Default Svelte 5 page component (no `$props()`).
- `[settingsPanels.ts:SettingsPanelId]` - Exported union `"appearance" | "general" | "agent-directories" | "sync" | "tool-result-images" | "embeddings" | "github" | "remote-access"`.
- `[settingsPanels.ts:movedSettingsPanels]` - Exported `Map<string, string>` redirecting `"language"`, `"date-ranges"`, and `"terminal"` to `"general"`.
- `[settingsPanels.ts:SettingsPanelMeta]` - Exported interface for category navigation metadata.
- `[settingsPanels.ts:settingsPanels]` - Exported function returning all 8 localized panel metadata entries.
- `[AgentDirSettings.svelte]`, `[AppearanceSettings.svelte]`, `[ArchiveContentSettings.svelte]`, `[DateRangeSettings.svelte]`, `[EmbeddingsSettings.svelte]`, `[GithubSettings.svelte]`, `[MessageColorPreview.svelte]`, `[RemoteSettings.svelte]`, `[SyncSettings.svelte]`, `[ToolImageCleanup.svelte]` - Default Svelte 5 panel components with no `$props()` or exports.
- `[LanguageSettings.svelte:beforeChange]` - Default Svelte 5 component accepting optional prop `beforeChange?: () => void`.
- `[RestartAction.svelte:notice]` & `[RestartAction.svelte:recoverySteps]` - Default Svelte 5 component accepting required `notice: string` and optional `recoverySteps?: boolean = true`.
- `[TerminalSettings.svelte:handOffDraft]` - Default Svelte 5 component exporting `handOffDraft(): void` to persist unsaved draft state across reload/navigation.

## Invariants
- `[SettingsPage.svelte:active]` & `[SettingsPage.svelte:settings-standalone]` - Resolves legacy panel IDs via `movedSettingsPanels`, normalizes NFD/diacritics for search filtering, keeps all panels mounted with `hidden`, gates settings behind error/loading/auth screens, and blocks Resync when `sync.readOnly` (hiding it when `sync.archiveOnly`).
- `[AgentDirSettings.svelte:busy]` & `[AgentDirSettings.svelte:clearScanDraft]` - Disables mutations while any provider/home/scan save or `settings.readOnly` is active; rolls back optimistic `pendingDisabledAgents` on save failure; increments `fieldRevision[key]` to remount `TextInput` on reverted edits; rejects duplicates and empty edits; renders `"env"` scan dirs read-only.
- `[AppearanceSettings.svelte:currentMode]` & `[AppearanceSettings.svelte:roleColor]` - Maps `ui.highContrast` + `ui.theme` to high-contrast modes, validates chart palette with `isChartPalette`, includes `"custom"` preset only when active, and flags contrast warnings via `colorIssues(role, custom)`.
- `[ArchiveContentSettings.svelte:TOOL_RESULT_IMAGE_OPTIONS]` - Restricts options to `"keep" | "drop" | "offload"`, disables when `settings.saving || settings.readOnly`, and shows `RestartAction` when `settings.restartRequired` is true.
- `[DateRangeSettings.svelte]` & `[MessageColorPreview.svelte]` - Explicit invariants: `None`.
- `[EmbeddingsSettings.svelte:schedule]` - Polls every `2000` ms while building/installing and `60000` ms when idle (refreshing generations every `5` active polls or on completion); halts polling when `disposed`, `document.hidden`, or `unavailableReason !== null` (HTTP `501`); guards async reads with `LatestRead`.
- `[GithubSettings.svelte:handleSave]` & `[LanguageSettings.svelte:handleLocaleSelect]` - `GithubSettings` ignores empty tokens or concurrent saves; `LanguageSettings` validates against `SUPPORTED_LOCALES` and invokes `beforeChange?.()` only when switching locales.
- `[RemoteSettings.svelte:handleTestConnection]` & `[RemoteSettings.svelte:handleDisconnect]` - Strips trailing slashes from `serverUrl`, serializes version checks with `LatestRead`, warns if `!supportsLiveSessionUpdates(data.api_version)`, and clears auth token before clearing server URL on disconnect.
- `[RestartAction.svelte:recoverySteps]` - Disables restart buttons while `settings.saving || settings.restarting`, branches across `!settings.restartSupported`, `settings.restartFailed`, and default restart state, and strips trailing punctuation from `settings.restartError`.
- `[SyncSettings.svelte:backgroundOptions]` & `[SyncSettings.svelte:choose]` - Parses Go duration strings (`durationSeconds`), filters background choices above `syncIdleAfter` (keeping `"0s"`), appends unknown saved durations, and holds optimistic `pending` state during save.
- `[TerminalSettings.svelte:edit]` & `[TerminalSettings.svelte:saveTerminal]` - Clears `draft` to `null` when matching `saved`, shows custom binary/args inputs only when `mode === "custom"`, normalizes empty strings to `undefined`, and clears `draft` only after `settings.load()` succeeds.
- `[ToolImageCleanup.svelte:writable]` & `[ToolImageCleanup.svelte:phase]` - Requires `!settings.readOnly && !isRemoteConnection()`; enforces mutual exclusion across `previewBusy` and `compactBusy`; requires `phase === "previewed" && preview.payloads > 0` before apply; freezes filters before `"remove"` confirmation modal; handles `403`/`501` (`deniedReason`) and `409`/`503`; guards awaits with `LatestRead` and `disposed`.

## Side Effects
- `[SettingsPage.svelte]` - Reads/writes auth token and server URL (`setAuthToken`, `setServerUrl`), calls `settings.load()`, calls `window.location.reload()`, mutates `router.replaceParams` and `ui.activeModal = "resync"`, scrolls `.kit-settings__scroll`, and attaches `overlayScrollbars`.
- `[AgentDirSettings.svelte]`, `[AppearanceSettings.svelte]`, `[ArchiveContentSettings.svelte]`, `[DateRangeSettings.svelte]`, `[SyncSettings.svelte]` - Call `settings.save(...)` or mutate `ui`, `messageColors`, and `yokedDates` stores; `AgentDirSettings` also attaches a `"pointerdown"` listener (`keepScanFocus`) calling `event.preventDefault()`.
- `[EmbeddingsSettings.svelte]` - Calls `EmbeddingsService.getApiV1EmbeddingsStatus` and `getApiV1EmbeddingsGenerations`, manages `setTimeout` polling (`schedule`), and listens to `document` `"visibilitychange"`.
- `[GithubSettings.svelte]` & `[LanguageSettings.svelte]` - Posts GitHub tokens via `ConfigService.postApiV1ConfigGithub` and reloads `settings`; updates active locale via `setLocale(locale)`.
- `[RemoteSettings.svelte]` - Calls `MetadataService.getApiV1Version`, mutates `settings` (`require_auth`), writes server URL / auth token, copies token via `copyToClipboard` with a `2000` ms reset timer, and triggers `window.location.reload()` after `500` ms.
- `[RestartAction.svelte]` & `[TerminalSettings.svelte]` - Calls `settings.checkConnection()` / `settings.restartDaemon()`; `TerminalSettings` posts `ConfigService.postApiV1ConfigTerminal`, calls `settings.load()`, and mutates `history.state` via `history.replaceState`.
- `[ToolImageCleanup.svelte]` - Calls `DataService` endpoints (`postApiV1DataMigrateImagesPreview`, `postApiV1DataStripImagesPreview`, `postApiV1DataMigrateImages`, `postApiV1DataStripImages`, `postApiV1DataCompact`) and cancels `previewRead` on `onDestroy`.

## Verification
- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
