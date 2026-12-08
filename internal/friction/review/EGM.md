# internal/friction/review

## Overview
Package `review` builds dated Friction Log digests from stored session findings and optional diagnostic signals, persisting digest snapshots, Markdown, summary JSON, digest subject memberships, and pattern updates via `Store`, and exposing catch-up, single-date build, rerender, and scheduled hourly poller job entrypoints `[runner.go:Runner]`, `[run_request.go:Runner.Run]`, `[job.go:Job]`.

## Interface
- Interfaces:
  - `Store` (`ReadOnly`, `FrictionPendingDates`, `FrictionSubjectsForDate`, `FrictionFindingsForSubjects`, `FrictionUsageForSessions`, `FrictionArchiveSpend`, `SaveFrictionDigest`, `GetFrictionDigest`, `LatestFrictionDigestDate`, `FrictionDigestDates`, `EarliestSessionDate`, `UpdateFrictionDigestRender`) `[runner.go:Store]`
  - `DiagnosticSource` (`DiagnosticSignalsForDate(ctx context.Context, date string, loc *time.Location) ([]friction.Signal, error)`) `[runner.go:DiagnosticSource]`
- Types & Constants:
  - `JobName = "friction-review"` `[job.go:JobName]`
  - `ErrIncompleteDate`, `ErrStaleSubjects`, `ErrDigestNotFound`, `ErrInvalidRunDate` `[runner.go:ErrIncompleteDate]`, `[run_request.go:ErrInvalidRunDate]`
  - `Runner`, `BuildOptions`, `Report`, `RunRequest`, `Snapshot`, `SpendSummary` `[runner.go:Runner]`, `[run_request.go:RunRequest]`, `[snapshot.go:Snapshot]`, `[fold.go:SpendSummary]`
- Functions & Methods:
  - `(r *Runner) SetAfterCatchUp(f func(context.Context) error)` `[runner.go:Runner.SetAfterCatchUp]`
  - `(r *Runner) BuildDate(ctx context.Context, date string, opts BuildOptions) (Report, error)` `[runner.go:Runner.BuildDate]`
  - `(r *Runner) CatchUp(ctx context.Context) ([]Report, error)` `[runner.go:Runner.CatchUp]`
  - `(r *Runner) Rerender(ctx context.Context, date string) error` `[runner.go:Runner.Rerender]`
  - `(r *Runner) LatestCompleteDate() string` `[run_request.go:Runner.LatestCompleteDate]`
  - `(r *Runner) Run(ctx context.Context, req RunRequest, exclusive func(func() error) error, onReport func(Report)) error` `[run_request.go:Runner.Run]`
  - `Job(r *Runner, exclusive func(func() error) error) poller.Job` `[job.go:Job]`
  - `Supported(store any, readOnly bool) bool` `[supported.go:Supported]`
  - `EncodeSnapshot(s Snapshot) ([]byte, error)`, `DecodeSnapshot(b []byte) (Snapshot, error)` `[snapshot.go:EncodeSnapshot]`, `[snapshot.go:DecodeSnapshot]`

## Invariants
- Defaults: nil `Loc` defaults to `time.UTC`, nil `Now` defaults to `time.Now()`, and `BackfillDays < 1` defaults to `7` `[runner.go:Runner.loc]`, `[runner.go:Runner.now]`, `[runner.go:Runner.backfillDays]`.
- Date & completeness bounds: `BuildDate` requires `timeutil.IsValidDate` and rejects `date >= localDate` with `ErrIncompleteDate` unless `opts.DryRun` is true; `Run` validates `time.DateOnly` round-trip and rejects `date > LatestCompleteDate()` with `ErrInvalidRunDate`; `addDays` panics on malformed dates `[runner.go:Runner.buildDate]`, `[run_request.go:Runner.Run]`, `[dates.go:addDays]`.
- Digest immutability & revisions: when `existing != nil && !opts.Rebuild && !opts.DryRun`, `buildDate` returns the stored snapshot; writes use revision `1` or `existing.Revision + 1`; `Rerender` no-ops when rendered Markdown and summary JSON are byte-identical `[runner.go:Runner.buildDate]`, `[runner.go:Runner.Rerender]`.
- Dry-run behavior: `Run` forces `Rebuild: req.Rebuild || req.DryRun`; `DryRun` skips date-completeness checks, stale-subject errors, and DB persistence `[run_request.go:Runner.Run]`, `[runner.go:Runner.buildDate]`.
- Subject staleness & ordering: subjects are sorted stably by `(Machine, FilePath, SubjectID)`; skipped subjects (`friction.SkippedRulesVersion`, or `":skipped"`/`""` when `ReadOnly`) are omitted; stale subjects (`!ReadOnly && RulesVersion != friction.RulesVersion`) fail non-dry-run builds with `ErrStaleSubjects` and are deferred during `CatchUp` `[runner.go:Runner.buildDate]`, `[runner.go:Runner.catchUp]`.
- Diagnostics & pattern counting: `DiagnosticSource` must never return an identity already stored in `friction_digest_sessions` for another date; diagnostic signals are excluded from `patternUpdates`; pattern updates deduplicate by `(Fingerprint, SubjectID)` and skip `AlreadyDigested` subjects `[runner.go:DiagnosticSource]`, `[runner.go:patternUpdates]`.
- Retries & conflicts: `BuildDate` retries at most once (`backoff.WithMaxTries(2)`) on `db.ErrFrictionMembershipConflict` or `db.ErrFrictionSubjectsChanged`; `SaveFrictionDigest` returning `db.ErrFrictionDigestConflict` returns `Written: false` without error `[runner.go:Runner.BuildDate]`, `[runner.go:Runner.buildDate]`.
- Poller cadence: `Job` configures `Interval: time.Hour`, `Jitter: 5*time.Minute`, `Cooldown: 10*time.Minute`, `RunAtStart: true` and runs `afterCatchUp` outside `exclusive` `[job.go:Job]`.

## Side Effects
- Store reads & writes (`Runner.Store`): reads pending dates, subjects, findings, usage, archive spend, digests, and earliest session date; persists digests/subjects/patterns via `SaveFrictionDigest` and `UpdateFrictionDigestRender` (serialized via `exclusive` when supplied to `Run`/`Job`) `[runner.go:Runner.buildDate]`, `[runner.go:Runner.Rerender]`, `[run_request.go:Runner.Run]`.
- Diagnostic queries: calls `Diagnostics.DiagnosticSignalsForDate` and optional `FrictionPendingDiagnosticDates` `[runner.go:Runner.diagnosticSignals]`, `[runner.go:Runner.catchUp]`.
- Atomic callback & hooks: `SetAfterCatchUp` updates `afterCatchUp` (`atomic.Pointer`), and `CatchUp`/`Run`/`Job` invoke `afterCatchUp`, `exclusive`, and `onReport` callbacks `[runner.go:Runner.SetAfterCatchUp]`, `[job.go:Job]`.
- Logging, UUIDs & clock: calls `log.Printf` on non-fatal usage/spend/conflict/stale notices, generates run IDs via `uuid.NewV7()`, and reads `time.Now()` `[runner.go:Runner.buildDate]`, `[runner.go:Runner.catchUp]`.

## Verification
- Run: `go test -tags fts5 ./internal/friction/review`
