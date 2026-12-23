package mercadona

import (
	"encoding/json"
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

func TestRejectChangedReview(t *testing.T) {
	for _, scenario := range []string{"price changed", "different slot", "missing total", "changed cart", "existing order"} {
		t.Run(scenario, func(t *testing.T) {
			c, a := offlineAccount(t, "checkout")
			start, end := -1, -1
			for i, x := range a.steps {
				if strings.Contains(x.URL, "/addresses/?") {
					start = i
				}
				if x.Method == "GET" && strings.Contains(x.URL, "/checkouts/") {
					end = i
					break
				}
			}
			if start < 0 || end <= start {
				t.Fatal("missing preparation requests")
			}
			a.steps = a.steps[start : end+1]
			last := &a.steps[len(a.steps)-1]
			var final checkoutResponse
			if json.Unmarshal(last.Response, &final) != nil {
				t.Fatal("invalid review")
			}
			switch scenario {
			case "price changed":
				final.Summary.Total = "0.01"
			case "different slot":
				final.Slot.ID = "changed"
			case "missing total":
				final.Summary.Total = ""
			case "changed cart":
				final.Cart.Lines[0].Quantity = "3"
			case "existing order":
				final.OrderID = json.RawMessage("1")
			}
			last.Response, _ = json.Marshal(final)
			out, err := c.Prepare(t.Context(), "vlc1", Selection{Address: 1, Card: 2, Slot: "slot"})
			if err == nil || out.Submitted {
				t.Fatal("accepted changed checkout")
			}
		})
	}
}
