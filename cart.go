package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

func located[I any](a *app, s *mcp.Server, name, desc string, fn func(context.Context, string, I) (any, error)) {
	tool(s, name, desc, func(ctx context.Context, in I) (any, error) {
		wh, e := a.catalog.Warehouse(ctx)
		if e != nil {
			return nil, e
		}
		return fn(ctx, wh, in)
	})
}
func (a *app) cartTools(s *mcp.Server) {
	located(a, s, "price_basket", "Estimate an anonymous basket without modifying your cart. Use decimal strings for quantities.", func(ctx context.Context, wh string, in struct {
		Items []mercadona.Item `json:"items"`
	}) (any, error) {
		return a.client.Price(ctx, wh, in.Items)
	})
	located(a, s, "get_cart", "Read the current cart and estimated total.", func(ctx context.Context, wh string, _ empty) (any, error) {
		cart, e := a.client.Cart(ctx, wh)
		if e != nil {
			return nil, e
		}
		return cart.Summary()
	})
	located(a, s, "update_cart", "Apply a batch with the user's chosen mode. Use replace and clear only on explicit request. Partial success defaults to true for add only.", func(ctx context.Context, wh string, ed mercadona.Edit) (any, error) {
		return a.client.Update(ctx, wh, ed)
	})
}
