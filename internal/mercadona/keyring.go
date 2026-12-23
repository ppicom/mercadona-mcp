package mercadona

import (
	"context"
	"encoding/json"
	"errors"

	native "github.com/zalando/go-keyring"
)

type Keyring struct{}

const service = "mercadona-mcp"

var errUnavailable = errors.New("OS credential store unavailable or session too large")

func (Keyring) Load(context.Context) (Session, error) {
	var s Session
	data, err := native.Get(service, "session")
	if errors.Is(err, native.ErrNotFound) {
		return s, ErrLoginRequired
	}
	if err != nil {
		return s, errUnavailable
	}
	if json.Unmarshal([]byte(data), &s) != nil || !s.Valid() {
		return Session{}, ErrLoginRequired
	}
	return s, nil
}

func (k Keyring) Save(ctx context.Context, s Session) error {
	if !s.Valid() {
		return ErrLoginRequired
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

func (Keyring) Delete(context.Context) error {
	if err := native.Delete(service, "session"); err != nil && !errors.Is(err, native.ErrNotFound) {
		return errUnavailable
	}
	return nil
}
