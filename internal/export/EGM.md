# internal/export

## Overview

Package `export` defines versioned JSON export contracts, JCS canonical JSON
digesting, export-time model pricing resolution and proportional cost
allocation, deterministic project/worktree identity derivation (with macOS
TCC/automount probe classification), immutable UTC-hour/day reporting
finalization, and Anthropic web-search fee math `[types.go:PricingBlock]`,
`[canonical_json.go:MarshalCanonical]`, `[pricing.go:PricingResolver]`,
`[project_identity.go:ResolveProjectReference]`,
`[reporting.go:FinalizeReportingHour]`, `[reporting_joint.go:ReportingJoint]`,
`[websearch.go:WebSearchFee]`.

## Interface

- Schema Versions & Shared DTOs:
    - `UsageDailySchemaVersion`, `ActivityReportSchemaVersion`,
      `SessionSummarySchemaVersion`, `SessionSummaryIDOrderSchemaVersion`
      `[types.go:UsageDailySchemaVersion]`
    - `CostSource` (`CostSourceComputed`, `CostSourceReported`,
      `CostSourceMixed`), `ProjectResolution`, `ProjectKind`,
      `WorktreeRelationship`, `CheckoutState`, `SessionClassification`
      `[types.go:CostSource]`, `[types.go:ProjectResolution]`
    - `PricingBlock`, `PricingFallback`, `ModelPricingProvenance`,
      `EffectiveModelRate`, `PricingBand`, `PricingApplication`,
      `AppliedPricingBand` `[types.go:PricingBlock]`
    - `IdentityScope`, `ProjectIdentity`, `StoredProjectIdentity`,
      `WorktreeReference`, `CheckoutReference`, `ProjectReference`,
      `RemoteSelection`, `ProjectMapEntry`, `ProjectIdentityInput`,
      `ProjectIdentityObservation`, `SessionExportCursor`, `SessionExportError`
      `[types.go:ProjectReference]`
- Canonical JSON & Web Search Fees:
    - `EffectivePricingDigest(rows []EffectivePricingRow) (string, error)`
      `[canonical_json.go:EffectivePricingDigest]`
    - `MarshalCanonical(v any) ([]byte, error)`,
      `DigestCanonical(v any) (string, error)`
      `[canonical_json.go:MarshalCanonical]`,
      `[canonical_json.go:DigestCanonical]`
    - `WebSearchRequestMicrodollars`,
      `WebSearchFee(requests int) (money.Money, error)`,
      `AddWebSearchFee(cost money.Money, requests int) (money.Money, error)`
      `[websearch.go:WebSearchFee]`
- Pricing Resolution & Cost Allocation:
    - `PricingRowSource` (`PricingRowSourceCustom`, `PricingRowSourceFetched`,
      `PricingRowSourceEmbedded`), `ModelRates`, `EffectivePricingRow`,
      `PricingLookup`, `PricingResolver`, `UsageRate`, `PricingRecord`
      `[pricing.go:PricingResolver]`
    - `NewPricingResolver`, `NewPricingResolverWithDigest`, `CombinedCostSource`,
      `AllocateCostByWeight`, `AllocateCostByWeightContext`
      `[pricing.go:NewPricingResolver]`,
      `[pricing.go:AllocateCostByWeightContext]`
    - Methods on `ModelRates`, `*PricingResolver` (`Copy`, `Lookup`, `Resolve*`,
      `ResolveBilled*`, `DependencyFingerprint`, `Record*`, `BuildBlock`,
      `UsageRateAt`, `PriceChanges`, `RecordedCounts`, `ReplayRecordedCounts`),
      and `UsageRate.Equal` `[pricing.go:PricingResolver.ResolveAt]`,
      `[pricing.go:PricingResolver.BuildBlock]`
