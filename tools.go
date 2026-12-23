package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"os"
)

type empty struct{}

func tool[I any](s *mcp.Server, name, desc string, fn func(context.Context, I) (any, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc}, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, any, error) {
		out, err := fn(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		b, e := json.Marshal(out)
		if e != nil {
			return nil, nil, e
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}, StructuredContent: map[string]any{"result": out}}, nil, nil
	})
}
func (a *app) auth(ctx context.Context, op string) (any, error) {
	store := a.client.Store
	if op != "status" && a.catalog != nil {
		defer a.catalog.Reset()
	}
	switch op {
	case "logout":
		if e := store.Delete(ctx); e != nil {
			return nil, e
		}
	case "status":
	case "login":
		if e := a.login(ctx); e != nil {
			return nil, e
		}
	default:
		return nil, errors.New("usage: mercadona-mcp [login|logout|status]")
	}
	_, e := store.Load(ctx)
	if e != nil && !errors.Is(e, mercadona.ErrLoginRequired) {
		return nil, e
	}
	return map[string]bool{"session_stored": e == nil}, nil
}
func (a *app) cli() error {
	if len(os.Args) != 2 {
		return errors.New("expected one command")
	}
	out, e := a.auth(context.Background(), os.Args[1])
	if e != nil {
		return e
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
	return nil
}
