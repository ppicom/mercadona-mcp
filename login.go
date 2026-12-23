package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

const loginURL = "https://tienda.mercadona.es/authenticate-user"
const readSession = `location.origin === "https://tienda.mercadona.es" ? localStorage.getItem("MO-user") || "" : ""`

func (a *app) login(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	defer cancel()
	opts := []chromedp.ExecAllocatorOption{chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck, chromedp.Flag("disable-sync", true)}
	if a.cfg.Chrome != "" {
		opts = append(opts, chromedp.ExecPath(a.cfg.Chrome))
	}
	allocator, stop := chromedp.NewExecAllocator(ctx, opts...)
	defer stop()
	quiet := func(string, ...any) {}
	tab, closeTab := chromedp.NewContext(allocator, chromedp.WithLogf(quiet), chromedp.WithErrorf(quiet))
	defer closeTab()
	nav, err := chromedp.Call(tab, page.Navigate, page.NavigateParams{URL: loginURL})
	if err != nil || nav.ErrorText != "" {
		return errors.New("cannot open Mercadona login, check Chrome and connectivity")
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-tab.Done():
			return errors.New("interactive login interrupted or timed out")
		case <-ticker.C:
			raw, err := chromedp.Run(tab, chromedp.Evaluate[string](readSession))
			var s mercadona.Session
			if err == nil && json.Unmarshal([]byte(raw), &s) == nil && s.Valid() {
				return a.client.Store.Save(ctx, s)
			}
		}
	}
}
