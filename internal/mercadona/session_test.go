package mercadona

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type fakeStore struct {
	sync.Mutex
	s Session
}

func (f *fakeStore) Load(context.Context) (Session, error) {
	f.Lock()
	defer f.Unlock()
	return f.s, nil
}
func (f *fakeStore) Save(_ context.Context, s Session) error {
	f.Lock()
	defer f.Unlock()
	f.s = s
	return nil
}
func (f *fakeStore) Delete(ctx context.Context) error { return f.Save(ctx, Session{}) }
func TestSharedRefresh(t *testing.T) {
	var calls atomic.Int32
	c := Client{Store: &fakeStore{s: Session{"account", "old", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "auth/tokens") {
			calls.Add(1)
			return response(200, `{"customer_id":"account","access_token":"new","refresh_token":"rotated"}`), nil
		}
		if r.Header.Get("Authorization") != "Bearer new" {
			return response(401, ""), nil
		}
		return response(200, "{}"), nil
	})}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if e := c.account(t.Context(), "GET", "cart/", "", nil, nil); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	s, _ := c.session(t.Context())
	if calls.Load() != 1 || s.Refresh != "rotated" {
		t.Fatal(calls.Load())
	}
}
