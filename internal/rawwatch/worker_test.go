package rawwatch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/agentsview/internal/parser"
	"go.kenn.io/agentsview/internal/rawcapture"
	"go.kenn.io/agentsview/internal/rawcheckpoint"
	"go.kenn.io/agentsview/internal/rawclient"
	"go.kenn.io/agentsview/internal/rawsync"
	"go.kenn.io/agentsview/internal/rawupload"
	syncpkg "go.kenn.io/agentsview/internal/sync"
)

type recordingRawUploadTransport struct {
	commits    int
	commitErrs []error
}

func (t *recordingRawUploadTransport) MissingObjects(
	context.Context,
	parser.AgentType,
	[]rawsync.ObjectRef,
) ([]rawsync.ObjectRef, error) {
	return nil, nil
}

func (t *recordingRawUploadTransport) UploadObject(
	context.Context,
	parser.AgentType,
	rawsync.ObjectRef,
	io.ReaderAt,
) error {
	return nil
}

func (t *recordingRawUploadTransport) CommitManifest(
	_ context.Context,
	_ rawsync.Manifest,
) (rawsync.CommitResult, error) {
	t.commits++
	if t.commits <= len(t.commitErrs) && t.commitErrs[t.commits-1] != nil {
		return rawsync.CommitResult{}, t.commitErrs[t.commits-1]
	}
	return rawsync.CommitResult{
		ManifestID: fmt.Sprintf("%064x", t.commits),
		Receipt:    fmt.Sprintf("%064x", t.commits+100),
		Generation: 1,
		Created:    true,
	}, nil
}

func TestWorkerDrainSkipsPermanentlyRejectedGeneration(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.jsonl", "second.jsonl"} {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o600))
	}
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.SetDevice(t.Context(), "device-a"))
	provider := newAuditProvider(root)
	capturer := rawcapture.New(store)
	transport := &recordingRawUploadTransport{commitErrs: []error{
		&rawclient.APIError{
			Status: http.StatusBadRequest, Code: rawclient.CodeInvalidRequest,
		},
	}}
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 16), rawupload.New(store, transport, "device-a"),
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true})

	require.NoError(t, err)
	assert.Equal(t, 2, transport.commits,
		"a rejected source must not prevent another source from uploading")
	status, err := store.ClientStatus(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, status.PermanentFailures)
}

func (p *auditProvider) SourcesForChangedPath(
	_ context.Context,
	req parser.ChangedPathRequest,
) ([]parser.SourceRef, error) {
	if _, err := os.Stat(req.Path); err != nil {
		if os.IsNotExist(err) {
			if !p.missingPathFallback {
				return nil, nil
			}
			return []parser.SourceRef{{
				Provider: parser.AgentClaude,
				Key:      filepath.Base(req.Path), DisplayPath: req.Path,
			}}, nil
		}
		return nil, err
	}
	return []parser.SourceRef{{
		Provider: parser.AgentClaude,
		Key:      filepath.Base(req.Path), DisplayPath: req.Path,
	}}, nil
}

type collidingRootProvider struct {
	parser.ProviderBase
	roots []string
}

func newCollidingRootProvider(roots ...string) *collidingRootProvider {
	return &collidingRootProvider{
		Def: parser.AgentDef{Type: parser.AgentForge},
		Caps: parser.Capabilities{RawCapture: parser.RawCaptureCapabilities{
			Support: parser.CapabilitySupported, Shape: parser.RawCaptureShapeFiles,
			Append:   parser.RawCaptureAppendReplaceOnly,
			Snapshot: parser.RawCaptureSnapshotNone,
		}},
		roots: roots,
	}
}

func (p *collidingRootProvider) Parse(
	context.Context, parser.ParseRequest,
) (parser.ParseOutcome, error) {
	panic("raw watch must not parse")
}

func (p *collidingRootProvider) Discover(context.Context) ([]parser.SourceRef, error) {
	return nil, nil
}

func (p *collidingRootProvider) WatchPlan(context.Context) (parser.WatchPlan, error) {
	plan := parser.WatchPlan{}
	for _, root := range p.roots {
		plan.Roots = append(plan.Roots, parser.WatchRoot{Path: root})
	}
	return plan, nil
}

