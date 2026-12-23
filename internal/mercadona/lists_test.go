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
			if called && test.edit.Action == "add" && r.Method == "PUT" && strings.HasSuffix(r.URL.Path, "/products/42/quantity/") {
				return response(200, "{}"), nil
			}
			called = true
			if got := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/customers/account/shopping-lists"); got != test.want {
				t.Fatal(got)
			}
			return response(200, `{"id":"3"}`), nil
		})}
		if _, e := c.EditList(t.Context(), "vlc1", test.edit); e != nil || !called {
			t.Fatal(e)
		}
	}
}

func TestAccountCollections(t *testing.T) {
	c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/customers/account/shopping-lists/":
			return response(200, `{"shopping_lists":[{"id":"test-list","name":"Test"}]}`), nil
		case "/api/customers/account/shopping-lists/test-list/":
			return response(200, `{"id":"test-list","products":[{"id":"42"}]}`), nil
		case "/api/customers/account/recommendations/myregulars/":
			return response(200, `[{"product":{"id":"42"}}]`), nil
		default:
			t.Fatal("unexpected request")
		}
		return nil, nil
	})}
	lists, err := c.Lists(t.Context(), "", "vlc1")
	if err != nil || len(lists.([]ShoppingList)) != 1 {
		t.Fatal(err)
	}
	list, err := c.Lists(t.Context(), "test-list", "vlc1")
	if err != nil || list.(ShoppingList).Products[0].ID != "42" {
		t.Fatal(err)
	}
	products, err := c.Regulars(t.Context(), "vlc1")
	if err != nil || len(products) != 1 || products[0].ID != "42" {
		t.Fatal(err)
	}
}
