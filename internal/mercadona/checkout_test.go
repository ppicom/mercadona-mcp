package mercadona

import (
	"net/http"
	"strings"
	"testing"
)

func TestReviewMinimum(t *testing.T) {
	c := Client{Transport: tape(t, "product")}
	cart := Cart{ID: "test", Lines: []Line{{Product: Product{ID: "4241"}, Quantity: "2"}}}
	if _, e := c.review(t.Context(), "vlc1", cart); e == nil || !strings.Contains(e.Error(), "minimum") {
		t.Fatal(e)
	}
	cart.Lines[0].Quantity = "4"
	if v, e := c.review(t.Context(), "vlc1", cart); e != nil || v.Total != "65.00" {
		t.Fatal(e)
	}
}
func TestNoWriteWhenAddressMissing(t *testing.T) {
	c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/addresses/") {
			t.Fatal("unexpected checkout request")
		}
		return response(200, `{"results":[]}`), nil
	})}
	if _, e := c.Prepare(t.Context(), "vlc1", Selection{Address: 1, Slot: "s", Card: 1}); e == nil {
		t.Fatal("unknown address")
	}
}

func TestPreparationStopsAfterReview(t *testing.T) {
	for _, scenario := range []string{"review", "price changed", "different slot", "missing total", "changed cart", "existing order"} {
		t.Run(scenario, func(t *testing.T) {
			cart := `{"id":"cart","version":1,"lines":[{"quantity":4,"product":{"id":"4241"}}]}`
			final := `{"id":7,"cart":` + cart + `,"address":{"id":1},"payment_method":{"id":2},"slot":{"id":"s"},"summary":{"total":"72.21","delivery_fee":"7.21"}}`
			switch scenario {
			case "price changed":
				final = strings.Replace(final, "72.21", "72.22", 1)
			case "different slot":
				final = strings.Replace(final, `"s"`, `"other"`, 1)
			case "missing total":
				final = strings.Replace(final, "72.21", "", 1)
			case "changed cart":
				final = strings.Replace(final, `"quantity":4`, `"quantity":3`, 1)
			case "existing order":
				final = strings.Replace(final, `"id":7`, `"id":7,"order_id":1`, 1)
			}
			steps := []struct{ method, path, body string }{
				{"GET", "customers/account/addresses/", `{"results":[{"id":1,"postal_code":"46001"}]}`},
				{"PUT", "postal-codes/actions/change-pc/", "{}"},
				{"GET", "customers/account/payment-cards/", `{"results":[{"id":2,"expiration_status":"valid","credit_card_number":"****1234"}]}`},
				{"GET", "customers/account/addresses/1/slots/", `{"results":[{"id":"s","available":true,"open":true,"start":"2099-01-01T10:00:00Z","price":"7.21"}]}`},
				{"GET", "customers/account/cart/", cart},
				{"GET", "products/4241/", `{"id":"4241","published":true,"limit":10,"price_instructions":{"unit_price":"16.25","min_bunch_amount":1,"increment_bunch_amount":1}}`},
				{"POST", "customers/account/checkouts/", `{"id":7,"cart":` + cart + "}"},
				{"PUT", "customers/account/checkouts/7/delivery-info/", "{}"},
				{"PUT", "customers/account/checkouts/7/payment-method/", "{}"},
				{"GET", "customers/account/checkouts/7/", final},
			}
			c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
				if len(steps) == 0 || r.Method != steps[0].method || r.URL.Path != "/api/"+steps[0].path {
					t.Fatal("unexpected checkout request")
				}
				res := response(200, steps[0].body)
				res.Header.Set("X-Customer-Wh", "vlc1")
				steps = steps[1:]
				return res, nil
			})}
			out, err := c.Prepare(t.Context(), "vlc1", Selection{Address: 1, Card: 2, Slot: "s"})
			if len(steps) != 0 || out.Submitted || (err == nil) != (scenario == "review") {
				t.Fatal(err, len(steps))
			}
			if err == nil && (out.Total != "72.21" || out.Delivery.Card.Ending != "1234") {
				t.Fatal("incorrect review")
			}
		})
	}
}
