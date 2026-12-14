# frontend/src/lib/components

## Overview

Svelte 5 UI components, page views, modals, and view-model helpers organized by
feature area (`activity`, `analytics`, `command-palette`, `content`, `data`,
`debug`, `filters`, `friction`, `import`, `layout`, `modals`, `pinned`,
`quality`, `recall`, `recentedits`, `settings`, `shared`, `sidebar`, `system`,
`trash`, and `usage`).

## Subdirectories & Boundaries

- `activity`: [./activity/EGM.md](./activity/EGM.md) - Activity report workspace
  (`ActivityPage`, `SummaryCards`, `ConcurrencyTimeline`, `SessionsTable`,
  `Breakdowns`, `ActivityInsight`) displaying concurrency, active/idle
  durations, cost, and session breakdowns.
- `analytics`: [./analytics/EGM.md](./analytics/EGM.md) - Session Analytics
  dashboard (`AnalyticsPage`), shared stat/status primitives, `heatmapRamp`,
  and analytics panels (timeline, heatmaps, velocity, shape, tool usage,
  skills, health, outcomes).
- `command-palette`: [./command-palette/EGM.md](./command-palette/EGM.md) -
  Modal `CommandPalette` launcher, `SemanticSetupHelp` inline embeddings
  assistant, and `semanticSetupRetries` ledger.
- `content`: [./content/EGM.md](./content/EGM.md) - Virtualized transcript list
  (`MessageList`), message/tool/subagent/vitals/recall/signal/docbank
  renderers, `EmptyArchivePanel`, in-session find (`SessionFindView`,
  `SessionFindBar`, `FindResultsList`, `FindOverviewRail`), and scroll
  settling helpers.
- `data`: [./data/EGM.md](./data/EGM.md) - Data management workspace
  (`DataPage`, `ProjectInventoryTable`, single/batch reclassification
  workspaces and editors, session previews, and `WorktreeMappingRules`).
- `debug`: [./debug/EGM.md](./debug/EGM.md) - Performance diagnostics overlay
  (`PerfDebugPanel`) rendering slowest operations and recent fetch timing
  samples.
- `filters`: [./filters/EGM.md](./filters/EGM.md) - Session and usage filter
  popover (`SessionFilterControl`) and active filter chips
  (`SessionActiveFilters`).
- `friction`: [./friction/EGM.md](./friction/EGM.md) - Friction digest workspace
  (`FrictionPage`), digest sections, review summary panel,
  `FrictionIssueControl`, `SessionFrictionFindings`, and formatting helpers.
- `import`: [./import/EGM.md](./import/EGM.md) - `ImportModal` dialog for
  Claude.ai/ChatGPT archive imports, Chrome extension / desktop relay browser
  sync, and ChatGPT project scope selection.
- `layout`: [./layout/EGM.md](./layout/EGM.md) - Application shell and session
  header chrome (`ThreeColumnLayout`, `AppHeader`, `StatusBar`,
  `SessionBreadcrumb`, `SessionOpenMenu`, `SessionUsageStats`,
  `SessionSignalPanels`, `SessionPromptPicker`, `TranscriptControls`,
  `TranscriptViewMenu`, `ProjectTypeahead`, `SidebarToggleButton`).
- `modals`: [./modals/EGM.md](./modals/EGM.md) - Self-contained modal dialogs
  (`AboutModal`, `ConfirmDeleteModal`, `GoToSessionModal`, `PublishModal`,
  `ResyncModal`, `ShortcutsModal`, `UpdateModal`).
- `pinned`: [./pinned/EGM.md](./pinned/EGM.md) - `PinnedPage` library view for
  browsing, copying, navigating to, and unpinning pinned messages.
- `quality`: [./quality/EGM.md](./quality/EGM.md) - `QualityPage` workspace,
  pure pattern/summary/recommendation builders (`qualityPatterns`),
  `QualityPatternCard`, `SignalEvidence` state, and `QualityEvidencePanel`
  drawer.
- `recall`: [./recall/EGM.md](./recall/EGM.md) - `RecallPage` workspace hosting
  `RecallCorpusPanel`, `GeneratedInsightsPanel`, and
  `ToolEffectivenessReport`.
- `recentedits`: [./recentedits/EGM.md](./recentedits/EGM.md) -
  `RecentEditsPage` virtualized file-edit library with `columnWidths`
  persistence.
- `settings`: [./settings/EGM.md](./settings/EGM.md) - `SettingsPage` container,
  `settingsPanels` metadata registry, and 16 panel/sub-panel `.svelte`
  components for appearance, general preferences, agent folders, sync, privacy
  & storage (`PrivacyStorageSettings`, `ArchiveContentSettings`,
  `ToolImageCleanup`), embeddings, recall (`RecallSettings`), GitHub
  (`GithubSettings`, `GithubTokenForm`), remote access, and daemon restart.
- `shared`: [./shared/EGM.md](./shared/EGM.md) - Shared UI primitives,
  `@kenn-io/kit-ui` wrappers, SVG chart pattern helpers, and pure local
  date-range selection utilities.
- `sidebar`: [./sidebar/EGM.md](./sidebar/EGM.md) - Virtualized sidebar session
  tree/list (`SessionList`, `SessionItem`) and `session-list-utils`
  grouping/keyboard helpers.
- `system`: [./system/EGM.md](./system/EGM.md) - `SystemBoundaryCard` rendering
  localized system boundary labels and collapsible raw content.
- `trash`: [./trash/EGM.md](./trash/EGM.md) - `TrashPage` library view for
  inspecting, restoring, and permanently deleting soft-deleted sessions.
- `usage`: [./usage/EGM.md](./usage/EGM.md) - `UsagePage` analytics workspace
  with cost/token pickers, KPI cards, daily stacked time-series chart,
  zoomable `Treemap` attribution, cache efficiency, top sessions, and pairwise
  comparison.
