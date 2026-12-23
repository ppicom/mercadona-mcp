package main

import (
	"context"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"log/slog"
	"os"
)

var version = "dev"

type app struct {
	cfg     config
	client  *mercadona.Client
	catalog *mercadona.Catalog
}

func (a *app) server() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "mercadona-mcp", Version: version}, nil)
	active := make(chan struct{}, 1)
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "tools/call" {
				select {
				case active <- struct{}{}:
					defer func() { <-active }()
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return next(ctx, method, req)
		}
	})
	for op, d := range map[string]string{"login": "Open Chrome for user sign-in", "logout": "Delete the local session", "status": "Check if a session is stored"} {
		tool(s, op, d, func(ctx context.Context, _ empty) (any, error) { return a.auth(ctx, op) })
	}
	a.catalogue(s)
	a.cartTools(s)
	a.accountTools(s)
	a.checkoutTools(s)
	return s
}
func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	dest := os.Stderr
	if cfg.LogFile != "" {
		dest, err = os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer func() { _ = dest.Close() }()
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(dest, &slog.HandlerOptions{Level: cfg.LogLevel})))
	a := &app{cfg: cfg, client: &mercadona.Client{Store: mercadona.Keyring{}}}
	if len(os.Args) > 1 {
		return a.cli()
	}
	return a.server().Run(context.Background(), &mcp.StdioTransport{})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
