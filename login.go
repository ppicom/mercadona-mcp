package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const loginURL = "https://tienda.mercadona.es/authenticate-user"
const readSession = `location.origin === "https://tienda.mercadona.es" ? localStorage.getItem("MO-user") : null`

type pipe struct {
	in  *bufio.Scanner
	out io.Writer
	id  int
}

func (p *pipe) call(method, session string, params any) (string, error) {
	p.id++
	msg := map[string]any{"method": method, "id": p.id, "params": params}
	if session != "" {
		msg["sessionId"] = session
	}
	data, _ := json.Marshal(msg)
	if _, e := p.out.Write(append(data, 0)); e != nil {
		return "", errors.New("Chrome disconnected")
	}
	for p.in.Scan() {
		var r struct {
			ID     int
			Error  any
			Result struct {
				TargetID, SessionID string
				Result              struct{ Value string }
			}
		}
		if json.Unmarshal(p.in.Bytes(), &r) != nil || r.ID != p.id {
			continue
		}
		if r.Error != nil {
			return "", errors.New("Chrome rejected login operation")
		}
		switch method {
		case "Target.createTarget":
			return r.Result.TargetID, nil
		case "Target.attachToTarget":
			return r.Result.SessionID, nil
		}
		return r.Result.Result.Value, nil
	}
	return "", errors.New("Chrome login interrupted")
}
func split(data []byte, _ bool) (int, []byte, error) {
	for i, b := range data {
		if b == 0 {
			return i + 1, data[:i], nil
		}
	}
	return 0, nil, nil
}
func (a *app) login(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	defer cancel()
	dir, e := os.MkdirTemp("", "mercadona-login-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	path := a.cfg.Chrome
	if path == "" {
		if runtime.GOOS == "darwin" {
			path = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
		} else {
			path = "google-chrome"
		}
	}
	if runtime.GOOS == "windows" {
		if a.cfg.Chrome == "" {
			path = os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`
		}
	}
	read, send, e := os.Pipe()
	if e != nil {
		return e
	}
	defer read.Close()
	defer send.Close()
	receive, write, e := os.Pipe()
	if e != nil {
		return e
	}
	defer receive.Close()
	defer write.Close()
	cmd := exec.CommandContext(ctx, path, "--user-data-dir="+dir, "--remote-debugging-pipe", "--no-first-run", "--no-default-browser-check", "about:blank")
	if e := connectPipe(cmd, read, write); e != nil {
		return e
	}
	if cmd.Start() != nil {
		return errors.New("cannot start Chrome, check MERCADONA_CHROME_PATH")
	}
	read.Close()
	write.Close()
	defer func() {
		send.Close()
		timer := time.AfterFunc(2*time.Second, func() { cmd.Process.Kill() })
		defer timer.Stop()
		cmd.Wait()
	}()
	scanner := bufio.NewScanner(receive)
	scanner.Split(split)
	scanner.Buffer(nil, 1<<20)
	p := pipe{in: scanner, out: send}
	id, e := p.call("Target.createTarget", "", map[string]string{"url": loginURL})
	if e != nil {
		return e
	}
	session, e := p.call("Target.attachToTarget", "", map[string]any{"targetId": id, "flatten": true})
	if e != nil {
		return e
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		raw, err := p.call("Runtime.evaluate", session, map[string]any{"expression": readSession, "returnByValue": true})
		if err != nil {
			return err
		}
		var s mercadona.Session
		if json.Unmarshal([]byte(raw), &s) == nil && s.Valid() {
			return a.client.Store.Save(ctx, s)
		}
	}
}