func (p *collidingRootProvider) SourcesForChangedPath(
	_ context.Context, req parser.ChangedPathRequest,
) ([]parser.SourceRef, error) {
	return []parser.SourceRef{{
		Provider: parser.AgentForge, Key: "state.db", DisplayPath: req.Path,
		FingerprintKey: req.Path,
	}}, nil
}

func (p *collidingRootProvider) PlanRawCapture(
	_ context.Context, source parser.SourceRef,
) (parser.RawCapturePlan, error) {
	root := filepath.Dir(source.DisplayPath)
	return parser.RawCapturePlan{
		ConfiguredRoot: root, CaptureRoot: root, SourceKey: source.Key,
		Entries: []parser.RawCaptureEntry{{
			Path: "state.db", LocalPath: source.DisplayPath,
		}},
	}, nil
}

func TestWorkerCapturesCollidingSourceKeysFromSeparateRoots(t *testing.T) {
	firstRoot := t.TempDir()
	secondRoot := t.TempDir()
	firstPath := filepath.Join(firstRoot, "state.db")
	secondPath := filepath.Join(secondRoot, "state.db")
	require.NoError(t, os.WriteFile(firstPath, []byte("first"), 0o600))
	require.NoError(t, os.WriteFile(secondPath, []byte("second"), 0o600))
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	provider := newCollidingRootProvider(firstRoot, secondRoot)
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 16), nil,
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{
		Paths: []string{firstPath, secondPath},
	})

	require.NoError(t, err)
	for _, rootPath := range []string{firstRoot, secondRoot} {
		root, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentForge, rootPath)
		require.NoError(t, err)
		_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
			Provider: parser.AgentForge, ConfiguredRootID: root.ID, SourceKey: "state.db",
		})
		require.NoError(t, err)
		assert.True(t, ok, rootPath)
	}
}

func TestWorkerFullSyncAuditsBeyondBoundedLimit(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.jsonl", "second.jsonl", "third.jsonl"} {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o600))
	}
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	provider := newAuditProvider(root)
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 1), nil,
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true})
	require.NoError(t, err)
	configured, err := store.ResolveConfiguredRoot(
		t.Context(), parser.AgentClaude, root,
	)
	require.NoError(t, err)
	for _, name := range []string{"first.jsonl", "second.jsonl", "third.jsonl"} {
		baseState, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
			Provider: parser.AgentClaude, ConfiguredRootID: configured.ID, SourceKey: name,
		})
		require.NoError(t, err)
		require.True(t, ok, name)
		assert.Equal(t, rawsync.ManifestSnapshot, baseState.Kind)
	}
}

func TestWorkerPromotesUncertainWatchBatchesToAudit(t *testing.T) {
	tests := map[string]syncpkg.WatchBatch{
		"reconcile root": {ReconcileRoots: []string{"lost-event-root"}},
		"rename":         {Renames: []syncpkg.WatchRename{{Path: "renamed-source"}}},
	}
	for name, batch := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "session.jsonl")
			require.NoError(t, os.WriteFile(path, []byte("session\n"), 0o600))
			base := t.TempDir()
			store, err := rawcheckpoint.OpenWithOptions(
				t.Context(), filepath.Join(base, "checkpoint.db"),
				rawcheckpoint.Options{
					SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
				},
			)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, store.Close()) })
			provider := newAuditProvider(root)
			capturer := rawcapture.New(store)
			worker := NewWorker(
				[]parser.Provider{provider}, capturer,
				NewAuditor(store, capturer, 16), nil,
			)

			require.NoError(t, worker.HandleBatch(t.Context(), batch))

			configured, err := store.ResolveConfiguredRoot(
				t.Context(), parser.AgentClaude, root,
			)
			require.NoError(t, err)
			_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
				Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
				SourceKey: "session.jsonl",
			})
			require.NoError(t, err)
			assert.True(t, ok, "the audit must capture sources absent from batch.Paths")
		})
	}
}

