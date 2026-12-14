# internal/friction/filing

## Overview

Package `filing` files Friction Log patterns to Kata, manages local
pattern-to-issue links, runs automatic filing/retry reconciliation passes,
redacts sensitive signal text before constructing Kata issues, and reopens
closed-done linked issues when later digests record a recurrence
`[filer.go:Filer]`, `[reconcile.go:Filer.Reconcile]`, `[recur.go:Filer.Reopen]`.
Only the AgentsView hub (`pg serve` or a standalone instance without a
PostgreSQL push target) is eligible to file `[eligible.go:EligibleHost]`.

## Interface

- Eligibility & Hub Gate:
    - `EligibleHost(isPGServe, hasPushTarget bool) bool`
      `[eligible.go:EligibleHost]`
    - `CheckHub(cfg kata.Config) error` `[filer.go:CheckHub]`
- Constants & Sentinel Errors:
    - `MetadataFingerprint = "friction.fingerprint"`
      `[issue.go:MetadataFingerprint]`
    - `ErrPatternNotFound`, `ErrNotFileable`, `ErrNotLinked`, `ErrKataNotReady`,
      `ErrKataDisabled`, `ErrNotHub` `[filer.go:ErrPatternNotFound]`
- Interfaces & Types:
    - `AmbiguousError` (`Candidates []kata.Issue`, `Error() string`)
      `[filer.go:AmbiguousError]`
    - `Kata` (compile-time satisfied by `*kata.Conn`) `[filer.go:Kata]`
    - `Store` (embeds `db.FrictionReader`, `db.FrictionIssueLinkWriter`)
      `[filer.go:Store]`
    - `Result` (`Link db.FrictionIssueLink`, `Created bool`) `[filer.go:Result]`
    - `Policy` (`Kinds []friction.Kind`, `Since string`, `MinSessions int`,
      `MaxNew int`) `[reconcile.go:Policy]`
    - `ReconcileReport` (`Created, Linked, Retry, NeedsPerson int`)
      `[reconcile.go:ReconcileReport]`
    - `Filer` struct and methods:
        - `Preview(ctx context.Context, fingerprint string) (kata.CreateIssue, error)`
          `[filer.go:Filer.Preview]`
        - `File(ctx context.Context, fingerprint string) (Result, error)`
          `[filer.go:Filer.File]`
        - `Link(ctx context.Context, fingerprint, ref string) (db.FrictionIssueLink, error)`
          `[filer.go:Filer.Link]`
        - `Unlink(ctx context.Context, fingerprint string) error`
          `[filer.go:Filer.Unlink]`
        - `Reconcile(ctx context.Context, p Policy) (ReconcileReport, error)`
          `[reconcile.go:Filer.Reconcile]`
        - `Reopen(ctx context.Context, since, latest string, loc *time.Location) (int, error)`
          `[recur.go:Filer.Reopen]`

## Invariants

- Hub gating: `EligibleHost` requires `isPGServe || !hasPushTarget`; `CheckHub`
  requires `cfg.Enabled` (`ErrKataDisabled`) and `cfg.Hub` (`ErrNotHub`)
  `[eligible.go:EligibleHost]`, `[filer.go:CheckHub]`.
- Pattern & signal preconditions: `Preview` and `File` require an existing
  pattern (`ErrPatternNotFound`), `friction.Fileable` kind (`ErrNotFileable`),
  and a matching signal in the `LastSeenDate` digest
  `[filer.go:Filer.pattern]`, `[filer.go:Filer.lastSignal]`.
- Non-destructive filing & pause preservation: `File` returns an existing
  `p.Issue` without calling Kata; `Reconcile` skips `db.FrictionFilingPaused`
  and persists via `AddFrictionIssueLinkUnlessPaused`; `Unlink` returns
  `ErrNotLinked` when no link was removed `[filer.go:Filer.file]`,
  `[filer.go:Filer.add]`, `[filer.go:Filer.Unlink]`.
- Deduplication & idempotency: `File` searches
  `FindByMetadata(ctx, MetadataFingerprint, fingerprint)` before creating with
  idempotency key `"friction-" + fingerprint`, maps >1 candidates or
  `duplicate_candidates` to `*AmbiguousError`, and resolves
  `idempotency_mismatch` via `GetIssue` `[filer.go:Filer.file]`,
  `[filer.go:Filer.onCreateError]`.
- Redaction & payload shaping: `shareableText` truncates with
  `friction.CutByDetector`, runs `redact` (decoding escaped newlines inside
  `PRIVATE KEY` blocks before `secrets.Redact` and normalizing
  `/Users/<user>`, `/home/<user>`, `<Drive>:\Users\<user>` to `~`), strips
  incomplete PEM blocks/partial trailing tokens, and appends
  `friction.TruncatedMarker` `[issue.go:shareableText]`, `[issue.go:redact]`.
- Reconcile & backoff bounds: retries are uncapped and collected before
  `MaxNew`-capped fresh candidates (sorted by `OccurrenceCount` desc,
  `SessionCount` desc); backoff uses `retryFirst = 1h`, `retryMax = 24h`,
  `giveUpAfter = 14*24h`, and `maxStoredError = 500` bytes
  `[reconcile.go:Filer.Reconcile]`, `[reconcile.go:retryDelay]`,
  `[reconcile.go:Filer.recordFailure]`.
- Recurrence & reopen bounds: `Reopen` fetches digests day-by-day via
  `GetFrictionDigest` and queries `ListFrictionPatterns` in chunks of
  `db.MaxFrictionFingerprints` fingerprints, reopens only `Status == "closed"`
  with `ClosedReason == "done"` and `occurred.After(*is.ClosedAt)` after
  re-verifying the link, and uses idempotency key
  `"friction-recur-" + IssueUID + "-" + ClosedAt.UTC().Format(RFC3339Nano)`
  `[recur.go:Filer.Reopen]`, `[recur.go:Filer.reopenIfRecurred]`. Callers
  sharing `Filer.EvaluatedOccurrences` must serialize access
  `[filer.go:Filer]`.

## Side Effects

- Store reads & writes (`f.Store`): reads `ListFrictionPatterns` and
  `GetFrictionDigest`; writes `AddFrictionIssueLink`,
  `AddFrictionIssueLinkUnlessPaused`, `SaveFrictionIssueLink`,
  `DeleteFrictionIssueLink`, and `SaveFrictionFilingState` (wrapped in
  `f.Exclusive` when non-nil) `[filer.go:Filer.write]`,
  `[reconcile.go:Filer.recordFailure]`.
- External Kata API calls (`f.Kata`): `Status`, `InstanceUID`, `ProjectUID`,
  `FindByMetadata`, `CreateIssue`, `GetIssue`, `Comment`, `Reopen`
  `[filer.go:Filer.file]`, `[recur.go:Filer.reopenIfRecurred]`.
- In-memory state mutation: updates `f.EvaluatedOccurrences[p.Issue.IssueUID]`
  `[recur.go:Filer.reopenIfRecurred]`.
- Logging & clock: logs per-issue reopen failures via `log.Printf` and reads
  wall-clock time via `f.Now()` or `time.Now()` `[recur.go:Filer.Reopen]`,
  `[filer.go:Filer.now]`.

## Verification

- Run: `go test -tags fts5 ./internal/friction/filing`
