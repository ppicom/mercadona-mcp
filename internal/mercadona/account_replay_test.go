package mercadona

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

var captureAccount = flag.String("record-account", "", "record reads, lists or checkout with MERCADONA_RECORD=true")

func (a *accountTape) replay(r *http.Request) (*http.Response, error) {
	if len(a.steps) == 0 {
		a.t.Fatal("unexpected extra request")
	}
	step := a.steps[0]
	var b []byte
	if r.Body != nil {
		var e error
		b, e = io.ReadAll(r.Body)
		_ = r.Body.Close()
		if e != nil {
			return nil, e
		}
	}
	if !step.matchesAccount(a.t, r, b) {
		a.t.Fatalf("unmatched %s in %s, expected %s %s (check query and body)", r.Method, a.scenario, step.Method, step.URL)
	}
	if strings.Contains(step.URL, "/customers/") != (r.Header.Get("Authorization") != "") {
		a.t.Fatal("unexpected authorization scope")
	}
	body := string(step.Response)
	if body == "null" {
		body = ""
	}
	res := response(step.Status, body)
	if step.Warehouse != "" {
		res.Header.Set("X-Customer-Wh", step.Warehouse)
	}
	if strings.Contains(step.URL, "/receipt/") {
		if r.Header.Get("Accept") != "application/pdf" {
			a.t.Fatal("expected receipt request")
		}
		pdf, err := os.ReadFile("testdata/receipt.pdf")
		if err != nil {
			a.t.Fatal(err)
		}
		res = response(step.Status, string(pdf))
	}
	a.steps = a.steps[1:]
	return res, nil
}

func accountClient(t *testing.T, scenario string) (*Client, *accountTape) {
	t.Helper()
	a := &accountTape{t: t, scenario: scenario}
	if *captureAccount != "" {
		if *captureAccount != scenario {
			t.Skip("different recording selected")
		}
		if os.Getenv("MERCADONA_RECORD") != "true" {
			t.Fatal("explicit recording required")
		}
		s, err := (Keyring{}).Load(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		a.session = s
		t.Cleanup(a.save)
		return &Client{Store: Keyring{}, Transport: a}, a
	}
	return offlineAccount(t, scenario)
}

func offlineAccount(t *testing.T, scenario string) (*Client, *accountTape) {
	a := &accountTape{t: t, scenario: scenario}
	data, err := os.ReadFile("testdata/" + scenario + ".json")
	if err != nil || json.Unmarshal(data, &a.steps) != nil || len(a.steps) == 0 {
		t.Fatal("missing account recording", scenario)
	}
	a.session = Session{"account", "old", "refresh"}
	t.Cleanup(func() {
		if len(a.steps) != 0 {
			t.Error("unused recorded requests", len(a.steps))
		}
	})
	return &Client{Store: &fakeStore{s: a.session}, Transport: transport(a.replay)}, a
}

func (a *accountTape) locate(c *Client) {
	t := a.t
	addr, err := c.Addresses(t.Context())
	if err != nil || len(addr) != 1 {
		t.Fatal("expected one address", err)
	}
	a.postal = addr[0].Postal
	a.address = addr[0].ID
	cat := Catalog{Client: c}
	a.wh, err = cat.Set(t.Context(), a.postal)
	if err != nil {
		t.Fatal(err)
	}
}

func (a *accountTape) selection(c *Client) Selection {
	t := a.t
	cards, err := c.Cards(t.Context())
	if err != nil || len(cards) != 1 || !cards[0].Default || len(cards[0].Ending) != 4 {
		t.Fatal("expected one masked default card", err)
	}
	if *captureAccount == "" && cards[0].Ending != "0000" {
		t.Fatal("incorrect masked ending")
	}
	a.card = cards[0].ID
	slots, err := c.Slots(t.Context(), a.address, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := len(slots) - 1; i >= 0; i-- {
		if slots[i].usable(time.Now()) {
			a.slot = slots[i].ID
			return Selection{Address: a.address, Card: a.card, Slot: a.slot}
		}
	}
	t.Fatal("no available slot")
	return Selection{}
}

func TestRecordedReads(t *testing.T) {
	c, a := accountClient(t, "reads")
	ctx := t.Context()
	s, err := c.refresh(ctx, a.session)
	if err != nil || s.Token == a.session.Token || s.Refresh == a.session.Refresh {
		t.Fatal("expected rotation", err)
	}
	a.session = s
	a.locate(c)
	a.selection(c)
	regulars, err := c.Regulars(ctx, a.wh)
	if err != nil || len(regulars) == 0 || regulars[0].ID == "" {
		t.Fatal("regulars", err)
	}
	page, err := c.Orders(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(page)
	var p struct{ Results []Order }
	if json.Unmarshal(data, &p) != nil || len(p.Results) == 0 {
		t.Fatal("missing orders")
	}
	a.order, err = p.Results[0].ID.Int64()
	if err != nil {
		t.Fatal("invalid order ID")
	}
	order, err := c.Order(ctx, a.order)
	if err != nil || order.ID != p.Results[0].ID || len(order.Status) == 0 && len(order.Display) == 0 {
		t.Fatal("order", err)
	}
	if items, e := c.repeatLines(ctx, a.order, a.wh); e != nil || len(items) == 0 {
		t.Fatal("repeat", e)
	}
	dir := t.TempDir()
	path, err := c.Receipt(ctx, a.order, dir)
	if err != nil {
		t.Fatal("receipt download failed")
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 100 || len(b) > 1024 {
		t.Fatal("unexpected blank receipt")
	}
}

func TestAccountRouteBoundary(t *testing.T) {
	a := accountTape{scenario: "checkout", session: Session{ID: "account"}, checkout: 7}
	for _, path := range []string{"customers/account/checkouts/7/confirm/", "customers/account/checkouts/7/orders/", "customers/account/checkouts/8/delivery-info/", "customers/other/cart/", "customers/account/orders/", "customers/account/payment-cards/new/"} {
		for _, method := range []string{"POST", "PUT", "DELETE"} {
			r, _ := http.NewRequest(method, shop+path+"?lang=es", nil)
			r.Header.Set("Authorization", "Bearer private")
			if _, _, ok := a.route(r); ok {
				t.Fatal("unsafe live route", method, path)
			}
		}
	}
}

func (x exchange) matchesAccount(t *testing.T, r *http.Request, b []byte) bool {
	if x.Method != r.Method || x.URL != r.URL.String() {
		return false
	}
	if len(b) == 0 {
		return len(x.Body) == 0 || string(x.Body) == "null"
	}
	return json.Valid(b) && canonicalBody(t, b) == canonicalBody(t, x.Body)
}

func TestRecordedCartMatching(t *testing.T) {
	step := exchange{URL: shop + "customers/account/cart/?lang=es&wh=vlc1", Method: "PUT", Body: json.RawMessage(`{"id":"cart","version":2,"lines":[]}`)}
	r, _ := http.NewRequest("PUT", step.URL, nil)
	if !step.matchesAccount(t, r, []byte(`{"lines":[],"version":2,"id":"cart"}`)) {
		t.Fatal("key order should not matter")
	}
	for _, bad := range []string{`{"id":"wrong","version":2,"lines":[]}`, `{"id":"cart","version":1,"lines":[]}`, `{}`, ""} {
		if step.matchesAccount(t, r, []byte(bad)) {
			t.Fatal("unexpected body match")
		}
	}
	r.URL.RawQuery = "lang=es&wh=other"
	if step.matchesAccount(t, r, step.Body) {
		t.Fatal("wrong warehouse")
	}
}
