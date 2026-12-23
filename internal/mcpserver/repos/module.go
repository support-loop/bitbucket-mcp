package repos

import (
	"github.com/go-core-fx/logger"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/tool"
	"go.uber.org/fx"
)

// Module registers the repositories tool group into the mcp_tools Fx group.
func Module() fx.Option {
	return fx.Module(
		"repos",
		logger.WithNamedLogger("repos"),
		fx.Provide(fx.Annotate(
			New,
			fx.As(new(tool.Tool)),
			fx.ResultTags(`group:"mcp_tools"`),
		)),
	)
}