- Project Identity & Probe Safety:
    - `ProjectIdentityKeySourceGitRemote`, `ProjectIdentityKeySourceRootPath`,
      `LocalRepositoryLabel`, `LocalPathProbeClass` (`LocalPathProbeSafe`,
      `LocalPathProbeProtectedUserData`, `LocalPathProbeAutomountNamespace`)
      `[project_identity.go:LocalPathProbeClass]`
    - `NormalizeGitRemote`, `SanitizeGitRemoteForStorage`,
      `WithRecordedGitRemote`, `SanitizeStoredProjectIdentityObservation`,
      `SelectRemote`, `ResolveRemoteSelection`, `SafeProjectDisplayLabel`
      `[project_identity.go:NormalizeGitRemote]`,
      `[project_identity.go:ResolveRemoteSelection]`
    - `ResolveProjectReference`, `ResolveProjectReferenceFromObservation`,
      `AggregateIdentityScope`, `LegacySharedStoreIdentityScope`,
      `BuildProjectIdentity`, `BuildStoredProjectIdentity`,
      `ProjectCatalogIdentity`, `BuildProjectsMap`, `BuildProjectsMapWithScope`,
      `ProjectMapForWire`, `ProjectKeyForEntry`, `ProjectRepositoryPath`,
      `RepositoryTouchReference`, `WithholdLocalTouchEvidence`
      `[project_identity.go:ResolveProjectReference]`,
      `[project_identity.go:BuildProjectsMapWithScope]`,
      `[project_identity.go:ProjectRepositoryPath]`,
      `[project_identity.go:WithholdLocalTouchEvidence]`
    - `NormalizeRootPath`, `NormalizeStoredRootPath`, `IsAutomountNamespacePath`,
      `IsCanonicalAutomountNamespacePath`, `RegisterAutomountPrefixes`,
      `RegisteredAutomountPrefixes`, `IsProtectedUserDataPath`,
      `IsMountedVolumePath`, `ClassifyLocalPathProbe`
      `[project_identity.go:ClassifyLocalPathProbe]`
- Reporting DTOs & Finalization:
    - `ReportingSchemaVersion`, `ReportingJointSchemaVersion`,
      `ReportingAccountSchemaVersion`, `ReportingCursorSchemaVersion`,
      `ReportingTouchSchemaVersion`, `DefaultReportingBucket`
      `[reporting.go:ReportingSchemaVersion]`,
      `[reporting_joint.go:DefaultReportingBucket]`
    - `IsSupportedReportingSchemaVersion`, `IsJointReportingSchema`,
      `IsAccountReportingSchema`, `IsCursorReportingSchema`,
      `ParseReportingHourKey`, `ParseReportingDate`, `FinalizeReportingHour`,
      `FinalizeReportingDay`, `ParseReportingBucket`,
      `ValidateReportingProjectScope` `[reporting.go:FinalizeReportingHour]`,
      `[reporting_joint.go:ParseReportingBucket]`
    - `ReportingCursorEvent`, `ReportingCursorPoll`, `ReportingHour`,
      `ReportingDay`, `ReportingDigest`, `ReportingDigestDay`,
      `ReportingActivity`, `ReportingActivityTotals`, `ReportingActivityPeak`,
      `ReportingActivityBucket`, `ReportingActivityBreakdown`,
      `ReportingActivityProjectBreakdown`, `ReportingUsage`,
      `ReportingUsageTotals`, `ReportingUsageBreakdown`,
      `ReportingUsageProjectBreakdown`, `ReportingJoint`, `ReportingCell`,
      `ReportingCellPricing` `[reporting.go:ReportingHour]`,
      `[reporting_joint.go:ReportingJoint]`

## Invariants

- Closed contract enums (`CostSource`, `ProjectResolution`,
  `SessionClassification`) require bumping emitting schema versions if
  extended; `StoredProjectIdentity` and evidence-excluded fields carry
  `json:"-"` `[types.go:CostSource]`, `[types.go:StoredProjectIdentity]`.
