// Package rawwatch captures provider watcher events and repairs missed events
// with bounded periodic audits, without invoking normalized parsing.
package rawwatch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"go.kenn.io/agentsview/internal/parser"
	"go.kenn.io/agentsview/internal/rawcapture"
	"go.kenn.io/agentsview/internal/rawcheckpoint"
)

// AuditResult summarizes bounded work for one provider pass.
type AuditResult struct {
	Candidates        int
	Changed           int
	Unsupported       int
	PassFinished      bool
	PassClean         bool
	DiscoveryComplete bool
	DiscoveryErr      error
	Visited           int
	Captured          int
	Unchanged         int
	Tombstoned        int
	Degraded          int
	Rejected          int
	Complete          bool
	omittedSources    bool
}

// Auditor rotates capture work and repairs sources missed by watcher events.
type Auditor struct {
	runID         string
	store         *rawcheckpoint.Store
	capturer      *rawcapture.Capturer
	maxWork       int
	scans         map[parser.AgentType]*auditDiscoveryScan
	nextKnownRoot map[parser.AgentType]int
	knownAfter    map[string]string
}

// NewAuditor constructs a bounded auditor. maxWork must be positive.
func NewAuditor(
	store *rawcheckpoint.Store,
	capturer *rawcapture.Capturer,
	maxWork int,
) *Auditor {
	if maxWork <= 0 {
		maxWork = 1
	}
	return &Auditor{
		store: store, capturer: capturer, maxWork: maxWork,
		scans:         make(map[parser.AgentType]*auditDiscoveryScan),
		nextKnownRoot: make(map[parser.AgentType]int),
		knownAfter:    make(map[string]string),
	}
}

// AuditProvider reconciles at most maxWork source captures or tombstones.
func (a *Auditor) AuditProvider(
	ctx context.Context,
	provider parser.Provider,
) (AuditResult, error) {
	return a.auditProviderBounded(ctx, provider)
}

// AuditProviderFull reconciles every currently discovered or absent source.
// It is reserved for explicit full-sync markers; periodic audits stay bounded.
func (a *Auditor) AuditProviderFull(
	ctx context.Context,
	provider parser.Provider,
) (AuditResult, error) {
	a.stopDiscoveryScan(provider.Definition().Type)
	return a.auditProviderFull(ctx, provider)
}

type auditDiscoveryEvent struct {
	source   parser.SourceRef
	complete bool
	err      error
	terminal bool
	progress bool
	resume   chan struct{}
}

type auditDiscoveryScan struct {
	done              chan struct{}
	roots             []parser.WatchRoot
	checkedBefore     int
	checkedAfter      int
	failed            bool
	rejected          bool
	identityUncertain bool
	events            <-chan auditDiscoveryEvent
	cancel            context.CancelFunc
	resume            chan struct{}
	terminal          *auditDiscoveryEvent
	known             []rawcheckpoint.SourceCheckpoint
	presentKnown      map[string]bool
	knownRoot         *parser.WatchRoot
}

