package mercadona

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStaleSlot(t *testing.T) {
	s := DeliverySlot{Open: true, Available: true, Start: "2026-12-22T09:00:00Z", Cutoff: "2026-12-21T18:00:00Z"}
	now, _ := time.Parse(time.RFC3339, s.Cutoff)
	if s.usable(now) || !s.usable(now.Add(-time.Hour)) {
		t.Fatal("cutoff")
	}
}
func TestMaskedCard(t *testing.T) {
	c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/payment-cards/") {
			t.Fatal("unexpected request")
		}
		return response(200, `{"results":[{"id":7,"credit_card_number":"private1234","expiration_status":"valid"}]}`), nil
	})}
	v, e := c.Cards(t.Context())
	raw, _ := json.Marshal(v)
	if e != nil || len(v) != 1 || v[0].Ending != "1234" || v[0].ID != 7 || strings.Contains(string(raw), "private") {
		t.Fatal(e)
	}
}
