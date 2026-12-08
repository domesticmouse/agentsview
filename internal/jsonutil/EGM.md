# internal/jsonutil

## Overview
Package `jsonutil` provides generic `encoding/json/v2` marshaling and unmarshaling helpers that serialize `time.Duration` struct fields as integer nanoseconds (`int64`) `[duration.go:MarshalDurationFields]`, `[duration.go:UnmarshalDurationFields]`.

## Interface
- `MarshalDurationFields[T any](out *jsontext.Encoder, value T) error` `[duration.go:MarshalDurationFields]`
- `UnmarshalDurationFields[T any](in *jsontext.Decoder, value *T) error` `[duration.go:UnmarshalDurationFields]`

## Invariants
- `time.Duration` values always encode as JSON integers equal to `int64(d)` nanoseconds and decode from `int64` JSON integers into `time.Duration(ns)` `[duration.go:durationMarshalers]`, `[duration.go:durationUnmarshalers]`.

## Side Effects
- Writes encoded JSON tokens to `out` in `MarshalDurationFields` and reads from `in` to mutate `*value` in `UnmarshalDurationFields` `[duration.go:MarshalDurationFields]`, `[duration.go:UnmarshalDurationFields]`.

## Verification
- Run: `go test -tags fts5 ./internal/jsonutil`
