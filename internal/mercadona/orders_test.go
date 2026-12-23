package mercadona

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestRejectHTMLReceipt(t *testing.T) {
	dir := t.TempDir()
	body := "<html>"
	c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Accept") != "application/pdf" || r.URL.Path != "/api/customers/account/orders/24/receipt/" {
			t.Fatal("unexpected receipt request")
		}
		return response(200, body), nil
	})}
	if _, e := c.Receipt(t.Context(), 24, dir); e == nil {
		t.Fatal("accepted HTML")
	}
}
func TestInvalidRepeat(t *testing.T) {
	if _, e := new(Client).Repeat(t.Context(), 2, "vlc1", "clear"); e == nil {
		t.Fatal("invalid repeat")
	}
}

func TestNextOrderPage(t *testing.T) {
	c, a := offlineAccount(t, "reads")
	for i, x := range a.steps {
		if strings.HasSuffix(x.URL, "/orders/?lang=es&page=1") {
			a.steps = a.steps[i : i+1]
			break
		}
	}
	if len(a.steps) != 1 {
		t.Fatal("missing order page")
	}
	step := &a.steps[0]
	step.URL = strings.Replace(step.URL, "page=1", "page=2", 1)
	var body object
	if json.Unmarshal(step.Response, &body) != nil {
		t.Fatal("invalid page")
	}
	body["next_page"] = 3
	step.Response, _ = json.Marshal(body)
	page, err := c.Orders(t.Context(), 2)
	data, _ := json.Marshal(page)
	if err != nil || !strings.Contains(string(data), `"next_page":3`) {
		t.Fatal(err)
	}
}

func TestRepeatQuantities(t *testing.T) {
	a, b := Product{ID: "a"}, Product{ID: "b"}
	items, err := repeatItems([]Line{{Product: a, Quantity: "0.1"}, {Product: b, Quantity: "1"}, {Product: a, Quantity: "0.2"}})
	if err != nil || len(items) != 2 || items[0].Quantity != "0.3" || items[1].ID != "b" {
		t.Fatal(items, err)
	}
}
