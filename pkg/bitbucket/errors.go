package bitbucket

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrAuth reports a 401 or 403 response.
	ErrAuth = errors.New("auth failed")
	// ErrNotFound reports a 404 response.
	ErrNotFound = errors.New("not found")
	// ErrValidation reports a 4xx response other than auth/not-found/rate-limited.
	ErrValidation = errors.New("validation failed")
	// ErrRateLimited reports a 429 response; AsRateLimit exposes the retry delay.
	ErrRateLimited = errors.New("rate limited")
	// ErrUpstream reports a 5xx response or a network/infrastructure failure.
	ErrUpstream = errors.New("upstream error")
)

// rateLimitError attaches the retry delay to a rate-limit failure.
type rateLimitError struct {
	retryAfter time.Duration
}

func (e *rateLimitError) Error() string {
	return fmt.Sprintf("rate limited: retry after %s", e.retryAfter)
}

func (e *rateLimitError) Unwrap() error {
	return ErrRateLimited
}

// AsRateLimit extracts the retry delay attached to a 429 error.
func AsRateLimit(err error) (RateLimitInfo, bool) {
	if target, ok := errors.AsType[*rateLimitError](err); ok {
		return RateLimitInfo{RetryAfter: target.retryAfter}, true
	}

	return RateLimitInfo{RetryAfter: 0}, false
}
