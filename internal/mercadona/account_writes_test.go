package mercadona

import (
	"testing"
)

func TestRecordedLists(t *testing.T) {
	c, a := accountClient(t, "lists")
	ctx := t.Context()
	a.locate(c)
	name := recordListName
	if *captureAccount == "" {
		name = "Test"
	}
	read := func() []ShoppingList {
		x, e := c.Lists(ctx, "", a.wh)
		if e != nil {
			t.Fatal("cannot read lists", e)
		}
		return x.([]ShoppingList)
	}
	for _, v := range read() {
		if v.Name == name {
			t.Fatal("test list already exists")
		}
	}
	created, err := c.EditList(ctx, a.wh, ListEdit{Action: "create", Name: name})
	if err != nil {
		t.Fatal("create list", err)
	}
	a.list = created.(ShoppingList).ID
	if !identifier.MatchString(a.list) {
		t.Fatal("invalid created list ID")
	}
	detail := func() ShoppingList {
		x, e := c.Lists(ctx, a.list, a.wh)
		if e != nil {
			t.Fatal("cannot read temporary list", e)
		}
		l := x.(ShoppingList)
		if l.ID != a.list || l.Name != name || len(l.Products) > 1 || len(l.Products) == 1 && l.Products[0].ID != "4241" {
			t.Fatal("temporary list changed externally")
		}
		return l
	}
	defer func() {
		detail()
		if _, e := c.EditList(ctx, a.wh, ListEdit{Action: "delete", List: a.list}); e != nil {
			t.Fatal("temporary list cleanup", e)
		}
		for _, v := range read() {
			if v.ID == a.list {
				t.Fatal("temporary list remains")
			}
		}
		t.Log("verified temporary list removal")
	}()
	found := false
	for _, v := range read() {
		if v.ID == a.list && v.Name == name {
			found = true
		}
	}
	if !found {
		t.Fatal("missing temporary list")
	}
	for _, edit := range []ListEdit{{Action: "add", Quantity: "1"}, {Action: "set", Quantity: "2"}, {Action: "remove"}} {
		edit.List = a.list
		edit.Product = "4241"
		if _, e := c.EditList(ctx, a.wh, edit); e != nil {
			t.Fatal("edit list", edit.Action, e)
		}
		if (len(detail().Products) == 0) != (edit.Action == "remove") {
			t.Fatal("unexpected list contents")
		}
	}
}

func TestRecordedCheckout(t *testing.T) {
	c, a := accountClient(t, "checkout")
	ctx := t.Context()
	a.locate(c)
	selection := a.selection(c)
	read := func() Cart {
		cart, err := c.Cart(ctx, a.wh)
		if err != nil || cart.Open != nil || cart.Version == nil {
			t.Fatal("expected a versioned shopping cart", err)
		}
		return cart
	}
	before := read()
	if len(before.Lines) != 0 {
		t.Fatal("recording requires an empty cart")
	}
	a.cart = before.ID
	a.version = *before.Version
	edit := func(quantity string) (Result, error) {
		return c.Update(ctx, a.wh, Edit{Mode: "set", Items: []Item{{ID: "4241", Quantity: quantity}}})
	}
	result, err := edit("4")
	if err != nil || !result.Changed {
		t.Fatal("failed to populate test cart", err)
	}
	saved := read()
	if saved.ID != a.cart || len(saved.Lines) != 1 || saved.Lines[0].Product.ID != "4241" || amount(saved.Lines[0].Quantity.String()).Cmp(amount("4")) != 0 {
		t.Fatal("cart changed externally")
	}
	a.version = *saved.Version
	defer func() {
		current := read()
		if !equalAmounts(saved, current) || *current.Version != a.version {
			t.Fatal("concurrent change, check test item before cleanup")
		}
		if _, err := edit("0"); err != nil {
			t.Fatal("test cart cleanup failed", err)
		}
		if !equalAmounts(before, read()) {
			t.Fatal("cart not restored")
		}
		t.Log("verified original empty cart")
		slots, err := c.Slots(ctx, a.address, 0)
		if err != nil {
			t.Fatal("slot check failed", err)
		}
		for _, s := range slots {
			if s.ID == a.slot && s.Available && s.Open {
				t.Log("selected slot still available")
				return
			}
		}
		t.Error("could not verify slot availability")
	}()
	review, err := c.Prepare(ctx, a.wh, selection)
	if err != nil || review.Submitted || review.ID <= 0 || review.Basket.Total != result.Cart.Total || review.Delivery.Slot.ID != a.slot || review.Fee != review.Delivery.Slot.Price {
		t.Fatal("checkout review failed")
	}
}
