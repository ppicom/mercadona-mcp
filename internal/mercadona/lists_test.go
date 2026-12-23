package mercadona

import (
	"net/http"
	"strings"
	"testing"
)

func TestListOperations(t *testing.T) {
	for _, test := range []struct {
		edit ListEdit
		want string
	}{
		{ListEdit{Action: "create", Name: "Weekly"}, "POST /"},
		{ListEdit{Action: "rename", Name: "Today", List: "3"}, "PUT /3/"},
		{ListEdit{Action: "add", List: "3", Product: "42", Quantity: "2"}, "POST /3/products/"},
		{ListEdit{Action: "set", List: "3", Product: "42", Quantity: "1"}, "PUT /3/products/42/quantity/"},
		{ListEdit{Action: "remove", List: "3", Product: "42"}, "DELETE /3/products/42/"},
		{ListEdit{Action: "delete", List: "3"}, "DELETE /3/"},
	} {
		called := false
		c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.Method == "GET" && r.URL.Path == "/api/products/42/" {
				return response(200, `{"id":"42","published":true,"limit":5,"price_instructions":{"min_bunch_amount":1,"increment_bunch_amount":1}}`), nil
			}
			called = true
			if got := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/customers/account/shopping-lists"); got != test.want {
				t.Fatal(got)
			}
			return response(200, `{"id":3}`), nil
		})}
		if _, e := c.EditList(t.Context(), "vlc1", test.edit); e != nil || !called {
			t.Fatal(e)
		}
	}
}
