package dash0

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestStaticAuthTokenProvider(t *testing.T) {
	t.Run("returns the token it was built with", func(t *testing.T) {
		provider := StaticAuthTokenProvider("auth_static")

		got, err := provider.AuthToken(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertEqual(t, "AuthToken", got, "auth_static")
	})

	t.Run("returns the same token on every call", func(t *testing.T) {
		provider := StaticAuthTokenProvider("dash0_at_static")

		for i := range 3 {
			got, err := provider.AuthToken(context.Background())
			if err != nil {
				t.Fatalf("call %d: unexpected error: %v", i, err)
			}
			assertEqual(t, "AuthToken", got, "dash0_at_static")
		}
	})

	t.Run("does not implement RefreshingAuthTokenProvider", func(t *testing.T) {
		// A fixed token cannot be refreshed, so the client must surface a 401
		// rather than attempt a replay.
		if _, ok := StaticAuthTokenProvider("auth_static").(RefreshingAuthTokenProvider); ok {
			t.Error("StaticAuthTokenProvider must not implement RefreshingAuthTokenProvider")
		}
	})

	t.Run("tolerates an empty token", func(t *testing.T) {
		// Rejecting the shape is validateAuthToken's job, at the point of use.
		// The provider itself is a plain carrier.
		got, err := StaticAuthTokenProvider("").AuthToken(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertEqual(t, "AuthToken", got, "")
	})
}

func TestValidateAuthToken(t *testing.T) {
	tests := []struct {
		name      string
		authToken string
		wantErr   string
	}{
		{name: "static token prefix", authToken: "auth_abc123"},
		{name: "OAuth access token prefix", authToken: "dash0_at_abc123"},
		{name: "secret token prefix", authToken: "dash0_sk_AbC1234xyz"},
		{name: "public token prefix", authToken: "dash0_pk_AbC1234xyz"},
		{name: "prefix only", authToken: "auth_"},
		{name: "future Dash0 token type", authToken: "dash0_xx_abc123"},
		{name: "no Dash0 prefix", authToken: "abc123"},
		{name: "empty", authToken: "", wantErr: "empty"},
		{name: "leading space", authToken: " auth_abc123", wantErr: "whitespace"},
		{name: "trailing newline", authToken: "auth_abc123\n", wantErr: "whitespace"},
		{name: "trailing CRLF", authToken: "auth_abc123\r\n", wantErr: "whitespace"},
		{name: "leading tab", authToken: "\tdash0_sk_abc123", wantErr: "whitespace"},
		{name: "bearer scheme included", authToken: "Bearer auth_abc", wantErr: `"Bearer "`},
		{name: "lowercase bearer scheme included", authToken: "bearer dash0_sk_abc", wantErr: `"Bearer "`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateAuthToken(tc.authToken)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tc.wantErr)
			}
			if !errors.Is(err, ErrInvalidAuthToken) {
				t.Errorf("error = %v, want it to match ErrInvalidAuthToken", err)
			}
		})
	}
}

var malformedAuthTokens = []struct {
	name      string
	authToken string
	wantErr   string
}{
	{name: "empty", authToken: "", wantErr: "empty"},
	{name: "leading space", authToken: " auth_abc123", wantErr: "whitespace"},
	{name: "trailing newline", authToken: "dash0_sk_abc123\n", wantErr: "whitespace"},
	{name: "bearer scheme included", authToken: "Bearer auth_abc123", wantErr: `"Bearer "`},
}