func TestWorkerFullSyncReportsOutboxBackpressure(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.jsonl", "second.jsonl"} {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o600))
	}
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 2000,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.SetDevice(t.Context(), "device-a"))
	provider := newAuditProvider(root)
	capturer := rawcapture.New(store)
	transport := &recordingRawUploadTransport{}
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 1), rawupload.New(store, transport, "device-a"),
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true})

	require.ErrorIs(t, err, ErrFullSyncIncomplete)
	assert.Equal(t, 1, transport.commits, "queued work must drain before the retry")
	require.NoError(t, worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true}))
	assert.Equal(t, 2, transport.commits, "the retry must capture and drain deferred work")
	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, root)
	require.NoError(t, err)
	for _, name := range []string{"first.jsonl", "second.jsonl"} {
		_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
			Provider: parser.AgentClaude, ConfiguredRootID: configured.ID, SourceKey: name,
		})
		require.NoError(t, err)
		assert.True(t, ok, name)
	}
}

func TestWorkerFullSyncRetriesChangedSource(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "session.jsonl"), []byte("session\n"), 0o600))
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	provider := newAuditProvider(root)
	provider.planErrorAt = 2 // Fail capture after discovery resolves the source identity.
	provider.planError = rawcapture.ErrSourceChanged
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 1), nil,
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true})

	require.ErrorIs(t, err, ErrFullSyncIncomplete)
	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, root)
	require.NoError(t, err)
	identity := rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID, SourceKey: "session.jsonl",
	}
	_, ok, err := store.CaptureBase(t.Context(), identity)
	require.NoError(t, err)
	assert.False(t, ok, "the changed source must remain uncaptured")

	require.NoError(t, worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true}))
	capture, ok, err := store.CaptureBase(t.Context(), identity)
	require.NoError(t, err)
	require.True(t, ok, "the retry must capture the source")
	assert.Equal(t, rawsync.ManifestSnapshot, capture.Kind)
}

func TestWorkerFullSyncReportsIncompleteDiscovery(t *testing.T) {
	healthyRoot := t.TempDir()
	healthyPath := filepath.Join(healthyRoot, "session.jsonl")
	require.NoError(t, os.WriteFile(healthyPath, []byte("healthy"), 0o600))
	unavailableRoot := filepath.Join(t.TempDir(), "unavailable")
	provider := newPartialAuditProvider(healthyRoot, unavailableRoot)
	provider.unavailableRoot = unavailableRoot
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 16), nil,
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{FullSync: true})

	require.ErrorIs(t, err, ErrFullSyncIncomplete)
	configured, err := store.ResolveConfiguredRoot(
		t.Context(), parser.AgentClaude, healthyRoot,
	)
	require.NoError(t, err)
	_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "session.jsonl",
	})
	require.NoError(t, err)
	assert.True(t, ok, "healthy sources must still be captured")
}

func TestWorkerAuditsMissingFallbackAndContinuesBatch(t *testing.T) {
	root := t.TempDir()
	deletedPath := filepath.Join(root, "deleted.jsonl")
	changedPath := filepath.Join(root, "changed.jsonl")
	require.NoError(t, os.WriteFile(deletedPath, []byte("old\n"), 0o600))
	require.NoError(t, os.WriteFile(changedPath, []byte("one\n"), 0o600))
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	provider := newAuditProvider(root)
	provider.missingPathFallback = true
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 16), nil,
	)
	require.NoError(t, worker.AuditAll(t.Context()))
	require.NoError(t, os.Remove(deletedPath))
	require.NoError(t, os.WriteFile(changedPath, []byte("two\n"), 0o600))

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{
		Paths: []string{deletedPath, changedPath},
	})

	require.NoError(t, err)
	configured, err := store.ResolveConfiguredRoot(
		t.Context(), parser.AgentClaude, root,
	)
	require.NoError(t, err)
	deleted, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "deleted.jsonl",
	})
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, rawsync.ManifestTombstone, deleted.Kind)
	changed, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "changed.jsonl",
	})
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, rawsync.ManifestSnapshot, changed.Kind)
	assert.Equal(t, int64(4), changed.Entries[0].Length)
}

