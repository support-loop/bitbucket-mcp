package config

import (
	"github.com/go-core-fx/fiberfx"
	"github.com/go-core-fx/fiberfx/openapi"
	"github.com/go-core-fx/httpfx"
	"github.com/support-loop/bitbucket-mcp/internal/mcpserver/repos"
	"github.com/support-loop/bitbucket-mcp/pkg/bitbucket"
	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module(
		"config",
		fx.Provide(New, fx.Private),
		fx.Provide(
			func(cfg Config) fiberfx.Config {
				return fiberfx.Config{
					Address:     cfg.HTTP.Address,
					ProxyHeader: cfg.HTTP.ProxyHeader,
					Proxies:     cfg.HTTP.Proxies,
				}
			},
			func(cfg Config) openapi.Config {
				return openapi.Config{
					Enabled:    cfg.HTTP.OpenAPI.Enabled,
					PublicHost: cfg.HTTP.OpenAPI.PublicHost,
					PublicPath: cfg.HTTP.OpenAPI.PublicPath,
				}
			},
			func(cfg Config) httpfx.Config {
				return httpfx.Config{
					ProxyURL:            cfg.HTTPClient.ProxyURL,
					Bypass:              cfg.HTTPClient.Bypass,
					Timeout:             cfg.HTTPClient.Timeout,
					MaxIdleConns:        cfg.HTTPClient.MaxIdleConns,
					MaxIdleConnsPerHost: cfg.HTTPClient.MaxIdleConnsPerHost,
					IdleConnTimeout:     cfg.HTTPClient.IdleConnTimeout,
					TLS: httpfx.TLSConfig{
						RootCAFile:          cfg.HTTPClient.TLS.RootCAFile,
						RootCAPEM:           cfg.HTTPClient.TLS.RootCAPEM,
						RootCAReplaceSystem: cfg.HTTPClient.TLS.RootCAReplaceSystem,
					},
				}
			},
			func(cfg Config) bitbucket.Config {
				return bitbucket.Config{
					Token:   cfg.Bitbucket.Token,
					BaseURL: cfg.Bitbucket.BaseURL,
				}
			},
			func(cfg Config) repos.Config {
				return repos.Config{
					DefaultWorkspace: cfg.Bitbucket.Workspace,
				}
			},
		),
	)
}
