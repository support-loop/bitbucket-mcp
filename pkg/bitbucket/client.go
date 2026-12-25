package bitbucket

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	restkit "github.com/capcom6/go-restkit"
)

const (
	defaultBaseURL   = "https://api.bitbucket.org/2.0/"
	retryAfterHeader = "Retry-After"
)

// Client is a typed wrapper over the restkit client with per-request Bearer auth.
type Client struct {
	rest *restkit.Client
	auth string
}

// NewClient builds the client from the configured token. The shared HTTP
// client supplies timeout and transport.
func NewClient(cfg Config, client *http.Client) (*Client, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, fmt.Errorf("%w: token is required", ErrValidation)
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/") + "/"

	restClient, err := restkit.NewClient(restkit.Config{Client: client, BaseURL: baseURL})
	if err != nil {
		return nil, fmt.Errorf("create rest client: %w", err)
	}

	return &Client{rest: restClient, auth: "Bearer " + cfg.Token}, nil
}

func (c *Client) do(ctx context.Context, method, path string, payload, response any) (RateLimitInfo, error) {
	headers := http.Header{}
	headers.Set("Authorization", c.auth)

	respHeaders, err := c.rest.DoWithHeaders(ctx, method, path, headers, payload, response)
	info := parseRateLimit(respHeaders)
	if err == nil {
		return info, nil
	}

	if apiErr, ok := errors.AsType[*restkit.APIError](err); ok && len(respHeaders) == 0 {
		info = parseRateLimit(apiErr.Headers)
	}

	return info, classify(err, info)
}

// doGet issues a GET through do. Read paths share it so the verb-taking do
// keeps its method parameter available for future non-GET requests.
func (c *Client) doGet(ctx context.Context, path string, response any) (RateLimitInfo, error) {
	return c.do(ctx, http.MethodGet, path, nil, response)
}

func classify(err error, info RateLimitInfo) error {
	if apiErr, ok := errors.AsType[*restkit.APIError](err); ok {
		return classifyStatus(apiErr.StatusCode, info)
	}

	return fmt.Errorf("%w: %w", ErrUpstream, err)
}

func classifyStatus(status int, info RateLimitInfo) error {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: status %d", ErrAuth, status)
	case status == http.StatusNotFound:
		return fmt.Errorf("%w: status %d", ErrNotFound, status)
	case status == http.StatusTooManyRequests:
		return &rateLimitError{retryAfter: info.RetryAfter}
	case status >= 400 && status < 500:
		return fmt.Errorf("%w: status %d", ErrValidation, status)
	default:
		return fmt.Errorf("%w: status %d", ErrUpstream, status)
	}
}

func parseRateLimit(headers http.Header) RateLimitInfo {
	raw := strings.TrimSpace(headers.Get(retryAfterHeader))
	if raw == "" {
		return RateLimitInfo{RetryAfter: 0}
	}

	if seconds, err := strconv.Atoi(raw); err == nil {
		if seconds < 0 {
			return RateLimitInfo{RetryAfter: 0}
		}

		// Bound before converting: seconds * time.Second overflows
		// time.Duration above ~9.2e9.
		if int64(seconds) > int64(math.MaxInt64/time.Second) {
			return RateLimitInfo{RetryAfter: time.Duration(math.MaxInt64)}
		}

		return RateLimitInfo{RetryAfter: time.Duration(seconds) * time.Second}
	}

	// Retry-After also accepts an HTTP date; past dates mean "retry now".
	if when, err := http.ParseTime(raw); err == nil {
		return RateLimitInfo{RetryAfter: max(time.Until(when), 0)}
	}

	return RateLimitInfo{RetryAfter: 0}
}

func withQuery(path string, values url.Values) string {
	if encoded := values.Encode(); encoded != "" {
		return path + "?" + encoded
	}

	return path
}
