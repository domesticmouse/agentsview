# internal/pathutil

## Overview
Package `pathutil` provides local filesystem path normalization, OS-aware comparison keys, symlink resolution that tolerates missing leaf paths, and Git pointer path resolution.

## Interface
- `[home.go:ExpandHome]`: Expands a leading `"~"` or `"~"` followed by the OS path separator to `os.UserHomeDir()`.
- `[home.go:LocalComparisonKey]`: Returns `filepath.Abs(path)`, folded to lowercase when `runtime.GOOS == "windows"`.
- `[home.go:ResolveAbsolute]`: Converts `path` via `filepath.Abs` and resolves symlinks via `filepath.EvalSymlinks`, walking parent directories recursively on `os.ErrNotExist` so non-existent targets beneath existing symlinks still resolve.
- `[git_pointer.go:GitPointerPath]`: Converts slash-separated Git pointer paths with `filepath.FromSlash` and resolves relative paths against `base`, absolute paths with `filepath.Clean`, and drive-less rooted Windows `\...` paths against `cwd`'s volume.

## Invariants
- `[home.go:ExpandHome]`: Leaves empty strings, named-user shorthands (`~user`), and non-leading tildes unchanged.
- `[home.go:LocalComparisonKey]`: Preserves case on non-Windows platforms and lowercases paths on Windows.
- `[home.go:ResolveAbsolute]`: Caps manual symlink resolution hops at 255 (`links > 255` returns an error) and stops parent recursion when `parent == path` (filesystem root).
- `[git_pointer.go:GitPointerPath]`: Returns `""` when `pointer == ""`, when a Windows pointer is drive-relative (`volume != "" && !filepath.IsAbs(pointer)`), or when a drive-less rooted Windows path cannot obtain a 2-character `X:` drive volume from `cwd`.

## Side Effects
- `[home.go:ExpandHome]`: Reads the current user's home directory via `os.UserHomeDir()` when `path` begins with `"~"` or `"~" + os.PathSeparator`.
- `[home.go:LocalComparisonKey]`, `[home.go:ResolveAbsolute]`: Reads working directory state via `filepath.Abs` for relative inputs; `[home.go:ResolveAbsolute]` also inspects filesystem metadata via `filepath.EvalSymlinks`, `os.Lstat`, and `os.Readlink`.

## Verification
- Run: `go test -tags fts5 ./internal/pathutil`
