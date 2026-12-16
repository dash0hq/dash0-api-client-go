package dash0

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// AuthTokenProvider supplies the bearer token used to authenticate a Dash0 API
// request.
// The client calls [AuthTokenProvider.AuthToken] once per request rather than
// caching a token for the client's lifetime, so a provider backed by a
// short-lived credential can renew it without the caller rebuilding the client.
//
// Implementations must be safe for concurrent use: the client issues up to
// [MaxConcurrentRequests] requests in parallel, and each one asks for a token.
type AuthTokenProvider interface {
	// AuthToken returns the bearer token to authenticate the next request.
	// The client checks only the token's shape before the request leaves the
	// process: it rejects an empty token, surrounding whitespace, and a
	// leading "Bearer " scheme with [ErrInvalidAuthToken]. It also rejects a
	// public token ([AuthTokenPrefixPublic]) on Dash0 API requests with
	// [ErrPublicAuthToken], because the API never accepts one. Any other
	// prefix is sent, and the Dash0 API decides.
	AuthToken(ctx context.Context) (string, error)
}

// RefreshingAuthTokenProvider is an [AuthTokenProvider] that can discard its
// current token and mint a replacement on demand.
//
// The client calls [RefreshingAuthTokenProvider.ForceRefreshAuthToken] after a
// request comes back 401, which recovers from a token the server stopped
// accepting earlier than its stated expiry — clock skew between the client and
// the authorization server, or a revocation performed elsewhere.
// Providers that hold an immutable token (see [StaticAuthTokenProvider]) do not
// implement this interface, and the client then surfaces the 401 unchanged.
type RefreshingAuthTokenProvider interface {
	AuthTokenProvider

	// ForceRefreshAuthToken returns a token to replace staleAuthToken, which the
	// server has just rejected.
	//
	// staleAuthToken lets an implementation tell "nobody has replaced this yet,
	// mint a new one" from "a concurrent caller already replaced it, hand that
	// result back". Without it, a single revocation 401s every request in
	// flight and each one mints again; for an OAuth provider that means one
	// refresh-token rotation per in-flight request, and every extra rotation is
	// another chance to land on invalid_grant and force an interactive login.
	//
	// Returning staleAuthToken unchanged is allowed and signals that no fresher
	// credential is available.
	ForceRefreshAuthToken(ctx context.Context, staleAuthToken string) (string, error)
}

// StaticAuthTokenProvider adapts a fixed auth token to [AuthTokenProvider].
// It exists so the request path has a single code path for authentication
// regardless of whether the caller supplied a static token or a renewing one.
//
// The returned provider deliberately does not implement
// [RefreshingAuthTokenProvider]: a static token cannot be refreshed, so a 401
// is surfaced to the caller instead of being retried.
func StaticAuthTokenProvider(authToken string) AuthTokenProvider {
	return staticAuthTokenProvider(authToken)
}

// staticAuthTokenProvider is the [StaticAuthTokenProvider] implementation.
// It is a string rather than a struct so it carries no mutable state and is
// trivially safe for concurrent use.
type staticAuthTokenProvider string

func (p staticAuthTokenProvider) AuthToken(context.Context) (string, error) {
	return string(p), nil
}

// Auth token prefixes. The client does not require a token to carry one of
// them; it uses them to reject public tokens on API requests and to explain a
// 401 for a token that carries none. Callers that inspect a token should
// compare against these constants rather than repeating the literals.
const (
	// AuthTokenPrefixStatic marks a long-lived organization token, created in
	// the Dash0 settings UI.
	AuthTokenPrefixStatic = "auth_"
	// AuthTokenPrefixOAuth marks an access token issued by the Dash0
	// authorization server, which expires and has to be refreshed.
	AuthTokenPrefixOAuth = "dash0_at_"
	// AuthTokenPrefixSecret marks a long-lived secret organization token, the
	// successor of [AuthTokenPrefixStatic] tokens.
	AuthTokenPrefixSecret = "dash0_sk_"
	// AuthTokenPrefixPublic marks a public organization token, which may be
	// embedded in web pages and only sends Web SDK telemetry.
	// The Dash0 API rejects it, so the client refuses to send it there.
	AuthTokenPrefixPublic = "dash0_pk_"
)

// ErrInvalidAuthToken is wrapped by every error for an auth token that cannot
// be a credential: a missing or empty token, surrounding whitespace, or a
// leading "Bearer " scheme.
// [NewClient] returns it for a token passed with [WithAuthToken], and a request
// returns it for a token from an [AuthTokenProvider]; match it with [errors.Is].
// A public token is well-formed and does not match it; see [ErrPublicAuthToken].
var ErrInvalidAuthToken = errors.New("dash0: invalid auth token")

// ErrPublicAuthToken is returned when a public token ([AuthTokenPrefixPublic])
// would be sent to the Dash0 API, by [NewClient] for a token passed with
// [WithAuthToken] and on the request for a provider-supplied one.
// It does not match [ErrInvalidAuthToken], because a public token is
// well-formed and OTLP requests accept it; a caller that treats both as a
// configuration error checks for each.
var ErrPublicAuthToken = errors.New("dash0: public tokens (" + AuthTokenPrefixPublic +
	") only send Web SDK data, and the Dash0 API rejects them; use a secret token (" +
	AuthTokenPrefixSecret + " or " + AuthTokenPrefixStatic + ")")

// knownAPIAuthTokenPrefixes are the prefixes of tokens the Dash0 API accepts.
var knownAPIAuthTokenPrefixes = []string{AuthTokenPrefixStatic, AuthTokenPrefixSecret, AuthTokenPrefixOAuth}

// unknownAuthTokenPrefixHint is added to the [APIError] of a 401 whose token
// carries none of [knownAPIAuthTokenPrefixes].
var unknownAuthTokenPrefixHint = fmt.Sprintf(
	"the auth token does not start with a known Dash0 prefix (%s); check that it is a Dash0 auth token",
	strings.Join(knownAPIAuthTokenPrefixes, ", "))

// validateAuthToken rejects a token whose shape cannot be a valid credential.
// It deliberately accepts any prefix, so a new Dash0 token type works without a
// client release.
func validateAuthToken(authToken string) error {
	if authToken == "" {
		return fmt.Errorf("%w: it is empty", ErrInvalidAuthToken)
	}
	if strings.TrimSpace(authToken) != authToken {
		return fmt.Errorf("%w: it has leading or trailing whitespace; remove it, for example a newline read from a file", ErrInvalidAuthToken)
	}
	if len(authToken) >= len("Bearer ") && strings.EqualFold(authToken[:len("Bearer ")], "Bearer ") {
		return fmt.Errorf(`%w: it starts with "Bearer "; pass the token alone, the client adds the scheme`, ErrInvalidAuthToken)
	}
	return nil
}

// validateAPIAuthToken rejects a token that the Dash0 API never accepts.
func validateAPIAuthToken(authToken string) error {
	if strings.HasPrefix(authToken, AuthTokenPrefixPublic) {
		return ErrPublicAuthToken
	}
	return nil
}

func hasKnownAPIAuthTokenPrefix(authToken string) bool {
	for _, prefix := range knownAPIAuthTokenPrefixes {
		if strings.HasPrefix(authToken, prefix) {
			return true
		}
	}
	return false
}
