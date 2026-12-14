# extract

## Overview

Implements the offline recall extraction pipeline: segments session transcripts
into bounded intent and action units (`TurnsV1`), calls OpenAI-compatible
`/chat/completions` and `/models` endpoints with schema-constrained output and
credential-safe error handling (`Client`), resolves extraction recipes
(`ResolveRecipe`), coordinates per-generation extraction passes with
privacy/project-filter/secret/snapshot gates and recursive unit splitting
(`Manager`), and runs standalone privacy retraction (`Reconciler`).

## Interface

- Segmentation (`segment.go`): `PromptRole` (`RoleIntent`, `RoleAction`,
  `RoleGeneric`), `Message`, `Unit`, `Segmenter`, `TurnsV1` (`Name`, `Params`,
  `PromptRoles`, `Units`), `VisibleContents` `[segment.go:PromptRole]`,
  `[segment.go:Segmenter]`, `[segment.go:TurnsV1]`,
  `[segment.go:VisibleContents]`.
- Prompts & Fingerprinting (`prompts.go`): `RequestShape`, `Profile`,
  `ModelIdentity`, `ResolveProfile`, `PromptsFor`, `LoadPromptOverrides`,
  `Fingerprint` `[prompts.go:RequestShape]`, `[prompts.go:Profile]`,
  `[prompts.go:ModelIdentity]`, `[prompts.go:ResolveProfile]`,
  `[prompts.go:PromptsFor]`, `[prompts.go:LoadPromptOverrides]`,
  `[prompts.go:Fingerprint]`.
- Extraction Client (`client.go`): `ErrContextOverflow`,
  `ErrPersistentTruncation`, `ErrSplitBudgetExceeded`, `RefuseRedirects`,
  `Entry`, `Usage`, `Client` (`ValidateRequestShape`, `DistillWithRecovery`),
  `SplitFloorChars` `[client.go:ErrContextOverflow]`,
  `[client.go:ErrPersistentTruncation]`, `[client.go:ErrSplitBudgetExceeded]`,
  `[client.go:RefuseRedirects]`, `[client.go:Client]`,
  `[client.go:SplitFloorChars]`.
- Model Listing & Failure Classification (`models.go`):
  `ErrModelServerRefusedKey`, `ErrModelServerUnreachable`, `CallFailure`
  (`CallRejected`, `CallUnreachable`, `CallRefusedKey`, `CallBusy`,
  `CallRedirect`), `ClassifyCallFailure`, `Client.ListModels`
  `[models.go:ErrModelServerRefusedKey]`,
  `[models.go:ErrModelServerUnreachable]`, `[models.go:CallFailure]`,
  `[models.go:ClassifyCallFailure]`, `[models.go:Client.ListModels]`.
- Recipe Resolution (`recipe.go`): `Recipe`, `ResolveRecipe`
  `[recipe.go:Recipe]`, `[recipe.go:ResolveRecipe]`.
- Generation Manager (`manager.go`): `ErrPassRunning`, `ManagerConfig`,
  `Manager` (`Fingerprint`, `RunPass`, `TryPass`, `Activate`, `Retire`,
  `Status`), `PassOptions`, `PassResult`, `Status` (`EligibleBacklog`,
  `ProjectExcludedSessions`), `NewManager`, `EntryID`
  `[manager.go:ErrPassRunning]`, `[manager.go:ManagerConfig]`,
  `[manager.go:Manager]`, `[manager.go:Status]`, `[manager.go:NewManager]`,
  `[manager.go:EntryID]`.
- Reconciler (`reconciler.go`): `Reconciler`, `NewReconciler`,
  `Reconciler.TryPass` `[reconciler.go:Reconciler]`,
  `[reconciler.go:NewReconciler]`, `[reconciler.go:TryPass]`.

## Invariants

- `TurnsV1.Units` flushes active assistant runs and resets `pendingToolUse` on
  any ordinal discontinuity, enforces `MaxWindowChars` per assistant unit
  (allowing single oversized blocks), and treats
  `!IsSystem && Role in {"user","assistant"} && TrimSpace(Content) != ""` as
  the sole visible message set `[segment.go:TurnsV1.Units]`,
  `[segment.go:VisibleContents]`.
