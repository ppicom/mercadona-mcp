package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"time"
)

func duration(s string) time.Duration { d, _ := time.ParseDuration(s); return d }
func (a *app) catalogue(s *mcp.Server) {
	c := &mercadona.Catalog{Client: a.client, Postal: a.cfg.Postal, Categories: duration(a.cfg.Categories), Products: duration(a.cfg.Products), Searches: duration(a.cfg.Searches)}
	a.catalog = c
	tool(s, "set_postal_code", "Select a warehouse for this session without changing saved addresses", func(ctx context.Context, in struct {
		Postal string `json:"postal_code"`
	}) (any, error) {
		return c.Set(ctx, in.Postal)
	})
	tool(s, "list_categories", "List Spanish category IDs", func(ctx context.Context, _ empty) (any, error) { return c.CategoriesAt(ctx, 0) })
	tool(s, "get_category", "Browse a subcategory and its products", func(ctx context.Context, in struct {
		ID int `json:"category_id"`
	}) (any, error) {
		return c.CategoriesAt(ctx, in.ID)
	})
	for name, d := range map[string]string{"search_products": "Search Spanish terms. Prefer saved choices, past purchases, then comparable unit prices.", "get_product": "Look up product IDs. Use verbose for ingredients, allergens and links.", "find_alternatives": "Find similar items by product ID. Follow the user's substitution instructions."} {
		tool(s, name, d, func(ctx context.Context, b mercadona.Batch) (any, error) { return c.Lookup(ctx, name, b) })
	}
}
