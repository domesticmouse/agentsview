# Settings

## Overview

Implements the Settings workspace (`SettingsPage.svelte`), panel registry
(`settingsPanels.ts`), and 16 panel/sub-panel components covering appearance,
general preferences (language, linked date ranges, terminal launcher), agent
directories, sync intervals, privacy & storage (archive content policy, blocked
tool categories, folder collection, tool-result image policy and archive
cleanup), embeddings setup/polling, recall extraction configuration, GitHub
token configuration, remote access, and daemon restart recovery.

## Interface

- `[SettingsPage.svelte]` - Default Svelte 5 page component (no `$props()`).
- `[settingsPanels.ts:SettingsPanelId]` - Exported union
  `"appearance" | "general" | "agent-directories" | "sync" | "tool-result-images" | "embeddings" | "recall" | "github" | "remote-access"`.
- `[settingsPanels.ts:movedSettingsPanels]` - Exported `Map<string, string>`
  redirecting `"language"`, `"date-ranges"`, and `"terminal"` to `"general"`.
- `[settingsPanels.ts:SettingsPanelMeta]` - Exported interface for category
  navigation metadata.
- `[settingsPanels.ts:settingsPanels]` - Exported function returning all 9
  localized panel metadata entries (mapping `"tool-result-images"` to Privacy
  & Storage metadata via `m.settings_privacy_storage_title()`).
- `[AgentDirSettings.svelte]`, `[AppearanceSettings.svelte]`,
  `[ArchiveContentSettings.svelte]`, `[DateRangeSettings.svelte]`,
  `[EmbeddingsSettings.svelte]`, `[GithubSettings.svelte]`,
  `[MessageColorPreview.svelte]`, `[PrivacyStorageSettings.svelte]`,
  `[RecallSettings.svelte]`, `[RemoteSettings.svelte]`,
  `[SyncSettings.svelte]`, `[ToolImageCleanup.svelte]` - Default Svelte 5
  panel components with no `$props()` or exports.
- `[GithubTokenForm.svelte:Props]` - Default Svelte 5 component accepting
  optional `{ onsaved?: () => void; autofocus?: boolean }`.
- `[LanguageSettings.svelte:beforeChange]` - Default Svelte 5 component
  accepting optional prop `beforeChange?: () => void`.
- `[RestartAction.svelte:notice]` & `[RestartAction.svelte:recoverySteps]` -
  Default Svelte 5 component accepting required `notice: string` and optional
  `recoverySteps?: boolean = true`.
- `[TerminalSettings.svelte:handOffDraft]` - Default Svelte 5 component
  exporting `handOffDraft(): void` to persist unsaved draft state across
  reload/navigation.

## Invariants

- `[SettingsPage.svelte:active]` & `[SettingsPage.svelte:settings-standalone]` -
  Resolves legacy panel IDs via `movedSettingsPanels`, normalizes
  NFD/diacritics for search filtering, keeps all panels mounted with `hidden`,
  gates settings behind error/loading/auth screens, and blocks Resync when
  `sync.readOnly` (hiding it when `sync.archiveOnly`).
- `[AgentDirSettings.svelte:busy]` & `[AgentDirSettings.svelte:clearScanDraft]`
  \- Disables mutations while any provider/home/scan save or
  `settings.readOnly` is active; rolls back optimistic `pendingDisabledAgents`
  on save failure; increments `fieldRevision[key]` to remount `TextInput` on
  reverted edits; rejects duplicates and empty edits; renders `"env"` scan
  dirs read-only.
- `[AppearanceSettings.svelte:currentMode]` &
  `[AppearanceSettings.svelte:roleColor]` - Maps `ui.highContrast` +
  `ui.theme` to high-contrast modes, validates chart palette with
  `isChartPalette`, includes `"custom"` preset only when active, and flags
  contrast warnings via `colorIssues(role, custom)`.
- `[ArchiveContentSettings.svelte:TOOL_RESULT_IMAGE_OPTIONS]` - Restricts
  options to `"keep" | "drop" | "offload"` and disables when
  `settings.saving || settings.readOnly`.
