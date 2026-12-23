package mercadona

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sync"
	"time"
)

type entry struct {
	raw   json.RawMessage
	until time.Time
}
type Catalog struct {
	Client                         *Client
	Postal                         string
	Categories, Products, Searches time.Duration
	lock                           sync.Mutex
	override, wh                   string
	cache                          map[string]entry
}

var postal = regexp.MustCompile(`^[0-9]{5}$`)
var warehouse = regexp.MustCompile(`^[a-z0-9]{1,16}$`)

type Address struct {
	ID        int    `json:"id"`
	Postal    string `json:"postal_code"`
	Town      string `json:"town"`
	Permanent bool   `json:"permanent_address"`
	Default   bool   `json:"default_address"`
}

func (c *Client) Addresses(ctx context.Context) ([]Address, error) {
	var v struct{ Results []Address }
	e := c.account(ctx, "GET", "addresses/", "", nil, &v)
	return v.Results, e
}
func (c *Catalog) Reset() {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.wh = ""
	c.override = ""
	c.cache = nil
}
func (c *Catalog) Set(ctx context.Context, pc string) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	if !postal.MatchString(pc) {
		return "", errors.New("expected a five-digit postal code")
	}
	wh, e := c.resolve(ctx, pc)
	if e == nil {
		c.override = pc
	}
	return wh, e
}
func (c *Catalog) Warehouse(ctx context.Context) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	if c.wh != "" {
		return c.wh, nil
	}
	pc := c.override
	if pc == "" {
		if _, err := c.Client.session(ctx); err == nil {
			addresses, e := c.Client.Addresses(ctx)
			if e != nil {
				return "", e
			}
			for _, a := range addresses {
				if a.Default || len(addresses) == 1 {
					pc = a.Postal
					break
				}
			}
		}
	}
	if pc == "" {
		pc = c.Postal
	}
	return c.resolve(ctx, pc)
}
func (c *Catalog) resolve(ctx context.Context, pc string) (string, error) {
	if !postal.MatchString(pc) {
		return "", errors.New("use set_postal_code before shopping")
	}
	h, e := c.Client.request(ctx, "PUT", "postal-codes/actions/change-pc/", "", "", map[string]string{"new_postal_code": pc}, nil, true)
	if e != nil {
		return "", e
	}
	wh := h.Get("X-Customer-Wh")
	if !warehouse.MatchString(wh) {
		return "", errors.New("missing warehouse")
	}
	c.wh = wh
	c.cache = make(map[string]entry)
	return wh, nil
}
func (c *Catalog) fetch(ctx context.Context, path string, body, out any, ttl time.Duration) error {
	wh, e := c.Warehouse(ctx)
	if e != nil {
		return e
	}
	if path == "search" {
		path = "/1/indexes/products_prod_" + wh + "_es/query"
	}
	encoded, _ := json.Marshal(body)
	k := wh + ":" + path + ":" + string(encoded)
	c.lock.Lock()
	v := c.cache[k]
	c.lock.Unlock()
	if time.Now().Before(v.until) {
		return json.Unmarshal(v.raw, out)
	}
	method := "GET"
	if body != nil {
		method = "POST"
	}
	var raw json.RawMessage
	h, e := c.Client.request(ctx, method, path, wh, "", body, &raw, true)
	if e != nil {
		return e
	}
	if actual := h.Get("X-Customer-Wh"); warehouse.MatchString(actual) && actual != wh {
		c.lock.Lock()
		c.wh = actual
		c.cache = nil
		c.lock.Unlock()
		return errors.New("warehouse changed, repeat lookup")
	}
	if json.Unmarshal(raw, out) != nil {
		return errors.New("unexpected catalogue response")
	}
	c.lock.Lock()
	defer c.lock.Unlock()
	if wh != c.wh {
		return errors.New("location changed during request")
	}
	if ttl > 0 {
		if len(c.cache) >= 128 || c.cache == nil {
			c.cache = map[string]entry{}
		}
		c.cache[k] = entry{raw, time.Now().Add(ttl)}
	}
	return nil
}
