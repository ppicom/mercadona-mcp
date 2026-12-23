package mercadona

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestUncertainWrite(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		writes := 0
		v := 2
		cart := Cart{ID: "c", Version: &v, Lines: []Line{{Product: Product{ID: "a", Price: Price{Unit: "1"}}, Quantity: "2"}}}
		c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.Method == "PUT" {
				writes++
				if conflict {
					cart.Lines[0].Quantity = "3"
					return response(409, ""), nil
				}
				cart.Lines = []Line{}
				return nil, errors.New("lost response")
			}
			b, _ := json.Marshal(cart)
			return response(200, string(b)), nil
		})}
		_, e := c.Update(t.Context(), "vlc1", Edit{Mode: "clear"})
		if writes != 1 || (e != nil) != conflict {
			t.Fatal(writes, e)
		}
	}
}

func TestRepeatMergesOnlyDisjointEdits(t *testing.T) {
	for _, overlap := range []bool{false, true} {
		writes, reads := 0, 0
		item := Product{ID: "a", Published: true, Limit: 9, Price: Price{Unit: "2", Min: "1", Step: "1"}}
		version := 1
		cart := Cart{ID: "cart", Version: &version, Lines: []Line{
			{ID: 11, Quantity: "1", Product: item},
			{ID: 12, Quantity: "1", Product: Product{ID: "b", Price: Price{Unit: "1"}}},
		}}
		c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
			var value any
			switch r.Method + " " + r.URL.Path {
			case "GET /api/customers/account/orders/24/repeat/":
				value = map[string]any{"results": cart.Lines[:1]}
			case "GET /api/products/a/":
				value = item
			case "GET /api/customers/account/cart/":
				reads++
				value = cart
			case "PUT /api/customers/account/cart/":
				writes++
				var body struct {
					Version int
					Lines   []writeLine
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Version != version || len(body.Lines) != 2 {
					t.Fatal("stale cart")
				}
				if writes == 1 {
					version++
					i := 1
					if overlap {
						i = 0
					}
					cart.Lines[i].Quantity = "3"
					return response(409, ""), nil
				}
				if body.Lines[0].Quantity != "2" || body.Lines[1].Quantity != "3" || body.Lines[1].ID != 12 {
					t.Fatal("lost phone edit")
				}
				cart.Lines[0].Quantity = "2"
				value = cart
			default:
				t.Fatal("unexpected request")
			}
			data, _ := json.Marshal(value)
			return response(200, string(data)), nil
		})}
		result, err := c.Repeat(t.Context(), 24, "vlc1", "add")
		if reads != 2 || (overlap && (writes != 1 || err == nil)) || (!overlap && (writes != 2 || err != nil || result.Cart.Total != "7.00")) {
			t.Fatal(reads, writes, result, err)
		}
	}
}
