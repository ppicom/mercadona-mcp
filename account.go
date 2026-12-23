package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

type orderID struct {
	ID int64 `json:"order_id"`
}

func (a *app) accountTools(s *mcp.Server) {
	c := a.client
	tool(s, "list_orders", "List previous orders and status by page.", func(ctx context.Context, in struct {
		Page int `json:"page,omitempty"`
	}) (any, error) {
		return c.Orders(ctx, in.Page)
	})
	tool(s, "get_order", "Check a placed order's status and delivery slot.", func(ctx context.Context, in orderID) (any, error) { return c.Order(ctx, in.ID) })
	tool(s, "download_receipt", "Save an order receipt PDF locally and return the path.", func(ctx context.Context, in orderID) (any, error) { return c.Receipt(ctx, in.ID, a.cfg.Receipts) })
	located(a, s, "repeat_order", "Copy an earlier order to the cart. Use add, ensure or replace according to the user's instructions.", func(ctx context.Context, wh string, in struct {
		ID   int64  `json:"order_id"`
		Mode string `json:"mode"`
	}) (any, error) {
		return c.Repeat(ctx, in.ID, wh, in.Mode)
	})
	located(a, s, "get_shopping_lists", "List saved shopping lists or read one by ID.", func(ctx context.Context, wh string, in struct {
		ID string `json:"list_id,omitempty"`
	}) (any, error) {
		return c.Lists(ctx, in.ID, wh)
	})
	located(a, s, "edit_shopping_list", "Manage a native shopping list. Delete only on explicit request.", func(ctx context.Context, wh string, in mercadona.ListEdit) (any, error) {
		return c.EditList(ctx, wh, in)
	})
	located(a, s, "get_my_regulars", "Read frequently purchased products for this account.", func(ctx context.Context, wh string, _ empty) (any, error) { return c.Regulars(ctx, wh) })
	located(a, s, "remove_regular", "Remove an item from regular purchases only on explicit request.", func(ctx context.Context, wh string, in struct {
		ID string `json:"product_id"`
	}) (any, error) {
		return c.RemoveRegular(ctx, wh, in.ID)
	})
}
