# internal/activity

## Overview

Package `activity` implements backend-agnostic activity range resolution,
streaming interval aggregation, session concurrency/duration/token/cost
reporting, launcher/parent-title ancestor resolution, model-alias grouping, and
deterministic session pagination over storage-supplied metadata, interval
candidates, and usage rows. Storage backends (SQLite, PostgreSQL, ClickHouse)
stream ordered candidates or compact `SessionRuns` into the package's
single-pass sweep-line and fold pipelines without retaining raw intervals in
memory.

## Interface

- Query & Bucket Resolution (`query.go`, `activity.go`):
    - `type BucketUnit string` (`BucketMinute`, `BucketHour`, `BucketDay`,
      `BucketWeek`) `[query.go:BucketUnit]`
    - `type BucketSpec struct` (`Unit`, `NominalSeconds`) `[query.go:BucketSpec]`
    - `type QueryInput struct` (`Preset`, `Date`, `From`, `To`, `Timezone`,
      `BucketOverride`) `[query.go:QueryInput]`
    - `type Query struct` (`Timezone`, `Loc`, `RangeStart`, `RangeEnd`,
      `EffectiveEnd`, `Partial`, `Bucket`, `GapCapSeconds`) `[query.go:Query]`
    - `type BucketWindow struct` (`Start`, `End`) `[query.go:BucketWindow]`
    - `func ResolveQuery(input QueryInput, now time.Time) (Query, error)`
      `[query.go:ResolveQuery]`
    - `func ValidateResolvedQuery(q Query) error`
      `[query.go:ValidateResolvedQuery]`
    - `func ResolveBucket(start, end time.Time, override string, _ *time.Location) (BucketSpec, error)`
      `[query.go:ResolveBucket]`
    - `func BuildBuckets(start, end time.Time, spec BucketSpec, loc *time.Location) ([]BucketWindow, error)`
      `[query.go:BuildBuckets]`
    - `func QueryWindows(q Query) []BucketWindow` `[activity.go:QueryWindows]`
    - `func WindowIndex(windows []BucketWindow, t time.Time) int`
      `[activity.go:WindowIndex]`
- Core Inputs & Report Outputs (`activity.go`, `joint.go`, `streaming.go`,
  `runs.go`):
    - `type Params struct` (`RangeStart`, `RangeEnd`, `Loc`, `EffectiveEnd`,
      `Partial`, `GapCapSeconds`, `Bucket`, `Waiting`, `Evidence`)
      `[activity.go:Params]`
    - `type SessionMeta struct` (includes `GitBranch`) +
      `WithExplicitTitle(string) SessionMeta`, `ActivityCategory() string`
      `[activity.go:SessionMeta]`,
      `[activity.go:SessionMeta.WithExplicitTitle]`,
      `[activity.go:SessionMeta.ActivityCategory]`
    - `type ActivityEvent struct` `[activity.go:ActivityEvent]`
    - `type IntervalCandidate struct`, `type CandidateSource`,
      `type TranscriptMessage struct`, `type BucketMembership []uint64`
      (`Contains`, `Intersects`), `type CandidateArtifacts struct`
      `[streaming.go:IntervalCandidate]`, `[streaming.go:CandidateSource]`,
      `[streaming.go:TranscriptMessage]`, `[streaming.go:BucketMembership]`,
      `[streaming.go:CandidateArtifacts]`
    - `type Run struct`, `type RunSource`, `type RunSourceBackend interface`,
      `type SessionRuns struct`, `type SessionRunsWire`,
      `type SessionRunsBuilder struct`, `type SessionCandidates struct`
      `[runs.go:Run]`, `[runs.go:RunSource]`, `[runs.go:RunSourceBackend]`,
      `[runs.go:SessionRuns]`, `[runs.go:SessionRunsWire]`,
      `[runs.go:SessionRunsBuilder]`, `[runs.go:SessionCandidates]`
    - `type Report struct` (includes `ByBranch []BranchKeyMinutes`),
      `type Bucket struct`, `type ReportInterval struct`, `type Peak struct`,
      `type Totals struct`, `type KeyMinutes struct`,
      `type BranchKeyMinutes struct`, `type SessionRow struct`
      `[activity.go:Report]`, `[activity.go:Bucket]`,
      `[activity.go:ReportInterval]`, `[activity.go:Peak]`,
      `[activity.go:Totals]`, `[activity.go:KeyMinutes]`,
      `[activity.go:BranchKeyMinutes]`, `[activity.go:SessionRow]`
    - `type JointActivityCell struct` `[joint.go:JointActivityCell]`
