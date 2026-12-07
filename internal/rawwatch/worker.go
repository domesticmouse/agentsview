package rawwatch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"go.kenn.io/agentsview/internal/parser"
	"go.kenn.io/agentsview/internal/rawcapture"
	"go.kenn.io/agentsview/internal/rawupload"
	syncpkg "go.kenn.io/agentsview/internal/sync"
)

// ErrFullSyncIncomplete keeps a full-sync marker retryable when outbox
// backpressure prevents the current pass from reconciling every source.
var ErrFullSyncIncomplete = errors.New("rawwatch: full audit incomplete")

// ErrUpload wraps failures returned while uploading already-captured
// generations, distinguishing them from local capture or audit errors.
var ErrUpload = errors.New("upload generation")

// ErrCaptureRejected reports that raw capture rejected a source whose canonical
// manifest metadata exceeded the upload limit.
var ErrCaptureRejected = errors.New("capture rejected: source metadata exceeds limit")

// ErrDiscoveryIncomplete reports that provider source discovery finished with
// incomplete coverage (for example an unreadable directory).
var ErrDiscoveryIncomplete = errors.New("source discovery incomplete")

type generationUploader interface {
	UploadNext(context.Context) (rawupload.Result, bool, error)
}

// Worker serializes watcher capture, audit, and upload work so hosted raw mode
// has one bounded laptop-side work stream.
type Worker struct {
	mu        sync.Mutex
	providers []parser.Provider
	capturer  *rawcapture.Capturer
	auditor   *Auditor
	uploader  generationUploader
}

// AuditAllResult reports per-provider audit and soft-failure outcomes across
// one worker pass so callers can surface non-fatal discovery or capture
// rejections without blocking sibling sources or uploads, retire prior errors
// only after clean complete discovery, and drop errors for providers removed on
// reload.
type AuditAllResult struct {
	Providers          []parser.AgentType
	CompletedProviders []parser.AgentType
	FailedProviders    []parser.AgentType
	SoftError          error
}

type fullAuditStatus struct {
	degraded int
	complete bool
}

// NewWorker constructs one serialized raw-capture worker.
func NewWorker(
	providers []parser.Provider,
	capturer *rawcapture.Capturer,
	auditor *Auditor,
	uploader generationUploader,
) *Worker {
	return &Worker{
		providers: append([]parser.Provider(nil), providers...),
		capturer:  capturer, auditor: auditor, uploader: uploader,
	}
}

// HandleBatch captures physical sources named by one watcher batch, promotes
// uncertain or removal-shaped batches to bounded audit, then drains uploads.
func (w *Worker) HandleBatch(
	ctx context.Context,
	batch syncpkg.WatchBatch,
) error {
	_, err := w.HandleBatchStatus(ctx, batch)
	return err
}