func (a *Auditor) auditProviderBounded(
	ctx context.Context,
	provider parser.Provider,
) (AuditResult, error) {
	result := AuditResult{}
	providerType := provider.Definition().Type
	traversalRemaining := a.maxWork
	scan, err := a.discoveryScan(ctx, provider, &traversalRemaining)
	if err != nil {
		return result, err
	}
	if a.runID != "" && scan.failed && scan.events == nil {
		result.PassFinished = true
		a.stopDiscoveryScan(providerType)
		return result, nil
	}
	if scan.events == nil {
		return result, nil
	}
	if scan.resume != nil {
		close(scan.resume)
		scan.resume = nil
		traversalRemaining--
		if traversalRemaining == 0 {
			return result, nil
		}
	}

	remaining := a.maxWork
	seenPhysical := make(map[string]struct{}, a.maxWork)
	var captureErr error
	if scan.terminal != nil {
		event := *scan.terminal
		scan.terminal = nil
		return a.finishDiscoveryScan(
			ctx, providerType, scan, event, result, remaining, &traversalRemaining,
		)
	}
	for {
		if traversalRemaining == 0 {
			return result, captureErr
		}
		var event auditDiscoveryEvent
		var ok bool
		select {
		case <-ctx.Done():
			a.stopDiscoveryScan(providerType)
			return result, ctx.Err()
		case event, ok = <-scan.events:
		}
		if !ok {
			result.PassFinished = true
			a.stopDiscoveryScan(providerType)
			return result, captureErr
		}
		if event.terminal {
			res, finishErr := a.finishDiscoveryScan(
				ctx, providerType, scan, event, result, remaining, &traversalRemaining,
			)
			return res, errors.Join(captureErr, finishErr)
		}
		if event.progress {
			traversalRemaining--
			if traversalRemaining == 0 {
				scan.resume = event.resume
				return result, captureErr
			}
			close(event.resume)
			continue
		}
		result.Candidates++
		// Backfill charges every candidate so resume skips cannot bypass the
		// batch bound; watch charges only capture attempts.
		if a.runID != "" {
			remaining--
		}
		identity, supported, err := a.rawCaptureSourceIdentity(ctx, provider, event.source)
		if err != nil {
			if a.runID == "" && ctx.Err() == nil {
				scan.failed = true
				scan.identityUncertain = true
				captureErr = errors.Join(captureErr, err)
				remaining--
				if remaining == 0 {
					return result, captureErr
				}
				continue
			}
			a.stopDiscoveryScan(providerType)
			return result, err
		}
		if !supported {
			result.Unsupported++
			scan.failed = true
			if a.runID != "" && remaining == 0 {
				return result, captureErr
			}
			continue
		}
		key := auditSourceIdentityKey(identity)
		if _, tracked := scan.presentKnown[key]; tracked {
			scan.presentKnown[key] = true
		}
		physicalKey := rawWatchSourceDedupKey(event.source)
		if _, duplicate := seenPhysical[physicalKey]; duplicate {
			if a.runID != "" && remaining == 0 {
				return result, captureErr
			}
			continue
		}
		seenPhysical[physicalKey] = struct{}{}
		var capture rawcapture.Result
		if a.runID != "" {
			member, found, lookupErr := a.store.BackfillSource(ctx, a.runID, identity)
			if lookupErr != nil {
				a.stopDiscoveryScan(providerType)
				return result, lookupErr
			}
			if found {
				if member.Status == "invalidated" {
					a.stopDiscoveryScan(providerType)
					return result, rawcheckpoint.ErrBackfillIncomplete
				}
				capture = rawcapture.Result{Status: rawcapture.StatusUnchanged, CaptureID: member.CaptureID, Source: identity}
			} else {
				capture, err = a.capturer.CaptureForBackfill(ctx, provider, event.source, a.runID)
			}
		} else {
			capture, err = a.capturer.Capture(ctx, provider, event.source)
			remaining--
		}
		result.Visited++
		if errors.Is(err, rawcapture.ErrSourceChanged) {
			result.Changed++
			scan.failed = true
			if remaining == 0 {
				return result, captureErr
			}
			continue
		}
		if err != nil {
			if a.runID == "" && ctx.Err() == nil {
				scan.failed = true
				captureErr = errors.Join(captureErr, err)
				if remaining == 0 {
					return result, captureErr
				}
				continue
			}
			a.stopDiscoveryScan(providerType)
			return result, err
		}
		result.countCapture(capture.Status, scan)
		if remaining == 0 {
			return result, captureErr
		}
	}
}

