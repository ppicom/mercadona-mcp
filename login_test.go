package main

import (
	"bufio"
	"context"
	"errors"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"io"
	"strings"
	"testing"
)

func TestPipe(t *testing.T) {
	scan := bufio.NewScanner(strings.NewReader("{\"method\":\"event\"}\x00{\"id\":1,\"result\":{\"targetId\":\"tab\"}}\x00"))
	scan.Split(split)
	p := pipe{in: scan, out: io.Discard}
	if id, e := p.call("Target.createTarget", "", nil); id != "tab" || e != nil {
		t.Fatal(id, e)
	}
	if e := (keyring{}).Save(context.Background(), mercadona.Session{}); !errors.Is(e, mercadona.LoginRequired) {
		t.Fatal(e)
	}
}
