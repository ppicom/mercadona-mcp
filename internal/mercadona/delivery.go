package mercadona

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

type Card struct {
	ID      int    `json:"id"`
	Ending  string `json:"ending"`
	Default bool   `json:"default_card"`
	Status  string `json:"expiration_status"`
}

var lastFour = regexp.MustCompile(`[0-9]{4}$`)

func (c *Client) Cards(ctx context.Context) ([]Card, error) {
	var v struct {
		Results []struct {
			Card
			Number string `json:"credit_card_number"`
		}
	}
	if e := c.account(ctx, "GET", "payment-cards/", "", nil, &v); e != nil {
		return nil, e
	}
	cards := []Card{}
	for _, r := range v.Results {
		r.Card.Ending = lastFour.FindString(r.Number)
		cards = append(cards, r.Card)
	}
	return cards, nil
}
func (c *Client) Slots(ctx context.Context, address, size int) ([]DeliverySlot, error) {
	if address <= 0 || size < 0 {
		return nil, errors.New("invalid address or size")
	}
	path := fmt.Sprintf("addresses/%d/slots/", address)
	if size > 0 {
		path += fmt.Sprintf("?size=%d", size)
	}
	var v struct{ Results []DeliverySlot }
	if e := c.account(ctx, "GET", path, "", nil, &v); e != nil {
		return nil, e
	}
	return v.Results, nil
}

type Selection struct {
	Address int    `json:"address_id"`
	Slot    string `json:"slot_id"`
	Card    int    `json:"card_id"`
	Size    int    `json:"size,omitempty"`
}
type Delivery struct {
	Address Address      `json:"address"`
	Slot    DeliverySlot `json:"slot"`
	Card    Card         `json:"card"`
}

func (s DeliverySlot) usable(now time.Time) bool {
	if !s.Available || !s.Open {
		return false
	}
	start, e := time.Parse(time.RFC3339, s.Start)
	if e != nil || !start.After(now) {
		return false
	}
	if s.Cutoff == "" {
		return true
	}
	cutoff, e := time.Parse(time.RFC3339, s.Cutoff)
	return e == nil && cutoff.After(now)
}
func (c *Client) delivery(ctx context.Context, wh string, in Selection) (Delivery, error) {
	var d Delivery
	if in.Address <= 0 || in.Card <= 0 || in.Slot == "" {
		return d, errors.New("select an address, slot and saved card")
	}
	addresses, e := c.Addresses(ctx)
	if e != nil {
		return d, e
	}
	for _, a := range addresses {
		if a.ID == in.Address {
			d.Address = a
		}
	}
	if !postal.MatchString(d.Address.Postal) {
		return d, errors.New("unknown delivery address")
	}
	loc := Catalog{Client: c}
	resolved, e := loc.Set(ctx, d.Address.Postal)
	if e != nil {
		return d, e
	}
	if resolved != wh {
		return d, errors.New("address uses a different warehouse, set its postal code and review the cart")
	}
	cards, e := c.Cards(ctx)
	if e != nil {
		return d, e
	}
	for _, card := range cards {
		if card.ID == in.Card && card.Status == "valid" {
			d.Card = card
		}
	}
	if d.Card.ID == 0 {
		return d, errors.New("choose a valid saved card in Mercadona")
	}
	slots, e := c.Slots(ctx, in.Address, in.Size)
	if e != nil {
		return d, e
	}
	for _, slot := range slots {
		if slot.ID == in.Slot && slot.usable(time.Now()) {
			d.Slot = slot
			return d, nil
		}
	}
	return d, errors.New("delivery slot unavailable, refresh slots")
}
