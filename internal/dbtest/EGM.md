# internal/dbtest

## Overview

Package `dbtest` provides shared test-database lifecycle utilities, fixture
seeding helpers, and cross-backend store parity assertions for SQLite archives
and mirror stores (`db.Store`, `db.CommitLinkReader`, `db.VectorSearcher`)
`[dbtest.go:OpenTestDB]`.

## Interface

- Lifecycle & File Utilities:
    - `Ptr[T any](v T) *T` `[dbtest.go:Ptr]`
    - `FullRebuildVersion() int` `[dbtest.go:FullRebuildVersion]`
    - `WriteTestFile(t *testing.T, path string, content []byte)`
      `[dbtest.go:WriteTestFile]`
    - `MkdirTempWithCleanup(tb testing.TB) string`
      `[dbtest.go:MkdirTempWithCleanup]`
    - `OpenTestDB(tb testing.TB) *db.DB` `[dbtest.go:OpenTestDB]`
    - `OpenTestDBAt(tb testing.TB, path string) *db.DB` `[dbtest.go:OpenTestDBAt]`
    - `EnsureTestDBAt(tb testing.TB, path string)` `[dbtest.go:EnsureTestDBAt]`
- Core Session, Message, Usage & Vector Helpers:
    - `SeedMessages(t *testing.T, d *db.DB, msgs ...db.Message)`
      `[dbtest.go:SeedMessages]`
    - `UserMsg(sid string, ordinal int, content string) db.Message`
      `[dbtest.go:UserMsg]`
    - `UserMessagesf(sid string, count int, format string) []db.Message`
      `[dbtest.go:UserMessagesf]`
    - `AsstMsg(sid string, ordinal int, content string) db.Message`
      `[dbtest.go:AsstMsg]`
    - `SeedSession(t *testing.T, d *db.DB, id, project string, opts ...func(*db.Session))`
      `[dbtest.go:SeedSession]`
    - `WithMessageCount(n int) func(*db.Session)` `[dbtest.go:WithMessageCount]`
    - `WithMessageCounts(total, user int) func(*db.Session)`
      `[dbtest.go:WithMessageCounts]`
    - `SeedSessionWithMessages(t *testing.T, d *db.DB, id, project string, msgs []db.Message, opts ...func(*db.Session))`
      `[dbtest.go:SeedSessionWithMessages]`
    - `SeedUsageGroups(t *testing.T, conn *sql.DB)` `[dbtest.go:SeedUsageGroups]`
    - `AssertUsageGroups(t *testing.T, store db.Store)`
      `[dbtest.go:AssertUsageGroups]`
    - `SemanticSearch(ctx context.Context, s db.VectorSearcher, query string, limit int) ([]db.VectorHit, error)`
      `[dbtest.go:SemanticSearch]`
- Antigravity Title Fixtures:
    - `AntigravityTitleID` (`"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"`)
      `[antigravity.go:AntigravityTitleID]`
    - `WriteAntigravityTitleTranscript(t *testing.T, root, content string) string`
      `[antigravity.go:WriteAntigravityTitleTranscript]`
    - `SetAntigravityTitle(t *testing.T, root string, title any) string`
      `[antigravity.go:SetAntigravityTitle]`
    - `SetAntigravityTitleFor(t *testing.T, root, id string, title any) string`
      `[antigravity.go:SetAntigravityTitleFor]`
- Commit Link Fixtures & Parity Assertions:
    - `SeedCommitLinks(t *testing.T, d *db.DB)`
      `[commit_links.go:SeedCommitLinks]`
    - `AssertCommitLinkParity(t *testing.T, local *db.DB, store db.CommitLinkReader)`
      `[commit_links.go:AssertCommitLinkParity]`
    - `AssertRetainedCommitLinkScope(t *testing.T, local *db.DB, reader func() db.CommitLinkReader, push func(projects, exclude []string))`
      `[commit_links.go:AssertRetainedCommitLinkScope]`
    - `AssertTrailerIncrementalPush(t *testing.T, local *db.DB, reader func() db.CommitLinkReader, push func())`
      `[commit_links.go:AssertTrailerIncrementalPush]`
    - `AssertRetainedCommitLink(t *testing.T, reader db.CommitLinkReader, want bool)`
      `[commit_links.go:AssertRetainedCommitLink]`
    - `SeedRetainedCommitLink(t *testing.T, d *db.DB, id, sha string)`
      `[commit_links.go:SeedRetainedCommitLink]`
    - `RebuildCommitArchive(t *testing.T, source *db.DB, policy config.ArchiveContent) *db.DB`
      `[commit_links.go:RebuildCommitArchive]`
    - `AssertSharedCommitLinks(t *testing.T, reader db.CommitLinkReader, shared int, distinct ...string)`
      `[commit_links.go:AssertSharedCommitLinks]`
