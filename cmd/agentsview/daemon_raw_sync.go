package main

import (
	"context"
	"errors"
	"log"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cenkalti/backoff/v7"
	"go.kenn.io/agentsview/internal/config"
	"go.kenn.io/agentsview/internal/parser"
	"go.kenn.io/agentsview/internal/rawcheckpoint"
	"go.kenn.io/agentsview/internal/rawclient"
	"go.kenn.io/agentsview/internal/rawwatch"
	"go.kenn.io/agentsview/internal/server"
	syncpkg "go.kenn.io/agentsview/internal/sync"
)

const (
	defaultDaemonRawSyncSetupInitialBackoff = 5 * time.Second
	defaultDaemonRawSyncSetupMaxBackoff     = 5 * time.Minute
)

type daemonRawSyncRuntime interface {
	HandleBatchStatus(context.Context, syncpkg.WatchBatch) (rawwatch.AuditAllResult, error)
	AuditAllStatus(context.Context) (rawwatch.AuditAllResult, error)
	Drain(context.Context) error
	ClientSummary(context.Context) (rawcheckpoint.ClientStatus, error)
	Roots() []syncpkg.WatchRoot
	Close() error
}

func (r *rawSyncRuntime) HandleBatchStatus(ctx context.Context, batch syncpkg.WatchBatch) (rawwatch.AuditAllResult, error) {
	return r.worker.HandleBatchStatus(ctx, batch)
}

func (r *rawSyncRuntime) AuditAllStatus(ctx context.Context) (rawwatch.AuditAllResult, error) {
	return r.worker.AuditAllStatus(ctx)
}

func (r *rawSyncRuntime) Drain(ctx context.Context) error {
	return r.worker.Drain(ctx)
}

func (r *rawSyncRuntime) ClientSummary(ctx context.Context) (rawcheckpoint.ClientStatus, error) {
	if r.activeRoots != nil || len(r.providers) > 0 {
		return r.store.ClientSummaryForRoots(ctx, r.currentActiveRoots(ctx))
	}
	return r.store.ClientSummary(ctx)
}

func (r *rawSyncRuntime) Roots() []syncpkg.WatchRoot {
	return r.roots
}

type daemonRawSyncOptions struct {
	SharedWatcher       bool
	WaitWatchers        <-chan struct{}
	IdleTracker         *server.IdleTracker
	Debounce            time.Duration
	AuditInterval       time.Duration
	RetryInterval       time.Duration
	AuditLimit          int
	SetupInitialBackoff time.Duration
	SetupMaxBackoff     time.Duration
	OpenRuntime         func(context.Context, config.Config, rawSyncConnection, int) (daemonRawSyncRuntime, error)
	StartOwnedWatcher   func(config.Config, []syncpkg.WatchRoot, func(syncpkg.WatchBatch)) (func(), func() error, error)
}

// daemonRawSync manages hosted raw capture and upload inside the writable
// daemon. When local archive ingestion is active it shares the daemon's single
// file watcher via ObserveBatch; in hosted mode it owns one watcher itself.
type daemonRawSync struct {
	board         *rawwatch.StatusBoard
	idleTracker   *server.IdleTracker
	sharedWatcher bool
	waitWatchers  <-chan struct{}

	debounce            time.Duration
	auditInterval       time.Duration
	retryInterval       time.Duration
	auditLimit          int
	setupInitialBackoff time.Duration
	setupMaxBackoff     time.Duration

	openRuntime       func(context.Context, config.Config, rawSyncConnection, int) (daemonRawSyncRuntime, error)
	startOwnedWatcher func(config.Config, []syncpkg.WatchRoot, func(syncpkg.WatchBatch)) (func(), func() error, error)

	cfg atomic.Pointer[config.Config]

	batchMu      sync.Mutex
	batches      *syncpkg.WatchBatchAccumulator
	retryBatches *syncpkg.WatchBatchAccumulator
	stopped      bool

	// auditFailed is owned by the supervisor goroutine and persists across
	// provider reloads so an incomplete bounded scan on a replacement worker
	// cannot clear an unresolved audit error before clean discovery finishes.
	auditFailed map[parser.AgentType]struct{}

	batchWake chan struct{}
	reloadCh  chan struct{}

	mu      sync.Mutex
	started bool
	cancel  context.CancelFunc
	done    chan struct{}
}