- Aggregation, Pairing & Compact Runs (`activity.go`, `streaming.go`,
  `joint.go`, `runs.go`, `messagecounts.go`):
    - `func Aggregate(p Params, sessions []SessionMeta, activity []ActivityEvent, usage []UsageRow) (Report, error)`
      `[activity.go:Aggregate]`
    - `func EffectiveIntervalBounds(previous, current, start, end time.Time, gapCap time.Duration) (time.Time, time.Time, bool)`
      `[activity.go:EffectiveIntervalBounds]`
    - `func AggregateCandidates(...)`, `func AggregateCandidateSource(...)`,
      `func BuildCandidateArtifacts(...)`,
      `func BuildCandidateArtifactsFromSource(...)`,
      `func BuildCandidateArtifactsFromSourceWithSurvivorUsage(...)`
      `[streaming.go:AggregateCandidates]`,
      `[streaming.go:AggregateCandidateSource]`,
      `[streaming.go:BuildCandidateArtifacts]`,
      `[streaming.go:BuildCandidateArtifactsFromSource]`,
      `[streaming.go:BuildCandidateArtifactsFromSourceWithSurvivorUsage]`
    - `func AggregateCandidatesWithJointActivity(ctx context.Context, p Params, sessions []SessionMeta, candidates []IntervalCandidate, usage []UsageRow) (Report, error)`
      `[joint.go:AggregateCandidatesWithJointActivity]`
    - `func BuildRunArtifactsWithSurvivorUsage(ctx context.Context, p Params, sessions []SessionMeta, source RunSource, usage func() ([]UsageRow, error)) (CandidateArtifacts, error)`
      `[runs.go:BuildRunArtifactsWithSurvivorUsage]`
    - `func PairActivityEvents(...)`, `func AppendTranscriptPairs(...)`,
      `func MergeCandidateSlice(...)`,
      `func CandidateLess(a, b IntervalCandidate) bool`,
      `func SortRuns(runs []Run)` `[streaming.go:PairActivityEvents]`,
      `[streaming.go:AppendTranscriptPairs]`,
      `[streaming.go:MergeCandidateSlice]`, `[streaming.go:CandidateLess]`,
      `[runs.go:SortRuns]`
    - `func NewSessionRunsBuilder(gapCapSeconds float64) *SessionRunsBuilder` +
      `Add`, `AddPiece`, `Finish`,
      `SessionRuns.{Wire,GobEncode,GobDecode,Bytes,Runs,AppendClipped,AppendClippedBefore}`,
      `encodedSessionRuns.Restore` `[runs.go:NewSessionRunsBuilder]`,
      `[runs.go:SessionRunsBuilder.Add]`,
      `[runs.go:SessionRuns.AppendClippedBefore]`,
      `[runs.go:encodedSessionRuns.Restore]`
    - `func DeriveSessionRuns(...)`, `func GroupSessionCandidates(...)`,
      `func EachInParallel[W any](...)`, `func DeriveSessionRunsInParallel(...)`
      `[runs.go:DeriveSessionRuns]`, `[runs.go:GroupSessionCandidates]`,
      `[runs.go:EachInParallel]`, `[runs.go:DeriveSessionRunsInParallel]`
    - `type MessageAccumulator struct`,
      `func NewMessageAccumulator(q Query, artifacts *CandidateArtifacts) *MessageAccumulator`,
      `Add`, `AddSorted` `[messagecounts.go:MessageAccumulator]`,
      `[messagecounts.go:NewMessageAccumulator]`,
      `[messagecounts.go:MessageAccumulator.Add]`,
      `[messagecounts.go:MessageAccumulator.AddSorted]`
