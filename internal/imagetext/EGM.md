# internal/imagetext

## Overview
Package `imagetext` executes time-budgeted OCR passes over retained image assets in the local SQLite database using a `glmocr.Client`, verifying SHA-256 digests and image MIME prefixes before submitting OCR requests and storing extracted text or retry markers `[pass.go:Manager]`, `[pass.go:Manager.Run]`.

## Interface
- `Manager` (`DB *db.DB`, `Client *glmocr.Client`, `Processor string`) `[pass.go:Manager]`
- `(m *Manager) Run(ctx context.Context) error` `[pass.go:Manager.Run]`
- `ProcessorKey(policy glmocr.Policy) (string, error)` `[pass.go:ProcessorKey]`

## Invariants
- `Manager.Run` enforces a `2 * time.Minute` `passBudget` on starting new image OCR calls and pages pending work in batches of `20` (`pageSize`) `[pass.go:Manager.Run]`.
- Each retained image read is bounded by `glmocr.MaxDocumentBytes`, verified against its expected hex `sha256.Sum256` digest, and checked for an `"image/"` prefix from `http.DetectContentType` `[pass.go:Manager.processImage]`.
- `db.ErrImageTooLarge`, non-`"image/"` content types, and `ocr.ErrorInvalidInput` errors persist empty text with `retry=false`; transient OCR errors and exhausted readable sources persist empty text with `retry=true` `[pass.go:Manager.processImage]`.
- `ProcessorKey` excludes the service endpoint (`Endpoint: glmocr.DefaultEndpoint`) when computing `canonical.Fingerprint()` `[pass.go:ProcessorKey]`.

## Side Effects
- Database reads/writes: calls `BackfillImageTextOccurrences`, `PendingImageText`, `ImageTextSources`, and `SaveImageText` on `m.DB` `[pass.go:Manager.Run]`, `[pass.go:Manager.processImage]`.
- Disk I/O: reads retained image files via `db.ReadRetainedImage(m.DB.AssetsDir(), ...)` `[pass.go:Manager.processImage]`.
- Network/service calls: submits OCR requests via `m.Client.Process` `[pass.go:Manager.processImage]`.
- Logging & clock: logs skipped oversized/unreadable images via `log.Printf` and reads `time.Now()` `[pass.go:Manager.Run]`, `[pass.go:Manager.processImage]`.

## Verification
- Run: `go test -tags fts5 ./internal/imagetext`
