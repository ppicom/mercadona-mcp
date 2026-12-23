package mercadona

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

type exchange struct {
	Method, URL string
	Body        json.RawMessage
	Status      int
	Warehouse   string
	Response    json.RawMessage
}

func canonical(t *testing.T, b []byte) string     { return normalizeBody(t, b, true) }
func canonicalBody(t *testing.T, b []byte) string { return normalizeBody(t, b, false) }
func normalizeBody(t *testing.T, b []byte, normalizeID bool) string {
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
		if _, lines := obj["lines"]; normalizeID && lines {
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
		if len(b) == 0 {
			b = nil
		}
		if os.Getenv("MERCADONA_RECORD") == "true" && name == "product" {
			if !recordable(r, b) {
				t.Fatal("only the anonymous product request can be recorded")
			}
			res, e := http.DefaultTransport.RoundTrip(r)
			if e != nil {
				t.Fatal("recording failed")
			}
			defer func() { _ = res.Body.Close() }()
			data, e := io.ReadAll(io.LimitReader(res.Body, 16<<20))
			if e != nil || !json.Valid(data) || res.StatusCode != 200 {
				t.Fatal("unexpected response while recording")
			}
			if regexp.MustCompile(`(?i)"(access_token|refresh_?token|credit_card_number|token|email|address|phone|customer_id|uuid|userToken|payment_method)"\s*:`).Match(data) {
				t.Fatal("sensitive field in fixture")
			}
			x = exchange{r.Method, r.URL.String(), b, res.StatusCode, res.Header.Get("X-Customer-Wh"), data}
			raw, e := json.MarshalIndent(x, "", "  ")
			if e != nil || os.WriteFile(p, append(raw, 10), 0600) != nil {
				t.Fatal("fixture write failed")
			}
		} else {
			raw, e := os.ReadFile(p)
			if e != nil || json.Unmarshal(raw, &x) != nil {
				t.Fatal("missing or invalid fixture", name)
			}
			if !x.matches(t, r, b) {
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
		r, _ := http.NewRequest("GET", shop+path, nil)
		if recordable(r, nil) {
			t.Fatal(path)
		}
	}
}

func recordable(r *http.Request, b []byte) bool {
	return r.Method == "GET" && r.URL.String() == shop+"products/4241/?lang=es&wh=vlc1" && len(b) == 0 && r.Header.Get("Authorization") == "" && r.Header.Get("Cookie") == ""
}

func (x exchange) matches(t *testing.T, r *http.Request, b []byte) bool {
	u, err := url.Parse(x.URL)
	if err != nil {
		return false
	}
	u.RawQuery = u.Query().Encode()
	got := *r.URL
	got.RawQuery = got.Query().Encode()
	return x.Method == r.Method && u.String() == got.String() && canonical(t, b) == canonical(t, x.Body)
}

func TestRequestMatching(t *testing.T) {
	r, _ := http.NewRequest("GET", shop+"products/4241/?lang=es&wh=vlc1", nil)
	x := exchange{Method: "GET", URL: shop + "products/4241/?wh=vlc1&lang=es"}
	if !x.matches(t, r, nil) || !recordable(r, nil) {
		t.Fatal("expected public request")
	}
	r.Header.Set("Authorization", "private")
	if recordable(r, nil) || x.matches(t, r, []byte("{}")) {
		t.Fatal("unexpected match")
	}
	r.URL.Path = "/api/products/1/"
	if x.matches(t, r, nil) {
		t.Fatal("wrong product")
	}
}