- Recorded Cost & Session Total Fixtures:
    - `RecordedCostDay` (`"2026-08-12"`), `RecordedCostDailyTotal` (`19500`),
      `SessionTotalSessionID` (`"rc-session-total"`), `RecordedCostCase`,
      `RecordedCostCases` `[recorded_cost.go:RecordedCostCases]`
    - `SeedRecordedCostSessions(tb testing.TB, local *db.DB)`
      `[recorded_cost.go:SeedRecordedCostSessions]`
    - `AssertRecordedCostUsage(t *testing.T, store db.Store)`
      `[recorded_cost.go:AssertRecordedCostUsage]`
    - `SessionUsageTotalFixture() *db.SessionUsageTotal`
      `[recorded_cost.go:SessionUsageTotalFixture]`
    - `SeedSessionUsageTotal(tb testing.TB, local *db.DB)`
      `[recorded_cost.go:SeedSessionUsageTotal]`
    - `AssertSessionUsageTotal(t *testing.T, store db.Store)`
      `[recorded_cost.go:AssertSessionUsageTotal]`
- Search, Annotations, Exclusions, Tool & Trends Fixtures:
    - `SeedDialogueSearch(t *testing.T, d *db.DB)`,
      `AssertDialogueSearchParity(t *testing.T, archive, mirror db.Store, modes ...string)`
      `[dialogue_search.go:SeedDialogueSearch]`,
      `[dialogue_search.go:AssertDialogueSearchParity]`
    - `SeedLexicalScope(t *testing.T, d *db.DB)`,
      `AssertLexicalScope(t *testing.T, store db.Store)`,
      `AssertHybridKeywordOnlyScope(t *testing.T, store db.Store)`
      `[lexical_scope.go:SeedLexicalScope]`,
      `[lexical_scope.go:AssertLexicalScope]`,
      `[lexical_scope.go:AssertHybridKeywordOnlyScope]`
    - `NameSearchProject` (`"name-search"`),
      `SeedNameSearch(t *testing.T, d *db.DB)`,
      `AssertNameSearch(t *testing.T, store db.Store)`
      `[name_search.go:NameSearchProject]`, `[name_search.go:SeedNameSearch]`,
      `[name_search.go:AssertNameSearch]`
    - `SeedRawSuffix(t *testing.T, d *db.DB)`,
      `TrashRawSuffix(t *testing.T, d *db.DB)`,
      `AssertRawSuffix(t *testing.T, store db.Store)`
      `[raw_suffix.go:SeedRawSuffix]`, `[raw_suffix.go:TrashRawSuffix]`,
      `[raw_suffix.go:AssertRawSuffix]`
    - `AnnotatedLauncherID`, `AnnotatedWorkerID`, `AnnotatedOtherID`,
      `AnnotatedPlainID`, `AnnotatedPRLink(repo string, number int) db.PRLink`,
      `SeedSessionAnnotations(t *testing.T, d *db.DB)`,
      `AssertSessionAnnotationParity(t *testing.T, archive, mirror db.Store)`,
      `SeedPushPRSession(t *testing.T, d *db.DB)`,
      `ResolvePushPRSession(t *testing.T, d *db.DB)`
      `[session_annotations.go:SeedSessionAnnotations]`
    - `SeedSessionExclusions(t *testing.T, d *db.DB)`,
      `AssertSessionExclusionCounts(t *testing.T, store db.Store)`
      `[session_exclusions.go:SeedSessionExclusions]`,
      `[session_exclusions.go:AssertSessionExclusionCounts]`
    - `UsagePinEmptyID`, `UsagePinMessagesID`, `UsagePinEventsID`,
      `UsagePinGrowingID`, `SeedSessionUsagePins(t *testing.T, d *db.DB)`,
      `GrowSessionUsagePin(t *testing.T, d *db.DB)`,
      `AssertSessionUsagePins(t *testing.T, store db.Store)`,
      `AssertGrownSessionUsagePin(t *testing.T, store db.Store)`
      `[session_usage.go:SeedSessionUsagePins]`
    - `SeedToolFilters(t *testing.T, d *db.DB)`,
      `AssertToolFilters(t *testing.T, store db.Store)`
      `[tool_filters.go:SeedToolFilters]`, `[tool_filters.go:AssertToolFilters]`
    - `SeedToolSequencesExample(t *testing.T, d *db.DB, sessionID string, options ...func(*db.Session))`,
      `SeedToolSequencesParity(t *testing.T, d *db.DB) []string`,
      `ToolSequencesExampleMessages(sessionID string) []db.Message`
      `[tool_sequences.go:SeedToolSequencesParity]`
    - `SeedTrendsWindow(t *testing.T, d *db.DB)`,
      `AssertTrendsWindow(t *testing.T, store db.Store)`,
      `AssertTrendsPartsReuse(t *testing.T, open func(bool) db.Store, change func(string))`,
      `ChangeTrendsWindow(t *testing.T, d *db.DB, action string)`
      `[trends_window.go:SeedTrendsWindow]`,
      `[trends_window.go:AssertTrendsPartsReuse]`
    - `SeedWordSearch(t *testing.T, d *db.DB)`,
      `AssertMirrorWordAccents(t *testing.T, store db.Store)`,
      `AssertExplicitMirrorFTS(t *testing.T, store db.Store, modes ...string)`,
      `AssertWordSearch(t *testing.T, store db.Store)`
      `[word_search.go:SeedWordSearch]`, `[word_search.go:AssertWordSearch]`
