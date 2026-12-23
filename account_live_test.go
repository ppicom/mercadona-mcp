package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestAccountReads(t *testing.T) {
	binary := os.Getenv("MERCADONA_ACCOUNT_BINARY")
	if binary == "" {
		t.Skip("requires explicit authenticated binary")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	dir := t.TempDir()
	config := filepath.Join(dir, "config.json")
	if err := os.WriteFile(config, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MERCADONA_CONFIG", config)
	t.Setenv("MERCADONA_RECEIPT_DIR", dir)
	checkAccountTools(t, ctx, exec.CommandContext(ctx, binary), dir)
}

func checkAccountTools(t *testing.T, ctx context.Context, cmd *exec.Cmd, dir string) {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "account-test", Version: "1"}, nil)
	s, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal("failed to connect")
	}
	defer func() { _ = s.Close() }()
	call := func(name string, args map[string]any, out any) {
		t.Helper()
		if args == nil {
			args = map[string]any{}
		}
		r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || r.IsError {
			t.Fatal(name, "failed")
		}
		raw, err := json.Marshal(r.StructuredContent)
		var data struct{ Result json.RawMessage }
		if err != nil || json.Unmarshal(raw, &data) != nil || json.Unmarshal(data.Result, out) != nil {
			t.Fatal(name, "invalid output")
		}
		t.Log(name, "passed")
	}
	var status struct {
		Stored bool `json:"session_stored"`
	}
	call("status", nil, &status)
	if !status.Stored {
		t.Fatal("login required")
	}
	var addresses []struct{ ID int }
	call("list_addresses", nil, &addresses)
	if len(addresses) > 0 {
		var slots []json.RawMessage
		call("list_delivery_slots", map[string]any{"address_id": addresses[0].ID}, &slots)
	}
	var cards []struct{ Ending string }
	call("list_payment_methods", nil, &cards)
	for _, card := range cards {
		if len(card.Ending) > 4 {
			t.Fatal("unmasked card")
		}
	}
	var cart struct{ Lines []json.RawMessage }
	call("get_cart", nil, &cart)
	var lists, regulars []json.RawMessage
	call("get_shopping_lists", nil, &lists)
	call("get_my_regulars", nil, &regulars)
	t.Log("cart lines", len(cart.Lines), "lists", len(lists), "regular products", len(regulars))
	var page struct{ Results []struct{ ID int64 } }
	call("list_orders", map[string]any{"page": 1}, &page)
	if len(page.Results) > 0 {
		args := map[string]any{"order_id": page.Results[0].ID}
		var order struct{ ID int64 }
		call("get_order", args, &order)
		if order.ID != page.Results[0].ID {
			t.Fatal("wrong order")
		}
		var path string
		call("download_receipt", args, &path)
		if filepath.Dir(path) != dir {
			t.Fatal("unexpected receipt location")
		}
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatal("empty receipt")
		}
	}
}
