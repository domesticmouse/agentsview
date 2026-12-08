# extract

## Overview
Implements the offline recall extraction pipeline: segments session transcripts into bounded intent and action units (`TurnsV1`), calls OpenAI-compatible `/chat/completions` endpoints with schema-constrained output and credential-safe error handling (`Client`), coordinates per-generation extraction passes with privacy/secret/snapshot gates and recursive unit splitting (`Manager`), and runs standalone privacy retraction (`Reconciler`).

## Interface
- Segmentation (`segment.go`): `PromptRole` (`RoleIntent`, `RoleAction`, `RoleGeneric`), `Message`, `Unit`, `Segmenter`, `TurnsV1` (`Name`, `Params`, `PromptRoles`, `Units`), `VisibleContents` `[segment.go:PromptRole]`, `[segment.go:Segmenter]`, `[segment.go:TurnsV1]`, `[segment.go:VisibleContents]`.
- Prompts & Fingerprinting (`prompts.go`): `RequestShape`, `Profile`, `ModelIdentity`, `ResolveProfile`, `PromptsFor`, `LoadPromptOverrides`, `Fingerprint` `[prompts.go:RequestShape]`, `[prompts.go:Profile]`, `[prompts.go:ModelIdentity]`, `[prompts.go:ResolveProfile]`, `[prompts.go:PromptsFor]`, `[prompts.go:LoadPromptOverrides]`, `[prompts.go:Fingerprint]`.
- Extraction Client (`client.go`): `ErrContextOverflow`, `ErrPersistentTruncation`, `ErrSplitBudgetExceeded`, `RefuseRedirects`, `Entry`, `Usage`, `Client` (`ValidateRequestShape`, `DistillWithRecovery`), `SplitFloorChars` `[client.go:ErrContextOverflow]`, `[client.go:ErrPersistentTruncation]`, `[client.go:ErrSplitBudgetExceeded]`, `[client.go:RefuseRedirects]`, `[client.go:Client]`, `[client.go:SplitFloorChars]`.
- Generation Manager (`manager.go`): `ErrPassRunning`, `ManagerConfig`, `Manager` (`Fingerprint`, `RunPass`, `TryPass`, `Activate`, `Retire`, `Status`), `PassOptions`, `PassResult`, `Status`, `NewManager`, `EntryID` `[manager.go:ErrPassRunning]`, `[manager.go:ManagerConfig]`, `[manager.go:Manager]`, `[manager.go:NewManager]`, `[manager.go:EntryID]`.
- Reconciler (`reconciler.go`): `Reconciler`, `NewReconciler`, `Reconciler.TryPass` `[reconciler.go:Reconciler]`, `[reconciler.go:NewReconciler]`, `[reconciler.go:TryPass]`.

## Invariants
- `TurnsV1.Units` flushes active assistant runs and resets `pendingToolUse` on any ordinal discontinuity, enforces `MaxWindowChars` per assistant unit (allowing single oversized blocks), and treats `!IsSystem && Role in {"user","assistant"} && TrimSpace(Content) != ""` as the sole visible message set `[segment.go:TurnsV1.Units]`, `[segment.go:VisibleContents]`.
- `Client` refuses all HTTP redirects (`RefuseRedirects`), rejects `ExtraBody` overrides of reserved keys (`model`, `messages`, `max_tokens`, `temperature`, `response_format`), requires `MaxTokens > 0`, caps HTTP 200 response bodies at 16 MiB, suppresses sensitive bodies/errors when `credentialedEndpoint()` is true, and validates strict schema bounds (`<= 100` entries, allowed types, rune limits, no unknown keys or nulls) `[client.go:RefuseRedirects]`, `[client.go:Client.ValidateRequestShape]`, `[client.go:Client.DistillWithRecovery]`.
- `ResolveProfile` returns deep copies of built-in profiles (`qwen`, `base`); `LoadPromptOverrides` rejects empty/whitespace override files; `Fingerprint` pins `extractionProtocolVersion` (`6`) with deterministic JSON hashing `[prompts.go:ResolveProfile]`, `[prompts.go:LoadPromptOverrides]`, `[prompts.go:Fingerprint]`.
- `Manager` serializes passes and lifecycle transitions via `passMu`, rejects extraction when `DB.ArchiveContent().UsageOnly()`, enforces privacy/secret-scan/quiet-period/active-session gates before and during extraction, brackets message reads with two `GetSessionFull` snapshots, re-scans raw and concatenated visible text with `secrets.Scan` (or `ScanDefinite` when `AllowCandidateFindings` is true), stages unfinished generations as `recall.StatusArchived`, bounds per-unit split recovery at 256 model calls (`ErrSplitBudgetExceeded`), runs `ReconcileIneligibleExtractSessions` before and after passes, and never forces retirement of an active generation `[manager.go:NewManager]`, `[manager.go:Manager.RunPass]`, `[manager.go:Manager.TryPass]`, `[manager.go:Manager.Activate]`, `[manager.go:Manager.Retire]`.
- `Reconciler.TryPass` enforces non-overlapping runs via `mu.TryLock()` and advances `watermark` monotonically only on nil error `[reconciler.go:TryPass]`.

## Side Effects
- Performs outbound HTTP `POST <BaseURL>/chat/completions` requests and retry backoff timers (`time.NewTimer`) `[client.go:Client.DistillWithRecovery]`.
- Reads prompt override files (`intent.txt`, `action.txt`, `generic.txt`) from disk `[prompts.go:LoadPromptOverrides]`.
- Acquires `passMu`, spawns bounded worker goroutines (`min(Concurrency, len(sessionIDs))`), updates internal monotonic watermarks, and reads/mutates SQLite extraction generations, progress, staged recall entries, and policy flags `[manager.go:NewManager]`, `[manager.go:Manager.RunPass]`, `[manager.go:Manager.TryPass]`, `[manager.go:Manager.Activate]`, `[manager.go:Manager.Retire]`.
- `Reconciler.TryPass` locks `mu`, updates `watermark`, and calls `ReconcileIneligibleExtractSessions` on the database `[reconciler.go:TryPass]`.

## Verification
- Run: `go test -tags fts5 ./internal/recall/extract`
