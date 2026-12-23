package main

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	native "github.com/zalando/go-keyring"
)

type keyring struct{}

const service = "mercadona-mcp"

var errUnavailable = errors.New("OS credential store unavailable or session too large")

func (keyring) Load(context.Context) (mercadona.Session, error) {
	var s mercadona.Session
	data, err := native.Get(service, "session")
	if errors.Is(err, native.ErrNotFound) {
		return s, mercadona.ErrLoginRequired
	}
	if err != nil {
		return s, errUnavailable
	}
	if json.Unmarshal([]byte(data), &s) != nil || !s.Valid() {
		return mercadona.Session{}, mercadona.ErrLoginRequired
	}
	return s, nil
}

func (k keyring) Save(ctx context.Context, s mercadona.Session) error {
	if !s.Valid() {
		return mercadona.ErrLoginRequired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil || native.Set(service, "session", string(b)) != nil {
		return errUnavailable
	}
	if check, e := k.Load(ctx); e != nil || check != s {
		return errUnavailable
	}
	return nil
}

func (keyring) Delete(context.Context) error {
	if err := native.Delete(service, "session"); err != nil && !errors.Is(err, native.ErrNotFound) {
		return errUnavailable
	}
	return nil
}
