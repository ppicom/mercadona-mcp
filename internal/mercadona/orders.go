package mercadona

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Order struct {
	ID        json.Number     `json:"id"`
	Status    json.RawMessage `json:"status"`
	Display   json.RawMessage `json:"status_ui,omitempty"`
	Slot      *DeliverySlot   `json:"slot,omitempty"`
	Warehouse string          `json:"warehouse_code,omitempty"`
}
type DeliverySlot struct {
	ID        string `json:"id"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Price     string `json:"price"`
	Available bool   `json:"available"`
	Open      bool   `json:"open"`
	Cutoff    string `json:"cutoff_time"`
	Zone      string `json:"timezone"`
}

func (c *Client) Orders(ctx context.Context, page int) (any, error) {
	if page < 0 {
		return nil, errors.New("invalid page")
	}
	var v struct {
		Results []Order         `json:"results"`
		Next    json.RawMessage `json:"next_page"`
	}
	e := c.account(ctx, "GET", fmt.Sprintf("orders/?page=%d", max(1, page)), "", nil, &v)
	return v, e
}
func (c *Client) Order(ctx context.Context, id int64) (Order, error) {
	var o Order
	if id <= 0 {
		return o, errors.New("invalid order ID")
	}
	e := c.account(ctx, "GET", fmt.Sprintf("orders/%d/", id), "", nil, &o)
	if e == nil && o.ID.String() != fmt.Sprint(id) {
		return Order{}, errors.New("unexpected order response")
	}
	return o, e
}
func (c *Client) Repeat(ctx context.Context, id int64, wh string, mode string) (Result, error) {
	if id <= 0 || (mode != "add" && mode != "ensure" && mode != "replace") {
		return Result{}, errors.New("expected an order ID and add, ensure or replace")
	}
	items, err := c.repeatLines(ctx, id, wh)
	if err != nil {
		return Result{}, err
	}
	return c.Update(ctx, wh, Edit{Mode: mode, Items: items})
}

func (c *Client) repeatLines(ctx context.Context, id int64, wh string) ([]Item, error) {
	var order struct {
		Lines []Line `json:"results"`
	}
	if e := c.account(ctx, "GET", fmt.Sprintf("orders/%d/repeat/", id), wh, nil, &order); e != nil {
		return nil, e
	}
	if len(order.Lines) == 0 {
		return nil, errors.New("no repeatable lines returned")
	}
	return repeatItems(order.Lines)
}

func repeatItems(lines []Line) ([]Item, error) {
	positions := map[string]int{}
	items := make([]Item, 0, len(lines))
	for _, line := range lines {
		id := line.Product.ID
		q := amount(line.Quantity.String())
		if !productID.MatchString(id) || q == nil || q.Sign() <= 0 {
			return nil, errors.New("invalid repeat line")
		}
		if i, ok := positions[id]; ok {
			q.Add(q, amount(items[i].Quantity))
			if amount(quantity(q).String()) == nil {
				return nil, errors.New("repeat quantity too large")
			}
			items[i].Quantity = quantity(q).String()
			continue
		}
		positions[id] = len(items)
		items = append(items, Item{ID: id, Quantity: quantity(q).String()})
	}
	return items, nil
}
func (c *Client) Receipt(ctx context.Context, id int64, dir string) (string, error) {
	if id <= 0 {
		return "", errors.New("invalid order ID")
	}
	var pdf []byte
	if e := c.account(ctx, "GET", fmt.Sprintf("orders/%d/receipt/", id), "", nil, &pdf); e != nil {
		return "", e
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		return "", errors.New("expected PDF receipt")
	}
	dir, e := filepath.Abs(dir)
	if e != nil {
		return "", e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, fmt.Sprintf("receipt-%d-*.pdf", id))
	if e != nil {
		return "", e
	}
	_, writeErr := f.Write(pdf)
	if e = errors.Join(writeErr, f.Close()); e != nil {
		_ = os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}