func TestWorkerCapturesChangedPathAndAuditsDeletionWithoutParsing(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "session.jsonl")
	require.NoError(t, os.WriteFile(path, []byte("one\n"), 0o600))
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	provider := newAuditProvider(root)
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer,
		NewAuditor(store, capturer, 16), nil,
	)

	err = worker.HandleBatch(t.Context(), syncpkg.WatchBatch{Paths: []string{path}})
	require.NoError(t, err)
	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, root)
	require.NoError(t, err)
	identity := rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "session.jsonl",
	}
	first, ok, err := store.CaptureBase(t.Context(), identity)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, rawsync.ManifestSnapshot, first.Kind)

	require.NoError(t, os.WriteFile(path, []byte("two\n"), 0o600))
	require.NoError(t, worker.HandleBatch(
		t.Context(), syncpkg.WatchBatch{Paths: []string{path}},
	))
	second, ok, err := store.CaptureBase(t.Context(), identity)
	require.NoError(t, err)
	require.True(t, ok)
	assert.NotEqual(t, first.CaptureID, second.CaptureID)

	require.NoError(t, os.Remove(path))
	require.NoError(t, worker.HandleBatch(
		t.Context(), syncpkg.WatchBatch{Paths: []string{path}},
	))
	deleted, ok, err := store.CaptureBase(t.Context(), identity)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, rawsync.ManifestTombstone, deleted.Kind)
}

func TestWorkerAuditSkipsMissingProviderRootAndContinues(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	healthyRoot := t.TempDir()
	healthyPath := filepath.Join(healthyRoot, "session.jsonl")
	require.NoError(t, os.WriteFile(healthyPath, []byte("healthy\n"), 0o600))
	missing := newAuditProvider(filepath.Join(t.TempDir(), "missing"))
	healthy := newAuditProvider(healthyRoot)
	capturer := rawcapture.New(store)
	worker := NewWorker(
		[]parser.Provider{missing, healthy}, capturer,
		NewAuditor(store, capturer, 16), nil,
	)

	err = worker.AuditAll(t.Context())

	require.NoError(t, err)
	configured, err := store.ResolveConfiguredRoot(
		t.Context(), parser.AgentClaude, healthyRoot,
	)
	require.NoError(t, err)
	_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "session.jsonl",
	})
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestWorkerAuditAllStatusRequiresCompleteDiscoveryToMarkProviderCompleted(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	healthyRoot := t.TempDir()
	unavailableRoot := filepath.Join(t.TempDir(), "unreadable-root")
	require.NoError(t, os.MkdirAll(unavailableRoot, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(healthyRoot, "a.jsonl"), []byte("a\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(healthyRoot, "b.jsonl"), []byte("b\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(healthyRoot, "c.jsonl"), []byte("c\n"), 0o600))

	provider := &partialAuditProvider{
		auditProvider:   newAuditProvider(healthyRoot),
		roots:           []string{healthyRoot, unavailableRoot},
		unavailableRoot: unavailableRoot,
	}
	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 2)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Run bounded chunks until the pass finishes with incomplete discovery:
	// earlier scan-limit pauses must NOT report a discovery failure while
	// independent uploads continue; the terminal incomplete discovery chunk
	// must surface FailedProviders + ErrDiscoveryIncomplete and leave
	// CompletedProviders empty.
	var sawCleanPause bool
	var sawDiscoveryFailure bool
	for range 8 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		assert.Equal(t, []parser.AgentType{parser.AgentClaude}, res.Providers)
		assert.Empty(t, res.CompletedProviders)
		if res.SoftError == nil {
			sawCleanPause = true
			assert.Empty(t, res.FailedProviders)
			continue
		}
		assert.Equal(t, []parser.AgentType{parser.AgentClaude}, res.FailedProviders)
		require.ErrorIs(t, res.SoftError, ErrDiscoveryIncomplete)
		sawDiscoveryFailure = true
		break
	}
	assert.True(t, sawCleanPause, "bounded scan-limit pauses must be exempt from discovery failure")
	assert.True(t, sawDiscoveryFailure, "incomplete discovery must report FailedProviders and ErrDiscoveryIncomplete")
	assert.Equal(t, 3, transport.commits, "independent uploads continue despite bounded pauses and incomplete discovery")

	// Once the unavailable root recovers, a clean complete discovery pass marks
	// the provider completed with no soft error.
	provider.unavailableRoot = ""
	var completed []parser.AgentType
	for range 8 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		assert.Empty(t, res.FailedProviders)
		require.NoError(t, res.SoftError)
		if len(res.CompletedProviders) > 0 {
			completed = res.CompletedProviders
			break
		}
	}
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, completed)
}

type oversizedMetadataAuditProvider struct {
	*auditProvider
	oversizedName string
}

