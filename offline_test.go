package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type sampleTransport struct{}

func (sampleTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer func() { _ = r.Body.Close() }()
	}
	if r.Header.Get("Authorization") != "" {
		return nil, fmt.Errorf("unexpected credentials")
	}
	h := make(http.Header)
	body := []byte("{}")
	var file string
	switch r.Method + " " + r.URL.Path {
	case "PUT /api/postal-codes/actions/change-pc/":
		h.Set("X-Customer-Wh", "vlc1")
	case "GET /api/categories/":
		file = "categories"
	case "GET /api/categories/112/":
		file = "category-detail"
	case "GET /api/products/4241/":
		file = "product"
	case "POST /api/carts/":
		file = "carts-validate-response"
	case "POST /1/indexes/products_prod_vlc1_es/query":
		var q struct{ Query string }
		if !strings.HasSuffix(r.URL.Host, ".algolia.net") || json.NewDecoder(r.Body).Decode(&q) != nil || q.Query != "leche semidesnatada" {
			return nil, fmt.Errorf("unexpected search")
		}
		file = "algolia-search"
	default:
		return nil, fmt.Errorf("unexpected sample request")
	}
	if file != "" {
		data, err := os.ReadFile("docs/samples/" + file + ".json")
		if err != nil {
			return nil, err
		}
		body = data
	}
	return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(bytes.NewReader(body))}, nil
}