- Usage Deduplication, Attribution & Cost Settlement (`activity.go`,
  `session_usage.go`):
    - `type UsageRow struct`, `type SessionTokenCoverage struct`,
      `type SessionUsageRows struct`, `type UsageCostAllocation struct`,
      `type UsageDedupToken struct`, `type UsageIdentity struct`,
      `type UsageSelectionRow struct` `[activity.go:UsageRow]`,
      `[activity.go:SessionTokenCoverage]`, `[activity.go:SessionUsageRows]`,
      `[activity.go:UsageCostAllocation]`, `[activity.go:UsageDedupToken]`,
      `[activity.go:UsageIdentity]`, `[activity.go:UsageSelectionRow]`
    - `type UsagePrice struct`,
      `func SelectSessionUsageRows(ctx context.Context, rows []UsageRow, price func(int, int) (UsagePrice, error)) (*SessionUsageRows, error)`
      `[session_usage.go:UsagePrice]`,
      `[session_usage.go:SelectSessionUsageRows]`
    - `func UsageDataContributes(...) bool`, `func AllocateUsageCosts(...)`,
      `func AllocateUsageCostsContext(...)`
      `[activity.go:UsageDataContributes]`, `[activity.go:AllocateUsageCosts]`,
      `[activity.go:AllocateUsageCostsContext]`
    - `func AddUsageDedupToken(...)`, `func SessionUsageDedupTokenForRow(...)`,
      `func KeepSessionUsageRow(...)` `[activity.go:AddUsageDedupToken]`,
      `[activity.go:SessionUsageDedupTokenForRow]`,
      `[activity.go:KeepSessionUsageRow]`
    - `func ClaudeSnapshotSurvivorSelection(...)`,
      `func ClaudeSnapshotSurvivorSelectionContext(...)`,
      `func CanonicalSessionTokenCoverageContext(...)`,
      `func UsageSurvivorSelection(...)`,
      `func UsageSurvivorSelectionForSessions(...)`,
      `func SelectUsageSurvivorsForSessions(...)`
      `[activity.go:ClaudeSnapshotSurvivorSelection]`,
      `[activity.go:ClaudeSnapshotSurvivorSelectionContext]`,
      `[activity.go:CanonicalSessionTokenCoverageContext]`,
      `[activity.go:UsageSurvivorSelection]`,
      `[activity.go:UsageSurvivorSelectionForSessions]`,
      `[activity.go:SelectUsageSurvivorsForSessions]`