- `MarshalCanonical` uses `jsontext.CanonicalizeRawInts(false)` and
  `DigestCanonical` returns `"sha256:"`-prefixed SHA-256 hex;
  `EffectivePricingDigest` sorts rows and bands deterministically and omits
  zero `CacheWrite1hPerMTok` `[canonical_json.go:MarshalCanonical]`,
  `[canonical_json.go:EffectivePricingDigest]`.
- `PricingResolver` has no internal locks; concurrent callers must call `Copy()`
  `[pricing.go:PricingResolver.Copy]`. `PricingRowSourceCustom` overrides
  bypass alias rewriting, GenAI historical pricing, Ollama placeholder
  substitution, and provider billing ratio/priority adjustments
  `[pricing.go:PricingResolver.resolveFlat]`,
  `[pricing.go:PricingResolver.ResolveBilledAt]`.
- `AllocateCostByWeightContext` computes exact `big.Int` shares, assigns the
  remainder to the last positive weight (or last index when total weight is
  zero), and panics with `money.ErrOverflow` on `int64` overflow
  `[pricing.go:AllocateCostByWeightContext]`.
- `NormalizeGitRemote` accepts only `ssh`, `git`, `https`, `http` or SCP-style
  network remotes; `ResolveRemoteSelection` prefers `"origin"`, else returns
  `Unknown`/`Resolved`/`Ambiguous` `[project_identity.go:NormalizeGitRemote]`,
  `[project_identity.go:ResolveRemoteSelection]`.
- `ClassifyLocalPathProbe` walks raw path components in kernel order, checks
  macOS autofs and TCC-protected user directories before `os.Lstat`, and caps
  symlink hops at `40` `[project_identity.go:ClassifyLocalPathProbe]`.
- `ParseReportingHourKey` requires closed UTC hours strictly before
  `now.UTC().Truncate(time.Hour)` `[reporting.go:ParseReportingHourKey]`.
- Bucket durations apply only to joint schemas (`5`..`8`), must be whole minutes
  in `[60s, 3600s]` dividing 1 hour evenly, and
  `FinalizeReportingHour`/`FinalizeReportingDay` require exact bucket
  alignment, sorted arrays, and complete 24-hour days for `Day.Digest`
  `[reporting.go:FinalizeReportingHour]`,
  `[reporting.go:FinalizeReportingDay]`,
  `[reporting_joint.go:ParseReportingBucket]`.

## Side Effects

- In-memory state & mutations: `PricingResolver` caches lookups in `lookupCache`
  and records provenance counts in `recorded` / `recordedBandKeys` /
  `unattributedReported` `[pricing.go:PricingResolver.Lookup]`,
  `[pricing.go:PricingResolver.accumulateResolved]`.
  `WithholdLocalTouchEvidence` mutates the passed `[]ProjectReference` slice
  in place, stripping local identity/ancestor keys and setting `DisplayLabel`
  to `LocalRepositoryLabel` on machine-root or unknown-remote touches
  `[project_identity.go:WithholdLocalTouchEvidence]`.
- Process-global state: `project_identity.go` updates
  `registeredAutomountPrefixes` (`atomic.Pointer`) via
  `RegisterAutomountPrefixes` and caches probe home paths in `probeHomesCache`
  (`sync.Map`) `[project_identity.go:RegisterAutomountPrefixes]`,
  `[project_identity.go:probeHomesCache]`.
- Read-only filesystem metadata & runtime inspection: `NormalizeRootPath` and
  `ClassifyLocalPathProbe` call `filepath.EvalSymlinks`, `filepath.Abs`,
  `os.Lstat`, `os.Readlink`, and inspect `runtime.GOOS`
  `[project_identity.go:NormalizeRootPath]`,
  `[project_identity.go:ClassifyLocalPathProbe]`.

## Verification

- Run: `go test -tags fts5 ./internal/export`
