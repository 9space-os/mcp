package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"9front-mcp/rcexec"
)

const maxRcOutput = 30000

func runRc(ctx context.Context, cfg *Config, ss *Session, args json.RawMessage) (string, error) {
	var a struct {
		Command string `json:"command"`
		Dir     string `json:"dir"`
		Timeout int    `json:"timeout"`
	}
	if err := unmarshal(args, &a); err != nil {
		return "", err
	}
	if strings.TrimSpace(a.Command) == "" {
		return "", errors.New("command is empty")
	}
	if r := denied(cfg.Deny.rules(), a.Command, false); r != nil {
		return "", r
	}
	if f := cfg.Deny.file(); f != "" && strings.Contains(a.Command, f) {
		return "", fmt.Errorf("refused: the command names the server's deny list (%s); the user changes it, then reload_deny", f)
	}
	dir := cfg.Dir
	if a.Dir != "" {
		var err error
		if dir, err = resolve(cfg, a.Dir); err != nil {
			return "", err
		}
	}
	if fi, err := os.Stat(dir); err != nil {
		return "", err
	} else if !fi.IsDir() {
		return "", fmt.Errorf("%s is not a directory", dir)
	}
	timeout := 120 * time.Second
	if a.Timeout > 0 {
		timeout = time.Duration(min(a.Timeout, 600)) * time.Second
	}

	c := rcexec.Cmd{Shell: cfg.Shell, Script: a.Command, Dir: dir, Timeout: timeout}
	if cfg.Guard != "" {
		// the guard runs first in the command's own name group, then the
		// command in an rc of its own: a syntax error in it cannot keep
		// the guard from running
		c.Script = cfg.Guard + "exec " + rcexec.Quote(cfg.Shell) + " -c $mcpcmd"
		c.Env = []string{"mcpcmd=" + a.Command}
	}
	r, err := rcexec.Run(ctx, c)
	text := capOutput(r.Output, maxRcOutput)
	if errors.Is(err, rcexec.ErrTimeout) {
		return text, fmt.Errorf("timed out after %v: note group killed", timeout)
	}
	if err != nil {
		return text, err
	}
	status := r.Status
	if text == "" {
		text = "(no output)\n"
	} else if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if status != "" {
		text += "status: " + status + "\n"
	}
	return text, nil
}
