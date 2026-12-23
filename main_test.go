package main

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"os"
	"os/exec"
	"path/filepath"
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
		if run() != nil {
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
	if _, e = s.ListTools(t.Context(), nil); e != nil {
		t.Fatal(e)
	}
}
