package mercadona

import (
	"errors"
	"math/big"
	"reflect"
)

type Edit struct {
	Mode    string `json:"mode" jsonschema:"add increases, ensure tops up to target, set assigns (0 removes), replace discards omitted products, clear empties"`
	Items   []Item `json:"items"`
	Partial *bool  `json:"allow_partial,omitempty"`
}
type Result struct {
	Cart    Summary           `json:"cart"`
	Skipped map[string]string `json:"skipped,omitempty"`
	Changed bool              `json:"changed"`
}

func (c Cart) index() map[string]Line {
	m := map[string]Line{}
	for _, l := range c.Lines {
		m[l.Product.ID] = l
	}
	return m
}
func (c Cart) valid() bool {
	if c.ID == "" || c.Lines == nil || len(c.index()) != len(c.Lines) {
		return false
	}
	for _, l := range c.Lines {
		if !identifier.MatchString(l.Product.ID) || amount(l.Quantity.String()) == nil {
			return false
		}
	}
	return true
}
func change(p Product, l Line, it Item, mode string) (Line, error) {
	q := amount(it.Quantity)
	if q == nil {
		return l, errors.New("invalid decimal quantity")
	}
	old := new(big.Rat)
	if l.Product.ID != "" {
		old = amount(l.Quantity.String())
	}
	if mode == "add" {
		if q.Sign() == 0 {
			return l, errors.New("expected positive quantity")
		}
		q.Add(q, old)
	}
	if mode == "ensure" && old.Cmp(q) >= 0 {
		return l, nil
	}
	if q.Sign() == 0 && mode == "set" {
		return Line{}, nil
	}
	if _, e := validate(p, q); e != nil {
		return l, e
	}
	diff := new(big.Rat).Sub(q, old)
	diff.Quo(diff, amount(string(p.Price.Step)))
	source := "+SA"
	if diff.Sign() < 0 {
		source = "-CA"
		diff.Abs(diff)
	}
	if !diff.IsInt() || diff.Cmp(big.NewRat(10000, 1)) > 0 {
		return l, errors.New("incompatible sale increment")
	}
	l.Sources = append(append([]string{}, l.Sources...), repeated(source, int(diff.Num().Int64()))...)
	l.Product = p
	l.Quantity = quantity(q)
	return l, nil
}
func (ed Edit) check() error {
	switch ed.Mode {
	case "clear":
		if len(ed.Items) == 0 {
			return nil
		}
		return errors.New("clear takes an empty items array")
	case "add", "ensure", "set", "replace":
	default:
		return errors.New("unknown cart operation")
	}
	if len(ed.Items) < 1 || len(ed.Items) > 100 {
		return errors.New("expected 1-100 items")
	}
	ids := map[string]bool{}
	for _, it := range ed.Items {
		if !identifier.MatchString(it.ID) || ids[it.ID] {
			return errors.New("invalid or duplicate ID")
		}
		ids[it.ID] = true
	}
	return nil
}
func (ed Edit) apply(cart Cart, products map[string]Product) (Cart, map[string]string, error) {
	if e := ed.check(); e != nil {
		return Cart{}, nil, e
	}
	if !cart.valid() || cart.Open != nil {
		return Cart{}, nil, errors.New("cannot update an invalid cart or an order draft")
	}
	partial := ed.Mode == "add"
	if ed.Partial != nil {
		partial = *ed.Partial && ed.Mode != "replace"
	}
	old := cart.index()
	next := cart
	next.Lines = []Line{}
	touched := map[string]bool{}
	skipped := map[string]string{}
	for _, it := range ed.Items {
		l, e := change(products[it.ID], old[it.ID], it, ed.Mode)
		if e != nil {
			if !partial {
				return Cart{}, nil, errors.New(it.ID + ": " + e.Error())
			}
			skipped[it.ID] = e.Error()
			continue
		}
		touched[it.ID] = true
		if l.Product.ID != "" {
			next.Lines = append(next.Lines, l)
		}
	}
	if len(skipped) == len(ed.Items) && len(skipped) > 0 {
		return cart, skipped, nil
	}
	if ed.Mode != "replace" && ed.Mode != "clear" {
		for _, l := range cart.Lines {
			if !touched[l.Product.ID] {
				next.Lines = append(next.Lines, l)
			}
		}
	}
	return next, skipped, nil
}
func (ed Edit) disjoint(before, after Cart) bool {
	if ed.Mode == "replace" || ed.Mode == "clear" || before.ID != after.ID || after.Open != nil {
		return false
	}
	a, b := before.index(), after.index()
	for _, it := range ed.Items {
		if !reflect.DeepEqual(a[it.ID], b[it.ID]) {
			return false
		}
	}
	return true
}
