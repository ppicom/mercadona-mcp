package mercadona

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

type Checkout struct {
	ID        int64    `json:"id"`
	Delivery  Delivery `json:"delivery"`
	Basket    Summary  `json:"basket"`
	Fee       string   `json:"delivery_eur"`
	Total     string   `json:"total_eur"`
	Submitted bool     `json:"submitted"`
}

func (c *Client) review(ctx context.Context, wh string, cart Cart) (Summary, error) {
	if !cart.valid() || cart.Open != nil || len(cart.Lines) == 0 {
		return Summary{}, errors.New("expected a nonempty shopping cart")
	}
	water := new(big.Rat)
	for i, l := range cart.Lines {
		var p Product
		h, e := c.request(ctx, "GET", "products/"+l.Product.ID+"/", wh, "", nil, &p, true)
		if e != nil {
			return Summary{}, e
		}
		if actual := h.Get("X-Customer-Wh"); actual != "" && actual != wh {
			return Summary{}, errors.New("product warehouse changed")
		}
		q := amount(l.Quantity.String())
		if _, e := validate(p, q); e != nil || p.ID != l.Product.ID {
			return Summary{}, fmt.Errorf("review unavailable item %s or its quantity", l.Product.ID)
		}
		if p.Badges.Water {
			size := amount(p.Price.Size.String())
			if size == nil {
				return Summary{}, errors.New("unknown water size")
			}
			switch strings.ToLower(p.Price.SizeFormat) {
			case "ml":
				size.Quo(size, big.NewRat(1000, 1))
			case "cl":
				size.Quo(size, big.NewRat(100, 1))
			case "l":
			default:
				return Summary{}, errors.New("unknown water unit")
			}
			water.Add(water, size.Mul(size, q))
		}
		cart.Lines[i].Product = p
	}
	if water.Cmp(big.NewRat(100, 1)) > 0 {
		return Summary{}, errors.New("water exceeds 100 L")
	}
	summary, e := cart.Summary()
	if e != nil {
		return Summary{}, e
	}
	total := amount(summary.Total)
	if total == nil || total.Cmp(big.NewRat(50, 1)) < 0 {
		return Summary{}, errors.New("basket must reach the €50 minimum")
	}
	return summary, nil
}

type checkoutResponse struct {
	OrderID json.RawMessage `json:"order_id"`
	ID      int64           `json:"id"`
	Cart    Cart            `json:"cart"`
	Address struct{ ID int }
	Slot    struct{ ID string }
	Payment struct{ ID int } `json:"payment_method"`
	Summary struct {
		Total string `json:"total"`
		Fee   string `json:"delivery_fee"`
	}
}

func (c *Client) Prepare(ctx context.Context, wh string, in Selection) (Checkout, error) {
	c.writes.Lock()
	defer c.writes.Unlock()
	var result Checkout
	d, e := c.delivery(ctx, wh, in)
	if e != nil {
		return result, e
	}
	cart, e := c.Cart(ctx, wh)
	if e != nil {
		return result, e
	}
	basket, e := c.review(ctx, wh, cart)
	if e != nil {
		return result, e
	}
	var created checkoutResponse
	if e = c.account(ctx, "POST", "checkouts/", wh, map[string]any{"cart": cart.payload()}, &created); e != nil {
		return result, e
	}
	if !created.pending() || created.ID <= 0 || !equalAmounts(cart, created.Cart) {
		return result, errors.New("checkout contents changed, review on Mercadona")
	}
	result.ID = created.ID
	path := fmt.Sprintf("checkouts/%d/", created.ID)
	delivery := map[string]any{"address": map[string]int{"id": in.Address}, "slot": map[string]string{"id": in.Slot}}
	if e = c.account(ctx, "PUT", path+"delivery-info/", wh, delivery, nil); e != nil {
		return result, fmt.Errorf("checkout %d delivery: %w", created.ID, e)
	}
	payment := map[string]any{"payment_method": map[string]int{"id": in.Card}}
	if e = c.account(ctx, "PUT", path+"payment-method/", wh, payment, nil); e != nil {
		return result, fmt.Errorf("checkout %d payment: %w", created.ID, e)
	}
	var final checkoutResponse
	if e = c.account(ctx, "GET", path, wh, nil, &final); e != nil {
		return result, e
	}
	if !final.pending() || !d.Slot.usable(time.Now()) || final.ID != created.ID || final.Address.ID != in.Address || final.Slot.ID != in.Slot || final.Payment.ID != in.Card || !equalAmounts(cart, final.Cart) {
		return result, errors.New("checkout changed, review directly in Mercadona")
	}
	total, fee := amount(final.Summary.Total), amount(final.Summary.Fee)
	quoted := amount(d.Slot.Price)
	if total == nil || fee == nil || quoted == nil || fee.Cmp(quoted) != 0 || total.Cmp(new(big.Rat).Add(amount(basket.Total), fee)) != 0 {
		return result, errors.New("unknown or changed totals, review directly in Mercadona")
	}
	result.Basket = basket
	result.Delivery = d
	result.Fee = final.Summary.Fee
	result.Total = final.Summary.Total
	return result, nil
}

func (v checkoutResponse) pending() bool {
	return len(v.OrderID) == 0 || string(v.OrderID) == "null"
}
