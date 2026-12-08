# internal/fsevents

## Overview
Package `fsevents` (`//go:build darwin && cgo`) wraps macOS CoreServices `FSEventStream` and `libdispatch` serial queues via CGo (`bridge_darwin.h`, `bridge_darwin.c`, `fsevents_darwin.go`) to watch directory trees and deliver bounded file-event batches to Go sinks `[fsevents_darwin.go:Queue]`, `[fsevents_darwin.go:Stream]`.

## Interface
- Go Types & Functions (`fsevents_darwin.go`):
  - `Event` (`Path string`, `ID uint64`, `Flags EventFlags`) `[fsevents_darwin.go:Event]`
  - `EventFlags uint32` `[fsevents_darwin.go:EventFlags]`
  - `Queue` `[fsevents_darwin.go:Queue]`
  - `Stream` `[fsevents_darwin.go:Stream]`
  - `NewQueue() (*Queue, error)` `[fsevents_darwin.go:NewQueue]`
  - `NewStream(q *Queue, root string, latency time.Duration, sink func([]Event)) (*Stream, error)` `[fsevents_darwin.go:NewStream]`
  - `(s *Stream) Start() error` `[fsevents_darwin.go:Stream.Start]`
  - `(s *Stream) Close() error` `[fsevents_darwin.go:Stream.Close]`
  - `goFSEventsCallback` (`//export goFSEventsCallback`) `[fsevents_darwin.go:goFSEventsCallback]`
- C Bridge (`bridge_darwin.h`, `bridge_darwin.c`):
  - `AVFSEventsQueueRef`, `AVFSEventsStreamRef` `[bridge_darwin.h:AVFSEventsQueueRef]`
  - `avFSEventsQueueCreate`, `avFSEventsQueueRetain`, `avFSEventsQueueRelease`, `avFSEventsQueueDrain` `[bridge_darwin.c:avFSEventsQueueCreate]`
  - `avFSEventsStreamCreate` (flags `kFSEventStreamCreateFlagFileEvents | kFSEventStreamCreateFlagWatchRoot`, `kFSEventStreamEventIdSinceNow`), `avFSEventsStreamStart`, `avFSEventsStreamStop`, `avFSEventsStreamInvalidate`, `avFSEventsStreamRelease`, `avFSEventsInvokeTestCallback` `[bridge_darwin.c:avFSEventsStreamCreate]`
- Build Flags:
  - `//go:build darwin && cgo`, `#cgo darwin LDFLAGS: -framework CoreServices` `[fsevents_darwin.go:fsevents_darwin.go]`

## Invariants
- `NewStream` requires `q != nil`, `root != ""`, `latency >= 0`, `sink != nil`, and an active `q.native != nil` (`errQueueUnavailable`) `[fsevents_darwin.go:NewStream]`.
- `sink` executes synchronously on `q`'s serial dispatch queue and must never call `Stream.Close()` synchronously (would deadlock `avFSEventsQueueDrain`'s `dispatch_sync_f`) `[fsevents_darwin.go:NewStream]`, `[bridge_darwin.c:avFSEventsQueueDrain]`.
- `Stream.Start` returns `errStreamClosed` when `s == nil`, `s.stopping.Load()`, or `s.native == nil`, and is idempotent when already started `[fsevents_darwin.go:Stream.Start]`.
- `Stream.Close` is nil-safe and idempotent via `closeOnce`; it sets `stopping`, stops and invalidates the stream, drains the dispatch queue, then releases the stream, deletes `cgo.Handle`, and decrements the queue reference `[fsevents_darwin.go:Stream.Close]`.
- `goFSEventsCallback` drops batches when `stopping` or `count == 0`, and collapses batches exceeding `callbackMaxEvents` (`8192`), `callbackMaxPathBytes` (`2 << 20`), `NULL` paths, or `MustScanSubDirs`/`UserDropped`/`KernelDropped`/`EventIDsWrapped` flags into a single `[]Event{{Flags: eventFlagMustScanSubDirs}}` rescan signal `[fsevents_darwin.go:goFSEventsCallback]`.

## Side Effects
- OS/CGo resource allocation: creates/retains/releases `libdispatch` queue `"agentsview.fsevents"` and CoreFoundation/FSEvents `FSEventStreamRef` instances, plus `C.CString`/`calloc`/`free` allocations `[bridge_darwin.c:avFSEventsQueueCreate]`, `[bridge_darwin.c:avFSEventsStreamCreate]`, `[fsevents_darwin.go:NewStream]`.
- Runtime global state: registers and deletes `cgo.Handle` entries and installs a GC finalizer on `Queue` via `runtime.SetFinalizer` `[fsevents_darwin.go:NewQueue]`, `[fsevents_darwin.go:NewStream]`, `[fsevents_darwin.go:Stream.Close]`.
- Synchronization & callbacks: acquires `Queue.mu`/`Stream.mu` mutexes, performs blocking `dispatch_sync_f` barriers on `Close`, and invokes `sink` asynchronously from OS dispatch threads `[fsevents_darwin.go:Stream.Close]`, `[fsevents_darwin.go:Stream.deliverCallback]`.

## Verification
- Run: `go test -tags fts5 ./internal/fsevents`
