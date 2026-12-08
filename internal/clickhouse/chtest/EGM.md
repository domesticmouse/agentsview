# chtest

## Overview
Integration test harness package for `internal/clickhouse` that provisions shared throwaway ClickHouse Docker containers via `testcontainers-go` or connects to externally managed servers from environment variables. Each test receives a uniquely named database so suites execute in parallel against one server.

## Interface
- `Image` (`[chtest.go:Image]`): Pinned ClickHouse server image (`clickhouse/clickhouse-server:26.8`).
- `ServerURL(tb testing.TB) string` (`[chtest.go:ServerURL]`): Returns the DSN for the shared default ClickHouse server, starting a container on first use unless `TEST_CLICKHOUSE_URL` is set.
- `NoExchangeServerURL(tb testing.TB) string` (`[chtest.go:NoExchangeServerURL]`): Returns the DSN for a shared ClickHouse server running under a seccomp profile that fails flagged `renameat2` syscalls with `EINVAL`, or reads `TEST_CLICKHOUSE_NO_EXCHANGE_URL`.
- `Terminate()` (`[chtest.go:Terminate]`): Terminates both shared test containers (`defaultServer`, `noExchangeServer`); intended for `TestMain` cleanup.
- `FreshDatabase(tb testing.TB) (dsn, database string)` (`[chtest.go:FreshDatabase]`): Creates an isolated database on `ServerURL(tb)` and registers `tb.Cleanup` to drop it.
- `FreshDatabaseOn(tb testing.TB, dsn string) (string, string)` (`[chtest.go:FreshDatabaseOn]`): Creates an isolated database on the provided `dsn` and registers `tb.Cleanup` to drop it.
- `CreateDatabaseOn(tb testing.TB, dsn string) (string, string, func(context.Context) error)` (`[chtest.go:CreateDatabaseOn]`): Creates an isolated database on `dsn` and returns `(dsn, database, dropFn)` for caller-owned cleanup.
- `Open(tb testing.TB, dsn, database string) *sql.DB` (`[chtest.go:Open]`): Opens a `*sql.DB` connection scoped to `database` with `final=1`, pings the server, and registers `tb.Cleanup` to close it.
- `Count(tb testing.TB, conn *sql.DB, table string, where string, args ...any) int` (`[chtest.go:Count]`): Queries `SELECT COUNT(*) FROM <table>` with an optional `WHERE` clause.

## Invariants
- Shared test server initialization (`defaultServer`, `noExchangeServer`) is serialized by `sync.Mutex` (`[chtest.go:testServer]`), caching the resolved DSN once initialized (`[chtest.go:start]`).
- When `TEST_CLICKHOUSE_SKIP_CONTAINER` is non-empty and the target URL env var is unset, or when container creation fails, tests skip via `tb.Skip` / `tb.Skipf` (`[chtest.go:start]`).
- `noRenameFlagsSeccomp` intercepts `renameat2` calls with non-zero flags and returns `errno 22` (`EINVAL`) to emulate NFS behavior where `EXCHANGE TABLES` is unsupported (`[chtest.go:noRenameFlagsSeccomp]`).
- `CreateDatabaseOn` injects `async_insert_busy_timeout_min_ms=1` into the returned DSN when absent and generates random database names prefixed with `agentsview_test_` plus 6 random hex-encoded bytes (`[chtest.go:CreateDatabaseOn]`).
- `FreshDatabaseOn` detaches context cancellation via `context.WithoutCancel(tb.Context())` when dropping the test database during `tb.Cleanup` (`[chtest.go:FreshDatabaseOn]`).
- `Open` enforces `opt.Settings["final"] = 1` on test connections (`[chtest.go:Open]`).

## Side Effects
- Reads environment variables `TEST_CLICKHOUSE_URL`, `TEST_CLICKHOUSE_NO_EXCHANGE_URL`, `TEST_CLICKHOUSE_SKIP_CONTAINER`, and `TEST_SERVICE_LEASE` (`[chtest.go:start]`, `[chtest.go:containerRequest]`).
- Starts and terminates Docker containers exposing `9000/tcp` and `8123/tcp` with `CLICKHOUSE_SKIP_USER_SETUP=1` and optional `test-service.lease` labels (`[chtest.go:containerRequest]`, `[chtest.go:Terminate]`).
- Executes `CREATE DATABASE` and `DROP DATABASE IF EXISTS ... SYNC` DDL statements against the target ClickHouse server (`[chtest.go:CreateDatabaseOn]`).
- Opens TCP connections to ClickHouse (`*sql.DB`) and registers `tb.Cleanup` hooks (`[chtest.go:FreshDatabaseOn]`, `[chtest.go:Open]`).

## Verification
- Run: `go test -tags fts5 ./internal/clickhouse/chtest`