- Report Orchestration, Launchers, Model Aliases & Paging (`report_base.go`,
  `launchers.go`, `modelaliases.go`, `reportartifacts.go`, `activity.go`):
    - `type ReportBackend interface`, `type ConcurrentUsageBackend interface`,
      `type EvidenceBackend interface`, `type LauncherBackend interface`
      `[report_base.go:ReportBackend]`,
      `[report_base.go:ConcurrentUsageBackend]`,
      `[report_base.go:EvidenceBackend]`, `[launchers.go:LauncherBackend]`
    - `type Launcher struct`, `type Launchers struct`,
      `func ResolveLaunchers(...) (Launchers, error)` `[launchers.go:Launcher]`,
      `[launchers.go:Launchers]`, `[launchers.go:ResolveLaunchers]`
    - `func BuildReportArtifacts(...)`, `func ReportWithSessions(...)`,
      `func ReportProgress(...)`, `func ProjectLabels(...)`,
      `func SanitizeProjectLabels(...)`, `func ApplyModelAliases(...)`
      `[report_base.go:BuildReportArtifacts]`,
      `[report_base.go:ReportWithSessions]`, `[report_base.go:ReportProgress]`,
      `[report_base.go:ProjectLabels]`, `[activity.go:SanitizeProjectLabels]`,
      `[modelaliases.go:ApplyModelAliases]`
    - `const DefaultSessionPageLimit = 200`, `const MaxSessionPageLimit = 500`,
      `type ProgressPhase string`, `type SessionSort string`,
      `type Progress struct`, `type ProgressFunc`, `type SourceProbe struct`,
      `type SessionPageOptions struct`, `type BucketRange struct`,
      `type SessionPageOptionPresence struct`, `type SessionPage struct`
      `[reportartifacts.go:DefaultSessionPageLimit]`,
      `[reportartifacts.go:MaxSessionPageLimit]`,
      `[reportartifacts.go:ProgressPhase]`, `[reportartifacts.go:SessionSort]`,
      `[reportartifacts.go:Progress]`, `[reportartifacts.go:SourceProbe]`,
      `[reportartifacts.go:SessionPageOptions]`,
      `[reportartifacts.go:SessionPage]`
    - `func NormalizeSessionPageOptions(...)`,
      `func ResolveSessionPageOptions(...)`, `func PageSessions(...)`,
      `func OrderSessions(...)`, `func PageSessionsFromOrder(...)`,
      `func ArtifactDigest(...)`, `func EstimatedArtifactBytes(...)`
      `[reportartifacts.go:NormalizeSessionPageOptions]`,
      `[reportartifacts.go:ResolveSessionPageOptions]`,
      `[reportartifacts.go:PageSessions]`, `[reportartifacts.go:OrderSessions]`,
      `[reportartifacts.go:PageSessionsFromOrder]`,
      `[reportartifacts.go:ArtifactDigest]`,
      `[reportartifacts.go:EstimatedArtifactBytes]`

## Invariants

- **Query & bucket bounds**: `ResolveQuery` and `ValidateResolvedQuery` enforce
  `RangeStart < RangeEnd`, span `<= 365*24h`, at most `2000` buckets,
  `GapCapSeconds == 300.0`, `Bucket` in
  `{5m (300s), 15m (900s), 1h (3600s), 1d (86400s), 1w (604800s)}`, and
  `EffectiveEnd` clamped into `[RangeStart, RangeEnd]` matching
  `Partial == (EffectiveEnd < RangeEnd)` `[query.go:ResolveQuery]`,
  `[query.go:ValidateResolvedQuery]`.
- **Monotonic candidate stream**: Candidate streams must arrive sorted by
  `(Start.UnixMicro(), SessionID, StartOrdinal)` ascending (`CandidateLess`);
  `buildIntervalArtifacts` rejects decreasing `iv.start` regressions with an
  error to enforce non-decreasing order, and `MergeCandidateSlice` yields
  `extra` items strictly before `source` items so `source` wins ties
  `[streaming.go:CandidateLess]`, `[streaming.go:buildIntervalArtifacts]`,
  `[streaming.go:MergeCandidateSlice]`.
- **Half-open intervals & disjoint session categories**: All range/bucket checks
  and sweep-line windows use `[Start, End)` half-open intervals; session
  category precedence is strictly `IsSubagent` > `IsAutomated` >
  `interactive`, ensuring category totals sum to `Totals.Sessions`
  `[activity.go:EffectiveIntervalBounds]`,
  `[activity.go:SessionMeta.ActivityCategory]`, `[activity.go:Totals]`.
- **Usage sorting & Claude survivor selection**: `UsageRow` inputs must arrive
  in `(ts, session_id, COALESCE(message_ordinal, -1))` order
  `[activity.go:UsageRow]`. In-range filtering
  (`start <= t < end && t < effEnd`) happens before snapshot selection so
  out-of-range rows cannot claim keys `[activity.go:usageSelection]`. Claude
  rows group by `(ClaudeMessageID, ClaudeRequestID)` selecting the fullest
  `OutputTokens` snapshot with earliest-session attribution and
  `max(WebSearchRequests)` `[activity.go:claudeSnapshotSelectionContext]`.
