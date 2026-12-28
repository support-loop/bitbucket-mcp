// Package bitbucketerr wires the Bitbucket error taxonomy into toolerr
// without toolerr importing the domain client.
package bitbucketerr

import (
	"time"

	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
)

// Taxonomy returns the Bitbucket sentinel mapping for toolerr.Describe.
func Taxonomy() toolerr.Taxonomy {
	return toolerr.Taxonomy{
		Auth:        bitbucket.ErrAuth,
		NotFound:    bitbucket.ErrNotFound,
		Validation:  bitbucket.ErrValidation,
		RateLimited: bitbucket.ErrRateLimited,
		Envelope:    nil,
		Upstream:    bitbucket.ErrUpstream,
		RateLimit: func(err error) (time.Duration, int, bool) {
			info, ok := bitbucket.AsRateLimit(err)
			if !ok {
				return 0, 0, false
			}

			return info.RetryAfter, 0, true
		},
	}
}
