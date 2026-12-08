# timeutil

## Overview
Provides UTC timestamp formatting, date/RFC3339 validation, relative-duration parsing, and local timezone resolution utilities.

## Interface
- `[timeutil.go:Ptr]` `func Ptr(t time.Time) *string` — Formats a non-zero `time.Time` in UTC RFC3339Nano, or returns `nil` for zero time.
- `[timeutil.go:Format]` `func Format(t time.Time) string` — Formats a non-zero `time.Time` in UTC RFC3339Nano, or returns `""` for zero time.
- `[timeutil.go:IsValidDate]` `func IsValidDate(s string) bool` — Validates `YYYY-MM-DD` date strings.
- `[timeutil.go:IsValidTimestamp]` `func IsValidTimestamp(s string) bool` — Validates `time.RFC3339` or `time.RFC3339Nano` timestamp strings.
- `[timeutil.go:ParseSince]` `func ParseSince(now time.Time, s string) (time.Time, error)` — Parses either `YYYY-MM-DD` or relative `<N><unit>` offsets relative to `now`.
- `[timeutil.go:BestEffortLocalTimezone]` `func BestEffortLocalTimezone() string` — Resolves a validated IANA local timezone name if available.
- `[timeutil.go:LocalTimezoneOrUTC]` `func LocalTimezoneOrUTC() string` — Returns the validated local timezone name or `"UTC"`.
- `[timeutil.go:LocalLocation]` `func LocalLocation() *time.Location` — Returns a `*time.Location` for the resolved local timezone, falling back to `time.Local`.

## Invariants
- `[timeutil.go:Ptr]` Returns `nil` for zero `time.Time`; non-zero values are converted to UTC and formatted with `time.RFC3339Nano`.
- `[timeutil.go:Format]` Returns `""` for zero `time.Time`; non-zero values are converted to UTC and formatted with `time.RFC3339Nano`.
- `[timeutil.go:IsValidDate]` Accepts only strings matching Go layout `"2006-01-02"`.
- `[timeutil.go:IsValidTimestamp]` Accepts only strings parseable as `time.RFC3339` or `time.RFC3339Nano`.
- `[timeutil.go:ParseSince]` Accepts only `YYYY-MM-DD` (parsed in `now.Location()`) or `<N><unit>` where `len(s) >= 2`, `N > 0`, and unit is one of `'h'`, `'d'`, `'w'`, `'m'`, or `'y'`; `'h'`/`'d'`/`'w'` apply fixed durations via `now.Add` while `'m'`/`'y'` apply calendar-aware `now.AddDate`.
- `[timeutil.go:resolveLocalTimezone]` Evaluates candidates in strict precedence (`TZ` env var, `time.Now().Location().String()`, then `tzlocal.LocalTZ()`), returning `""` when none is valid.
- `[timeutil.go:validatedTimezoneName]` Rejects `""`, `"Local"`, and any name rejected by `time.LoadLocation`.
- `[timeutil.go:LocalTimezoneOrUTC]` Always returns either a validated timezone name or `"UTC"`.
- `[timeutil.go:LocalLocation]` Always returns a non-nil `*time.Location` when `time.Local` is non-nil, falling back to `time.Local` if resolution is empty or `time.LoadLocation` fails.

## Side Effects
- `[timeutil.go:BestEffortLocalTimezone]` Reads environment variable `TZ` via `os.Getenv("TZ")`, queries `time.Now().Location()`, and queries OS timezone via `tzlocal.LocalTZ()`.
- `[timeutil.go:LocalTimezoneOrUTC]` Calls `BestEffortLocalTimezone` and `time.LoadLocation` (via `validatedTimezoneName`), reading environment/OS timezone state and tzdata.
- `[timeutil.go:LocalLocation]` Calls `BestEffortLocalTimezone` and `time.LoadLocation`, reading environment/OS timezone state and tzdata.

## Verification
- Run: `go test -tags fts5 ./internal/timeutil`
