# internal/money

## Overview
Package `money` provides an exact signed `int64` microdollar type (`Money`), overflow-checked arithmetic and per-million-token cost calculation, human-facing USD formatting, exact decimal/float parsing with half-away-from-zero rounding, and `database/sql` `Valuer`/`Scanner` integration `[money.go:Money]`, `[format.go:FormatUSD]`, `[decimal.go:ParseScaledDecimal]`, `[sql.go:Money.Scan]`.

## Interface
- Sentinel Errors & Types:
  - `ErrInvalidDecimal`, `ErrNegative`, `ErrOverflow` `[money.go:ErrInvalidDecimal]`
  - `Money` (`Microdollars int64`), `RatedTokens` (`Tokens int64`, `Rate Money`), `DisplayPrecision`, `DisplayCents` `[money.go:Money]`, `[money.go:RatedTokens]`, `[format.go:DisplayCents]`
- Arithmetic & Token Pricing:
  - `Add(a, b Money) (Money, error)`, `Sub(a, b Money) (Money, error)`, `Sum(values ...Money) (Money, error)`, `MustAdd(a, b Money) Money`, `MustSub(a, b Money) Money` `[money.go:Add]`, `[money.go:MustAdd]`
  - `Divide(value Money, divisor int64) (Money, error)`, `ScaleRatio(value Money, numerator, denominator int64) (Money, error)` `[money.go:Divide]`, `[money.go:ScaleRatio]`
  - `CostPerMillion(parts []RatedTokens) (Money, error)`, `SignedCostPerMillion(parts []RatedTokens) (Money, error)` `[money.go:CostPerMillion]`, `[money.go:SignedCostPerMillion]`
- Formatting, Parsing & SQL:
  - `FormatUSD(value Money, _ DisplayPrecision) string` `[format.go:FormatUSD]`
  - `ParseDollars(value string) (Money, error)`, `MustParseDollars(value string) Money`, `ParseCents(value string) (Money, error)`, `FromFloatDollars(value float64) (Money, error)`, `ParseScaledDecimal(value string, scale uint) (int64, error)` `[decimal.go:ParseDollars]`, `[decimal.go:ParseScaledDecimal]`
  - `(m Money) Value() (driver.Value, error)`, `(m *Money) Scan(src any) error` `[sql.go:Money.Value]`, `[sql.go:Money.Scan]`

## Invariants
- Arithmetic & pricing: `Add`/`Sub`/`Sum` return `ErrOverflow` on `int64` overflow; `Divide` (`divisor > 0`), `ScaleRatio` (`denominator > 0`, `numerator >= 0`), `CostPerMillion` (128-bit unsigned sum via `bits.Mul64`/`bits.Add64`/`bits.Div64`), and `SignedCostPerMillion` (`big.Int` sum) divide once and round halves away from zero `[money.go:Add]`, `[money.go:CostPerMillion]`, `[money.go:SignedCostPerMillion]`.
- Formatting: `FormatUSD` returns `"<$0.01"` for `0 < Microdollars < 5_000` and otherwise rounds half-away-from-zero to cents (handling `math.MinInt64` safely) `[format.go:FormatUSD]`.
- Decimal parsing: `ParseScaledDecimal` forbids whitespace, multiple dots, non-ASCII digits, exponents overflowing `int32`, `> 19` scaled digits, or `int64` overflow, rounding discarded digits half-away-from-zero; `FromFloatDollars` rejects `NaN`, `Inf`, and negative values `[decimal.go:ParseScaledDecimal]`, `[decimal.go:FromFloatDollars]`.
- SQL binding: `Money.Scan` rejects `nil` receivers and accepts only `int64`, base-10 `[]byte`, or base-10 `string` (never floats) `[sql.go:Money.Scan]`.

## Side Effects
- `Money.Scan` mutates `*m` (`m.Microdollars`); `MustAdd`, `MustSub`, and `MustParseDollars` panic on error `[sql.go:Money.Scan]`, `[money.go:MustAdd]`, `[decimal.go:MustParseDollars]`. No I/O, network, goroutines, or environment reads occur in this package.

## Verification
- Run: `go test -tags fts5 ./internal/money`
