# internal/httputil

## Overview
Package `httputil` provides stateless HTTP retry classification and `Retry-After` header parsing helpers shared by outbound HTTP clients `[retry.go:ParseRetryAfter]`, `[retry.go:IsTransientStatus]`.

## Interface
- `ParseRetryAfter(value string) time.Duration` `[retry.go:ParseRetryAfter]`
- `IsTransientStatus(status int) bool` `[retry.go:IsTransientStatus]`

## Invariants
- `ParseRetryAfter` returns `0` for empty strings, non-positive integer seconds, past/non-positive HTTP dates, or malformed header values `[retry.go:ParseRetryAfter]`.
- `IsTransientStatus` returns `true` only for `408` (`http.StatusRequestTimeout`), `429` (`http.StatusTooManyRequests`), and `5xx` statuses excluding `501` (`http.StatusNotImplemented`) `[retry.go:IsTransientStatus]`.

## Side Effects
- Reads wall-clock time via `time.Until` when `ParseRetryAfter` parses an HTTP-date `[retry.go:ParseRetryAfter]`.

## Verification
- Run: `go test -tags fts5 ./internal/httputil`
