# internal/apiclient

## Overview

Package `apiclient` is the Go HTTP client for the AgentsView daemon API. It
combines an `oapi-codegen-dd/v3` generated envelope-and-streaming client
(`client.gen.go`, filtered via `generate.yaml` to 86 OpenAPI operation IDs and
aliased onto internal Go domain structs via `models.overlay.yaml`) with
hand-written daemon transport setup (`http.go`) and unbuffered raw response
execution (`raw.go`).

## Interface

- Hand-Written Daemon Client & Freshness Tracking (`http.go`):
    - `const ArchiveStaleHeader = "X-Agentsview-Archive-Stale"`,
      `const ArchiveStaleWarning = "Archive results may be stale."`
      `[http.go:ArchiveStaleHeader]`, `[http.go:ArchiveStaleWarning]`
    - `const NotCollectingHeader = "X-Agentsview-Not-Collecting"`,
      `const NotCollectingWarning = "this AgentsView server isn't collecting new sessions; newer sessions may be missing from these results."`
      `[http.go:NotCollectingHeader]`, `[http.go:NotCollectingWarning]`
    - `func NewHTTPClient(baseURL, token string, client *http.Client) (*Client, error)`
      `[http.go:NewHTTPClient]` — wraps a shallow copy of `client` (defaulting
      `CheckRedirect` to `SameOriginCheckRedirect(baseURL)` when `client == nil`
      or `client.CheckRedirect == nil`) with
      `requestsign.ClientFromEnvironment`, configures bearer auth, injects
      non-GET `Origin`, and strips trailing `/` from `baseURL`.
    - `func SameOriginCheckRedirect(base string) func(*http.Request, []*http.Request) error`
      `[http.go:SameOriginCheckRedirect]` — returns a `CheckRedirect` policy
      permitting up to 10 same-scheme, same-host redirects without userinfo.
    - `func FormatArchiveWarning(warning string) string`
      `[http.go:FormatArchiveWarning]` — prefixes `"Warning: "`.
    - `func TrackArchiveFreshness(ctx context.Context, onWarning func(string)) (context.Context, func() bool)`
      `[http.go:TrackArchiveFreshness]` — attaches an `*archiveFreshness`
      tracker to `ctx` and returns a getter for the `stale` flag.
    - `func ArchiveWarnings(ctx context.Context) []string`
      `[http.go:ArchiveWarnings]` — returns observed warning strings
      (`ArchiveStaleWarning`, `NotCollectingWarning`) from `ctx`.
    - `func ObserveArchiveFreshness(ctx context.Context, response *http.Response)`
      `[http.go:ObserveArchiveFreshness]` — records `X-Agentsview-Archive-Stale`
      / `X-Agentsview-Not-Collecting` response headers and fires `onWarning`
      once per kind.
- Unbuffered Raw Response Transport (`raw.go`):
    - `func RawRequest(baseURL string, httpClient *http.Client, operation func(*Client) error, editors ...runtime.RequestEditorFn) (*http.Response, error)`
      `[raw.go:RawRequest]` — executes one generated `*Client` operation via a
      custom `runtime.APIClient` transport that returns the open
      `*http.Response` without reading or closing `Body`.
- Codegen Boundary & Overlay (`generate.yaml`, `models.overlay.yaml`,
  `client.gen.go`):
    - `generate.yaml` configures `oapi-codegen-dd/v3` (`package: apiclient`,
      single-file `client.gen.go`, `client: false`,
      `client-with-response: true`, `client-streaming: true`) across 86 filtered
      OpenAPI operation IDs `[generate.yaml]`.
    - `models.overlay.yaml` overrides `DiagnosticAppendInputBody.id` (`string`),
      `FrictionIssuePreview.metadata` (`map[string]any`), and aliases 30+
      OpenAPI schemas to internal Go structs (`internal/activity`,
      `internal/db`, `internal/export`, `internal/kata`, `internal/money`,
      `internal/rawsync`, `internal/service`, `internal/vector`)
      `[models.overlay.yaml]`.
    - `client.gen.go` exposes `type Client struct`,
      `func NewClient(apiClient runtime.APIClient) *Client`,
      `func NewDefaultClient(baseURL string, opts ...runtime.APIClientOption) (*Client, error)`,
      and `type ClientInterface interface` (86 non-stream `*WithResponse`
      methods + 13 `*StreamWithResponse` SSE methods, 99 total, returning
      `*<Op>Resp` envelopes with `Validate()`-checked `*RequestOptions` and
      `APIErrorResponse`) `[client.gen.go:Client]`, `[client.gen.go:NewClient]`,
      `[client.gen.go:NewDefaultClient]`, `[client.gen.go:ClientInterface]`,
      `[client.gen.go:APIErrorResponse]`.