func newDaemonRawSync(
	cfg config.Config,
	board *rawwatch.StatusBoard,
	opts daemonRawSyncOptions,
) *daemonRawSync {
	if opts.Debounce <= 0 {
		opts.Debounce = defaultRawSyncDebounce
	}
	if opts.AuditInterval <= 0 {
		opts.AuditInterval = defaultRawSyncAudit
	}
	if opts.RetryInterval <= 0 {
		opts.RetryInterval = defaultRawSyncRetry
	}
	if opts.AuditLimit <= 0 {
		opts.AuditLimit = defaultRawSyncAuditLimit
	}
	if opts.SetupInitialBackoff <= 0 {
		opts.SetupInitialBackoff = defaultDaemonRawSyncSetupInitialBackoff
	}
	if opts.SetupMaxBackoff <= 0 {
		opts.SetupMaxBackoff = defaultDaemonRawSyncSetupMaxBackoff
	}
	if opts.OpenRuntime == nil {
		opts.OpenRuntime = func(
			ctx context.Context, appCfg config.Config, conn rawSyncConnection, auditLimit int,
		) (daemonRawSyncRuntime, error) {
			return openRawSyncRuntime(ctx, appCfg, conn, auditLimit)
		}
	}
	if opts.StartOwnedWatcher == nil {
		opts.StartOwnedWatcher = startDaemonRawSyncOwnedWatcher
	}
	d := &daemonRawSync{
		board:               board,
		idleTracker:         opts.IdleTracker,
		sharedWatcher:       opts.SharedWatcher,
		waitWatchers:        opts.WaitWatchers,
		debounce:            opts.Debounce,
		auditInterval:       opts.AuditInterval,
		retryInterval:       opts.RetryInterval,
		auditLimit:          opts.AuditLimit,
		setupInitialBackoff: opts.SetupInitialBackoff,
		setupMaxBackoff:     opts.SetupMaxBackoff,
		openRuntime:         opts.OpenRuntime,
		startOwnedWatcher:   opts.StartOwnedWatcher,
		batches:             syncpkg.NewWatchBatchAccumulator(nil),
		retryBatches:        syncpkg.NewWatchBatchAccumulator(nil),
		auditFailed:         make(map[parser.AgentType]struct{}),
		batchWake:           make(chan struct{}, 1),
		reloadCh:            make(chan struct{}, 1),
	}
	d.cfg.Store(&cfg)
	return d
}

// ObserveBatch queues a filesystem change batch observed by the shared daemon
// watcher. It never blocks and is safe to call before Start or after Stop.
func (d *daemonRawSync) ObserveBatch(batch syncpkg.WatchBatch) {
	if d == nil {
		return
	}
	d.batchMu.Lock()
	if d.stopped {
		d.batchMu.Unlock()
		return
	}
	d.batches.Add(batch)
	d.batchMu.Unlock()
	select {
	case d.batchWake <- struct{}{}:
	default:
	}
}

// Reload updates the provider configuration used by daemon raw capture and
// schedules a runtime refresh so newly added or changed roots take effect.
func (d *daemonRawSync) Reload(next config.Config) {
	if d == nil {
		return
	}
	d.cfg.Store(&next)
	select {
	case d.reloadCh <- struct{}{}:
	default:
	}
}

