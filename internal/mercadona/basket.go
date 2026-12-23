package mercadona

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

type Item struct {
	ID       string `json:"product_id"`
	Quantity string `json:"quantity" jsonschema:"Exact decimal string in sale units or kg"`
}
type Line struct {
	ID       int64       `json:"id,omitempty"`
	Version  *int        `json:"version,omitempty"`
	Quantity json.Number `json:"quantity"`
	Sources  []string    `json:"sources,omitempty"`
	Product  Product     `json:"product"`
}
type Cart struct {
	ID      string `json:"id"`
	Version *int   `json:"version,omitempty"`
	Open    *int64 `json:"open_order_id,omitempty"`
	Lines   []Line `json:"lines"`
}
type writeLine struct {
	ID       int64       `json:"id,omitempty"`
	Version  *int        `json:"version,omitempty"`
	Quantity json.Number `json:"quantity"`
	Sources  []string    `json:"sources"`
	Product  string      `json:"product_id"`
}

func (c Cart) payload() any {
	lines := make([]writeLine, 0, len(c.Lines))
	for _, l := range c.Lines {
		lines = append(lines, writeLine{l.ID, l.Version, l.Quantity, l.Sources, l.Product.ID})
	}
	return struct {
		ID      string      `json:"id"`
		Version *int        `json:"version,omitempty"`
		Lines   []writeLine `json:"lines"`
	}{c.ID, c.Version, lines}
}

var decimal = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})(\.[0-9]{1,6})?$`)

func amount(v string) *big.Rat {
	v = strings.TrimSpace(v)
	if !decimal.MatchString(v) {
		return nil
	}
	r, _ := new(big.Rat).SetString(v)
	return r
}
func quantity(q *big.Rat) json.Number {
	return json.Number(strings.TrimRight(strings.TrimRight(q.FloatString(6), "0"), "."))
}
func validate(p Product, q *big.Rat) (int, error) {
	minQ, step := amount(string(p.Price.Min)), amount(string(p.Price.Step))
	if !p.Published || q == nil || q.Sign() <= 0 || minQ == nil || step == nil || step.Sign() <= 0 || q.Cmp(minQ) < 0 || q.Cmp(big.NewRat(int64(p.Limit), 1)) > 0 {
		return 0, errors.New("unavailable or outside quantity limits")
	}
	n := new(big.Rat).Quo(q, step)
	if !n.IsInt() || n.Cmp(big.NewRat(10000, 1)) > 0 {
		return 0, errors.New("invalid quantity increment")
	}
	return int(n.Num().Int64()), nil
}

type Summary struct {
	Lines []Line `json:"lines"`
	Total string `json:"estimated_eur"`
}

func (c Cart) Summary() (Summary, error) {
	total := new(big.Rat)
	lines := append([]Line{}, c.Lines...)
	for i, l := range lines {
		p := l.Product.Price
		price := amount(p.Unit)
		if p.Method == 1 {
			price = amount(p.Bulk)
		}
		q := amount(l.Quantity.String())
		if price == nil || q == nil || p.Method < 0 || p.Method > 1 {
			return Summary{}, errors.New("unknown line price")
		}
		part, _ := new(big.Rat).SetString(price.Mul(price, q).FloatString(2))
		total.Add(total, part)
		lines[i].Sources = nil
		lines[i].Product.compact()
	}
	return Summary{lines, total.FloatString(2)}, nil
}
func (c *Client) Price(ctx context.Context, wh string, items []Item) (Summary, error) {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	cart := Cart{ID: fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])}
	if len(items) == 0 || len(items) > 100 {
		return Summary{}, errors.New("expected 1-100 products")
	}
	seen := map[string]bool{}
	for _, it := range items {
		if !identifier.MatchString(it.ID) || seen[it.ID] {
			return Summary{}, errors.New("invalid or duplicate ID")
		}
		seen[it.ID] = true
		var p Product
		if _, e := c.request(ctx, "GET", "products/"+it.ID+"/", wh, "", nil, &p, true); e != nil {
			return Summary{}, e
		}
		if p.ID != it.ID {
			return Summary{}, errors.New("product mismatch")
		}
		q := amount(it.Quantity)
		n, e := validate(p, q)
		if e != nil {
			return Summary{}, fmt.Errorf("%s: %w", it.ID, e)
		}
		cart.Lines = append(cart.Lines, Line{Product: p, Quantity: quantity(q), Sources: repeated("+SA", n)})
	}
	var result Cart
	_, e := c.request(ctx, "POST", "carts/", wh, "", cart.payload(), &result, true)
	if e != nil {
		return Summary{}, e
	}
	result.ID = cart.ID
	if !equalAmounts(cart, result) {
		return Summary{}, errors.New("basket contents changed, review quantities")
	}
	return result.Summary()
}
func repeated(s string, n int) []string {
	v := make([]string, n)
	for i := range v {
		v[i] = s
	}
	return v
}
