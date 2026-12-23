package mercadona

import "testing"

func TestCartEdit(t *testing.T) {
	p := Product{ID: "a", Limit: 5, Published: true, Price: Price{Step: "1", Min: "1"}}
	c := Cart{ID: "c", Lines: []Line{{ID: 7, Product: p, Quantity: "2"}, {Product: Product{ID: "b"}, Quantity: "1"}}}
	ed := Edit{Mode: "add", Items: []Item{{"a", "1"}, {"missing", "1"}}}
	result, skipped, e := ed.apply(c, map[string]Product{"a": p})
	if e != nil || len(skipped) != 1 || len(result.Lines) != 2 || result.Lines[0].Quantity != "3" || result.Lines[0].ID != 7 {
		t.Fatal(result, skipped, e)
	}
	ed.Items = ed.Items[:1]
	if ed.disjoint(c, result) {
		t.Fatal("overlap")
	}
	result.Lines[0] = c.Lines[0]
	result.Lines[1].Quantity = "3"
	if !ed.disjoint(c, result) {
		t.Fatal("disjoint")
	}
	ed.Mode = "ensure"
	result, _, e = ed.apply(c, nil)
	if e != nil || result.Lines[0].Quantity != "2" {
		t.Fatal(e)
	}
	ed.Mode = "replace"
	if _, _, e = ed.apply(c, nil); e == nil {
		t.Fatal("invalid replacement")
	}
}

func TestPartialReplacementRejected(t *testing.T) {
	partial := true
	edit := Edit{Mode: "replace", Partial: &partial, Items: []Item{{"a", "1"}, {"b", "1"}}}
	p := Product{ID: "a", Limit: 5, Published: true, Price: Price{Step: "1", Min: "1"}}
	if _, _, err := edit.apply(Cart{ID: "cart", Lines: []Line{}}, map[string]Product{"a": p}); err == nil {
		t.Fatal("incomplete replacement")
	}
}
