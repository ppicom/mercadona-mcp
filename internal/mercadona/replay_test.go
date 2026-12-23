package mercadona

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type exchange struct {
	Method, URL string
	Body        json.RawMessage
	Status      int
	Warehouse   string
	Response    json.RawMessage
}

var public = regexp.MustCompile(`^https://(tienda\.mercadona\.es/api/(products/[0-9]+/(similars/)?|categories/([0-9]+/)?|postal-codes/actions/change-pc/)|7uzjkl1dj0-dsn\.algolia\.net/1/indexes/products_prod_[a-z0-9]+_es/query)$`)

func canonical(t *testing.T, b []byte) string {
	t.Helper()
	if len(b) == 0 {
		return "null"
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if d.Decode(&v) != nil {
		t.Fatal("invalid fixture body")
	}
	if obj, ok := v.(map[string]any); ok {
		if _, lines := obj["lines"]; lines {
			obj["id"] = "cart"
		}
	}
	data, _ := json.Marshal(v)
	return string(data)
}
func tape(t *testing.T, name string) http.RoundTripper {
	t.Helper()
	p := filepath.Join("testdata", name+".json")
	return transport(func(r *http.Request) (*http.Response, error) {
		var b []byte
		if r.Body != nil {
			b, _ = io.ReadAll(r.Body)
			_ = r.Body.Close()
			r.Body = io.NopCloser(bytes.NewReader(b))
		}
		var x exchange
		if os.Getenv("MERCADONA_RECORD") == "true" && public.MatchString("https://"+r.URL.Host+r.URL.Path) && r.URL.Scheme == "https" && r.Header.Get("Authorization") == "" {
			res, e := http.DefaultTransport.RoundTrip(r)
			if e != nil {
				t.Fatal("recording failed")
			}
			defer func() { _ = res.Body.Close() }()
			data, e := io.ReadAll(io.LimitReader(res.Body, 16<<20))
			if e != nil || !json.Valid(data) || res.StatusCode != 200 {
				t.Fatal("unexpected response while recording")
			}
			if regexp.MustCompile(`(?i)"(access_token|refresh_token|token|email|address|phone|customer_id|uuid|userToken|payment_method)"\s*:`).Match(data) {
				t.Fatal("sensitive field in fixture")
			}
			x = exchange{r.Method, r.URL.String(), b, res.StatusCode, res.Header.Get("X-Customer-Wh"), data}
			raw, e := json.MarshalIndent(x, "", "  ")
			if e != nil || os.WriteFile(p, raw, 0600) != nil {
				t.Fatal("fixture write failed")
			}
		} else {
			raw, e := os.ReadFile(p)
			if e != nil || json.Unmarshal(raw, &x) != nil {
				t.Fatal("missing or invalid fixture", name)
			}
			if r.Method != x.Method || r.URL.String() != x.URL || canonical(t, b) != canonical(t, x.Body) {
				t.Fatalf("unmatched %s request for %s (expected %s, check path, query and body)", r.Method, name, x.Method)
			}
		}
		res := response(x.Status, string(x.Response))
		res.Header.Set("X-Customer-Wh", x.Warehouse)
		return res, nil
	})
}
func TestProductReplay(t *testing.T) {
	c := Client{Transport: tape(t, "product")}
	var v struct{ ID string }
	_, err := c.request(t.Context(), "GET", "products/4241/", "vlc1", "", nil, &v, true)
	if err != nil || v.ID != "4241" {
		t.Fatal(err)
	}
}
func TestRecordingScope(t *testing.T) {
	for _, path := range []string{"customers/a/cart/", "auth/tokens/", "customers/a/checkouts/1/confirm/"} {
		if public.MatchString(strings.Join([]string{shop, path}, "")) {
			t.Fatal(path)
		}
	}
}
