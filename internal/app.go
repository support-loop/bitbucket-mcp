package internal

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-core-fx/healthfx"
	"github.com/samber/lo"
	"github.com/support-loop/bitbucket-mcp/internal/commands"
	"github.com/urfave/cli/v3"
)

func Run(version healthfx.Version) {
	app := &cli.Command{
		Name:           "bitbucket-mcp",
		Usage:          "Bitbucket read-only MCP server",
		Description:    "Read-only Bitbucket MCP server (HTTP) for the Support Loop agent",
		Version:        version.Version,
		DefaultCommand: "serve",
		Flags:          []cli.Flag{},
		Commands:       commands.Commands(version),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	if err := app.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)

		exitCode := 1
		if exitErr, ok := lo.ErrorsAs[cli.ExitCoder](err); ok {
			exitCode = exitErr.ExitCode()
		}

		stop()
		os.Exit(exitCode)
	}

	stop()
}
