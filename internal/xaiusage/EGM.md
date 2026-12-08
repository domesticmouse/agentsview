# xaiusage

## Overview
Parses and validates exported xAI account usage CSV files into `db.CursorUsageEvent` records with deduplication keys, USD pricing, and token breakdown counters.

## Interface
- `[csv.go:ReadCSV]` `func ReadCSV(r io.Reader) ([]db.CursorUsageEvent, error)` — Parses and validates an xAI usage CSV stream into `[]db.CursorUsageEvent`.

## Invariants
- `[csv.go:ReadCSV]` Strips a leading UTF-8 BOM (`\uFEFF`) from CSV headers and requires all 11 columns: `"Billing Item ID"`, `"Event Time"`, `"Product"`, `"Charge Category"`, `"Usage Type"`, `"Principal ID"`, `"Usage"`, `"Pricing Currency"`, `"Pricing Contracted"`, `"Model"`, and `"User Email"`.
- `[csv.go:ReadCSV]` Validates the entire CSV before returning any events; any read or record error returns `nil` and a wrapped error (including 1-based line number from `reader.FieldPos(0)` on record errors).
- `[csv.go:parseRecord]` `"Billing Item ID"` must be non-empty after `strings.TrimSpace`, setting `DedupKey` to `"xai:" + id`.
- `[csv.go:parseRecord]` `"Product"` must be `"grok-build"` (mapped to `Agent: "grok"`), `"grok-bot"`, or `"cursor"` (mapped verbatim); `"Event Time"` must parse as `time.RFC3339Nano` and formats `OccurredAt` in UTC `time.RFC3339Nano`.
- `[csv.go:parseRecord]` `"Pricing Currency"` must equal `"USD"` and `"Pricing Contracted"` must parse via `money.ParseDollars`.
- `[csv.go:parseRecord]` `"Usage"` must unmarshal into a non-nil `map[string]string` containing only known token counters (`"Prompt text tokens"`/`"prompt-text-tokens"`, `"Completion text tokens"`/`"completion-text-tokens"`, `"Cached prompt text tokens"`/`"cached-prompt-text-tokens"`, `"cache-write-text-tokens"`), with no duplicate counters targeting the same token field and non-negative `strconv.Atoi` counts.
- `[csv.go:parseRecord]` Sets `Kind` to `"<Product>:<Charge Category>:<Usage Type>"`, `UserID` to `"Principal ID"`, `UserEmail` to `"User Email"`, and `Model` to `"Model"` (may be empty).

## Side Effects
- `[csv.go:ReadCSV]` Reads and consumes bytes from the supplied `io.Reader` via `csv.NewReader`.

## Verification
- Run: `go test -tags fts5 ./internal/xaiusage`