func TestErrInvalidAuthToken(t *testing.T) {
	t.Run("NewClient", func(t *testing.T) {
		for _, tc := range malformedAuthTokens {
			t.Run(tc.name, func(t *testing.T) {
				_, err := NewClient(WithApiUrl("https://api.example.com"), WithAuthToken(tc.authToken))
				if !errors.Is(err, ErrInvalidAuthToken) {
					t.Fatalf("error = %v, want it to match ErrInvalidAuthToken", err)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err, tc.wantErr)
				}
			})
		}
	})

	t.Run("NewClient without a credential", func(t *testing.T) {
		_, err := NewClient(WithApiUrl("https://api.example.com"))
		if !errors.Is(err, ErrInvalidAuthToken) {
			t.Fatalf("error = %v, want it to match ErrInvalidAuthToken", err)
		}
	})

	t.Run("per-request token provider", func(t *testing.T) {
		for _, tc := range malformedAuthTokens {
			t.Run(tc.name, func(t *testing.T) {
				var requests atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
				}))
				defer server.Close()

				client, err := NewClient(
					WithApiUrl(server.URL),
					WithMaxRetries(0),
					WithAuthTokenProvider(StaticAuthTokenProvider(tc.authToken)),
				)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				defer func() { _ = client.Close(context.Background()) }()

				_, err = client.ListDashboards(context.Background(), nil)
				if !errors.Is(err, ErrInvalidAuthToken) {
					t.Fatalf("error = %v, want it to match ErrInvalidAuthToken", err)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err, tc.wantErr)
				}
				if n := requests.Load(); n != 0 {
					t.Errorf("server saw %d requests, want 0", n)
				}
			})
		}
	})

	t.Run("a public token is not malformed", func(t *testing.T) {
		_, err := NewClient(WithApiUrl("https://api.example.com"), WithAuthToken("dash0_pk_AbC1234public"))
		if !errors.Is(err, ErrPublicAuthToken) {
			t.Fatalf("error = %v, want it to match ErrPublicAuthToken", err)
		}
		if errors.Is(err, ErrInvalidAuthToken) {
			t.Errorf("error = %v, want it not to match ErrInvalidAuthToken", err)
		}
	})
}

// TestValidateAuthTokenAcceptsNearMisses guards against reintroducing a prefix
// allow-list: tokens that merely look like a known prefix reach the API, which
// decides, and a 401 then carries the unknown-prefix hint.
func TestValidateAuthTokenAcceptsNearMisses(t *testing.T) {
	for _, authToken := range []string{"DASH0_SK_abc123", "dash0_rt_abc123", "dash0_xx_abc123", "AUTH_abc123", "xauth_abc123"} {
		t.Run(authToken, func(t *testing.T) {
			if err := validateAuthToken(authToken); err != nil {
				t.Errorf("validateAuthToken: unexpected error: %v", err)
			}
			if err := validateAPIAuthToken(authToken); err != nil {
				t.Errorf("validateAPIAuthToken: unexpected error: %v", err)
			}
			if hasKnownAPIAuthTokenPrefix(authToken) {
				t.Error("hasKnownAPIAuthTokenPrefix = true, want false so a 401 carries the hint")
			}
		})
	}
}

func TestValidateAPIAuthToken(t *testing.T) {
	t.Run("rejects a public token", func(t *testing.T) {
		err := validateAPIAuthToken("dash0_pk_AbC1234xyz")
		if !errors.Is(err, ErrPublicAuthToken) {
			t.Fatalf("error = %v, want ErrPublicAuthToken", err)
		}
		for _, want := range []string{"dash0_pk_", "Web SDK", "dash0_sk_"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to mention %q", err, want)
			}
		}
	})

	for _, authToken := range []string{"auth_abc123", "dash0_at_abc123", "dash0_sk_abc123", "dash0_xx_abc123"} {
		t.Run("accepts "+authToken, func(t *testing.T) {
			if err := validateAPIAuthToken(authToken); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestHasKnownAPIAuthTokenPrefix(t *testing.T) {
	for _, authToken := range []string{"auth_abc123", "dash0_at_abc123", "dash0_sk_abc123"} {
		if !hasKnownAPIAuthTokenPrefix(authToken) {
			t.Errorf("hasKnownAPIAuthTokenPrefix(%q) = false, want true", authToken)
		}
	}
}
