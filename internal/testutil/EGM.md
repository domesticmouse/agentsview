# testutil

## Overview

Provides shared test-only helper utilities for git environment isolation,
Windows file change-time inspection, private temp directories and private files,
mutex deadlock stack inspection, legacy image-text and T3 Code schemas, trends
window test fixtures, and wildcard-listen gating.

## Interface

- `[change_time_windows.go:FileChangeTime]`
  `func FileChangeTime(t *testing.T, path string) int64` — Reads Windows
  `FileBasicInfo.ChangeTime` for `path` (Windows-only build).
- `[git.go:IsolateGit]` `func IsolateGit(t *testing.T)` — Isolates git
  environment variables and config for tests, skipping if `git` is absent from
  `PATH`.
- `[goroutine.go:GoroutineBlockedOnMutexIn]`
  `func GoroutineBlockedOnMutexIn(fn string) bool` — Scans goroutine stack
  dumps for a goroutine blocked on a mutex inside `fn`.
- `[legacy_image_text.go:LegacyImageTextLayout]`
  `type LegacyImageTextLayout string` — Constants
  `LegacyImageTextLayoutA08089649` and `LegacyImageTextLayoutB831F99CC`.
- `[legacy_image_text.go:LegacyImageTextSchema]`
  `func LegacyImageTextSchema(tb testing.TB, db interface{ ExecContext(context.Context, string, ...any) (sql.Result, error) }, layout LegacyImageTextLayout)`
  — Installs legacy image-text SQLite schema fixtures.
- `[private_dir_unix.go:PrivateTempDir]`
  `[private_dir_windows.go:PrivateTempDir]`
  `func PrivateTempDir(t *testing.T) string` — Creates a private temporary
  directory (calling `os.Chmod(..., 0o700)` on both `dir` and
  `filepath.Dir(dir)` on `!windows`, and enforcing a restricted DACL on
  Windows).
- `[private_file.go:WritePrivateFile]`
  `func WritePrivateFile(tb testing.TB, path, contents string)` — Removes any
  existing file at `path` and writes `contents` via
  `safefileio.CreatePrivateFile`.
- `[t3_schema.go:T3StateSchema]` `const T3StateSchema` — SQL DDL creating
  `orchestration_v2_projection_subagents`, `orchestration_v2_projection_runs`,
  and `orchestration_v2_projection_provider_threads` for delegated-run tests.
- `[trends.go:TrendsSessionWindowCase]` `[trends.go:TrendsWindowMessage]`
  `[trends.go:TrendsSessionWindowCases]`
  `[trends.go:TrendsSessionWindowCase.Messages]` — Shared synthetic test cases
  for session window time-bucketing tests.
- `[wildcard_listen.go:WildcardListenEnv]`
  `const WildcardListenEnv = "AGENTSVIEW_TEST_WILDCARD_LISTEN"` — Environment
  override controlling wildcard-listen test permission.
- `[wildcard_listen.go:WildcardListenAllowed]`
  `func WildcardListenAllowed() bool` — Reports whether tests may bind
  wildcard addresses.
- `[wildcard_listen.go:RequireWildcardListen]`
  `func RequireWildcardListen(tb testing.TB)` — Skips `tb` unless
  `WildcardListenAllowed()` is true.

## Invariants

- `[change_time_windows.go://go:build windows]`
  `[private_dir_windows.go://go:build windows]`
  `[private_dir_unix.go://go:build !windows]` Platform-specific helpers are
  guarded by `windows` / `!windows` build tags.
- `[change_time_windows.go:FileChangeTime]` Requires `os.Open`, `file.Close`,
  and `windows.GetFileInformationByHandleEx` to succeed and `ChangeTime` to be
  non-zero via `require`.
- `[git.go:IsolateGit]` Strips all `GIT_*` env vars, overrides `HOME`,
  `USERPROFILE`, `XDG_CONFIG_HOME`, sets `GIT_CONFIG_GLOBAL` to an empty
  `.gitconfig` and `GIT_CONFIG_NOSYSTEM=1`, and skips the test if `git` is
  missing from `PATH`.
- `[goroutine.go:GoroutineBlockedOnMutexIn]` Inspects up to `1 MiB` (`1<<20`) of
  `runtime.Stack` output and matches only goroutines containing `fn` with
  header `"[sync.Mutex.Lock"` or (`"[chan receive"` and
  `"(*engineSyncLock).Lock"`).
- `[legacy_image_text.go:LegacyImageTextSchema]` Accepts only
  `LegacyImageTextLayoutA08089649` or `LegacyImageTextLayoutB831F99CC` and
  fails via `require.FailNow` otherwise.
- `[private_dir_unix.go:PrivateTempDir]` Tightens permissions via
  `os.Chmod(..., 0o700)` on both `dir` and `filepath.Dir(dir)`.
- `[private_dir_windows.go:PrivateTempDir]` Applies a protected DACL granting
  inherited full access (`OICI;FA`) only to `SYSTEM`,
  `Built-in Administrators`, and the current process user SID.
- `[private_file.go:WritePrivateFile]` Removes any existing file at `path`
  (ignoring `fs.ErrNotExist`) before creating a current-user-only private file
  with `safefileio.CreatePrivateFile`.
- `[trends.go:TrendsSessionWindowCase.Messages]` Returns a fresh slice
  containing `c.Before`, a synthetic user `"seam"` message at `c.Timestamp`,
  and `c.After` without mutating `c.Before`.
- `[wildcard_listen.go:WildcardListenAllowed]` `"1"`/`"0"` in
  `AGENTSVIEW_TEST_WILDCARD_LISTEN` override the default; otherwise true only
  when `runtime.GOOS != "windows"` or `os.Getenv("CI") == "true"`.

## Side Effects

- `[change_time_windows.go:FileChangeTime]` Opens/closes `path`, invokes
  `windows.GetFileInformationByHandleEx`, and calls `t.Helper` / `require`.
- `[git.go:IsolateGit]` Calls `t.Helper`, unsets `GIT_*` via
  `t.Setenv`/`os.Unsetenv`, creates temp dirs via `t.TempDir`, writes an empty
  `0o600` `.gitconfig`, searches `PATH`, and may skip `t`.
- `[goroutine.go:GoroutineBlockedOnMutexIn]` Allocates a `1 MiB` buffer and
  dumps all goroutine stacks via `runtime.Stack(buf, true)`.
- `[legacy_image_text.go:LegacyImageTextSchema]` Executes DDL statements on `db`
  dropping and creating `message_search_content`, `image_text_cache`,
  `image_text_occurrences`, `image_text_fts`, and `image_text_session_delete`.
- `[private_dir_unix.go:PrivateTempDir]`
  `[private_dir_windows.go:PrivateTempDir]` Creates a temp directory via
  `t.TempDir`, calls `os.Chmod(..., 0o700)` on `dir` and `filepath.Dir(dir)`
  (`!windows`), and (on Windows) queries the process user SID and calls
  `windows.SetNamedSecurityInfo`.
- `[private_file.go:WritePrivateFile]` Calls `tb.Helper`, removes any
  pre-existing file at `path`, creates a private file on disk via
  `safefileio.CreatePrivateFile`, and writes `contents`.
- `[wildcard_listen.go:WildcardListenAllowed]`
  `[wildcard_listen.go:RequireWildcardListen]` Reads
  `AGENTSVIEW_TEST_WILDCARD_LISTEN` and `CI` env vars and may skip `tb`.

## Verification

- Run: `go test -tags fts5 ./internal/testutil`