// Start launches the raw-capture supervisor goroutine. Safe to call once.
func (d *daemonRawSync) Start(ctx context.Context) {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.started {
		d.mu.Unlock()
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	d.started = true
	d.cancel = cancel
	d.done = done
	d.mu.Unlock()

	go func() {
		defer close(done)
		d.run(runCtx)
	}()
}

// Stop cancels daemon raw capture and waits for the background worker, owned
// watcher, and checkpoint store to shut down cleanly.
func (d *daemonRawSync) Stop() {
	if d == nil {
		return
	}
	d.batchMu.Lock()
	d.stopped = true
	d.batchMu.Unlock()

	d.mu.Lock()
	cancel, done := d.cancel, d.done
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (d *daemonRawSync) takeObservedBatch() (syncpkg.WatchBatch, bool) {
	d.batchMu.Lock()
	defer d.batchMu.Unlock()
	return d.batches.Take()
}

func (d *daemonRawSync) takeRetryBatch() (syncpkg.WatchBatch, bool) {
	d.batchMu.Lock()
	defer d.batchMu.Unlock()
	return d.retryBatches.Take()
}

func (d *daemonRawSync) retryBatchesEmpty() bool {
	d.batchMu.Lock()
	defer d.batchMu.Unlock()
	return d.retryBatches.Empty()
}

func (d *daemonRawSync) retainRetryBatch(batch syncpkg.WatchBatch) {
	d.batchMu.Lock()
	defer d.batchMu.Unlock()
	if !d.stopped {
		d.retryBatches.Add(rawSyncWatchRetryBatch(batch))
	}
}

func (d *daemonRawSync) withWork(fn func()) {
	if d.idleTracker == nil {
		fn()
		return
	}
	done, ok := d.idleTracker.BeginWork()
	if !ok {
		return
	}
	defer done()
	fn()
}

func (d *daemonRawSync) run(ctx context.Context) {
	var isReload bool
	for ctx.Err() == nil {
		rt, conn, permanent, err := d.openWithBackoff(ctx)
		if err != nil {
			if !permanent || ctx.Err() != nil {
				return
			}
			// Permanent config/checkpoint error: stop retrying automatically
			// but stay alive so a provider or settings reload can recover.
			select {
			case <-ctx.Done():
				return
			case <-d.reloadCh:
				isReload = false
				continue
			}
		}
		reloadRequested := d.runActive(ctx, rt, conn, isReload)
		if err := rt.Close(); err != nil && ctx.Err() == nil {
			log.Printf("warning: daemon raw-sync checkpoint close failed%s", rawSyncErrorSuffix(err))
		}
		if !reloadRequested {
			return
		}
		isReload = true
	}
}

func (d *daemonRawSync) openWithBackoff(
	ctx context.Context,
) (daemonRawSyncRuntime, rawSyncConnection, bool, error) {
	policy := backoff.NewExponentialBackOff()
	policy.InitialInterval = d.setupInitialBackoff
	policy.MaxInterval = d.setupMaxBackoff
	policy.Reset()

	var lastLogged string
	for {
		// Drain any pending reload signal before loading current config.
		select {
		case <-d.reloadCh:
		default:
		}
		if ctx.Err() != nil {
			return nil, rawSyncConnection{}, false, ctx.Err()
		}

		cfg := *d.cfg.Load()
		resolved, err := resolveRawSyncConnection(cfg, "", "", false)
		if err != nil {
			reason := classifyDaemonRawSyncConfigError(err)
			d.board.SetState(rawwatch.StateConfigError, reason)
			d.board.RecordError(reason)
			if reason != lastLogged {
				log.Printf("warning: daemon raw-sync configuration invalid: %s (retrying)", reason)
				lastLogged = reason
			}
		} else {
			d.board.SetDeviceID(resolved.DeviceID)
			rt, openErr := d.openRuntime(ctx, cfg, resolved, d.auditLimit)
			if openErr == nil {
				return rt, resolved, false, nil
			}
			if ctx.Err() != nil {
				return nil, rawSyncConnection{}, false, ctx.Err()
			}
			switch {
			case errors.Is(openErr, rawcheckpoint.ErrDeviceMismatch),
				errors.Is(openErr, rawcheckpoint.ErrDestinationMismatch),
				errors.Is(openErr, rawcheckpoint.ErrDestinationUnknown):
				reason := rawwatch.ClassifyError(openErr)
				d.board.SetState(rawwatch.StateConfigError, reason)
				d.board.RecordError(reason)
				log.Printf("warning: daemon raw-sync disabled due to checkpoint conflict: %s", reason)
				return nil, rawSyncConnection{}, true, openErr
			case errors.Is(openErr, rawcheckpoint.ErrStoreLocked):
				reason := rawwatch.ClassifyError(openErr)
				d.board.SetState(rawwatch.StateError, reason)
				d.board.RecordError(reason)
				if reason != lastLogged {
					log.Printf("warning: daemon raw-sync waiting for checkpoint lock: %s", reason)
					lastLogged = reason
				}
			case errors.Is(openErr, errNoRawCaptureProviders):
				clear(d.auditFailed)
				d.board.ClearAuditError()
				reason := errNoRawCaptureProviders.Error()
				d.board.SetState(rawwatch.StateConfigError, reason)
				d.board.RecordError(reason)
				log.Printf("warning: daemon raw-sync disabled: %s", reason)
				return nil, rawSyncConnection{}, true, openErr
			default:
				reason := rawwatch.ClassifyError(openErr)
				if reason == "" {
					reason = "failed to open raw-sync checkpoint"
				}
				d.board.SetState(rawwatch.StateError, reason)
				d.board.RecordError(reason)
				if reason != lastLogged {
					log.Printf("warning: daemon raw-sync startup failed: %s (retrying)", reason)
					lastLogged = reason
				}
			}
		}

		wait := policy.NextBackOff()
		if wait == backoff.Stop {
			wait = d.setupMaxBackoff
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, rawSyncConnection{}, false, ctx.Err()
		case <-d.reloadCh:
			timer.Stop()
			policy.Reset()
		case <-timer.C:
		}
	}
}

func (d *daemonRawSync) runActive(
	ctx context.Context,
	rt daemonRawSyncRuntime,
	conn rawSyncConnection,
	isReload bool,
) bool {
	cfg := *d.cfg.Load()
	d.board.SetDeviceID(conn.DeviceID)
	d.board.SetState(rawwatch.StateRunning, "")
	if !isReload {
		d.board.ClearError()
	}

	var lastAccepted *time.Time
	if cs, err := rt.ClientSummary(ctx); err == nil {
		d.board.UpdateCheckpoint(cs)
		lastAccepted = cs.LastAcceptedAt
	}

	stopWatcher := func() {}
	var refreshRoots func() error
	if !d.sharedWatcher {
		stop, refresh, err := d.startOwnedWatcher(cfg, rt.Roots(), d.ObserveBatch)
		if err != nil {
			log.Printf("warning: daemon raw-sync watcher unavailable%s; periodic audit remains active", rawSyncErrorSuffix(err))
		} else {
			stopWatcher = stop
			refreshRoots = refresh
		}
	}
	defer stopWatcher()

	type rawSyncStepKind uint8
	const (
		stepDrain rawSyncStepKind = iota
		stepBatch
		stepAudit
	)

	isUploadFailure := func(err error) bool {
		var apiErr rawclient.APIError
		return errors.Is(err, rawwatch.ErrUpload) || rawclient.AsAPIError(err, &apiErr)
	}

	reconcileAuditFailures := func(res rawwatch.AuditAllResult, hardCaptureFailed bool) {
		// Retire failures for providers that were removed or disabled on reload.
		for provider := range d.auditFailed {
			if provider != "" && len(res.Providers) > 0 && !slices.Contains(res.Providers, provider) {
				delete(d.auditFailed, provider)
			}
		}
		for _, provider := range res.CompletedProviders {
			delete(d.auditFailed, provider)
		}
		for _, provider := range res.FailedProviders {
			d.auditFailed[provider] = struct{}{}
		}
		if hardCaptureFailed && len(res.FailedProviders) == 0 {
			d.auditFailed[""] = struct{}{}
		}
		if res.SoftError != nil {
			reason := rawwatch.ClassifyError(res.SoftError)
			if reason == "" {
				reason = "capture failed"
			}
			log.Printf("warning: daemon raw-sync capture incomplete: %s", reason)
			d.board.RecordAuditError(reason)
			return
		}
		if hardCaptureFailed {
			return
		}
		// When a fake/custom runtime reports no per-provider names, a clean
		// pass with empty FailedProviders clears the unnamed sentinel only if
		// CompletedProviders matched.
		if _, hasUnnamed := d.auditFailed[""]; hasUnnamed && len(res.CompletedProviders) > 0 {
			delete(d.auditFailed, "")
		}
		if len(d.auditFailed) == 0 {
			d.board.ClearAuditError()
		}
	}

	runStep := func(op string, kind rawSyncStepKind, fn func(context.Context) (rawwatch.AuditAllResult, error)) error {
		var auditRes rawwatch.AuditAllResult
		var stepErr error
		d.withWork(func() {
			auditRes, stepErr = fn(ctx)
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if stepErr != nil {
			reason := rawwatch.ClassifyError(stepErr)
			if reason == "" {
				reason = op + " failed"
			}
			log.Printf("warning: daemon raw-sync %s failed: %s", op, reason)
			switch {
			case kind == stepDrain || isUploadFailure(stepErr):
				d.board.RecordError(reason)
				// Capture itself finished and only the trailing upload drain
				// failed, so reconcile audit/soft-rejection state and retire
				// local capture errors when covered.
				if kind == stepAudit || kind == stepBatch {
					reconcileAuditFailures(auditRes, false)
				}
				if (kind == stepBatch || (kind == stepAudit && len(d.auditFailed) == 0)) && d.retryBatchesEmpty() {
					d.board.ClearCaptureError()
				}
			case kind == stepAudit:
				reconcileAuditFailures(auditRes, true)
				d.board.RecordAuditError(reason)
			case kind == stepBatch:
				reconcileAuditFailures(auditRes, false)
				if len(auditRes.FailedProviders) > 0 {
					d.board.RecordAuditError(reason)
				} else {
					d.board.RecordCaptureError(reason)
				}
			}
		} else {
			switch kind {
			case stepAudit:
				reconcileAuditFailures(auditRes, false)
				if len(d.auditFailed) == 0 && d.retryBatchesEmpty() {
					d.board.ClearCaptureError()
				}
			case stepBatch:
				reconcileAuditFailures(auditRes, false)
				if d.retryBatchesEmpty() {
					d.board.ClearCaptureError()
				}
			case stepDrain:
			}
		}
		if cs, err := rt.ClientSummary(ctx); err == nil {
			d.board.UpdateCheckpoint(cs)
			if stepErr == nil {
				retryablePending := max(cs.PendingGenerations-cs.PermanentFailures, 0)
				acceptedAdvanced := cs.LastAcceptedAt != nil &&
					(lastAccepted == nil || cs.LastAcceptedAt.After(*lastAccepted))
				if retryablePending == 0 || acceptedAdvanced {
					d.board.ClearError()
				}
			}
			if cs.LastAcceptedAt != nil {
				lastAccepted = cs.LastAcceptedAt
			}
		}
		return stepErr
	}

	// Wait for the daemon's shared watcher registration to finish before
	// running the initial raw-capture scan so edits made after the scan begins
	// cannot fall into a pre-registration blind spot. HTTP startup remains
	// non-blocking because runActive executes on the supervisor goroutine.
	if d.sharedWatcher && !isReload && d.waitWatchers != nil {
		select {
		case <-ctx.Done():
			return false
		case <-d.reloadCh:
			return true
		case <-d.waitWatchers:
		}
	}

	_ = runStep("initial audit", stepAudit, rt.AuditAllStatus)
	if ctx.Err() != nil {
		return false
	}

	auditTicker := time.NewTicker(d.auditInterval)
	retryTicker := time.NewTicker(d.retryInterval)
	defer auditTicker.Stop()
	defer retryTicker.Stop()

	var debounceTimer *time.Timer
	var debounceC <-chan time.Time
	stopDebounce := func() {
		if debounceTimer != nil {
			debounceTimer.Stop()
			debounceTimer = nil
			debounceC = nil
		}
	}
	defer stopDebounce()

	// Arm debounce immediately if events accumulated during startup audit.
	d.batchMu.Lock()
	hasBuffered := !d.batches.Empty()
	d.batchMu.Unlock()
	if hasBuffered {
		debounceTimer = time.NewTimer(d.debounce)
		debounceC = debounceTimer.C
	}

	for {
		select {
		case <-ctx.Done():
			return false
		case <-d.reloadCh:
			return true
		case <-d.batchWake:
			if debounceTimer == nil {
				debounceTimer = time.NewTimer(d.debounce)
				debounceC = debounceTimer.C
			}
		case <-debounceC:
			debounceTimer = nil
			debounceC = nil
			batch, ok := d.takeObservedBatch()
			if !ok {
				continue
			}
			if err := runStep("watch batch", stepBatch, func(ctx context.Context) (rawwatch.AuditAllResult, error) {
				return rt.HandleBatchStatus(ctx, batch)
			}); err != nil && ctx.Err() == nil {
				d.retainRetryBatch(batch)
			}
		case <-auditTicker.C:
			_ = runStep("audit", stepAudit, rt.AuditAllStatus)
		case <-retryTicker.C:
			if refreshRoots != nil {
				if err := refreshRoots(); err != nil && ctx.Err() == nil {
					log.Printf("warning: daemon raw-sync watcher registration retry failed%s", rawSyncErrorSuffix(err))
				}
			}
			if batch, ok := d.takeRetryBatch(); ok {
				err := runStep("watch retry", stepBatch, func(ctx context.Context) (rawwatch.AuditAllResult, error) {
					return rt.HandleBatchStatus(ctx, batch)
				})
				if err != nil && ctx.Err() == nil {
					d.retainRetryBatch(batch)
					// If capture failed before reaching upload drain, still
					// drain already-queued generations so one unreadable file
					// cannot starve uploads of other sources.
					if !isUploadFailure(err) {
						_ = runStep("upload retry", stepDrain, func(ctx context.Context) (rawwatch.AuditAllResult, error) {
							return rawwatch.AuditAllResult{}, rt.Drain(ctx)
						})
					}
				}
				continue
			}
			_ = runStep("upload retry", stepDrain, func(ctx context.Context) (rawwatch.AuditAllResult, error) {
				return rawwatch.AuditAllResult{}, rt.Drain(ctx)
			})
		}
	}
}

func startDaemonRawSyncOwnedWatcher(
	cfg config.Config,
	roots []syncpkg.WatchRoot,
	observe func(syncpkg.WatchBatch),
) (func(), func() error, error) {
	watcher, err := syncpkg.NewWatcherWithCallback(
		watcherBatchDelay,
		watcherBatchDelay,
		func(_ context.Context, batch syncpkg.WatchBatch) error {
			observe(batch)
			return nil
		},
		cfg.WatchExcludePatterns,
		syncpkg.WatcherOptions{},
	)
	if err != nil {
		return nil, nil, err
	}
	pendingRoots, uncovered := registerRawSyncRoots(watcher, roots)
	if uncovered != 0 {
		log.Printf("warning: daemon raw-sync watcher has %d uncovered roots; registration retry and periodic audit remain active", uncovered)
	}
	if err := watcher.Start(); err != nil {
		watcher.Stop()
		return nil, nil, err
	}
	refresh := func() error {
		var refreshErr error
		pendingRoots, refreshErr = refreshRawSyncRoots(watcher, pendingRoots)
		return refreshErr
	}
	return watcher.Stop, refresh, nil
}
