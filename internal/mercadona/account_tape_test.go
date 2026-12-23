package mercadona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type accountTape struct {
	versions                     map[string]int
	t                            *testing.T
	scenario                     string
	session                      Session
	wh, postal, list, cart, slot string
	address, card, version       int
	order, checkout              int64
	steps                        []exchange
	pdf                          []byte
}

func (a *accountTape) cartVersion(raw string) int {
	if a.versions == nil {
		a.versions = make(map[string]int)
	}
	if _, ok := a.versions[raw]; !ok {
		a.versions[raw] = len(a.versions) + 1
	}
	return a.versions[raw]
}

func (a *accountTape) route(r *http.Request) (string, string, bool) {
	u := r.URL
	if u.Scheme != "https" || u.Host != "tienda.mercadona.es" || u.User != nil || u.RawPath != "" || r.Header.Get("Cookie") != "" {
		return "", "", false
	}
	q := u.Query()
	if q.Get("lang") != "es" || q.Encode() != u.RawQuery {
		return "", "", false
	}
	if q.Has("wh") {
		if q.Get("wh") != a.wh || a.wh == "" {
			return "", "", false
		}
		q.Set("wh", "vlc1")
	}
	if q.Has("page") && q.Get("page") != "1" {
		return "", "", false
	}
	for k, values := range q {
		if len(values) != 1 || (k != "lang" && k != "page" && k != "wh") {
			return "", "", false
		}
	}
	suffix := "?" + q.Encode()
	if r.Header.Get("Authorization") == "" {
		switch r.Method + " " + u.Path {
		case "POST /api/auth/tokens/":
			return "refresh", shop + "auth/tokens/" + suffix, a.scenario == "reads"
		case "PUT /api/postal-codes/actions/change-pc/":
			return "postal", shop + "postal-codes/actions/change-pc/" + suffix, true
		case "GET /api/products/4241/":
			return "product", shop + "products/4241/" + suffix, true
		}
		return "", "", false
	}
	prefix := "/api/customers/" + a.session.ID + "/"
	if !strings.HasPrefix(u.Path, prefix) || a.session.ID == "" {
		return "", "", false
	}
	path := strings.TrimPrefix(u.Path, prefix)
	base := shop + "customers/account/"
	routes := map[string]string{"GET addresses/": "addresses", "GET payment-cards/": "cards", "GET cart/": "cart", "GET shopping-lists/": "lists", "GET recommendations/myregulars/": "regulars", "GET orders/": "orders"}
	if a.address > 0 && path == fmt.Sprintf("addresses/%d/slots/", a.address) && r.Method == "GET" {
		return "slots", base + "addresses/1/slots/" + suffix, true
	}
	if a.order > 0 && r.Method == "GET" {
		for end, kind := range map[string]string{"": "order", "repeat/": "repeat", "receipt/": "receipt"} {
			if path == fmt.Sprintf("orders/%d/%s", a.order, end) {
				return kind, base + "orders/24/" + end + suffix, true
			}
		}
	}
	if a.scenario == "lists" {
		routes["POST shopping-lists/"] = "create"
		if a.list != "" && identifier.MatchString(a.list) {
			p := "shopping-lists/" + a.list + "/"
			if strings.HasPrefix(path, p) {
				rest := strings.TrimPrefix(path, p)
				kind, ok := map[string]string{"GET ": "list", "DELETE ": "edit", "POST products/": "edit", "PUT products/4241/quantity/": "edit", "DELETE products/4241/": "edit"}[r.Method+" "+rest]
				return kind, base + "shopping-lists/list/" + rest + suffix, ok
			}
		}
	}
	if a.scenario == "checkout" {
		routes["PUT cart/"] = "cart"
		routes["POST checkouts/"] = "checkout"
		if a.checkout > 0 {
			p := fmt.Sprintf("checkouts/%d/", a.checkout)
			if strings.HasPrefix(path, p) {
				rest := strings.TrimPrefix(path, p)
				switch r.Method + " " + rest {
				case "GET ", "PUT delivery-info/", "PUT payment-method/":
					return "checkout", base + "checkouts/7/" + rest + suffix, true
				}
			}
		}
	}
	kind, ok := routes[r.Method+" "+path]
	return kind, base + path + suffix, ok
}