func (p *oversizedMetadataAuditProvider) PlanRawCapture(
	ctx context.Context,
	source parser.SourceRef,
) (parser.RawCapturePlan, error) {
	if filepath.Base(source.DisplayPath) != p.oversizedName {
		return p.auditProvider.PlanRawCapture(ctx, source)
	}
	// 3000 distinct 240-byte manifest paths pointing at the same small file
	// exceed the 1 MiB canonical manifest byte limit while staying below the
	// entry-count limit, triggering rawcapture.StatusRejected.
	entries := make([]parser.RawCaptureEntry, 0, 3000)
	for i := range 3000 {
		prefix := fmt.Sprintf("entries/%06d_", i)
		name := prefix + strings.Repeat("a", 240-len(prefix)) + ".jsonl"
		entries = append(entries, parser.RawCaptureEntry{
			Path:      name,
			LocalPath: source.DisplayPath,
		})
	}
	return parser.RawCapturePlan{
		ConfiguredRoot: p.root,
		CaptureRoot:    p.root,
		SourceKey:      p.oversizedName,
		Entries:        entries,
	}, nil
}

func TestWorkerReportsCaptureRejectionsDuringAuditAndLiveBatch(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 4 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	root := t.TempDir()
	oversizedPath := filepath.Join(root, "a-oversized.jsonl")
	healthyPath := filepath.Join(root, "b-healthy.jsonl")
	laterPath := filepath.Join(root, "c-healthy.jsonl")
	require.NoError(t, os.WriteFile(oversizedPath, []byte("big-meta\n"), 0o600))
	require.NoError(t, os.WriteFile(healthyPath, []byte("healthy\n"), 0o600))
	require.NoError(t, os.WriteFile(laterPath, []byte("later\n"), 0o600))

	provider := &oversizedMetadataAuditProvider{
		auditProvider: newAuditProvider(root),
		oversizedName: "a-oversized.jsonl",
	}
	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 2)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Live watch batch containing both an oversized source and a healthy sibling
	// must report the rejection, still capture/upload the healthy sibling, and
	// return err == nil so the sibling isn't blocked or retried endlessly.
	batchRes, err := worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{
		Paths: []string{oversizedPath, healthyPath},
	})
	require.NoError(t, err)
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, batchRes.FailedProviders)
	require.ErrorIs(t, batchRes.SoftError, ErrCaptureRejected)
	assert.Equal(t, "capture rejected (source metadata exceeds limit)", ClassifyError(batchRes.SoftError))
	assert.Equal(t, 1, transport.commits, "healthy sibling must still upload")

	// Multi-chunk bounded audit (maxWork=2 across 3 files): across the entire
	// scan (regardless of directory entry order), the oversized source reports
	// ErrCaptureRejected, later healthy siblings still upload, and the finished
	// pass must NOT mark the provider completed because scan.rejected is set.
	var sawRejection bool
	for range 6 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		assert.Empty(t, res.CompletedProviders, "pass with a rejected source must never mark provider completed")
		if res.SoftError != nil {
			assert.Equal(t, []parser.AgentType{parser.AgentClaude}, res.FailedProviders)
			require.ErrorIs(t, res.SoftError, ErrCaptureRejected)
			sawRejection = true
		}
	}
	assert.True(t, sawRejection, "bounded audit must report ErrCaptureRejected for the oversized source")
	assert.Equal(t, 2, transport.commits, "later healthy sibling still uploads")

	// Once the oversized source is removed, the next complete audit pass marks
	// the provider completed cleanly.
	require.NoError(t, os.Remove(oversizedPath))
	var completed []parser.AgentType
	for range 8 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		if len(res.CompletedProviders) > 0 {
			completed = res.CompletedProviders
			assert.Empty(t, res.FailedProviders)
			require.NoError(t, res.SoftError)
			break
		}
	}
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, completed)
}

type selectiveFailAuditProvider struct {
	*auditProvider
	failName string
	failErr  error
}

func (p *selectiveFailAuditProvider) PlanRawCapture(
	ctx context.Context,
	source parser.SourceRef,
) (parser.RawCapturePlan, error) {
	if p.failErr != nil && filepath.Base(source.DisplayPath) == p.failName {
		return parser.RawCapturePlan{}, p.failErr
	}
	return p.auditProvider.PlanRawCapture(ctx, source)
}