// HandleBatchStatus captures physical sources named by one watcher batch,
// promotes uncertain or removal-shaped batches to bounded audit, then drains
// uploads. Non-fatal capture rejections and discovery failures are returned in
// AuditAllResult while sibling sources and uploads continue.
func (w *Worker) HandleBatchStatus(
	ctx context.Context,
	batch syncpkg.WatchBatch,
) (AuditAllResult, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if batch.FullSync {
		res, status, auditErr := w.auditAllFullLocked(ctx)
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		drainErr := w.drainLocked(ctx)
		if auditErr != nil {
			return res, auditErr
		}
		if drainErr != nil {
			return res, drainErr
		}
		if status.degraded != 0 || !status.complete {
			return res, fmt.Errorf(
				"%w: degraded=%d discovery_complete=%t",
				ErrFullSyncIncomplete, status.degraded, status.complete,
			)
		}
		return res, nil
	}
	if len(batch.ReconcileRoots) != 0 || len(batch.Renames) != 0 {
		res, auditErr := w.auditAllWithStatusLocked(ctx)
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		drainErr := w.drainLocked(ctx)
		if auditErr != nil {
			return res, auditErr
		}
		return res, drainErr
	}
	var out AuditAllResult
	var captureErr error
	for _, provider := range w.providers {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if provider.Capabilities().RawCapture.Support != parser.CapabilitySupported {
			continue
		}
		typ := provider.Definition().Type
		plan, err := provider.WatchPlan(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			captureErr = errors.Join(captureErr, err)
			continue
		}
		needsAudit := false
		seen := make(map[string]struct{})
		for _, path := range batch.Paths {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			for _, root := range plan.Roots {
				if !rawWatchPathWithin(root.Path, path) {
					continue
				}
				if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
					needsAudit = true
					break
				} else if err != nil {
					captureErr = errors.Join(captureErr, fmt.Errorf("rawwatch: inspect changed source: %w", err))
					break
				}
				sources, err := parser.RawCaptureSourcesForChangedPath(
					ctx, provider, parser.ChangedPathRequest{
						Path: path, EventKind: "change", WatchRoot: root.Path,
					},
				)
				if err != nil {
					if ctx.Err() != nil {
						return out, ctx.Err()
					}
					captureErr = errors.Join(captureErr, err)
					continue
				}
				if len(sources) == 0 {
					needsAudit = true
				}
				for _, source := range sources {
					if ctx.Err() != nil {
						return out, ctx.Err()
					}
					key := rawWatchSourceDedupKey(source)
					if _, exists := seen[key]; exists {
						continue
					}
					seen[key] = struct{}{}
					capture, err := w.capturer.Capture(ctx, provider, source)
					if err != nil {
						if ctx.Err() != nil {
							return out, ctx.Err()
						}
						if errors.Is(err, rawcapture.ErrSourceChanged) ||
							rawWatchPathMissing(path) {
							needsAudit = true
							continue
						}
						captureErr = errors.Join(captureErr, fmt.Errorf("rawwatch: capture changed source: %w", err))
						continue
					}
					if capture.Status == rawcapture.StatusRejected {
						if !slices.Contains(out.FailedProviders, typ) {
							out.FailedProviders = append(out.FailedProviders, typ)
						}
						if out.SoftError == nil {
							out.SoftError = fmt.Errorf("rawwatch: capture %s: %w", typ, ErrCaptureRejected)
						}
					}
				}
			}
		}
		if needsAudit {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			res, err := w.auditor.AuditProvider(ctx, provider)
			if err != nil {
				if ctx.Err() != nil {
					return out, ctx.Err()
				}
				if !slices.Contains(out.FailedProviders, typ) {
					out.FailedProviders = append(out.FailedProviders, typ)
				}
				captureErr = errors.Join(captureErr, err)
				continue
			}
			recordProviderAuditResult(&out, typ, res)
		}
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	drainErr := w.drainLocked(ctx)
	if captureErr != nil {
		return out, captureErr
	}
	return out, drainErr
}

func rawWatchSourceDedupKey(source parser.SourceRef) string {
	physical := source.FingerprintKey
	if physical == "" {
		physical = source.DisplayPath
	}
	return string(source.Provider) + "\x00" + source.Key + "\x00" + physical
}