## Invariants

- **Base URL, bearer auth, redirect policy & non-GET `Origin`**: `NewHTTPClient`
  trims any trailing `"/"` from `baseURL`, sets `CheckRedirect` on its copied
  `*http.Client` to `SameOriginCheckRedirect(baseURL)` when `client == nil` or
  `client.CheckRedirect == nil` (refusing `len(via) >= 10`, invalid/empty
  origin scheme or host, `req.URL.User != nil`, or case-insensitive
  scheme/host mismatches), sets `Authorization: Bearer <token>` when
  `token != ""`, and sets `Origin` to the parsed scheme/host origin on every
  request where `req.Method != http.MethodGet` `[http.go:NewHTTPClient]`,
  `[http.go:SameOriginCheckRedirect]`.
- **Freshness observation filtering & deduplication**: `ObserveArchiveFreshness`
  is a no-op without `TrackArchiveFreshness` on `ctx`, ignores responses
  outside `200 <= StatusCode < 300` and `StatusCode != 404`, treats headers as
  active only when `"true"`, and fires `onWarning` at most once per warning
  kind using `atomic.Bool.CompareAndSwap(false, true)`
  `[http.go:ObserveArchiveFreshness]`, `[http.go:TrackArchiveFreshness]`.
- **Raw response ownership**: `RawRequest` does not read or close
  `response.Body` and returns `(transport.response, nil)` whenever an HTTP
  response was received—even if the generated wrapper returned a
  `ClientAPIError` on a non-2xx status—leaving body reading, status checks,
  and `Body.Close()` to the caller `[raw.go:RawRequest]`,
  `[raw.go:rawTransport.ExecuteRequest]`.
- **Generated client contract**: `Client` satisfies `ClientInterface` at compile
  time, configures a package-global `typesValidator` with
  `validator.WithRequiredStructEnabled()`, returns `nil` only on expected 2xx
  statuses (`200`, `202`, or `204` for `GetStartupProbeWithResponse`,
  `PostAPIV1EmbeddingsGenerationsIDActivateWithResponse`,
  `PostAPIV1EmbeddingsGenerationsIDRetireWithResponse`, and
  `DeleteAPIV1FrictionPatternsFingerprintIssueWithResponse`), and requires
  `resp.Streaming == true` (`text/event-stream`) on `*StreamWithResponse` HTTP
  200 responses `[client.gen.go:ClientInterface]`,
  `[client.gen.go:APIErrorResponse]`.

## Side Effects

- **HTTP network I/O**: `httpTransport.Do` and `rawTransport.ExecuteRequest`
  execute outbound HTTP requests via `http.Client.Do`
  `[http.go:httpTransport.Do]`, `[raw.go:rawTransport.ExecuteRequest]`.
- **Environment reads / request signing**: `NewHTTPClient` and `RawRequest` wrap
  HTTP clients with `requestsign.ClientFromEnvironment`
  `[http.go:NewHTTPClient]`, `[raw.go:RawRequest]`.
- **Context values, atomics & callbacks**: `TrackArchiveFreshness` and
  `ObserveArchiveFreshness` store `*archiveFreshness` on `context.Context`,
  mutate `atomic.Bool` flags, and synchronously invoke `onWarning`
  `[http.go:TrackArchiveFreshness]`, `[http.go:ObserveArchiveFreshness]`.
- **Package init**: `client.gen.go` `init()` initializes the package-global
  `typesValidator` singleton `[client.gen.go:typesValidator]`.

## Verification

- Run: `go test -tags fts5 ./internal/apiclient`
