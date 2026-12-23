package mercadona

import (
	"net/http"
	"testing"
	"time"
)

func TestLocation(t *testing.T) {
	calls := 0
	wh := "vlc1"
	c := Catalog{Client: &Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		res := response(200, "{}")
		res.Header.Set("X-Customer-Wh", wh)
		if r.Method == "GET" {
			calls++
			if r.URL.Query().Get("wh") != wh {
				t.Error("wrong warehouse")
			}
		}
		return res, nil
	})}}
	for i := range 2 {
		if _, e := c.Set(t.Context(), []string{"46001", "28001"}[i]); e != nil {
			t.Fatal(e)
		}
		for range 2 {
			if e := c.fetch(t.Context(), "categories/", nil, &struct{}{}, time.Hour); e != nil {
				t.Fatal(e)
			}
		}
		wh = "mad3"
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestCacheExpiry(t *testing.T) {
	calls := 0
	c := Catalog{wh: "vlc1", Client: &Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		calls++
		return response(200, "{}"), nil
	})}}
	for range 2 {
		if err := c.fetch(t.Context(), "categories/", nil, &struct{}{}, time.Hour); err != nil {
			t.Fatal(err)
		}
		for key, v := range c.cache {
			v.until = time.Now().Add(-time.Hour)
			c.cache[key] = v
		}
	}
	if calls != 2 {
		t.Fatal("stale cache entry reused")
	}
}