- `[PrivacyStorageSettings.svelte:save]` &
  `[PrivacyStorageSettings.svelte:missingFolders]` - Mounted by
  `SettingsPage.svelte` for `"tool-result-images"`; hosts
  `ArchiveContentSettings`, `ToolImageCleanup`, and `RestartAction` (when
  `settings.restartRequired` is true); edits `archive_content`
  (`"full" | "transcripts" | "usage"`), `result_content_blocked_categories`
  (disabled unless `shown.content === "full"`), and
  `sync_include_cwd_prefixes` (`"all" | "chosen"` requiring `>= 1` non-empty
  prefix); gates saves on `busy || missingFolders`
  (`settings.saving || settings.readOnly`) and increments `revision` to
  remount folder inputs on add/remove/discard/save.
- `[DateRangeSettings.svelte]` & `[MessageColorPreview.svelte]` - Explicit
  invariants: `None`.
- `[EmbeddingsSettings.svelte:schedule]` &
  `[EmbeddingsSettings.svelte:retryBuild]` - Embeds `SearchByMeaningControl`;
  polls every `2000` ms (`ACTIVE_POLL_MS`) while `running || settingUp`
  (`status?.setup?.busy || status?.setup?.installing`) and `60000` ms
  (`IDLE_POLL_MS`) when idle; requests generations with
  `{ omit_search_endpoint: true }` every `5` active polls or on completion
  (skipping `refreshGenerations()` when
  `next.setup?.enabled === false || next.setup?.busy || next.setup?.action === "turn-on"`);
  halts polling when `disposed`, `document.hidden`, or
  `unavailableReason !== null` (HTTP `501`); guards async reads with
  `LatestRead`; retries builds via
  `EmbeddingsService.postApiV1EmbeddingsBuild({})` while ignoring HTTP `409`
  and surfacing other errors via `showFlash`.
- `[GithubSettings.svelte]` & `[GithubTokenForm.svelte:handleSave]` -
  `GithubSettings` renders `settings.githubConfigured` status and embeds
  `GithubTokenForm`; `GithubTokenForm` ignores empty tokens or concurrent
  `settings.saving`, sets `settings.githubConfigured = true`, invokes
  `onsaved?.()` only while `mounted`, and reloads `settings.load()` if
  `settings.loading`.
- `[LanguageSettings.svelte:handleLocaleSelect]` - Validates against
  `SUPPORTED_LOCALES` and invokes `beforeChange?.()` only when switching
  locales.
- `[RecallSettings.svelte:test]` & `[RecallSettings.svelte:save]` - Mounted by
  `SettingsPage.svelte` for `"recall"`; disables controls when
  `!saved?.available || settings.readOnly || busy`
  (`saving || settings.restarting || testState === "testing"`); requires
  `testState === "works"` before enabling or saving edits (unless re-enabling
  the unchanged saved setup without a failed test); tests endpoints via
  `ConfigService.postApiV1ConfigRecallTest`; saves via
  `settings.save({ recall_extract })` (incrementing `toggleRevision` on
  failure); auto-restarts via `settings.restartDaemon(null)` when
  `settings.restartRequired && settings.restartSupported`.
- `[RemoteSettings.svelte:handleTestConnection]` &
  `[RemoteSettings.svelte:handleToggleRemote]` - Strips trailing slashes from
  `serverUrl`, serializes version checks with `LatestRead`, warns if
  `!supportsLiveSessionUpdates(data.api_version)`, clears auth token before
  clearing server URL on disconnect, syncs `pendingRequireAuth` via `$effect`
  when `!remoteToggling`, and persists `require_auth` via
  `settings.save({ require_auth })` while rendering `settings.authToken` with
  `@kenn-io/kit-ui` `CopyValue`.
- `[RestartAction.svelte:recoverySteps]` - Disables restart buttons while
  `settings.saving || settings.restarting`, branches across
  `!settings.restartSupported`, `settings.restartFailed`, and default restart
  state, and strips trailing punctuation from `settings.restartError`.