// countCapture records one capture outcome. A degraded or rejected source
// leaves the scan incomplete; only degraded also ends a backfill attempt, and
// a rejected one makes a bounded watch pass report incomplete without changing
// which absent sources reconcile.
func (r *AuditResult) countCapture(status rawcapture.Status, scan *auditDiscoveryScan) {
	switch status {
	case rawcapture.StatusCaptured:
		r.Captured++
	case rawcapture.StatusUnchanged:
		r.Unchanged++
	case rawcapture.StatusDegraded:
		scan.failed = true
		r.Degraded++
	case rawcapture.StatusRejected:
		scan.failed = true
		scan.rejected = true
		r.Rejected++
	}
}

func (a *Auditor) discoveryScan(
	ctx context.Context,
	provider parser.Provider,
	traversalRemaining *int,
) (*auditDiscoveryScan, error) {
	providerType := provider.Definition().Type
	if scan := a.scans[providerType]; scan != nil {
		if a.runID != "" {
			return a.prepareBackfillScan(ctx, provider, scan, traversalRemaining), nil
		}
		if scan.events == nil && *traversalRemaining > 0 {
			a.startDiscoveryScan(ctx, provider, scan)
		}
		return scan, nil
	}
	if a.runID != "" {
		roots, err := a.store.BackfillRoots(ctx, a.runID, providerType)
		if err != nil {
			return nil, err
		}
		scan := &auditDiscoveryScan{}
		for _, root := range roots {
			scan.roots = append(scan.roots, parser.WatchRoot{Path: root.LocalPath})
		}
		if len(roots) == 0 {
			scan.failed = true
		}
		a.scans[providerType] = scan
		return a.prepareBackfillScan(ctx, provider, scan, traversalRemaining), nil
	}
	watchPlan, err := provider.WatchPlan(ctx)
	if err != nil {
		return nil, err
	}
	known, knownRoot, err := a.nextKnownSourcePage(
		ctx, providerType, watchPlan.Roots, traversalRemaining,
	)
	if err != nil {
		return nil, err
	}
	presentKnown := make(map[string]bool, len(known))
	for _, source := range known {
		presentKnown[auditSourceIdentityKey(source.Source)] = false
	}

	scan := &auditDiscoveryScan{
		known: known, presentKnown: presentKnown,
		knownRoot: knownRoot,
	}
	a.scans[providerType] = scan
	if *traversalRemaining > 0 {
		a.startDiscoveryScan(ctx, provider, scan)
	}
	return scan, nil
}

func (a *Auditor) startDiscoveryScan(
	ctx context.Context,
	provider parser.Provider,
	scan *auditDiscoveryScan,
) {
	scanCtx, cancel := context.WithCancel(ctx)
	events := make(chan auditDiscoveryEvent)
	scan.events = events
	scan.cancel = cancel
	scan.done = make(chan struct{})
	go func() {
		defer close(scan.done)
		defer close(events)
		progressCtx := parser.WithRawCaptureDiscoveryProgress(scanCtx, func() error {
			resume := make(chan struct{})
			select {
			case events <- auditDiscoveryEvent{progress: true, resume: resume}:
			case <-scanCtx.Done():
				return scanCtx.Err()
			}
			select {
			case <-resume:
				return nil
			case <-scanCtx.Done():
				return scanCtx.Err()
			}
		})
		complete, discoveryErr := parser.StreamRawCaptureSources(
			progressCtx, provider, func(source parser.SourceRef) error {
				select {
				case events <- auditDiscoveryEvent{source: source}:
				case <-scanCtx.Done():
					return scanCtx.Err()
				}
				return nil
			},
		)
		select {
		case events <- auditDiscoveryEvent{
			complete: complete, err: discoveryErr, terminal: true,
		}:
		case <-scanCtx.Done():
		}
	}()
}

