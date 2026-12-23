package main

import (
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"postal_code":"46001","search_ttl":"9m"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MERCADONA_CONFIG", p)
	t.Setenv("MERCADONA_POSTAL_CODE", "28001")
	c, e := loadConfig()
	if e != nil || c.Postal != "28001" || c.Searches != "9m" || c.Products != "1h" {
		t.Fatal(c, e)
	}
	t.Setenv("MERCADONA_AUTO_ORDER", "true")
	t.Setenv("MERCADONA_MAX_ORDER_EUR", "0.00")
	if _, e = loadConfig(); e == nil {
		t.Fatal("zero limit")
	}
}
func TestStdio(t *testing.T) {
	if os.Getenv("TEST_MCP_CHILD") == "yes" {
		os.Args = os.Args[:1]
		a := app{client: &mercadona.Client{Transport: sampleTransport{}}}
		if a.server().Run(context.Background(), &mcp.StdioTransport{}) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	t.Setenv("TEST_MCP_CHILD", "yes")
	cmd := exec.Command(os.Args[0], "-test.run=^TestStdio$")
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	s, e := client.Connect(t.Context(), &mcp.CommandTransport{Command: cmd}, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = s.Close() }()
	tools, e := s.ListTools(t.Context(), nil)
	if e != nil || len(tools.Tools) != 24 {
		t.Fatal("tool discovery", e)
	}
	for _, tool := range tools.Tools {
		if strings.Contains(tool.Name, "confirm") {
			t.Fatal(tool.Name)
		}
	}
	for _, tc := range []struct{ name, args, want string }{
		{"set_postal_code", `{"postal_code":"46001"}`, "vlc1"},
		{"list_categories", "{}", "Aceite"},
		{"get_category", `{"category_id":112}`, "4241"},
		{"search_products", `{"queries":["leche semidesnatada"]}`, "Leche"},
		{"get_product", `{"queries":["4241"],"verbose":true}`, "ingredients"},
		{"price_basket", `{"items":[{"product_id":"4241","quantity":"2"}]}`, "32.50"},
	} {
		r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tc.name, Arguments: json.RawMessage(tc.args)})
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(r.StructuredContent)
		if r.IsError || !strings.Contains(string(raw), tc.want) {
			t.Fatalf("%s: %.140s", tc.name, r.Content[0].(*mcp.TextContent).Text)
		}
	}
	r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "prepare_checkout", Arguments: map[string]any{"address_id": 1, "slot_id": "slot", "card_id": 1}})
	if err != nil || !r.IsError {
		t.Fatal("expected login requirement", err)
	}
}
