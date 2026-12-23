package main

import (
	"errors"
	"testing"

	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	native "github.com/zalando/go-keyring"
)

func TestSessionStore(t *testing.T) {
	native.MockInit()
	k := keyring{}
	ctx := t.Context()
	if err := k.Save(ctx, mercadona.Session{}); !errors.Is(err, mercadona.ErrLoginRequired) {
		t.Fatal(err)
	}
	s := mercadona.Session{ID: "test", Token: "sample", Refresh: "rotate"}
	if err := k.Save(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := k.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Load(ctx); !errors.Is(err, mercadona.ErrLoginRequired) {
		t.Fatal(err)
	}
}