func (a *Auditor) finishDiscoveryScan(
	ctx context.Context,
	providerType parser.AgentType,
	scan *auditDiscoveryScan,
	event auditDiscoveryEvent,
	result AuditResult,
	remaining int,
	traversalRemaining *int,
) (AuditResult, error) {
	if a.runID != "" {
		for scan.checkedAfter < len(scan.roots) {
			if *traversalRemaining == 0 {
				scan.terminal = &event
				return result, nil
			}
			*traversalRemaining--
			if !rawAuditRootsComplete(ctx, scan.roots[scan.checkedAfter:scan.checkedAfter+1]) {
				result.PassFinished = true
				a.stopDiscoveryScan(providerType)
				return result, event.err
			}
			scan.checkedAfter++
		}
		result.PassFinished = true
		result.DiscoveryComplete = event.complete && event.err == nil
		result.Complete = event.complete && event.err == nil && !scan.failed
		result.omittedSources = (scan.rejected && event.complete && event.err == nil) ||
			parser.OnlyRawCaptureOmissions(event.err)
		a.stopDiscoveryScan(providerType)
		return result, event.err
	}
	discoveryComplete := event.complete
	var discoveryErr error
	if _, ok := errors.AsType[parser.DiscoveryIncompleteError](event.err); ok {
		discoveryComplete = false
		discoveryErr = event.err
	} else if errors.Is(event.err, os.ErrNotExist) {
		discoveryComplete = false
	} else if event.err != nil {
		a.stopDiscoveryScan(providerType)
		return result, event.err
	} else if !discoveryComplete {
		discoveryErr = ErrDiscoveryIncomplete
	}
	if discoveryComplete && len(scan.known) != 0 {
		if *traversalRemaining == 0 {
			scan.terminal = &event
			return result, nil
		}
		*traversalRemaining--
		if !rawAuditRootsComplete(ctx, []parser.WatchRoot{*scan.knownRoot}) {
			discoveryComplete = false
		}
	}
	if scan.identityUncertain {
		discoveryComplete = false
	}
	result.PassFinished = true
	result.DiscoveryComplete = discoveryComplete
	result.DiscoveryErr = discoveryErr
	result.Complete = discoveryComplete && !scan.rejected
	if discoveryComplete {
		for _, checkpoint := range scan.known {
			if remaining == 0 {
				break
			}
			if scan.presentKnown[auditSourceIdentityKey(checkpoint.Source)] {
				continue
			}
			remaining--
			_, queued, err := a.store.QueueTombstoneIfLatest(
				ctx, checkpoint.Source, checkpoint.CaptureID,
				checkpoint.ObservationRevision,
			)
			if errors.Is(err, rawcheckpoint.ErrOutboxFull) {
				scan.failed = true
				result.Degraded++
				continue
			}
			if err != nil {
				a.stopDiscoveryScan(providerType)
				return result, fmt.Errorf("rawwatch: queue tombstone: %w", err)
			}
			if queued {
				result.Tombstoned++
			}
		}
	}
	result.PassClean = discoveryComplete && !scan.failed && result.Degraded == 0
	a.stopDiscoveryScan(providerType)
	return result, nil
}

func (a *Auditor) stopDiscoveryScan(provider parser.AgentType) {
	if scan := a.scans[provider]; scan != nil {
		if scan.cancel != nil {
			scan.cancel()
		}
		if scan.done != nil {
			<-scan.done
		}
		delete(a.scans, provider)
	}
}

func (a *Auditor) rawCaptureSourceIdentity(
	ctx context.Context,
	provider parser.Provider,
	source parser.SourceRef,
) (rawcheckpoint.SourceIdentity, bool, error) {
	plan, supported, err := parser.ResolveRawCapturePlan(ctx, provider, source)
	if err != nil || !supported {
		return rawcheckpoint.SourceIdentity{}, supported, err
	}
	root, err := a.store.ResolveConfiguredRoot(
		ctx, source.Provider, plan.ConfiguredRoot,
	)
	if err != nil {
		return rawcheckpoint.SourceIdentity{}, false, err
	}
	return rawcheckpoint.SourceIdentity{
		Provider: source.Provider, ConfiguredRootID: root.ID,
		SourceKey: plan.SourceKey,
	}, true, nil
}

