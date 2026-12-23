package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	native "github.com/zalando/go-keyring"
)

func TestSessionStore(t *testing.T) {
	native.MockInit()
	k := mercadona.Keyring{}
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

func TestChromeCleanup(t *testing.T) {
	if !*chromeSmoke {
		t.Skip("requires local Chrome")
	}
	dir := t.TempDir()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, dir)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	a := app{cfg: config{Chrome: os.Getenv("MERCADONA_CHROME_PATH")}, client: &mercadona.Client{Store: discardSession{}}}
	done := make(chan error, 1)
	go func() { done <- a.login(ctx) }()
	pattern := filepath.Join(dir, "chromedp-runner*")
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	opened := false
	for !opened {
		select {
		case err := <-done:
			t.Fatalf("unexpected login exit: %v", err)
		case <-ticker.C:
			profiles, _ := filepath.Glob(pattern)
			opened = len(profiles) == 1
		case <-ctx.Done():
			t.Fatal("no temporary profile")
		}
	}
	timer := time.AfterFunc(8*time.Second, cancel)
	defer timer.Stop()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Fatal(err)
	}
	if profiles, err := filepath.Glob(pattern); err != nil || len(profiles) != 0 {
		t.Fatal("profile left behind")
	}
}

var chromeSmoke = flag.Bool("chrome-smoke", false, "open an isolated Chrome login window and cancel")

type discardSession struct{ mercadona.Store }

func (discardSession) Save(context.Context, mercadona.Session) error {
	return errors.New("unexpected session")
}
