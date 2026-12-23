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
