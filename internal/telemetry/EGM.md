# telemetry

## Overview
Wraps `kittelemetry` to provide opt-in, privacy-scoped PostHog telemetry reporting for AgentsView daemon lifecycle, setup completion, and allowlisted web UI events.

## Interface
- `[telemetry.go:EnabledEnv]` `const EnabledEnv = "AGENTSVIEW_TELEMETRY_ENABLED"` — Environment variable enabling/disabling telemetry.
- `[telemetry.go:GenericEnabledEnv]` `const GenericEnabledEnv = kittelemetry.GenericEnabledEnv` — Generic kit telemetry env flag.
- `[telemetry.go:EventDaemonActive]` ... `[telemetry.go:EventAnalyticsViewed]` Event name constants (`daemon_active`, `setup_finished`, `app_opened`, `visit_ended`, `screen_viewed`, `search_run`, `search_empty`, `error_shown`, `sync_failed`, `session_viewed`, `export_run`, `insight_generated`, `analytics_viewed`).
- `[telemetry.go:ErrUnsupportedEvent]` `var ErrUnsupportedEvent = kittelemetry.ErrUnsupportedEvent` — Returned for disallowed events or nil reporters.
- `[telemetry.go:Reporter]` `type Reporter struct` — Nil-safe wrapper around `*kittelemetry.Reporter`.
- `[telemetry.go:Options]` `type Options struct` — Configuration (`InstallationID`, `InstalledAt`, `Version`, `Commit`, `AgentTypes`, `InsightKinds`, `ScreenClaimsPath`).
- `[telemetry.go:EnabledFromEnv]` `func EnabledFromEnv() bool` — Evaluates whether telemetry is enabled via environment variables.
- `[telemetry.go:NewReporter]` `func NewReporter(opts Options) (*Reporter, error)` — Constructs a `Reporter` with strict event/property allowlists.
- `[telemetry.go:DisabledReporter]` `func DisabledReporter() *Reporter` — Returns a disabled `*Reporter`.
- `[telemetry.go:NewReporterOrDisabled]` `func NewReporterOrDisabled(opts Options) *Reporter` — Constructs a `Reporter`, falling back to `DisabledReporter()` on error.
- `[telemetry.go:Reporter.Enabled]` `func (r *Reporter) Enabled() bool` — Reports whether telemetry emission is active.
- `[telemetry.go:Reporter.CaptureDaemonActive]` `func (r *Reporter) CaptureDaemonActive(ctx context.Context) error` — Captures `daemon_active` if enabled and `ctx` is not canceled.
- `[telemetry.go:Reporter.EventAllowed]` `func (r *Reporter) EventAllowed(event string) bool` — Checks whether an event name is allowlisted.
- `[telemetry.go:Reporter.CaptureSetupFinished]` `func (r *Reporter) CaptureSetupFinished(ctx context.Context) error` — Reports `setup_finished` and verifies queued status.
- `[telemetry.go:Reporter.CaptureHandler]` `func (r *Reporter) CaptureHandler() http.Handler` — Returns an HTTP handler for UI telemetry capture.
- `[telemetry.go:Reporter.SanitizeProperties]` `func (r *Reporter) SanitizeProperties(event string, properties map[string]any) (map[string]any, error)` — Validates and sanitizes event properties against the allowlist.
- `[telemetry.go:Reporter.Close]` `func (r *Reporter) Close() error` — Flushes and closes the underlying reporter.

## Invariants
- `[telemetry.go:NewReporter]` Requires non-empty `strings.TrimSpace(opts.InstallationID)` whenever `EnabledFromEnv()` is true; even when disabled, the underlying `kittelemetry.Reporter` is initialized with `allowedEventOptions` so unknown events remain rejected.
- `[telemetry.go:NewReporterOrDisabled]` Always returns a non-nil `*Reporter` (falling back to `DisabledReporter()` if `NewReporter` fails).
- `[telemetry.go:Reporter.Enabled]` `[telemetry.go:Reporter.EventAllowed]` `[telemetry.go:Reporter.Close]` `[telemetry.go:Reporter.SanitizeProperties]` Nil-safe on `r == nil` or `r.client == nil` (`SanitizeProperties` returns `(nil, ErrUnsupportedEvent)`).
- `[telemetry.go:Reporter.CaptureDaemonActive]` No-ops returning `nil` if `!r.Enabled()`; checks `ctx.Done()` before capturing and returns `ctx.Err()` if canceled.
- `[telemetry.go:Reporter.CaptureSetupFinished]` Requires non-nil receiver and `kittelemetry.StatusQueued` from `r.client.Report`.
- `[telemetry.go:Reporter.CaptureHandler]` Rejects `EventSetupFinished` (`"setup_finished"`) via `kittelemetry.RejectEvents(EventSetupFinished)` and safely passes a nil client when `r == nil`.
- `[telemetry.go:kitOptions]` Leaves `APIKey` empty, sets `Application: "agentsview"`, `EnvPrefix: "AGENTSVIEW"`, `Source: "daemon"`, and `slog.DiscardHandler`.
- `[telemetry.go:allowedEventOptions]` Restricts telemetry to 13 allowlisted events with strict enum/property validation (`error_shown` coerced `kind`, `sync_failed` coerced `reason`, `visit_ended` duration buckets, daily-deduped `screen_viewed`, `search_run`, `session_viewed` agent list, `export_run`, `insight_generated` kind list, and `analytics_viewed`).

## Side Effects
- `[telemetry.go:EnabledFromEnv]` Reads environment variables (`AGENTSVIEW_TELEMETRY_ENABLED` and generic kit env) via `kittelemetry.EnabledFromEnv`.
- `[telemetry.go:allowedEventOptions]` Initializes a daily screen-claims store on disk at `opts.ScreenClaimsPath` via `kittelemetry.NewDailyClaims`.
- `[telemetry.go:newKitReporter]` Constructs a `kittelemetry.Reporter` client via `kittelemetry.NewReporter`.
- `[telemetry.go:Reporter.CaptureDaemonActive]` `[telemetry.go:Reporter.CaptureSetupFinished]` `[telemetry.go:Reporter.CaptureHandler]` Emits/queues telemetry events to PostHog via `kittelemetry`.
- `[telemetry.go:Reporter.Close]` Flushes and closes the underlying `kittelemetry.Reporter`.

## Verification
- Run: `go test -tags fts5 ./internal/telemetry`
