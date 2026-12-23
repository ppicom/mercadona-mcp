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