- **Cost settlement & money error propagation**: When a session has
  `SessionCost != nil`, the last carrier sets the session cost apportioned by
  catalog-cost weights across contributing rows (or directly onto the carrier
  if none contribute), and `money.Add` overflow/currency errors propagate out
  of aggregation and model aliasing `[activity.go:AllocateUsageCostsContext]`,
  `[activity.go:applyUsageRows]`, `[modelaliases.go:mergeAliasedModels]`.
- **Non-mutating aliasing & deterministic paging**: `ApplyModelAliases` clones
  `SessionRow` and `Models` slices before remapping rather than mutating
  cached inputs `[modelaliases.go:ApplyModelAliases]`. `OrderSessions` keeps
  `nil` timings at the end regardless of `"asc"`/`"desc"` and tie-breaks by
  `SessionID` ascending `[reportartifacts.go:OrderSessions]`.
- **Compact `SessionRuns` bounds**: `encodedSessionRuns.Restore` and
  `SessionRuns.GobDecode` enforce strictly monotonic non-overlapping
  `[first, last]` indices within `len(Bounds)`
  `[runs.go:encodedSessionRuns.Restore]`, `[runs.go:SessionRuns.GobDecode]`.
- **Non-context wrappers panic on error**: `AllocateUsageCosts`,
  `ClaudeSnapshotSurvivorSelection`, and `UsageSurvivorSelection` panic if
  their underlying `Context` variant returns an error
  `[activity.go:AllocateUsageCosts]`,
  `[activity.go:ClaudeSnapshotSurvivorSelection]`,
  `[activity.go:UsageSurvivorSelection]`.

## Side Effects

- **Concurrency & goroutines**: `EachInParallel` / `DeriveSessionRunsInParallel`
  spawns up to `runtime.GOMAXPROCS(0)` workers via `errgroup.WithContext` with
  atomic chunk claiming `[runs.go:EachInParallel]`,
  `[runs.go:DeriveSessionRunsInParallel]`; `BuildReportArtifacts` spawns a
  concurrent usage-query goroutine when
  `ConcurrentUsageBackend.ActivityReportSecondRead` succeeds, synchronized
  with `context.WithCancelCause` and a `ready` channel
  `[report_base.go:BuildReportArtifacts]`.
- **Caller callbacks & storage queries**: `BuildReportArtifacts` and
  `ResolveLaunchers` invoke backend query/load callbacks and progress hooks
  (`onProgress`), and `SelectSessionUsageRows` invokes the per-row `price`
  callback `[report_base.go:BuildReportArtifacts]`,
  `[launchers.go:ResolveLaunchers]`,
  `[session_usage.go:SelectSessionUsageRows]`.
- **TZ database lookup**: `loadLocation` calls `time.LoadLocation` for
  non-empty, non-UTC timezones `[query.go:loadLocation]`.
- **In-place mutations**: `SanitizeProjectLabels` (mutates
  `report.ByProject[i].{ProjectKey,Key}`,
  `report.ByBranch[i].{ProjectKey,Project}`, and
  `report.BySession[i].{Title,ProjectKey,Project}` in place),
  `MessageAccumulator.{Add,AddSorted}`, `ApplyModelAliases`, and
  `buildIntervalArtifacts` mutate target `Report`/`CandidateArtifacts`
  structs; `buildSessionsTableFromDedupedUsage` sorts `sessions` in place and
  `DeriveSessionRunsInParallel` sorts `SessionCandidates.Pairs` in place
  `[activity.go:SanitizeProjectLabels]`,
  `[activity.go:buildSessionsTableFromDedupedUsage]`,
  `[messagecounts.go:MessageAccumulator.Add]`,
  `[modelaliases.go:ApplyModelAliases]`,
  `[runs.go:DeriveSessionRunsInParallel]`.

## Verification

- Run: `go test -tags fts5 ./internal/activity`
