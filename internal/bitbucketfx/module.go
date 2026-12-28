// Package bitbucketfx wires the Bitbucket client into the Fx graph.
// The pure library lives in pkg/bitbucket; this package holds only Fx machinery.
package bitbucketfx

import (
	"github.com/go-core-fx/logger"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
	"go.uber.org/fx"
)

// Module wires the Bitbucket client. It has no background work.
func Module() fx.Option {
	return fx.Module(
		"bitbucket",
		logger.WithNamedLogger("bitbucket"),
		fx.Provide(bitbucket.NewClient),
	)
}
