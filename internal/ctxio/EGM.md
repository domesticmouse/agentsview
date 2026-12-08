# internal/ctxio

## Overview
Package `ctxio` provides thin `io.Reader` and `io.Writer` adapters that check `Context.Err()` before each `Read` or `Write` call so streaming loops can abort promptly on context cancellation between operations.

## Interface
- `type Reader struct { Context context.Context; io.Reader }` `[reader.go:Reader]`
- `func (r Reader) Read(p []byte) (int, error)` `[reader.go:Reader.Read]` — Returns `0, err` if `r.Context.Err() != nil`, otherwise delegates to `r.Reader.Read(p)`.
- `type Writer struct { Context context.Context; io.Writer }` `[writer.go:Writer]`
- `func (w Writer) Write(p []byte) (int, error)` `[writer.go:Writer.Write]` — Returns `0, err` if `w.Context.Err() != nil`, otherwise delegates to `w.Writer.Write(p)`.

## Invariants
- **Pre-call context check**: `Context` and the embedded `io.Reader` / `io.Writer` are assumed non-nil; `Context.Err()` is checked strictly before calling the underlying `Read` or `Write` and does not interrupt an already-blocked I/O call `[reader.go:Reader.Read]`, `[writer.go:Writer.Write]`.

## Side Effects
- **Stream I/O**: Delegates `Read` and `Write` calls to the embedded `io.Reader` and `io.Writer` when `Context.Err() == nil` `[reader.go:Reader.Read]`, `[writer.go:Writer.Write]`.

## Verification
- Run: `go test -tags fts5 ./internal/ctxio`
