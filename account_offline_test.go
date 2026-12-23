package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	native "github.com/zalando/go-keyring"
)

type recordedRead struct {
	Method, URL, Warehouse string
	Body, Response         json.RawMessage
	Status                 int
}

type accountSamples []recordedRead

func loadAccountSamples(t *testing.T) accountSamples {
	var samples accountSamples
	for _, file := range []string{"reads", "lists", "checkout"} {
		b, err := os.ReadFile("internal/mercadona/testdata/" + file + ".json")
		var steps accountSamples
		if err != nil || json.Unmarshal(b, &steps) != nil {
			t.Fatal("invalid recording", file)
		}
		for _, step := range steps {
			if step.Method == "GET" || step.Method == "PUT" && step.URL == "https://tienda.mercadona.es/api/postal-codes/actions/change-pc/?lang=es" {
				samples = append(samples, step)
			}
		}
	}
	return samples
}

func (samples accountSamples) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		defer func() { _ = r.Body.Close() }()
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
	}
	for _, s := range samples {
		if r.Method != s.Method || r.URL.String() != s.URL {
			continue
		}
		if r.Method == "PUT" {
			var compact bytes.Buffer
			if json.Compact(&compact, s.Body) != nil || !bytes.Equal(body, compact.Bytes()) {
				continue
			}
		}
		raw := []byte(s.Response)
		if r.Header.Get("Accept") == "application/pdf" {
			var err error
			raw, err = os.ReadFile("internal/mercadona/testdata/receipt.pdf")
			if err != nil {
				return nil, err
			}
		}
		h := make(http.Header)
		h.Set("X-Customer-Wh", s.Warehouse)
		return &http.Response{StatusCode: s.Status, Header: h, Body: io.NopCloser(bytes.NewReader(raw))}, nil
	}
	return nil, errors.New("unmatched offline account read")
}

func TestOfflineAccountTools(t *testing.T) {
	if os.Getenv("TEST_ACCOUNT_CHILD") == "yes" {
		native.MockInit()
		k := mercadona.Keyring{}
		if err := k.Save(t.Context(), mercadona.Session{ID: "account", Token: "sample", Refresh: "sample"}); err != nil {
			t.Fatal(err)
		}
		a := app{cfg: config{Receipts: os.Getenv("TEST_RECEIPTS")}, client: &mercadona.Client{Store: k, Transport: loadAccountSamples(t)}}
		if err := a.server().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	dir, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_ACCOUNT_CHILD", "yes")
	t.Setenv("TEST_RECEIPTS", dir)
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOfflineAccountTools$")
	checkAccountTools(t, t.Context(), cmd, dir)
}
