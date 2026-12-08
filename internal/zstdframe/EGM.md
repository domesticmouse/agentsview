# zstdframe

## Overview
Provides bounded-memory zstd frame inspection (for detecting complete vs. torn trailing frames), streaming decoding, and CRC-enabled single-frame encoding.

## Interface
- `[zstdframe.go:MaxWindow]` `const MaxWindow = 8 << 20` — Bounds decoder and encoder window size (8 MiB).
- `[zstdframe.go:DecoderMemory]` `const DecoderMemory = 64 << 20` — Bounds maximum memory allocated per decoder (64 MiB).
- `[zstdframe.go:Layout]` `type Layout struct { CompleteFrames int; FrameEnds []int64; Size int64; Torn bool }` — Frame scan summary returned by `Inspect`.
- `[zstdframe.go:Layout.End]` `func (l Layout) End(from int64) int64` — Returns the end offset of the last complete frame, or `from` if none.
- `[zstdframe.go:FormatError]` `type FormatError struct { Offset int64; Reason string }` — Frame corruption error with `Error() string`.
- `[zstdframe.go:Inspect]` `func Inspect(r io.ReaderAt, size, from int64) (Layout, error)` — Walks zstd frames in `r` from offset `from` up to `size`.
- `[zstdframe.go:NewDecoder]` `func NewDecoder(r io.Reader) (*zstd.Decoder, error)` — Constructs a bounded-memory single-threaded `*zstd.Decoder`.
- `[zstdframe.go:EncodeFrame]` `func EncodeFrame(src []byte) ([]byte, error)` — Compresses `src` into a single CRC-protected zstd frame.

## Invariants
- `[zstdframe.go:Inspect]` Every frame header must begin with little-endian magic `0xfd2fb528` (`"invalid frame magic"`) and have reserved descriptor bits `descriptor&0x18 == 0` (`"reserved frame-header bit"`), otherwise returning `*FormatError`.
- `[zstdframe.go:blocksEnd]` Block type `(header>>1)&0x03` must not be `0x03` (`"reserved block type"`), otherwise returning `*FormatError`.
- `[zstdframe.go:Inspect]` Truncated magic, frame-header fields, block headers/payloads, or 4-byte content checksum (`descriptor&0x04 != 0`) stops scanning and sets `Layout.Torn = true` rather than returning an error.
- `[zstdframe.go:readUintAt]` Treats `offset < 0` or `int64(width) > size-offset` as incomplete (`complete=false, err=nil`) rather than reading past `size`.
- `[zstdframe.go:Layout.End]` Returns `from` when `FrameEnds` is empty, otherwise the last element of `FrameEnds`.
- `[zstdframe.go:NewDecoder]` Configures concurrency `1`, `WithDecoderLowmem(true)`, `WithDecoderMaxMemory(DecoderMemory)`, and `WithDecoderMaxWindow(MaxWindow)`.
- `[zstdframe.go:encoder]` `EncodeFrame` uses `WithEncoderCRC(true)`, concurrency `1`, and `zstd.WithWindowSize(MaxWindow)`.

## Side Effects
- `[zstdframe.go:encoder]` Lazily initializes a package-level `*zstd.Encoder` singleton once via `sync.OnceValues` on first `EncodeFrame` call.
- `[zstdframe.go:Inspect]` `[zstdframe.go:readUintAt]` Invokes `r.ReadAt` on the supplied `io.ReaderAt`.
- `[zstdframe.go:NewDecoder]` Wraps and reads from the supplied `io.Reader`.

## Verification
- Run: `go test -tags fts5 ./internal/zstdframe`
