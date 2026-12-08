# serdejson

## Overview
Reproduces the exact byte output, number classification (`u64`/`i64`/`f64`), float formatting (`zmij`), and RFC3339 UTC timestamp formatting (`chrono::SecondsFormat::AutoSi`) of Rust's `serde_json` 1.x so digests, fingerprints, and ledger checksums match `jilog`.

## Interface
- `Decode(data []byte) (any, error)`: Decodes a single JSON value into `nil`, `bool`, `string`, `Number`, `[]any`, or `map[string]any` `[decode.go:Decode]`.
- `Compact(v any) ([]byte, error)`: Encodes `v` as compact JSON with sorted map keys, declaration-order struct fields, and unescaped `<`, `>`, `&`, `U+2028`, `U+2029` `[encode.go:Compact]`.
- `CompactString(v any) string`: Returns `string(Compact(v))` and panics on encoding error `[encode.go:CompactString]`.
- `Pretty(v any) ([]byte, error)`: Encodes `v` with `\n` line breaks, two-space indentation, a single space after object colons, and no trailing newline `[encode.go:Pretty]`.
- `Number`: JSON number literal string type `[number.go:Number]`.
- `NumberKind`, `NumberU64`, `NumberI64`, `NumberF64`: Enum distinguishing `u64` (`0`), `i64` (`1`), and `f64` (`2`) representations `[number.go:NumberKind]`.
- `Number.Kind() NumberKind`: Classifies a number literal into `NumberU64`, `NumberI64`, or `NumberF64` `[number.go:Number.Kind]`.
- `Number.Int64() (int64, bool)`: Converts `NumberI64` or bounded `NumberU64` (`<= math.MaxInt64`) to `int64` `[number.go:Number.Int64]`.
- `Number.Uint64() (uint64, bool)`: Converts `NumberU64` to `uint64` `[number.go:Number.Uint64]`.
- `Number.Float64() (float64, bool)`: Validates RFC 8259 grammar and parses finite `float64` values `[number.go:Number.Float64]`.
- `FormatTimestamp(t time.Time) string`: Formats `t` in UTC RFC3339 using 0, 3, 6, or 9 fractional-second digits (`AutoSi`) `[timestamp.go:FormatTimestamp]`.

## Invariants
- `Decode` enables `jsontext.AllowDuplicateNames(true)` (last duplicate key wins), rejects trailing non-EOF tokens, and rejects `NumberF64` literals outside finite `float64` range `[decode.go:Decode]`.
- `Compact` and `Pretty` encode invalid `reflect.Value` and nil pointers/interfaces as `"null"`, sort string-keyed maps byte-wise via `strings.Compare`, omit `,omitempty` fields only when nil-like (`pointer`, `interface`, `slice`, `map`), reject non-string map keys and unsupported kinds, and round `float32` via shortest 32-bit decimal before formatting `[encode.go:Compact]`, `[encode.go:Pretty]`.
- String escaping escapes only `"`, `\`, `\b`, `\f`, `\n`, `\r`, `\t`, and control runes `< 0x20` (`\u00xx`), replacing invalid UTF-8 sequences with `U+FFFD` `[encode.go:Compact]`.
- `Number.Kind` classifies literals containing `.`, `e`, `E`, or negative zero (`-0*`) as `NumberF64`, negative `int64` values as `NumberI64`, and non-negative `uint64` values as `NumberU64` `[number.go:Number.Kind]`.
- `Number.Float64` enforces RFC 8259 §6 syntax and rejects non-finite `float64` results `[number.go:Number.Float64]`.
- `Compact` and `Pretty` reject invalid `Number` literals or out-of-range floats, format non-finite Go `float64` values as `"null"`, format `0.0`/`-0.0` as `"0.0"`/`"-0.0"`, and switch between decimal (with `.0` on whole numbers) and scientific notation outside exponent range `[-5, 15]` `[number.go:Number]`.
- `FormatTimestamp` always converts `t` to UTC before selecting 0, 3, 6, or 9 subsecond digits `[timestamp.go:FormatTimestamp]`.

## Side Effects
- None (`CompactString` panics if `Compact` returns an error `[encode.go:CompactString]`).

## Verification
- Run: `go test -tags fts5 ./internal/serdejson`
