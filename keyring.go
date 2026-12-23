package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/ppicom/mercadona-mcp/internal/mercadona"
	"os/exec"
	"runtime"
	"strings"
)

type keyring struct{}

const service = "mercadona-mcp"

func credentials(ctx context.Context, op string, data []byte) ([]byte, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		args := []string{op + "-generic-password", "-a", "session", "-s", service}
		if op == "find" {
			args = append(args, "-w")
		}
		cmd = exec.CommandContext(ctx, "/usr/bin/security", args...)
		if op == "add" {
			cmd = exec.CommandContext(ctx, "/usr/bin/security", "-i")
			data = []byte("add-generic-password -U -a session -s " + service + " -X " + hex.EncodeToString(data) + "\n")
		}
	case "linux":
		args := map[string][]string{"find": {"lookup"}, "add": {"store", "--label=Mercadona MCP"}, "delete": {"clear"}}[op]
		cmd = exec.CommandContext(ctx, "secret-tool", append(args, "service", service, "account", "session")...)
	case "windows":
		init := `$ErrorActionPreference='Stop'; $vault=New-Object Windows.Security.Credentials.PasswordVault; `
		action := map[string]string{"find": `$cred=$vault.Retrieve('mercadona-mcp','session');$cred.RetrievePassword();[Console]::Write($cred.Password)`, "add": `$vault.Add((New-Object Windows.Security.Credentials.PasswordCredential('mercadona-mcp','session',[Console]::In.ReadToEnd())))`, "delete": `$vault.Remove($vault.Retrieve('mercadona-mcp','session'))`}[op]
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", init+action)
	default:
		return nil, errors.New("unsupported credential store")
	}
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if op == "find" && cmd.ProcessState != nil && (runtime.GOOS == "darwin" && cmd.ProcessState.ExitCode() == 44 || runtime.GOOS == "linux" && stderr.Len() == 0 || runtime.GOOS == "windows" && strings.Contains(stderr.String(), "0x80070490")) {
			return nil, mercadona.LoginRequired
		}
		return nil, errors.New("OS credential store unavailable")
	}
	return bytes.TrimSpace(out), nil
}
func (keyring) Load(ctx context.Context) (mercadona.Session, error) {
	var s mercadona.Session
	data, e := credentials(ctx, "find", nil)
	if e != nil {
		return s, e
	}
	if json.Unmarshal(data, &s) != nil || !s.Valid() {
		return s, mercadona.LoginRequired
	}
	return s, nil
}
func (k keyring) Save(ctx context.Context, s mercadona.Session) error {
	if !s.Valid() {
		return mercadona.LoginRequired
	}
	b, _ := json.Marshal(s)
	if _, e := credentials(ctx, "add", b); e != nil {
		return e
	}
	if check, e := k.Load(ctx); e != nil || s != check {
		return errors.New("session could not be verified in the OS credential store")
	}
	return nil
}
func (keyring) Delete(ctx context.Context) error { _, e := credentials(ctx, "delete", nil); return e }
