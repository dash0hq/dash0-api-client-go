package dash0

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const dryRunKey contextKey = "dash0_dry_run"

const dryRunQueryParam = "dryRun"

// ErrDryRunNotSupported is returned when a write runs under [WithDryRun] but its endpoint has no
// server-side dry run.
// The client returns it before sending the request, so nothing is written.
var ErrDryRunNotSupported = errors.New("dash0: dry run is not supported for this request")

// WithDryRun returns a context under which writes ask the server to run every check of the write,
// such as authorization, validation, limits and conflicts with stored assets, and store nothing.
// A dry-run write returns what the write would return: the asset it would store, or the same
// [*APIError].
//
// Reads run as usual.
// A write whose endpoint has no server-side dry run, including SendTraces, SendMetrics and
// SendLogs, fails with [ErrDryRunNotSupported] without being sent.
// Endpoints with a server-side dry run: the updates and deletes of check rules, dashboards, views,
// synthetic checks, notification channels, signal-to-metrics rules, recording rules, SLOs, sampling
// rules, time series aggregations, spam filters, telemetry transformation rules, datasets, teams,
// Agent0 custom skills, generative AI evaluations, AWS metric scrape configs and AWS log group
// instrumentation policies.
func WithDryRun(ctx context.Context) context.Context {
	return context.WithValue(ctx, dryRunKey, true)
}

// IsDryRun reports whether ctx was returned by [WithDryRun] or derives from such a context.
func IsDryRun(ctx context.Context) bool {
	v, ok := ctx.Value(dryRunKey).(bool)
	return ok && v
}

// dryRunParam returns the value of the dryRun query parameter for a write that supports it.
func dryRunParam(ctx context.Context) *bool {
	if !IsDryRun(ctx) {
		return nil
	}
	dryRun := true
	return &dryRun
}

// rejectUnsupportedDryRun is a request editor: it stops a dry-run write that does not carry the
// dryRun query parameter, because the server would run it as a real write.
// Read-only POST endpoints mark their context with withIdempotent and pass.
func rejectUnsupportedDryRun(ctx context.Context, req *http.Request) error {
	if !IsDryRun(ctx) || isIdempotent(ctx) || req.Method == http.MethodGet || req.Method == http.MethodHead {
		return nil
	}
	if req.URL.Query().Get(dryRunQueryParam) == "true" {
		return nil
	}
	return fmt.Errorf("%w: %s %s", ErrDryRunNotSupported, req.Method, req.URL.Path)
}
