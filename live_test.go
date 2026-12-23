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

func TestLive(t *testing.T) {
	binary := os.Getenv("MERCADONA_TEST_BINARY")
	if binary == "" {
		t.Skip("requires explicit live binary")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	config := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(config, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MERCADONA_CONFIG", config)
	client := mcp.NewClient(&mcp.Implementation{Name: "live", Version: "1"}, nil)
	s, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	list, err := s.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("tools", len(list.Tools))
	for _, call := range []struct{ name, args string }{
		{"set_postal_code", `{"postal_code":"46001"}`},
		{"search_products", `{"queries":["leche"],"limit_per_query":2}`},
		{"list_categories", "{}"},
		{"get_category", `{"category_id":112}`},
		{"get_product", `{"queries":["4241"]}`},
		{"find_alternatives", `{"queries":["4241"]}`},
		{"price_basket", `{"items":[{"product_id":"4241","quantity":"2"}]}`},
		{"set_postal_code", `{"postal_code":"28001"}`},
		{"search_products", `{"queries":["leche"],"limit_per_query":2}`},
	} {
		r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: call.name, Arguments: json.RawMessage(call.args)})
		if err != nil {
			t.Fatal(err)
		}
		if r.IsError {
			t.Error(call.name, r.Content[0].(*mcp.TextContent).Text)
			if call.name == "set_postal_code" {
				return
			}
			continue
		}
		data, _ := json.Marshal(r.StructuredContent)
		var out struct{ Result json.RawMessage }
		if json.Unmarshal(data, &out) != nil || len(out.Result) <= 2 {
			t.Fatal(call.name, "missing output")
		}
		var matches []struct{ Products []json.RawMessage }
		if call.name == "search_products" || call.name == "get_product" || call.name == "find_alternatives" {
			if json.Unmarshal(out.Result, &matches) != nil || len(matches) != 1 || len(matches[0].Products) == 0 {
				t.Error(call.name, string(data))
				continue
			}
		}
		t.Log(call.name, string(data[:min(len(data), 110)]))
	}
}