- `Client` refuses all HTTP redirects (`RefuseRedirects`), rejects `ExtraBody`
  overrides of reserved keys (`model`, `messages`, `max_tokens`,
  `temperature`, `response_format`), requires `MaxTokens > 0`, caps HTTP 200
  response bodies at 16 MiB (`maxResponseBodyBytes`) in both `distill` and
  `ListModels`, suppresses sensitive bodies/errors when
  `credentialedEndpoint()` is true, wraps transport errors in `distill` and
  `ListModels` with `ErrModelServerUnreachable`, classifies HTTP 401/403 as
  `ErrModelServerRefusedKey`/`CallRefusedKey` via `ClassifyCallFailure`, and
  validates strict schema bounds (`<= 100` entries, allowed types, rune
  limits, no unknown keys or nulls) `[client.go:RefuseRedirects]`,
  `[client.go:Client.ValidateRequestShape]`,
  `[client.go:Client.DistillWithRecovery]`, `[client.go:Client.distill]`,
  `[models.go:Client.ListModels]`, `[models.go:ClassifyCallFailure]`.
- `ResolveProfile` returns deep copies of built-in profiles (`qwen`, `base`);
  `LoadPromptOverrides` rejects empty/whitespace override files;
  `ResolveRecipe` shares profile, override, and `ValidateRequestShape`
  resolution across daemon startup and Settings saves; `Fingerprint` pins
  `extractionProtocolVersion` (`6`) with deterministic JSON hashing
  `[prompts.go:ResolveProfile]`, `[prompts.go:LoadPromptOverrides]`,
  `[recipe.go:ResolveRecipe]`, `[prompts.go:Fingerprint]`.
- `Manager` serializes passes and lifecycle transitions via `passMu`, rejects
  extraction when `DB.ArchiveContent().UsageOnly()`, enforces
  privacy/project-filter (`DB.ExtractProjectAllowed(s.Project)` in
  `extractableSession` and `recheckExtraction`), secret-scan, quiet-period,
  and active-session gates before and during extraction, brackets message
  reads with two `GetSessionFull` snapshots, re-scans raw and concatenated
  visible text with `secrets.Scan` (or `ScanDefinite` when
  `AllowCandidateFindings` is true), stages unfinished generations as
  `recall.StatusArchived`, bounds per-unit split recovery at 256 model calls
  (`ErrSplitBudgetExceeded`), runs `ReconcileIneligibleExtractSessions` before
  and after passes, populates `Status.ProjectExcludedSessions` via
  `DB.CountExtractProjectExcludedSessions` in `Manager.Status`, and never
  forces retirement of an active generation `[manager.go:NewManager]`,
  `[manager.go:Manager.RunPass]`, `[manager.go:Manager.TryPass]`,
  `[manager.go:Manager.Activate]`, `[manager.go:Manager.Retire]`,
  `[manager.go:Manager.extractableSession]`,
  `[manager.go:Manager.recheckExtraction]`, `[manager.go:Manager.Status]`.
- `Reconciler.TryPass` enforces non-overlapping runs via `mu.TryLock()` and
  advances `watermark` monotonically only on nil error
  `[reconciler.go:TryPass]`.

## Side Effects

- Performs outbound HTTP `POST <BaseURL>/chat/completions` and
  `GET <BaseURL>/models` requests and retry backoff timers (`time.NewTimer`)
  `[client.go:Client.DistillWithRecovery]`, `[models.go:Client.ListModels]`.
- Reads prompt override files (`intent.txt`, `action.txt`, `generic.txt`) from
  disk `[prompts.go:LoadPromptOverrides]`, `[recipe.go:ResolveRecipe]`.
- Acquires `passMu`, spawns bounded worker goroutines
  (`min(Concurrency, len(sessionIDs))`), updates internal monotonic
  watermarks, and reads/mutates SQLite extraction generations, progress,
  staged recall entries, and policy flags `[manager.go:NewManager]`,
  `[manager.go:Manager.RunPass]`, `[manager.go:Manager.TryPass]`,
  `[manager.go:Manager.Activate]`, `[manager.go:Manager.Retire]`.
- `Reconciler.TryPass` locks `mu`, updates `watermark`, and calls
  `ReconcileIneligibleExtractSessions` on the database
  `[reconciler.go:TryPass]`.

## Verification

- Run: `go test -tags fts5 ./internal/recall/extract`
