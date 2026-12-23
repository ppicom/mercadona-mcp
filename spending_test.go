package main

import (
	"testing"

	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

func TestSpending(t *testing.T) {
	for total, want := range map[string]string{"": "unknown", "0": "unknown", "50.009": "unknown", "50.00": "below", "50.01": "equal", "50.02": "over"} {
		for _, enabled := range []bool{false, true} {
			r := reviewSpending(mercadona.Checkout{Total: total}, config{Auto: enabled, Limit: "50.01"})
			if r.Comparison != want || r.Automatic || r.Submitted {
				t.Fatal(r)
			}
		}
	}
}