func TestWorkerHandleBatchStatusCapturesAndUploadsReadableSiblingsAfterFailure(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	root := t.TempDir()
	badPath := filepath.Join(root, "a-unreadable.jsonl")
	goodPath := filepath.Join(root, "b-readable.jsonl")
	require.NoError(t, os.WriteFile(badPath, []byte("bad\n"), 0o600))
	require.NoError(t, os.WriteFile(goodPath, []byte("good\n"), 0o600))

	provider := &selectiveFailAuditProvider{
		auditProvider: newAuditProvider(root),
		failName:      "a-unreadable.jsonl",
		failErr:       os.ErrPermission,
	}
	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 16)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Mixed batch where the first sorted path fails must still capture and
	// upload the later readable sibling while returning the failure so callers
	// retain retry coverage for the failed path.
	_, err = worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{
		Paths: []string{badPath, goodPath},
	})
	require.ErrorIs(t, err, os.ErrPermission)
	assert.Equal(t, 1, transport.commits, "readable sibling must be captured and uploaded despite earlier path failure")

	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, root)
	require.NoError(t, err)
	_, ok, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "b-readable.jsonl",
	})
	require.NoError(t, err)
	assert.True(t, ok)

	// Once the failed source recovers, retrying the batch captures and uploads it.
	provider.failErr = nil
	_, err = worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{
		Paths: []string{badPath, goodPath},
	})
	require.NoError(t, err)
	assert.Equal(t, 2, transport.commits)
}

type orderedAuditProvider struct {
	*auditProvider
	names []string
}

func (p *orderedAuditProvider) DiscoverRawCaptureSourcesEach(
	ctx context.Context,
	yield func(parser.SourceRef) error,
) (bool, error) {
	for _, name := range p.names {
		if err := parser.ReportRawCaptureDiscoveryProgress(ctx); err != nil {
			return false, err
		}
		if err := yield(parser.SourceRef{
			Provider:    p.Def.Type,
			Key:         name,
			DisplayPath: filepath.Join(p.root, name),
		}); err != nil {
			return false, err
		}
	}
	return true, nil
}

func TestWorkerAuditAllStatusRequiresPassCleanAcrossAllChunks(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 2048,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	root := t.TempDir()
	firstPath := filepath.Join(root, "first.jsonl")
	secondPath := filepath.Join(root, "second.jsonl")
	thirdPath := filepath.Join(root, "third.jsonl")
	// first.jsonl exceeds the 2 KiB outbox limit -> StatusDegraded in an early
	// chunk; second and third are tiny so the final chunk finishes with zero
	// failures of its own.
	require.NoError(t, os.WriteFile(firstPath, []byte(strings.Repeat("x", 3072)+"\n"), 0o600))
	require.NoError(t, os.WriteFile(secondPath, []byte("two\n"), 0o600))
	require.NoError(t, os.WriteFile(thirdPath, []byte("three\n"), 0o600))

	provider := &orderedAuditProvider{
		auditProvider: newAuditProvider(root),
		names:         []string{"first.jsonl", "second.jsonl", "third.jsonl"},
	}
	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 2)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{provider}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Run through the entire multi-chunk pass while first.jsonl is degraded:
	// even the final clean chunk must NOT mark the provider completed.
	for range 6 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		assert.Empty(t, res.CompletedProviders,
			"clean final chunk must not mark provider completed after an earlier chunk hit StatusDegraded")
	}
	assert.Equal(t, 2, transport.commits, "healthy siblings still upload")

	// Shrink first.jsonl so the next complete pass is clean across every chunk.
	require.NoError(t, os.WriteFile(firstPath, []byte("one\n"), 0o600))
	var completed []parser.AgentType
	for range 8 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		if len(res.CompletedProviders) > 0 {
			completed = res.CompletedProviders
			break
		}
	}
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, completed)
	assert.Equal(t, 3, transport.commits)
}

