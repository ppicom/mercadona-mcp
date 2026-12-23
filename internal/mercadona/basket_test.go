package mercadona

import (
	"net/http"
	"testing"
)

func TestBasket(t *testing.T) {
	c := Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "POST" {
			return tape(t, "basket").RoundTrip(r)
		}
		return tape(t, "product").RoundTrip(r)
	})}
	s, e := c.Price(t.Context(), "vlc1", []Item{{"4241", "2"}})
	if e != nil || s.Total != "32.50" {
		t.Fatal(e, s.Total)
	}
}
func TestBulk(t *testing.T) {
	p := Product{Published: true, Limit: 3, Price: Price{Step: "0.25", Min: "0.25", Method: 1, Bulk: "3.33"}}
	if _, e := validate(p, amount("0.3")); e == nil {
		t.Fatal("invalid increment")
	}
	if n, e := validate(p, amount("0.50")); e != nil || n != 2 {
		t.Fatal(n, e)
	}
	s, e := (Cart{Lines: []Line{{Product: p, Quantity: "0.5"}}}).Summary()
	if e != nil || s.Total != "1.67" {
		t.Fatal(s, e)
	}
}
