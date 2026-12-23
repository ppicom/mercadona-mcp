package mercadona

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReceipt(t *testing.T) {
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
	body = "%PDF-1.4\n%%EOF\n"
	p, e := c.Receipt(t.Context(), 24, dir)
	if e != nil || filepath.Dir(p) != dir {
		t.Fatal(p, e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != body {
		t.Fatal(e)
	}
}
func TestInvalidRepeat(t *testing.T) {
	if _, e := new(Client).Repeat(t.Context(), 2, "vlc1", "clear"); e == nil {
		t.Fatal("invalid repeat")
	}
}

func TestOrderPagesAndStatus(t *testing.T) {
	c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.RequestURI() {
		case "/api/customers/account/orders/?lang=es&page=2":
			return response(200, `{"results":[{"id":24,"status":"prepared"}],"next_page":3}`), nil
		case "/api/customers/account/orders/24/?lang=es":
			return response(200, `{"id":24,"status":"prepared"}`), nil
		default:
			t.Fatal("unexpected order request")
		}
		return nil, nil
	})}
	page, err := c.Orders(t.Context(), 2)
	data, _ := json.Marshal(page)
	if err != nil || !strings.Contains(string(data), `"next_page":3`) {
		t.Fatal(err)
	}
	o, err := c.Order(t.Context(), 24)
	if err != nil || o.Status != "prepared" {
		t.Fatal(o, err)
	}
}