func TestWorkerReconcileAndAuditContinueAcrossProviderAndSiblingFailures(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	claudeRoot := t.TempDir()
	claudeBad := filepath.Join(claudeRoot, "a-unreadable.jsonl")
	claudeGood := filepath.Join(claudeRoot, "b-readable.jsonl")
	require.NoError(t, os.WriteFile(claudeBad, []byte("bad\n"), 0o600))
	require.NoError(t, os.WriteFile(claudeGood, []byte("good\n"), 0o600))

	codexRoot := t.TempDir()
	codexGood := filepath.Join(codexRoot, "session.jsonl")
	require.NoError(t, os.WriteFile(codexGood, []byte("codex\n"), 0o600))

	claudeProvider := &selectiveFailAuditProvider{
		auditProvider: newAuditProvider(claudeRoot),
		failName:      "a-unreadable.jsonl",
		failErr:       os.ErrPermission,
	}
	codexAudit := newAuditProvider(codexRoot)
	codexAudit.Def.Type = parser.AgentCodex

	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 16)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{claudeProvider, codexAudit}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// A rename/reconcile batch hitting an unreadable Claude transcript must
	// still capture and upload both the readable Claude sibling and the
	// independent Codex session, while returning the error and marking only
	// Claude failed (Codex completed cleanly).
	res, err := worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{
		Renames: []syncpkg.WatchRename{{Path: claudeBad, Root: claudeRoot}},
	})
	require.ErrorIs(t, err, os.ErrPermission)
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, res.FailedProviders)
	assert.Equal(t, []parser.AgentType{parser.AgentCodex}, res.CompletedProviders)
	assert.Equal(t, 2, transport.commits,
		"readable Claude sibling and independent Codex session must both upload despite Claude failure")

	// Once the unreadable Claude file recovers, the next audit captures and
	// uploads it and marks both providers completed cleanly.
	claudeProvider.failErr = nil
	res, err = worker.AuditAllStatus(t.Context())
	require.NoError(t, err)
	assert.Empty(t, res.FailedProviders)
	assert.ElementsMatch(t, []parser.AgentType{parser.AgentClaude, parser.AgentCodex}, res.CompletedProviders)
	assert.Equal(t, 3, transport.commits)
}

func TestWorkerAuditDoesNotTombstoneSourceWhoseIdentityFailedToResolve(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	root := t.TempDir()
	firstPath := filepath.Join(root, "first.jsonl")
	secondPath := filepath.Join(root, "second.jsonl")
	thirdPath := filepath.Join(root, "third.jsonl")
	require.NoError(t, os.WriteFile(firstPath, []byte("first\n"), 0o600))
	require.NoError(t, os.WriteFile(secondPath, []byte("second\n"), 0o600))
	require.NoError(t, os.WriteFile(thirdPath, []byte("third\n"), 0o600))

	ordered := &orderedAuditProvider{
		auditProvider: newAuditProvider(root),
		names:         []string{"first.jsonl", "second.jsonl", "third.jsonl"},
	}
	// Wrap ordered discovery with selective planning failure so first.jsonl is
	// always visited in chunk 1 before third.jsonl in chunk 2.
	combined := &orderedSelectiveFailProvider{
		orderedAuditProvider: ordered,
		failName:             "first.jsonl",
	}

	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 2)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{combined}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Capture and upload all three sources cleanly first so first.jsonl is a
	// known checkpointed source.
	for range 8 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		require.NoError(t, auditErr)
		if len(res.CompletedProviders) > 0 {
			break
		}
	}
	require.Equal(t, 3, transport.commits)

	// Now inject a planning/identity error on first.jsonl AND add fourth.jsonl
	// so we verify independent sibling capture continues while first.jsonl is
	// NEVER tombstoned even when the multi-chunk pass finishes on a clean chunk.
	combined.failErr = os.ErrPermission
	fourthPath := filepath.Join(root, "fourth.jsonl")
	require.NoError(t, os.WriteFile(fourthPath, []byte("fourth\n"), 0o600))
	ordered.names = append(ordered.names, "fourth.jsonl")

	sawError := false
	for range 6 {
		res, auditErr := worker.AuditAllStatus(t.Context())
		if auditErr != nil {
			require.ErrorIs(t, auditErr, os.ErrPermission)
			sawError = true
		}
		assert.Empty(t, res.CompletedProviders,
			"pass with unresolved source identity must never mark provider completed")
	}
	assert.True(t, sawError)
	assert.Equal(t, 4, transport.commits, "updated sibling must still capture and upload")

	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, root)
	require.NoError(t, err)
	latest, found, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "first.jsonl",
	})
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, rawsync.ManifestSnapshot, latest.Kind,
		"source whose identity failed to resolve must NOT be tombstoned")
}

