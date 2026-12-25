package mcpserver_test

import (
	"net/http"
	"testing"

	"github.com/go-core-fx/healthfx"
	"github.com/support-loop/bitbucket-mcp/internal/bitbucketfx"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/repos"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func TestModuleProvidesServer(t *testing.T) {
	t.Parallel()

	app := fx.New(
		fx.Supply(healthfx.Version{
			Version:   "v1.2.3",
			ReleaseID: 1,
			BuildDate: "2026-12-09",
			GitCommit: "abc",
			GoVersion: "go1.26",
		}),
		fx.Supply(zap.NewNop()),
		fx.Supply(bitbucket.Config{
			Token:   "test-token",
			BaseURL: "https://api.bitbucket.org/2.0/",
		}),
		fx.Supply(repos.Config{DefaultWorkspace: "evotor"}),
		fx.Provide(func() *http.Client { return http.DefaultClient }),
		bitbucketfx.Module(),
		mcpserver.Module(),
		fx.Invoke(func(*mcpserver.Server) {}),
	)
	if err := app.Err(); err != nil {
		t.Fatalf("fx graph: %v", err)
	}
}
