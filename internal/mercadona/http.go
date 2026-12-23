package mercadona

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const shop = "https://tienda.mercadona.es/api/"
const searchHost = "https://7uzjkl1dj0-dsn.algolia.net"

type Client struct {
	writes    sync.Mutex
	Store     Store
	Transport http.RoundTripper
	mu        sync.Mutex
}
type HTTPError struct {
	Status int
	Code   string
}

func (e HTTPError) Error() string { return fmt.Sprintf("Mercadona HTTP %d %s", e.Status, e.Code) }
func status(err error) int {
	var h HTTPError
	if errors.As(err, &h) {
		return h.Status
	}
	return 0
}
func delay(header string, n int) time.Duration {
	if seconds, e := strconv.ParseUint(header, 10, 31); e == nil {
		return time.Duration(seconds) * time.Second
	}
	if d, e := http.ParseTime(header); e == nil {
		return max(0, time.Until(d))
	}
	base := 500 * time.Millisecond << n
	return base + rand.N(base/2)
}
func (c *Client) request(ctx context.Context, method, path, wh, token string, body, out any, safe bool) (http.Header, error) {
	var payload []byte
	if body != nil {
		b, e := json.Marshal(body)
		if e != nil {
			return nil, e
		}
		payload = b
	}
	target := shop + path
	search := strings.HasPrefix(path, "/1/indexes/")
	if search {
		target = searchHost + path
		token = ""
	}
	u, err := url.Parse(target)
	if err != nil {
		return nil, errors.New("invalid request")
	}
	if !search {
		q := u.Query()
		q.Set("lang", "es")
		if wh != "" {
			q.Set("wh", wh)
		}
		u.RawQuery = q.Encode()
	}
	client := http.Client{Transport: c.Transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for n := 0; ; n++ {
		req, e := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(payload))
		if e != nil {
			return nil, errors.New("invalid request")
		}
		req.Header.Set("User-Agent", "mercadona-mcp/0.1")
		if _, pdf := out.(*[]byte); pdf {
			req.Header.Set("Accept", "application/pdf")
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if search {
			req.Header.Set("X-Algolia-Application-Id", "7UZJKL1DJ0")
			req.Header.Set("X-Algolia-API-Key", "9d8f2e39e90df472b4f2e559a116fe17")
		}
		start := time.Now()
		res, e := client.Do(req)
		var h http.Header
		var data []byte
		code := 0
		if e == nil {
			code = res.StatusCode
			h = res.Header
			data, e = io.ReadAll(io.LimitReader(res.Body, 16<<20+1))
			_ = res.Body.Close()
			if len(data) > 16<<20 {
				return h, errors.New("oversized response")
			}
		}
		slog.Info("request", "method", method, "status", code, "duration", time.Since(start))
		if ctx.Err() != nil {
			return h, ctx.Err()
		}
		if safe && n < 2 && (e != nil || code == 429 || code == 502 || code == 503 || code == 504) {
			wait := delay(h.Get("Retry-After"), n)
			if wait <= 30*time.Second {
				select {
				case <-ctx.Done():
					return h, ctx.Err()
				case <-time.After(wait):
					continue
				}
			}
		}
		if e != nil {
			return h, errors.New("network error, check the current state before retrying")
		}
		if code < 200 || code >= 300 {
			var v struct{ Errors []struct{ Code string } }
			_ = json.Unmarshal(data, &v)
			var reason string
			if len(v.Errors) > 0 {
				switch k := v.Errors[0].Code; k {
				case "slot_taken", "slot_not_booked", "checkout_already_confirmed", "min_purchase_amount_in_cart_not_reached_error", "max_water_liters_in_cart_error", "max_size_area_exceeded", "not_authenticated":
					reason = k
				}
			}
			return h, HTTPError{code, reason}
		}
		if actual := h.Get("X-Customer-Wh"); wh != "" && !search && actual != "" && actual != wh {
			return h, errors.New("warehouse changed, set the postal code again and review current state")
		}
		if dst, ok := out.(*[]byte); ok {
			*dst = data
		} else if out != nil && json.Unmarshal(data, out) != nil {
			return h, errors.New("unexpected response format")
		}
		return h, nil
	}
}