type orderedSelectiveFailProvider struct {
	*orderedAuditProvider
	failName string
	failErr  error
}

func (p *orderedSelectiveFailProvider) PlanRawCapture(
	ctx context.Context,
	source parser.SourceRef,
) (parser.RawCapturePlan, error) {
	if p.failErr != nil && filepath.Base(source.DisplayPath) == p.failName {
		return parser.RawCapturePlan{}, p.failErr
	}
	return p.orderedAuditProvider.PlanRawCapture(ctx, source)
}

func TestWorkerFullSyncContinuesAcrossProviderAndSiblingFailuresWithoutTombstoningUncertainSources(t *testing.T) {
	base := t.TempDir()
	store, err := rawcheckpoint.OpenWithOptions(
		t.Context(), filepath.Join(base, "checkpoint.db"),
		rawcheckpoint.Options{
			SpoolDir: filepath.Join(base, "spool"), MaxOutboxBytes: 1 << 20,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.NoError(t, store.EnsureDevice(t.Context(), "device-a"))

	claudeRoot := t.TempDir()
	claudeKnown := filepath.Join(claudeRoot, "a-known.jsonl")
	claudeSibling := filepath.Join(claudeRoot, "b-sibling.jsonl")
	require.NoError(t, os.WriteFile(claudeKnown, []byte("known\n"), 0o600))

	codexRoot := t.TempDir()
	codexSession := filepath.Join(codexRoot, "codex.jsonl")

	claudeProvider := &selectiveFailAuditProvider{
		auditProvider: newAuditProvider(claudeRoot),
		failName:      "a-known.jsonl",
	}
	codexProvider := newAuditProvider(codexRoot)
	codexProvider.Def.Type = parser.AgentCodex

	transport := &recordingRawUploadTransport{}
	capturer := rawcapture.New(store)
	auditor := NewAuditor(store, capturer, 1)
	t.Cleanup(auditor.Close)
	worker := NewWorker(
		[]parser.Provider{claudeProvider, codexProvider}, capturer, auditor,
		rawupload.New(store, transport, "device-a"),
	)

	// Capture and upload a-known.jsonl cleanly first so it is checkpointed.
	_, err = worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{FullSync: true})
	require.NoError(t, err)
	require.Equal(t, 1, transport.commits)

	// Now inject a planning failure on a-known.jsonl and add both a readable
	// Claude sibling and an independent Codex session. FullSync must still
	// capture and upload both readable files, return the error with Claude
	// failed / Codex completed, and NOT tombstone a-known.jsonl.
	claudeProvider.failErr = os.ErrPermission
	require.NoError(t, os.WriteFile(claudeSibling, []byte("sibling\n"), 0o600))
	require.NoError(t, os.WriteFile(codexSession, []byte("codex\n"), 0o600))

	res, err := worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{FullSync: true})
	require.ErrorIs(t, err, os.ErrPermission)
	assert.Equal(t, []parser.AgentType{parser.AgentClaude}, res.FailedProviders)
	assert.Equal(t, []parser.AgentType{parser.AgentCodex}, res.CompletedProviders)
	assert.Equal(t, 3, transport.commits,
		"readable Claude sibling and independent Codex session must both upload during FullSync despite a-known.jsonl failure")

	configured, err := store.ResolveConfiguredRoot(t.Context(), parser.AgentClaude, claudeRoot)
	require.NoError(t, err)
	latest, found, err := store.CaptureBase(t.Context(), rawcheckpoint.SourceIdentity{
		Provider: parser.AgentClaude, ConfiguredRootID: configured.ID,
		SourceKey: "a-known.jsonl",
	})
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, rawsync.ManifestSnapshot, latest.Kind,
		"FullSync must not tombstone a source whose identity failed to resolve")

	// Once a-known.jsonl recovers, FullSync completes cleanly for both providers.
	claudeProvider.failErr = nil
	res, err = worker.HandleBatchStatus(t.Context(), syncpkg.WatchBatch{FullSync: true})
	require.NoError(t, err)
	assert.Empty(t, res.FailedProviders)
	assert.ElementsMatch(t, []parser.AgentType{parser.AgentClaude, parser.AgentCodex}, res.CompletedProviders)
}