func rawWatchPathMissing(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

// AuditAll runs one bounded repair pass per supported provider and drains any
// newly ready generations.
func (w *Worker) AuditAll(ctx context.Context) error {
	_, err := w.AuditAllStatus(ctx)
	return err
}

// AuditAllStatus runs one bounded repair pass per supported provider and drains
// any newly ready generations. The returned AuditAllResult lists active
// providers and those whose discovery pass finished cleanly and completely.
func (w *Worker) AuditAllStatus(ctx context.Context) (AuditAllResult, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	result, auditErr := w.auditAllWithStatusLocked(ctx)
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	drainErr := w.drainLocked(ctx)
	if auditErr != nil {
		return result, auditErr
	}
	return result, drainErr
}

// Drain uploads all currently ready generations until the durable retry fence
// or an empty outbox stops work.
func (w *Worker) Drain(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.drainLocked(ctx)
}

func (w *Worker) auditAllWithStatusLocked(ctx context.Context) (AuditAllResult, error) {
	var out AuditAllResult
	for _, provider := range w.providers {
		if provider.Capabilities().RawCapture.Support != parser.CapabilitySupported {
			continue
		}
		out.Providers = append(out.Providers, provider.Definition().Type)
	}
	var auditErr error
	for _, provider := range w.providers {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if provider.Capabilities().RawCapture.Support != parser.CapabilitySupported {
			continue
		}
		typ := provider.Definition().Type
		res, err := w.auditor.AuditProvider(ctx, provider)
		if err != nil {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			if !slices.Contains(out.FailedProviders, typ) {
				out.FailedProviders = append(out.FailedProviders, typ)
			}
			auditErr = errors.Join(auditErr, fmt.Errorf("rawwatch: audit %s: %w", typ, err))
			continue
		}
		recordProviderAuditResult(&out, typ, res)
	}
	return out, auditErr
}

func recordProviderAuditResult(
	out *AuditAllResult,
	typ parser.AgentType,
	res AuditResult,
) {
	softFailed := false
	if res.DiscoveryErr != nil {
		softFailed = true
		if !slices.Contains(out.FailedProviders, typ) {
			out.FailedProviders = append(out.FailedProviders, typ)
		}
		if out.SoftError == nil {
			out.SoftError = fmt.Errorf("rawwatch: audit %s: %w: %w", typ, ErrDiscoveryIncomplete, res.DiscoveryErr)
		}
	}
	if res.Rejected > 0 {
		softFailed = true
		if !slices.Contains(out.FailedProviders, typ) {
			out.FailedProviders = append(out.FailedProviders, typ)
		}
		if out.SoftError == nil {
			out.SoftError = fmt.Errorf("rawwatch: audit %s: %w", typ, ErrCaptureRejected)
		}
	}
	if !softFailed && res.PassFinished && res.PassClean && res.Complete &&
		res.Degraded == 0 && res.Changed == 0 && res.Unsupported == 0 {
		if !slices.Contains(out.CompletedProviders, typ) {
			out.CompletedProviders = append(out.CompletedProviders, typ)
		}
	}
}

func (w *Worker) auditAllFullLocked(ctx context.Context) (AuditAllResult, fullAuditStatus, error) {
	var out AuditAllResult
	for _, provider := range w.providers {
		if provider.Capabilities().RawCapture.Support != parser.CapabilitySupported {
			continue
		}
		out.Providers = append(out.Providers, provider.Definition().Type)
	}
	status := fullAuditStatus{complete: true}
	var auditErr error
	for _, provider := range w.providers {
		if ctx.Err() != nil {
			return out, status, ctx.Err()
		}
		if provider.Capabilities().RawCapture.Support != parser.CapabilitySupported {
			continue
		}
		typ := provider.Definition().Type
		result, err := w.auditor.AuditProviderFull(ctx, provider)
		if err != nil {
			if ctx.Err() != nil {
				return out, status, ctx.Err()
			}
			status.complete = false
			if !slices.Contains(out.FailedProviders, typ) {
				out.FailedProviders = append(out.FailedProviders, typ)
			}
			auditErr = errors.Join(auditErr, fmt.Errorf(
				"rawwatch: full audit %s: %w", typ, err,
			))
			continue
		}
		status.degraded += result.Degraded
		status.complete = status.complete && result.Complete
		if result.Complete && result.Degraded == 0 && !slices.Contains(out.CompletedProviders, typ) {
			out.CompletedProviders = append(out.CompletedProviders, typ)
		}
	}
	return out, status, auditErr
}

func (w *Worker) drainLocked(ctx context.Context) error {
	if w.uploader == nil {
		return nil
	}
	for {
		_, found, err := w.uploader.UploadNext(ctx)
		if err != nil {
			if errors.Is(err, rawupload.ErrPermanentFailure) {
				continue
			}
			return fmt.Errorf("rawwatch: %w: %w", ErrUpload, err)
		}
		if !found {
			return nil
		}
	}
}

func rawWatchPathWithin(root, path string) bool {
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