func (a *Auditor) nextKnownSourcePage(
	ctx context.Context,
	provider parser.AgentType,
	roots []parser.WatchRoot,
	traversalRemaining *int,
) ([]rawcheckpoint.SourceCheckpoint, *parser.WatchRoot, error) {
	if len(roots) == 0 {
		return nil, nil, nil
	}
	start := a.nextKnownRoot[provider] % len(roots)
	for offset := 0; offset < len(roots) && *traversalRemaining > 0; offset++ {
		rootIndex := (start + offset) % len(roots)
		a.nextKnownRoot[provider] = (rootIndex + 1) % len(roots)
		*traversalRemaining--
		if roots[rootIndex].Optional {
			if _, err := os.Stat(roots[rootIndex].Path); errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return nil, nil, err
			}
		}
		if !rawAuditRootsComplete(ctx, []parser.WatchRoot{roots[rootIndex]}) {
			continue
		}
		root, err := a.store.ResolveConfiguredRoot(
			ctx, provider, roots[rootIndex].Path,
		)
		if err != nil {
			return nil, nil, err
		}
		after := a.knownAfter[root.ID]
		sources, err := a.store.ConfiguredRootSourcesPage(
			ctx, root.Provider, root.ID, after, a.maxWork,
		)
		if err != nil {
			return nil, nil, err
		}
		if len(sources) == 0 {
			continue
		}
		a.knownAfter[root.ID] = sources[len(sources)-1].Source.SourceKey
		selectedRoot := roots[rootIndex]
		return sources, &selectedRoot, nil
	}
	return nil, nil, nil
}

func auditSourceIdentityKey(source rawcheckpoint.SourceIdentity) string {
	return string(source.Provider) + "\x00" + source.ConfiguredRootID + "\x00" + source.SourceKey
}

