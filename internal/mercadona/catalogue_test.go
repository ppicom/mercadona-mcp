package mercadona

import (
	"testing"
	"time"
)

func TestProductBatch(t *testing.T) {
	c := Catalog{Client: &Client{Transport: tape(t, "product")}, wh: "vlc1", Products: time.Hour}
	v, e := c.Lookup(t.Context(), "get_product", Batch{Queries: []string{"4241", "../"}})
	if e != nil || len(v[0].Products) != 1 || v[0].Products[0].Price.Unit != "16.25" || v[1].Error == "" {
		t.Fatal(v, e)
	}
}

func TestVariantIDs(t *testing.T) {
	if !productID.MatchString("12345.1") {
		t.Fatal("missing variant")
	}
	for _, bad := range []string{"..", "../1", "1.2/", "1%2F2", ".", "1..2"} {
		if productID.MatchString(bad) {
			t.Fatal(bad)
		}
	}
}
