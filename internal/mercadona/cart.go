package mercadona

import (
	"context"
	"errors"
)

func (c *Client) Cart(ctx context.Context, wh string) (Cart, error) {
	var cart Cart
	if e := c.account(ctx, "GET", "cart/", wh, nil, &cart); e != nil {
		return Cart{}, e
	}
	if !cart.valid() {
		return Cart{}, errors.New("unexpected cart response")
	}
	return cart, nil
}
func equalAmounts(a, b Cart) bool {
	if a.ID != b.ID || len(a.Lines) != len(b.Lines) || !b.valid() {
		return false
	}
	index := b.index()
	for _, l := range a.Lines {
		other, ok := index[l.Product.ID]
		if !ok || amount(l.Quantity.String()).Cmp(amount(other.Quantity.String())) != 0 {
			return false
		}
	}
	return true
}
func (c *Client) Update(ctx context.Context, wh string, ed Edit) (Result, error) {
	if e := ed.check(); e != nil {
		return Result{}, e
	}
	c.writes.Lock()
	defer c.writes.Unlock()
	before, e := c.Cart(ctx, wh)
	if e != nil {
		return Result{}, e
	}
	products := map[string]Product{}
	for _, it := range ed.Items {
		if ed.Mode == "set" && amount(it.Quantity) != nil && amount(it.Quantity).Sign() == 0 {
			continue
		}
		var p Product
		h, e := c.request(ctx, "GET", "products/"+it.ID+"/", wh, "", nil, &p, true)
		if status(e) == 404 {
			continue
		}
		if e != nil {
			return Result{}, e
		}
		if actual := h.Get("X-Customer-Wh"); actual != "" && actual != wh {
			return Result{}, errors.New("warehouse changed")
		}
		if p.ID != it.ID {
			return Result{}, errors.New("unexpected product")
		}
		products[it.ID] = p
	}
	for attempt := 0; attempt < 2; attempt++ {
		next, skipped, e := ed.apply(before, products)
		if e != nil {
			return Result{}, e
		}
		if equalAmounts(next, before) {
			s, e := before.Summary()
			return Result{s, skipped, false}, e
		}
		if before.Version == nil && len(before.Lines) > 0 {
			return Result{}, errors.New("cannot protect an unversioned cart")
		}
		var saved Cart
		e = c.account(ctx, "PUT", "cart/", wh, next.payload(), &saved)
		if e == nil && equalAmounts(next, saved) {
			s, e := saved.Summary()
			return Result{s, skipped, true}, e
		}
		current, readErr := c.Cart(ctx, wh)
		if readErr != nil {
			return Result{}, errors.New("cart update uncertain, check cart before retrying")
		}
		if equalAmounts(next, current) {
			s, e := current.Summary()
			return Result{s, skipped, true}, e
		}
		if status(e) == 409 && ed.disjoint(before, current) {
			before = current
			continue
		}
		if e != nil {
			return Result{}, e
		}
		return Result{}, errors.New("cart changed, check cart before making more changes")
	}
	return Result{}, errors.New("cart conflict, review latest quantities")
}
