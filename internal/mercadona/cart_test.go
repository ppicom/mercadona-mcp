package mercadona

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestUncertainWrite(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		writes := 0
		v := 2
		cart := Cart{ID: "c", Version: &v, Lines: []Line{{Product: Product{ID: "a", Price: Price{Unit: "1"}}, Quantity: "2"}}}
		c := Client{Store: &fakeStore{s: Session{"account", "token", "refresh"}}, Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.Method == "PUT" {
				writes++
				if conflict {
					cart.Lines[0].Quantity = "3"
					return response(409, ""), nil
				}
				cart.Lines = []Line{}
				return nil, errors.New("lost response")
			}
			b, _ := json.Marshal(cart)
			return response(200, string(b)), nil
		})}
		_, e := c.Update(t.Context(), "vlc1", Edit{Mode: "clear"})
		if writes != 1 || (e != nil) != conflict {
			t.Fatal(writes, e)
		}
	}
}
