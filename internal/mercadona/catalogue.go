package mercadona

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var productID = regexp.MustCompile(`^([A-Za-z0-9_-]{1,100}|[0-9]{1,12}[.][0-9]{1,6})$`)

type Product struct {
	Badges struct {
		Water bool `json:"is_water"`
	} `json:"badges"`
	ID           string          `json:"id"`
	Name         string          `json:"display_name"`
	Brand        string          `json:"brand,omitempty"`
	Packaging    string          `json:"packaging,omitempty"`
	Published    bool            `json:"published"`
	Limit        int             `json:"limit"`
	Price        Price           `json:"price_instructions"`
	From         string          `json:"unavailable_from,omitempty"`
	Days         []int           `json:"unavailable_weekdays,omitempty"`
	Restrictions json.RawMessage `json:"availability_restrictions,omitempty"`
	URL          string          `json:"share_url,omitempty"`
	Nutrition    json.RawMessage `json:"nutrition_information,omitempty"`
	Details      json.RawMessage `json:"details,omitempty"`
}
type Price struct {
	Unit       string      `json:"unit_price"`
	Bulk       string      `json:"bulk_price"`
	Reference  string      `json:"reference_price"`
	Format     string      `json:"reference_format"`
	Size       json.Number `json:"unit_size"`
	SizeFormat string      `json:"size_format"`
	Min        json.Number `json:"min_bunch_amount"`
	Step       json.Number `json:"increment_bunch_amount"`
	Method     int         `json:"selling_method"`
	Approx     bool        `json:"approx_size,omitempty"`
}
type Category struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Children []Category `json:"categories,omitempty"`
	Products []Product  `json:"products,omitempty"`
}

func (p *Product) compact() { p.Nutrition = nil; p.Details = nil; p.URL = "" }
func (c *Catalog) CategoriesAt(ctx context.Context, id int) (any, error) {
	if id == 0 {
		var v struct{ Results []Category }
		e := c.fetch(ctx, "categories/", nil, &v, c.Categories)
		return v.Results, e
	}
	if id < 0 {
		return nil, errors.New("invalid category")
	}
	var v Category
	e := c.fetch(ctx, "categories/"+strconv.Itoa(id)+"/", nil, &v, c.Categories)
	return v, e
}

type Batch struct {
	Queries []string `json:"queries" jsonschema:"One to forty Spanish terms or product IDs in input order"`
	Limit   int      `json:"limit_per_query,omitempty"`
	Verbose bool     `json:"verbose,omitempty"`
}
type Match struct {
	Query    string    `json:"query"`
	Products []Product `json:"products,omitempty"`
	Error    string    `json:"error,omitempty"`
}

func (c *Catalog) Lookup(ctx context.Context, kind string, b Batch) ([]Match, error) {
	if len(b.Queries) < 1 || len(b.Queries) > 40 || b.Limit < 0 || b.Limit > 50 {
		return nil, errors.New("provide 1-40 queries, limit 1-50")
	}
	if b.Limit == 0 {
		b.Limit = 5
	}
	v := make([]Match, len(b.Queries))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, q := range b.Queries {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			v[i].Query = q
			p, e := c.lookup(ctx, kind, q, b.Limit)
			if e != nil {
				v[i].Error = e.Error()
				return
			}
			if !b.Verbose {
				for j := range p {
					p[j].compact()
				}
			}
			v[i].Products = p
		})
	}
	wg.Wait()
	return v, ctx.Err()
}
func (c *Catalog) lookup(ctx context.Context, kind, q string, n int) ([]Product, error) {
	if strings.TrimSpace(q) == "" || len(q) > 200 {
		return nil, errors.New("invalid query")
	}
	if kind == "search_products" {
		var v struct{ Hits []Product }
		e := c.fetch(ctx, "search", map[string]any{"query": q, "hitsPerPage": n, "analytics": false}, &v, c.Searches)
		return v.Hits, e
	}
	if !productID.MatchString(q) {
		return nil, errors.New("invalid product ID")
	}
	path := "products/" + q + "/"
	if kind == "find_alternatives" {
		var v struct{ Results []Product }
		e := c.fetch(ctx, path+"similars/", nil, &v, c.Products)
		return v.Results[:min(n, len(v.Results))], e
	}
	var p Product
	e := c.fetch(ctx, path, nil, &p, c.Products)
	if e == nil && p.ID != q {
		return nil, errors.New("unexpected product ID")
	}
	return []Product{p}, e
}
