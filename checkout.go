package main

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

func (a *app) checkoutTools(s *mcp.Server) {
	c := a.client
	tool(s, "list_addresses", "List saved delivery locations by ID, town and postal code.", func(ctx context.Context, _ empty) (any, error) { return c.Addresses(ctx) })
	tool(s, "list_delivery_slots", "Check delivery windows and fees for a saved address. Use the cart size if known.", func(ctx context.Context, in struct {
		Address int `json:"address_id"`
		Size    int `json:"size,omitempty"`
	}) (any, error) {
		return c.Slots(ctx, in.Address, in.Size)
	})
	tool(s, "list_payment_methods", "List saved card IDs and last four digits. Add cards only in Mercadona.", func(ctx context.Context, _ empty) (any, error) { return c.Cards(ctx) })
	located(a, s, "prepare_checkout", "Prepare the current cart for review only on explicit request. May reserve a slot. Never submits an order. Review any changes in Mercadona before retrying.", func(ctx context.Context, wh string, in mercadona.Selection) (any, error) {
		checkout, err := c.Prepare(ctx, wh, in)
		if err != nil {
			return nil, err
		}
		return reviewSpending(checkout, a.cfg), nil
	})
}
