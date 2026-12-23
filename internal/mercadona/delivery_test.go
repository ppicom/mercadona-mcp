package mercadona

import (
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
