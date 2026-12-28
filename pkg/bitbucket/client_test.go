package bitbucket_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

const secretMarker = "test-token"

func newTestClient(t *testing.T, baseURL string) *bitbucket.Client {
	t.Helper()

	client, err := bitbucket.NewClient(bitbucket.Config{
		Token:   secretMarker,
		BaseURL: baseURL,
	}, http.DefaultClient)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	return client
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, _ = w.Write([]byte(body))
}

func TestNewClientRequiresToken(t *testing.T) {
	t.Parallel()

	_, err := bitbucket.NewClient(bitbucket.Config{}, http.DefaultClient)
	if !errors.Is(err, bitbucket.ErrValidation) {
		t.Fatalf("missing token error = %v, want ErrValidation", err)
	}
}

func TestErrorTaxonomy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		retryAfter string
		want       error
	}{
		{"unauthorized", http.StatusUnauthorized, "", bitbucket.ErrAuth},
		{"forbidden", http.StatusForbidden, "", bitbucket.ErrAuth},
		{"not found", http.StatusNotFound, "", bitbucket.ErrNotFound},
		{"bad request", http.StatusBadRequest, "", bitbucket.ErrValidation},
		{"rate limited", http.StatusTooManyRequests, "7", bitbucket.ErrRateLimited},
		{"server error", http.StatusInternalServerError, "", bitbucket.ErrUpstream},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != "Bearer "+secretMarker {
					t.Errorf("Authorization = %q, want Bearer token", got)
				}
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				writeJSON(w, tt.status, `{"type":"error","error":{"message":"boom"}}`)
			}))
			defer srv.Close()

			client := newTestClient(t, srv.URL+"/2.0/")
			_, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{})
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}

			if errors.Is(tt.want, bitbucket.ErrRateLimited) {
				info, ok := bitbucket.AsRateLimit(err)
				if !ok || info.RetryAfter != 7*time.Second {
					t.Fatalf("AsRateLimit = %+v, %v; want retry after 7s", info, ok)
				}
			}
		})
	}
}

func TestRetryAfterHTTPDate(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", time.Now().Add(30*time.Second).UTC().Format(http.TimeFormat))
		writeJSON(w, http.StatusTooManyRequests, `{"type":"error","error":{"message":"slow down"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	_, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{})
	if !errors.Is(err, bitbucket.ErrRateLimited) {
		t.Fatalf("error = %v, want ErrRateLimited", err)
	}

	info, ok := bitbucket.AsRateLimit(err)
	if !ok {
		t.Fatal("AsRateLimit not found for HTTP-date Retry-After")
	}
	if info.RetryAfter <= 0 || info.RetryAfter > 30*time.Second {
		t.Fatalf("RetryAfter = %s, want within (0s, 30s]", info.RetryAfter)
	}
}

func TestRetryAfterSecondsOverflowClamps(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// ~1e11 seconds overflows time.Duration when multiplied by time.Second.
		w.Header().Set("Retry-After", "99999999999")
		writeJSON(w, http.StatusTooManyRequests, `{"type":"error","error":{"message":"slow down"}}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL+"/2.0/")
	_, err := client.ListRepositories(context.Background(), "evotor", bitbucket.RepositoryListQuery{})
	if !errors.Is(err, bitbucket.ErrRateLimited) {
		t.Fatalf("error = %v, want ErrRateLimited", err)
	}

	info, ok := bitbucket.AsRateLimit(err)
	if !ok {
		t.Fatal("AsRateLimit not found for overflowing Retry-After")
	}
	if info.RetryAfter != time.Duration(math.MaxInt64) {
		t.Fatalf("RetryAfter = %s, want clamped max duration", info.RetryAfter)
	}
}

func TestNetworkErrorIsUpstream(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	baseURL := srv.URL + "/2.0/"
	srv.Close()

	client := newTestClient(t, baseURL)
	_, err := client.GetRepository(context.Background(), "evotor", "evotorretail")
	if !errors.Is(err, bitbucket.ErrUpstream) {
		t.Fatalf("error = %v, want ErrUpstream", err)
	}
}
