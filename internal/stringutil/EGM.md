# stringutil

## Overview
Provides low-level string utilities for unique string interning, idempotent UTF-8/control-character sanitization, and UTF-8 boundary-safe truncation.

## Interface
- `[intern.go:Interner]` `type Interner map[string]unique.Handle[string]` — Local cache mapping strings to `unique.Handle[string]`.
- `[intern.go:Interner.Intern]` `func (interned Interner) Intern(v string) unique.Handle[string]` — Returns a cached or newly interned `unique.Handle[string]` for `v`.
- `[sanitize.go:SanitizeUTF8]` `func SanitizeUTF8(s string) string` — Strips NUL bytes, invalid UTF-8 sequences, and non-whitespace control runes.
- `[truncate.go:SafeTruncate]` `func SafeTruncate[S ~string | ~[]byte](s S, maxBytes int) S` — Truncates a string or byte slice to at most `maxBytes` without splitting a UTF-8 rune.
- `[truncate.go:TruncateRunes]` `func TruncateRunes(s string, maxRunes int, suffix string) string` — Truncates `s` to `maxRunes` runes and appends `suffix` when truncated.

## Invariants
- `[intern.go:Interner.Intern]` Repeated lookups of the same string `v` on the same `Interner` return the identical `unique.Handle[string]`.
- `[sanitize.go:SanitizeUTF8]` Must remain idempotent (`SanitizeUTF8(SanitizeUTF8(s)) == SanitizeUTF8(s)`) because callers compare sanitized values across the write path and PostgreSQL readback.
- `[sanitize.go:SanitizeUTF8]` Strips NUL bytes prior to `strings.ToValidUTF8(s, "")` and removes C0 control runes below `U+0020`, `DEL` (`0x7f`), and C1 control runes (`U+0080..U+009F`) while preserving `\n`, `\t`, and `\r`.
- `[sanitize.go:isCleanText]` Must agree with `[sanitize.go:SanitizeUTF8]`: returns `true` iff `s` is valid UTF-8 with no NUL byte and no strippable control rune.
- `[truncate.go:SafeTruncate]` Assumes valid UTF-8 input and non-negative `maxBytes`; walks backward while `maxBytes > 0 && !utf8.RuneStart(s[maxBytes])` so no rune is split, and a truncated `[]byte` shares the input's backing array.
- `[truncate.go:TruncateRunes]` Assumes valid UTF-8 input and non-negative `maxRunes` (excluding `suffix`); appends `suffix` only when rune count exceeds `maxRunes` without sanitizing malformed UTF-8, trimming whitespace, or preserving grapheme clusters.

## Side Effects
- `[intern.go:Interner.Intern]` Mutates the receiver `Interner` map and interns `v` into the process-global `unique` table via `unique.Make(v)` on cache misses.

## Verification
- Run: `go test -tags fts5 ./internal/stringutil`
