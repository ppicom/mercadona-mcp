package mercadona

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

type Session struct {
	ID      string `json:"uuid"`
	Token   string `json:"token"`
	Refresh string `json:"refreshToken"`
}

var identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

func (s Session) Valid() bool {
	return identifier.MatchString(s.ID) && s.Token != "" && s.Refresh != "" && !strings.ContainsAny(s.Token, "\r\n")
}

type Store interface {
	Load(context.Context) (Session, error)
	Save(context.Context, Session) error
	Delete(context.Context) error
}

var ErrLoginRequired = errors.New("login_required: use login")

func (c *Client) session(ctx context.Context) (Session, error) {
	if c.Store == nil {
		return Session{}, ErrLoginRequired
	}
	s, e := c.Store.Load(ctx)
	if e != nil {
		return Session{}, e
	}
	if !s.Valid() {
		return Session{}, ErrLoginRequired
	}
	return s, nil
}
func (c *Client) refresh(ctx context.Context, old Session) (Session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, e := c.session(ctx)
	if e != nil {
		return Session{}, e
	}
	if s.ID != old.ID {
		return Session{}, errors.New("account changed")
	}
	if s.Token != old.Token {
		return s, nil
	}
	var v struct {
		ID      string `json:"customer_id"`
		Token   string `json:"access_token"`
		Refresh string `json:"refresh_token"`
	}
	_, e = c.request(ctx, "POST", "auth/tokens/", "", "", map[string]string{"refresh_token": s.Refresh}, &v, false)
	if status(e) == 401 || status(e) == 400 {
		return Session{}, ErrLoginRequired
	}
	if e != nil {
		return Session{}, e
	}
	next := Session{v.ID, v.Token, v.Refresh}
	if !next.Valid() || s.ID != next.ID {
		return Session{}, ErrLoginRequired
	}
	return next, c.Store.Save(ctx, next)
}
func (c *Client) account(ctx context.Context, method, path, wh string, body, out any) error {
	s, e := c.session(ctx)
	if e != nil {
		return e
	}
	send := func() error {
		_, err := c.request(ctx, method, "customers/"+s.ID+"/"+path, wh, s.Token, body, out, method == "GET")
		return err
	}
	e = send()
	if status(e) != 401 {
		return e
	}
	s, e = c.refresh(ctx, s)
	if e != nil {
		return e
	}
	if method != "GET" {
		return errors.New("session renewed, check state before retrying write")
	}
	e = send()
	if status(e) == 401 {
		return ErrLoginRequired
	}
	return e
}