- `[SyncSettings.svelte:backgroundOptions]` & `[SyncSettings.svelte:choose]` -
  Parses Go duration strings (`durationSeconds`), filters background choices
  above `syncIdleAfter` (keeping `"0s"`), appends unknown saved durations, and
  holds optimistic `pending` state during save.
- `[TerminalSettings.svelte:edit]` & `[TerminalSettings.svelte:saveTerminal]` -
  Clears `draft` to `null` when matching `saved`, shows custom binary/args
  inputs only when `mode === "custom"`, normalizes empty strings to
  `undefined`, and clears `draft` only after `settings.load()` succeeds.
- `[ToolImageCleanup.svelte:writable]` & `[ToolImageCleanup.svelte:phase]` -
  Requires `!settings.readOnly && !isRemoteConnection()`; enforces mutual
  exclusion across `previewBusy` and `compactBusy`; requires
  `phase === "previewed" && preview.payloads > 0` before apply; freezes
  filters before `"remove"` confirmation modal; handles `403`/`501`
  (`deniedReason`) and `409`/`503`; guards awaits with `LatestRead` and
  `disposed`.

## Side Effects

- `[SettingsPage.svelte]` - Reads/writes auth token and server URL
  (`setAuthToken`, `setServerUrl`), calls `settings.load()`, calls
  `window.location.reload()`, mutates `router.replaceParams` and
  `ui.activeModal = "resync"`, scrolls `.kit-settings__scroll`, and attaches
  `overlayScrollbars`.
- `[AgentDirSettings.svelte]`, `[AppearanceSettings.svelte]`,
  `[ArchiveContentSettings.svelte]`, `[DateRangeSettings.svelte]`,
  `[PrivacyStorageSettings.svelte]`, `[SyncSettings.svelte]` - Call
  `settings.save(...)` or mutate `ui`, `messageColors`, and `yokedDates`
  stores; `AgentDirSettings` also attaches a `"pointerdown"` listener
  (`keepScanFocus`) calling `event.preventDefault()`; `PrivacyStorageSettings`
  also calls `tick()`.
- `[EmbeddingsSettings.svelte]` - Calls
  `EmbeddingsService.getApiV1EmbeddingsStatus`,
  `getApiV1EmbeddingsGenerations`, and `postApiV1EmbeddingsBuild`, surfaces
  errors via `showFlash`, manages `setTimeout` polling (`schedule`), and
  listens to `document` `"visibilitychange"`.
- `[GithubTokenForm.svelte]` & `[LanguageSettings.svelte]` - `GithubTokenForm`
  posts GitHub tokens via `ConfigService.postApiV1ConfigGithub` inside
  `settings.runMutation`, invokes `onsaved?.()`, and calls `settings.load()`
  if `settings.loading`; `LanguageSettings` updates active locale via
  `setLocale(locale)`.
- `[RecallSettings.svelte]` - Calls `ConfigService.postApiV1ConfigRecallTest`,
  `settings.save({ recall_extract })`, and `settings.restartDaemon(null)`.
- `[RemoteSettings.svelte]` - Calls `MetadataService.getApiV1Version`, saves
  `require_auth` via `settings.save`, writes server URL / auth token, and
  triggers `window.location.reload()` after `500` ms.
- `[RestartAction.svelte]` & `[TerminalSettings.svelte]` - Calls
  `settings.checkConnection()` / `settings.restartDaemon()`;
  `TerminalSettings` posts `ConfigService.postApiV1ConfigTerminal`, calls
  `settings.load()`, and mutates `history.state` via `history.replaceState`.
- `[ToolImageCleanup.svelte]` - Calls `DataService` endpoints
  (`postApiV1DataMigrateImagesPreview`, `postApiV1DataStripImagesPreview`,
  `postApiV1DataMigrateImages`, `postApiV1DataStripImages`,
  `postApiV1DataCompact`) and cancels `previewRead` on `onDestroy`.

## Verification

- Run: `npm --prefix frontend run test` and `npm --prefix frontend run check`
