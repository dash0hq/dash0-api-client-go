package dash0

import "context"

type contextKey string

const (
	// idempotentKey is the context key for marking a request as idempotent.
	idempotentKey contextKey = "dash0_idempotent"

	// otlpKey marks a request to the OTLP endpoint, which accepts public
	// tokens, unlike the Dash0 API.
	otlpKey contextKey = "dash0_otlp"

	// unknownAuthTokenPrefixKey marks a 401 response whose request carried a
	// token without a known Dash0 prefix.
	unknownAuthTokenPrefixKey contextKey = "dash0_unknown_auth_token_prefix"
)

// withIdempotent returns a new context that marks the request as idempotent.
// This allows POST requests to be retried on transient failures.
// Use this for read-only POST endpoints like GetSpans and GetLogRecords.
//
// Example:
//
//	ctx := dash0.withIdempotent(context.Background())
//	spans, err := client.GetSpans(ctx, request)
func withIdempotent(ctx context.Context) context.Context {
	return context.WithValue(ctx, idempotentKey, true)
}

// isIdempotent returns true if the context has been marked as idempotent.
func isIdempotent(ctx context.Context) bool {
	v, ok := ctx.Value(idempotentKey).(bool)
	return ok && v
}

func withOTLP(ctx context.Context) context.Context {
	return context.WithValue(ctx, otlpKey, true)
}

func isOTLP(ctx context.Context) bool {
	v, ok := ctx.Value(otlpKey).(bool)
	return ok && v
}
