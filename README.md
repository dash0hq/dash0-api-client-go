# Dash0 Go API Client [![GoDoc](https://godoc.org/github.com/dash0hq/dash0-api-client-go?status.png)](https://godoc.org/github.com/dash0hq/dash0-api-client-go)

A Go client library for the [Dash0](https://www.dash0.com) API.

## Requirements

Go 1.26.10 or later.

## Installation

```bash
go get github.com/dash0hq/dash0-api-client-go
```

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/dash0hq/dash0-api-client-go"
)

func main() {
    // Create a new client
    client, err := dash0.NewClient(
        dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
        dash0.WithAuthToken("auth_your-auth-token"),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close(context.Background())

    // List dashboards in the "default" dataset
    dashboards, err := client.ListDashboards(context.Background(), dash0.String("default"))
    if err != nil {
        if dash0.IsUnauthorized(err) {
            log.Fatal("Invalid API token")
        }
        log.Fatal(err)
    }

    for _, d := range dashboards {
        fmt.Printf("Dashboard: %s (ID: %s)\n", d.Name, d.Id)
    }
}
```

## Sending Telemetry Data (OTLP)

The client can push OpenTelemetry traces, metrics, and logs to an OTLP endpoint with `otlp/json` encoding. You can create a client with only an OTLP endpoint, only a REST API URL, or both:

```go
// OTLP-only client (no REST API access)
client, err := dash0.NewClient(
    dash0.WithAuthToken("auth_your-auth-token"),
    dash0.WithOtlpEndpoint(dash0.OtlpEncodingJson, "https://otlp.eu-west-1.aws.dash0.com"),
)

// Combined client (REST API + OTLP)
client, err := dash0.NewClient(
    dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
    dash0.WithAuthToken("auth_your-auth-token"),
    dash0.WithOtlpEndpoint(dash0.OtlpEncodingJson, "https://otlp.eu-west-1.aws.dash0.com"),
)
```

The `SendTraces`, `SendMetrics`, and `SendLogs` methods accept [pdata](https://pkg.go.dev/go.opentelemetry.io/collector/pdata) types (`ptrace.Traces`, `pmetric.Metrics`, `plog.Logs`). Signal-specific paths (`/v1/traces`, `/v1/metrics`, `/v1/logs`) are appended automatically to the base endpoint URL. Pass `nil` as the dataset to send data to the `default` dataset in Dash0.

```go
// Send to the default dataset
err = client.SendTraces(ctx, traces, nil)
err = client.SendMetrics(ctx, metrics, nil)
err = client.SendLogs(ctx, logs, nil)

// Send to a specific dataset
err = client.SendTraces(ctx, traces, dash0.String("my-dataset"))
err = client.SendMetrics(ctx, metrics, dash0.String("my-dataset"))
err = client.SendLogs(ctx, logs, dash0.String("my-dataset"))
```

OTLP requests use the same HTTP client, retry logic, and rate limiting as the REST API calls. Call `Close` when the underlying HTTP client is no longer needed.

## Configuration Options

| Option                         | Description                              | Default                     |
|--------------------------------|------------------------------------------|-----------------------------|
| `WithApiUrl(url)`              | Dash0 API URL (required for REST API)    | -                           |
| `WithAuthToken(token)`         | Auth token for authentication (required) | -                           |
| `WithOtlpEndpoint(enc, url)`   | OTLP/HTTP endpoint for telemetry push (required for OTLP)   | -                           |
| `WithMaxConcurrentRequests(n)` | Maximum concurrent API requests (1-10)   | 3                           |
| `WithTimeout(duration)`        | HTTP request timeout                     | 30s                         |
| `WithHTTPClient(client)`       | Custom HTTP client                       | -                           |
| `WithUserAgent(ua)`            | Custom User-Agent header                 | `dash0-api-client-go/<version>` |
| `WithMaxRetries(n)`            | Maximum retries for failed requests (0-5)| 1                           |
| `WithRetryWaitMin(duration)`   | Minimum wait between retries             | 500ms                       |
| `WithRetryWaitMax(duration)`   | Maximum wait between retries             | 30s                         |
| `WithRetryOnConflict()`        | Retry requests that fail with 409 Conflict | Off unless passed         |

`NewClient` requires `WithAuthToken` and at least one of `WithApiUrl` or `WithOtlpEndpoint`. REST API methods (dashboards, check rules, etc.) require `WithApiUrl`; OTLP methods (`SendTraces`, `SendMetrics`, `SendLogs`) require `WithOtlpEndpoint`. Calling a method whose endpoint was not configured returns an error.

### Auth tokens

The client checks only the shape of an auth token, so a new Dash0 token type works without a client release:

- It rejects an empty token, a token with leading or trailing whitespace (such as a newline read from a file), and a token that starts with `Bearer `. Each of these errors matches `ErrInvalidAuthToken` with `errors.Is`, from `NewClient` for a token passed with `WithAuthToken` (or no token at all) and from the request for a token from an `AuthTokenProvider`. Treat it as a configuration error: retrying with the same token fails the same way.
- It rejects a public token (`dash0_pk_`) on Dash0 API requests with `ErrPublicAuthToken`, because public tokens only send Web SDK data. `NewClient` already returns this error for a public token passed with `WithAuthToken` when `WithApiUrl` is set. OTLP requests accept public tokens, so `ErrPublicAuthToken` does not match `ErrInvalidAuthToken`; a caller that treats both as configuration errors checks for each.
- It sends any other token. When the API answers 401 and the token does not start with `auth_`, `dash0_sk_`, or `dash0_at_`, the `APIError` carries a `Hint` saying so.

The `AuthTokenPrefix*` constants name the known prefixes.

## Automatic Retries

The client automatically retries failed requests with exponential backoff:

- **Retried errors**: 429 (rate limited) and 5xx (server errors)
- **Max retries**: 1 (configurable up to 5 via `WithMaxRetries`)
- **Backoff**: Exponential with jitter, starting at 500ms up to 30s
- **Retry-After**: Respected when present in response headers

Only idempotent requests (GET, PUT, DELETE, HEAD, OPTIONS) and OTLP sends are retried automatically.

### Retrying dataset version conflicts

A Dash0 dataset is guarded by an optimistic-concurrency dataset version.
When two writes to the same dataset race, exactly one wins and the other returns a 409 that asks the caller to retry.
This happens whenever writes to one dataset are issued concurrently, whether from goroutines in one process or from separate processes, such as a CI matrix that runs `dash0 apply` in parallel.

`WithRetryOnConflict()` retries those writes instead of failing them:

```go
client, err := dash0.NewClient(
    dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
    dash0.WithAuthToken("auth_yourtoken"),
    dash0.WithRetryOnConflict(),
)
```

- **Retried status**: 409 only, on every request including non-idempotent ones such as the `Import*` methods, which are POSTs.
  A 409 means the server rejected the write without applying it, so sending it again does not duplicate anything.
- **Max retries**: the budget `WithMaxRetries` sets.
- **Backoff**: full jitter, starting at 100ms and capped at 2s.
  This is deliberately shorter than the 429 and 5xx window, because the wait is on a writer that has already won rather than on an overloaded server.
- **Retry-After**: still respected when the response carries it.

The `Transport` equivalent is `WithTransportRetryOnConflict()`.

## Pagination with Iterators

For endpoints that return paginated results, use iterators to automatically fetch all pages:

```go
// Iterate over all spans in a time range
iter := client.GetSpansIter(ctx, &dash0.GetSpansRequest{
    TimeRange: dash0.TimeReferenceRange{
        From: dash0.TimeReferenceFromString("now-1h"),
        To:   dash0.TimeReferenceFromString("now"),
    },
})

for iter.Next() {
    resourceSpan := iter.Current()
    // process resourceSpan
}
if err := iter.Err(); err != nil {
    log.Fatal(err)
}
```

## Dry Run

Wrap a context with `dash0.WithDryRun` to have writes run every server-side check, such as authorization, validation, limits and conflicts with stored assets, without storing anything:

```go
ctx := dash0.WithDryRun(context.Background())
rule, err := client.UpdateCheckRule(ctx, "my-rule", rule, nil)
// err is the *APIError the real update would return; rule is what it would store.
```

Reads run as usual.
The updates and deletes of check rules, dashboards, views, synthetic checks, notification channels, signal-to-metrics rules, recording rules, SLOs, sampling rules, time series aggregations, spam filters, telemetry transformation rules, datasets, teams, Agent0 custom skills, generative AI evaluations, AWS metric scrape configs and AWS log group instrumentation policies support a dry run.
Any other write under `WithDryRun` returns `dash0.ErrDryRunNotSupported` without being sent.

## Error Handling

### HTTP errors

Both REST API and OTLP methods return `*dash0.APIError` for non-2xx HTTP responses. The error includes the status code, message, and trace ID for support:

```go
err := client.SendTraces(ctx, traces, nil)
if err != nil {
    if apiErr, ok := err.(*dash0.APIError); ok {
        fmt.Printf("API error: %s (status: %d, trace_id: %s)\n",
            apiErr.Message, apiErr.StatusCode, apiErr.TraceID)
    }
}
```

The same helper functions work for both REST API and OTLP errors:

```go
if dash0.IsUnauthorized(err) {
    // Handle 401 - invalid or expired token
}
if dash0.IsRateLimited(err) {
    // Handle 429 - too many requests
}
if dash0.IsServerError(err) {
    // Handle 5xx - server errors
}
if dash0.IsNotFound(err) {
    // Handle 404
}
if dash0.IsForbidden(err) {
    // Handle 403 - insufficient permissions
}
if dash0.IsBadRequest(err) {
    // Handle 400 - invalid request
}
if dash0.IsConflict(err) {
    // Handle 409 - resource conflict
}
```

### Not-configured errors

Calling a method whose endpoint was not configured returns a sentinel error that can be checked with `errors.Is`:

```go
if errors.Is(err, dash0.ErrOTLPNotConfigured) {
    // SendTraces/SendMetrics/SendLogs called without WithOtlpEndpoint
}
if errors.Is(err, dash0.ErrAPINotConfigured) {
    // REST API method called without WithApiUrl
}
```

## Testing

The `dash0.Client` is an interface, making it easy to mock in tests. Use `dash0test.MockClient` for a ready-to-use mock implementation:

```go
package mypackage

import (
    "context"
    "testing"

    "github.com/dash0hq/dash0-api-client-go"
    "github.com/dash0hq/dash0-api-client-go/dash0test"
)

// MyService uses the Dash0 client
type MyService struct {
    client dash0.Client
}

func TestMyService(t *testing.T) {
    // Create a mock client with custom behavior
    mock := &dash0test.MockClient{
        ListDashboardsFunc: func(ctx context.Context, dataset *string) ([]*dash0.DashboardApiListItem, error) {
            return []*dash0.DashboardApiListItem{
                {Id: dash0.Ptr("dashboard-1"), Name: dash0.Ptr("My Dashboard")},
            }, nil
        },
    }

    // Inject the mock into your service
    svc := &MyService{client: mock}

    // Test your service...
    _ = svc
}
```

## OAuth 2.0 authentication

The library provides a separate `OAuthClient` for the public OAuth endpoints (no API token required) and a `profiles` package that persists OAuth state to disk and transparently refreshes access tokens.

The CLI orchestration (PKCE code generation, browser redirect, callback server) lives in the Dash0 CLI repository; this library provides the API surface and state management it builds on.

End-to-end flow for a `dash0 login`-style command:

```go
// 1. Generate PKCE parameters and CSRF state.
pair, _ := dash0.GeneratePKCEPair()
state, _ := dash0.GenerateOAuthState()

// 2. Discover or register a client (omitted), then build the authorize URL.
oauthClient, _ := dash0.NewOAuthClient(dash0.WithApiUrl(apiURL))
defer oauthClient.Close(context.Background())

authorizeURL, _ := oauthClient.AuthorizeURL(&dash0.AuthorizeURLParams{
    ClientID:      clientID,
    RedirectURI:   "http://localhost:8080/callback",
    State:         state,
    CodeChallenge: pair.Challenge,
    // ResponseType defaults to dash0.OAuthResponseTypeCode.
    // CodeChallengeMethod defaults to dash0.OAuthCodeChallengeMethodS256.
})

// 3. After the user consents and the callback delivers the authorization code:
resp, _ := oauthClient.ExchangeToken(context.Background(), &dash0.OAuthTokenRequest{
    GrantType:    dash0.OAuthGrantTypeAuthorizationCode,
    Code:         dash0.Ptr(authorizationCode),
    RedirectUri:  dash0.Ptr("http://localhost:8080/callback"),
    CodeVerifier: dash0.Ptr(pair.Verifier),
    ClientId:     dash0.Ptr(clientID),
})

// 4. Persist the OAuth state, including the access token.
store, _ := profiles.NewStore()
_ = store.AddProfile(profiles.Profile{
    Name: "production",
    Configuration: profiles.Configuration{
        ApiUrl: apiURL,
        OAuth: &profiles.OAuthState{
            ClientID:     clientID,
            AccessToken:  resp.AccessToken,
            RefreshToken: *resp.RefreshToken,
            ExpiresAt:    time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second),
        },
    },
})
```

On subsequent invocations, `Store.GetActiveConfigurationContext(ctx)` returns the active configuration with the access token as stored on disk.
Pass `cfg.AuthTokenProvider()` to `dash0.WithAuthTokenProvider`, and the client refreshes the access token before a request when it is within 5 minutes of expiry.
A token that the authorization server rejects (`invalid_grant`) is cleared from disk and surfaces as `profiles.ErrReauthenticationRequired`, so the caller can trigger a fresh interactive login without retrying the dead credential.

### Files written under the config directory

The `profiles` package stores state in the directory resolved by `WithConfigDir` > `DASH0_CONFIG_DIR` > `~/.dash0/`:

| File | Purpose | Mode |
|------|---------|------|
| `profiles.json` | Named profiles, including OAuth refresh tokens. | 0600 |
| `activeProfile` | Name of the currently active profile. | 0600 |
| `oauth-clients.json` | Dynamic client registrations (RFC 7591) keyed by canonical API URL, including the RFC 7592 `RegistrationAccessToken`. | 0600 |
| `.profile-lock` | Sentinel file used for cross-process advisory locking (see below). | 0600 |

The directory itself is created with mode 0700.
All file writes go through a temp-file + `os.Rename` to avoid leaving a half-written file if the process crashes mid-write.

### Concurrency model

The `profiles.Store` serializes mutations of `profiles.json` and `activeProfile` at two layers:

* In-process: an internal mutex guards every read-modify-write sequence (`AddProfile`, `UpdateProfile`, `RemoveProfile`, `SetActiveProfile`, and the OAuth refresh inside `ResolvedConfiguration.AuthTokenProvider`).
* Cross-process: an OS-level advisory lock on `.profile-lock`, backed by [github.com/gofrs/flock](https://github.com/gofrs/flock), prevents two CLI invocations sharing a config directory from refreshing or mutating profiles concurrently.

Without the cross-process lock, two CLI invocations could both refresh the same profile in the 5-minute pre-expiry window, both rotate the server-side refresh-token family, and the loser would 401 on the next API call.
The lock makes the rotation deterministic: the second invocation waits, re-reads the freshly persisted tokens, and uses them instead of refreshing again with a stale refresh token.

## License

See [LICENSE](LICENSE) for details.
