package mercadona

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestAccountRedaction(t *testing.T) {
	for kind, body := range map[string]string{
		"refresh":   `{"customer_id":"PRIVATE","access_token":"PRIVATE","refresh_token":"PRIVATE"}`,
		"cards":     `{"results":[{"credit_card_number":"PRIVATE","id":123456789,"expiration_status":"valid","default_card":true}]}`,
		"addresses": `{"results":[{"id":123456789,"postal_code":"PRIVATE","address":"PRIVATE","latitude":"PRIVATE"}]}`,
		"order":     `{"status":2,"id":123456789,"service_rating_token":"PRIVATE","unknown":{"secret":"PRIVATE"}}`,
		"regulars":  `[{"product":{"id":"123456789","display_name":"PRIVATE"}}]`,
		"repeat":    `{"results":[{"product":{"id":"123456789"},"quantity":123456789}]}`,
		"checkout":  `{"cart":{"id":"PRIVATE","lines":[]},"summary":{"total":"65.00","products":"65.00","slot":"0.00"},"customer_phone":"PRIVATE","payment_method":{"id":123456789,"credit_card_number":"PRIVATE"}}`,
	} {
		v, err := scrubResponse(kind, []byte(body))
		b, e := json.Marshal(v)
		if err != nil || e != nil || bytes.Contains(b, []byte("PRIVATE")) || bytes.Contains(b, []byte("123456789")) {
			t.Fatal(kind)
		}
	}
	if _, err := scrubResponse("unknown", []byte("{}")); err == nil {
		t.Fatal("unknown route accepted")
	}
	pdf, err := blankReceipt([]byte("%PDF-1.4\nPRIVATE\n%%EOF"))
	if err != nil || bytes.Contains(pdf, []byte("PRIVATE")) {
		t.Fatal("receipt contents retained")
	}
}
