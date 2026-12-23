package mercadona

import (
	"net/http"
	"os"
	"path/filepath"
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