func (a *accountTape) request(kind string, r *http.Request, b []byte) (any, error) {
	if r.Method == "GET" || r.Method == "DELETE" {
		if len(b) == 0 {
			return nil, nil
		}
		return nil, errInvalidCapture
	}
	var o object
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if d.Decode(&o) != nil {
		return nil, errInvalidCapture
	}
	switch kind {
	case "refresh":
		if len(o) == 1 && o["refresh_token"] == a.session.Refresh {
			return object{"refresh_token": "refresh"}, nil
		}
	case "postal":
		if len(o) == 1 && o["new_postal_code"] == a.postal {
			return object{"new_postal_code": "46001"}, nil
		}
	case "create":
		if len(o) == 1 && o["name"] == recordListName {
			return object{"name": "Test"}, nil
		}
	case "edit":
		if len(o) == 1 && (o["merca_code"] == "4241" || o["quantity"] == json.Number("1") || o["quantity"] == json.Number("2")) {
			return o, nil
		}
	case "checkout":
		if strings.HasSuffix(r.URL.Path, "delivery-info/") {
			addr, _ := o["address"].(object)
			slot, _ := o["slot"].(object)
			if fmt.Sprint(addr["id"]) == fmt.Sprint(a.address) && slot["id"] == a.slot {
				return object{"address": object{"id": 1}, "slot": object{"id": "slot"}}, nil
			}
			return nil, errInvalidCapture
		}
		if strings.HasSuffix(r.URL.Path, "payment-method/") {
			card, _ := o["payment_method"].(object)
			if fmt.Sprint(card["id"]) == fmt.Sprint(a.card) {
				return object{"payment_method": object{"id": 2}}, nil
			}
			return nil, errInvalidCapture
		}
		o, _ = o["cart"].(object)
		fallthrough
	case "cart":
		if a.cart == "" || o["id"] != a.cart || fmt.Sprint(o["version"]) != fmt.Sprint(a.version) {
			return nil, errInvalidCapture
		}
		clean, err := scrubCart(o, true)
		if err != nil {
			return nil, err
		}
		clean["version"] = a.cartVersion(fmt.Sprint(o["version"]))
		if kind == "checkout" {
			return object{"cart": clean}, nil
		}
		return clean, nil
	}
	return nil, errInvalidCapture
}

func (a *accountTape) RoundTrip(r *http.Request) (*http.Response, error) {
	kind, path, ok := a.route(r)
	if !ok {
		a.t.Error("recorder blocked unexpected route")
		return nil, errInvalidCapture
	}
	var b []byte
	if r.Body != nil {
		var err error
		b, err = io.ReadAll(r.Body)
		_ = r.Body.Close()
		if err != nil {
			return nil, errInvalidCapture
		}
		r.Body = io.NopCloser(bytes.NewReader(b))
	}
	body, err := a.request(kind, r, b)
	if err != nil {
		a.t.Error("recorder blocked unexpected body", kind)
		return nil, errInvalidCapture
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		return nil, errors.New("live transport failed")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	_ = res.Body.Close()
	if err != nil {
		return nil, errInvalidCapture
	}
	step := exchange{Method: r.Method, URL: path, Status: res.StatusCode}
	if body != nil {
		step.Body, _ = json.Marshal(body)
	}
	if res.Header.Get("X-Customer-Wh") != "" {
		step.Warehouse = "vlc1"
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		a.t.Error("unexpected live status", kind, res.StatusCode)
	} else if kind == "receipt" {
		data, err = blankReceipt(data)
		if err != nil {
			return nil, err
		}
		a.pdf = data
	} else if len(data) > 0 {
		safe, e := scrubResponse(kind, data)
		if e != nil {
			a.t.Error("cannot sanitize", kind)
		} else {
			if kind == "cart" {
				var v struct{ Version int }
				if json.Unmarshal(data, &v) == nil {
					safe.(object)["version"] = a.cartVersion(fmt.Sprint(v.Version))
				}
			}
			step.Response, _ = json.Marshal(safe)
		}
		if kind == "checkout" && r.Method == "POST" {
			var v struct{ ID int64 }
			if json.Unmarshal(data, &v) == nil {
				a.checkout = v.ID
			}
		}
	}
	res.Body = io.NopCloser(bytes.NewReader(data))
	res.ContentLength = int64(len(data))
	a.steps = append(a.steps, step)
	return res, nil
}

func (a *accountTape) save() {
	if a.t.Failed() {
		return
	}
	path := filepath.Join("testdata", a.scenario+".json")
	data, err := json.MarshalIndent(a.steps, "", "  ")
	if err != nil || os.WriteFile(path, append(data, 10), 0600) != nil {
		a.t.Fatal("cannot save account fixture")
	}
	if a.pdf != nil && os.WriteFile("testdata/receipt.pdf", a.pdf, 0600) != nil {
		a.t.Fatal("cannot save blank receipt")
	}
}