- T3 State Fixtures:
    - `T3Delegate`,
      `WriteT3Delegations(t *testing.T, path, parentNativeID string, children map[string]T3Delegate)`
      `[t3_state.go:T3Delegate]`, `[t3_state.go:WriteT3Delegations]`

## Invariants

- `EnsureTestDBAt` leaves an existing file at `path` untouched; if template copy
  fails, `ensureTestDBAtWith` deletes `path`, `path-wal`, and `path-shm` and
  creates a fresh DB via `db.Open` `[dbtest.go:EnsureTestDBAt]`,
  `[dbtest.go:ensureTestDBAtWith]`.
- `buildTestDBTemplate` checkpoints WAL with a 30s timeout on a best-effort
  basis and logs failures to `os.Stderr` `[dbtest.go:buildTestDBTemplate]`.
- `MkdirTempWithCleanup` calls `runtime.GC()` and polls `os.RemoveAll` for up to
  10s (every 25ms) in `tb.Cleanup` to allow SQLite finalizers to release
  handles `[dbtest.go:MkdirTempWithCleanup]`.
- `SeedSession` applies defaults (`Machine: "local"`, `Agent: "claude"`,
  `MessageCount: 1`) before running `opts` `[dbtest.go:SeedSession]`.
- `AssertRecordedCostUsage` requires `GetSessionUsage`,
  `db.SummarizeRecordedCost`, `GetSessionUsageRows` (when implemented),
  `GetDailyUsage`, `GetTopSessionsByCost`, and `GetActivityReport` to agree on
  `RecordedCostCases` and `RecordedCostDailyTotal`
  `[recorded_cost.go:AssertRecordedCostUsage]`.
- `AssertSessionUsageTotal` requires `SessionTotal` to remain distinct from
  `Cost.Microdollars` and `GetDailyUsage` totals
  `[recorded_cost.go:AssertSessionUsageTotal]`.
- `AssertSessionExclusionCounts` expects `ExclusionCounts` on page 1 when
  exclusions are active and `nil` on subsequent cursor pages or when all
  categories are included
  `[session_exclusions.go:AssertSessionExclusionCounts]`.
- `ChangeTrendsWindow` accepts only `"rewrite"`, `"delete"`, or `"restore"` and
  fails the test otherwise `[trends_window.go:ChangeTrendsWindow]`.
- `AssertExplicitMirrorFTS` defaults empty `modes` to
  `[]string{"fts", "hybrid"}` `[word_search.go:AssertExplicitMirrorFTS]`.

## Side Effects

- Filesystem I/O: creates/removes temp directories and template DB copies
  (`0o600`/`0o644`/`0o755`) and writes Antigravity transcripts
  `[dbtest.go:WriteTestFile]`, `[dbtest.go:copyTestDBTemplate]`,
  `[antigravity.go:WriteAntigravityTitleTranscript]`.
- Database lifecycle & mutations: opens/closes `*db.DB` instances (with
  `tb.Cleanup(d.Close)`), opens standalone `sqlite3` DBs
  (`conversation_summaries` and synthetic T3 state DBs at `path` initialized
  with `testutil.T3StateSchema` and `orchestration_v2_projection_*` rows), and
  writes/deletes/replaces sessions, messages, usage events, pricing rows,
  labels, external parents, PR links, and commit links
  `[dbtest.go:OpenTestDBAt]`, `[antigravity.go:SetAntigravityTitleFor]`,
  `[t3_state.go:WriteT3Delegations]`, `[commit_links.go:SeedCommitLinks]`,
  `[recorded_cost.go:SeedRecordedCostSessions]`.
- Process-global state: initializes and caches the template DB bytes once via
  `sync.Once` (`testDBTemplateOnce`), toggles `db.SetTrendPartsReadObserver`
  in `AssertTrendsPartsReuse` (restored via `t.Cleanup`), and triggers
  `runtime.GC()` during cleanup `[dbtest.go:copyTestDBTemplate]`,
  `[dbtest.go:MkdirTempWithCleanup]`,
  `[trends_window.go:AssertTrendsPartsReuse]`.
- DB reads & test execution: all `Assert*` functions and `SemanticSearch` query
  `db.Store`/`db.CommitLinkReader`/`db.VectorSearcher`, spawn `t.Run`
  subtests, and record test assertions `[dbtest.go:AssertUsageGroups]`,
  `[dbtest.go:SemanticSearch]`.

## Verification

- Run: `go test -tags fts5 ./internal/dbtest`
