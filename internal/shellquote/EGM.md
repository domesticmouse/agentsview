# shellquote

## Overview
Provides shell-quoting helpers for safely escaping string arguments for POSIX shells and PowerShell commands.

## Interface
- `[shellquote.go:POSIX]` `func POSIX(s string) string` — Returns `s` unquoted when non-empty and all runes satisfy `posixSafe`; otherwise delegates to `POSIXLiteral`.
- `[shellquote.go:POSIXLiteral]` `func POSIXLiteral(s string) string` — Wraps `s` in single quotes and escapes embedded single quotes as `'\''`.
- `[shellquote.go:PowerShell]` `func PowerShell(s string) string` — Wraps `s` in single quotes and escapes embedded single quotes as `''`.

## Invariants
- `[shellquote.go:POSIX]` Returns `s` verbatim only when `s != ""` and every rune satisfies `[shellquote.go:posixSafe]` (ASCII letters, ASCII digits, or `@%+=:,./-_~`); empty and unsafe strings are always delegated to `[shellquote.go:POSIXLiteral]`.
- `[shellquote.go:POSIXLiteral]` Output is always wrapped in leading and trailing `'` with every embedded `'` replaced by `'\''`.
- `[shellquote.go:PowerShell]` Output is always wrapped in leading and trailing `'` with every embedded `'` replaced by `''`.

## Side Effects
- None

## Verification
- Run: `go test -tags fts5 ./internal/shellquote`