func (a *Auditor) auditProviderFull(
	ctx context.Context,
	provider parser.Provider,
) (AuditResult, error) {
	result := AuditResult{}
	discovery, err := parser.DiscoverRawCaptureSources(ctx, provider)
	if _, ok := errors.AsType[parser.DiscoveryIncompleteError](err); ok {
		discovery.Complete = false
	} else if errors.Is(err, os.ErrNotExist) {
		discovery.Complete = false
	} else if err != nil {
		return result, err
	}
	sources := discovery.Sources
	type discoveredSource struct {
		source parser.SourceRef
		rootID string
	}
	discovered := make([]discoveredSource, 0, len(sources))
	present := make(map[string]map[string]struct{})
	var captureErr error
	for _, source := range sources {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		plan, supported, err := parser.ResolveRawCapturePlan(ctx, provider, source)
		if err != nil {
			if ctx.Err() != nil {
				return result, ctx.Err()
			}
			discovery.Complete = false
			captureErr = errors.Join(captureErr, err)
			continue
		}
		if !supported {
			continue
		}
		root, err := a.store.ResolveConfiguredRoot(ctx, source.Provider, plan.ConfiguredRoot)
		if err != nil {
			if ctx.Err() != nil {
				return result, ctx.Err()
			}
			discovery.Complete = false
			captureErr = errors.Join(captureErr, err)
			continue
		}
		if present[root.ID] == nil {
			present[root.ID] = make(map[string]struct{})
		}
		present[root.ID][plan.SourceKey] = struct{}{}
		discovered = append(discovered, discoveredSource{source: source, rootID: root.ID})
	}

	watchPlan, err := provider.WatchPlan(ctx)
	if err != nil {
		return result, err
	}
	discovery.Complete = discovery.Complete && rawAuditRootsComplete(ctx, watchPlan.Roots)
	result.Complete = discovery.Complete
	var absent []rawcheckpoint.SourceIdentity
	reconciledRootIDs := make(map[string]struct{}, len(watchPlan.Roots))
	degradedRootIDs := make(map[string]struct{})
	if discovery.Complete {
		for _, watchRoot := range watchPlan.Roots {
			if watchRoot.Optional {
				if _, err := os.Stat(watchRoot.Path); errors.Is(err, os.ErrNotExist) {
					continue
				} else if err != nil {
					return result, err
				}
			}
			root, err := a.store.ResolveConfiguredRoot(
				ctx, provider.Definition().Type, watchRoot.Path,
			)
			if err != nil {
				return result, err
			}
			reconciledRootIDs[root.ID] = struct{}{}
			known, err := a.store.ConfiguredRootSources(ctx, root.Provider, root.ID)
			if err != nil {
				return result, err
			}
			for _, source := range known {
				if _, exists := present[root.ID][source.SourceKey]; exists {
					continue
				}
				absent = append(absent, source)
			}
		}
	}
	for _, source := range absent {
		_, queued, err := a.store.QueueTombstone(ctx, source)
		if errors.Is(err, rawcheckpoint.ErrOutboxFull) {
			result.Degraded++
			degradedRootIDs[source.ConfiguredRootID] = struct{}{}
			continue
		}
		if err != nil {
			return result, fmt.Errorf("rawwatch: queue tombstone: %w", err)
		}
		if queued {
			result.Tombstoned++
		}
	}
	for _, item := range discovered {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		capture, err := a.capturer.Capture(ctx, provider, item.source)
		result.Visited++
		if errors.Is(err, rawcapture.ErrSourceChanged) {
			result.Degraded++
			degradedRootIDs[item.rootID] = struct{}{}
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return result, ctx.Err()
			}
			degradedRootIDs[item.rootID] = struct{}{}
			captureErr = errors.Join(captureErr, err)
			continue
		}
		switch capture.Status {
		case rawcapture.StatusCaptured:
			result.Captured++
		case rawcapture.StatusUnchanged:
			result.Unchanged++
		case rawcapture.StatusDegraded, rawcapture.StatusRejected:
			result.Degraded++
			degradedRootIDs[item.rootID] = struct{}{}
		}
	}
	for rootID := range reconciledRootIDs {
		if _, degraded := degradedRootIDs[rootID]; degraded {
			continue
		}
		if err := a.store.CompleteRootReconciliation(ctx, rootID); err != nil {
			return result, fmt.Errorf(
				"rawwatch: complete root reconciliation: %w", err,
			)
		}
	}
	return result, captureErr
}

func rawAuditRootsComplete(ctx context.Context, roots []parser.WatchRoot) bool {
	for _, root := range roots {
		if ctx.Err() != nil {
			return false
		}
		dir, err := os.Open(root.Path)
		if err != nil {
			if root.Optional && errors.Is(err, os.ErrNotExist) {
				continue
			}
			return false
		}
		info, statErr := dir.Stat()
		_, readErr := dir.Readdirnames(1)
		closeErr := dir.Close()
		if statErr != nil || !info.IsDir() || closeErr != nil ||
			(readErr != nil && !errors.Is(readErr, io.EOF)) {
			return false
		}
	}
	return true
}

// Close cancels and joins all suspended discovery workers. The caller must not
// call Close concurrently with an audit batch.
func (a *Auditor) Close() {
	for provider := range a.scans {
		a.stopDiscoveryScan(provider)
	}
}

func (a *Auditor) prepareBackfillScan(ctx context.Context, provider parser.Provider, scan *auditDiscoveryScan, remaining *int) *auditDiscoveryScan {
	if scan.events != nil || scan.failed {
		return scan
	}
	for scan.checkedBefore < len(scan.roots) {
		if *remaining == 0 {
			return scan
		}
		*remaining--
		if !rawAuditRootsComplete(ctx, scan.roots[scan.checkedBefore:scan.checkedBefore+1]) {
			scan.failed = true
			return scan
		}
		scan.checkedBefore++
	}
	if *remaining > 0 {
		a.startDiscoveryScan(ctx, provider, scan)
	}
	return scan
}
