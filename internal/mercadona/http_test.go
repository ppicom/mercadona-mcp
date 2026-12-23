package mercadona

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(code int, b string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": {"0"}}, Body: io.NopCloser(strings.NewReader(b))}
}
func TestRetries(t *testing.T) {
	for _, safe := range []bool{true, false} {
		calls := 0
		c := Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Header.Get("Authorization") != "" {
				t.Fatal("token leak")
			}
			return response(503, "unavailable"), nil
		})}
		_, e := c.request(t.Context(), "POST", "/1/indexes/a/query", "", "private", nil, nil, safe)
		if status(e) != 503 || calls != map[bool]int{true: 3, false: 1}[safe] {
			t.Fatal(e, calls)
		}
	}
	if delay("4", 1) != 4*time.Second {
		t.Fatal("retry-after")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c := Client{Transport: transport(func(r *http.Request) (*http.Response, error) { return response(429, ""), nil })}
	if _, e := c.request(ctx, "GET", "products/1/", "", "", nil, nil, true); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}

func TestLogRedaction(t *testing.T) {
	var buf strings.Builder
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	c := Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return response(400, `{"errors":[{"code":"private"}]}`), nil
	})}
	_, err := c.request(t.Context(), "PUT", "customers/private/cart/", "", "private", "private", nil, false)
	if err == nil || strings.Contains(err.Error()+buf.String(), "private") || !strings.Contains(buf.String(), "duration") {
		t.Fatal("expected redacted request log")
	}
}
