package rcexec

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The tests run under /bin/sh on Unix: Run's work (groups, timeouts, the
// output's cap, the status) does not depend on the shell.

func TestQuote(t *testing.T) {
	if got := Quote("it's"); got != "'it''s'" {
		t.Errorf("Quote: %s", got)
	}
	if got := Unquote("'rm 269: x ''/y'''"); got != "rm 269: x '/y'" {
		t.Errorf("Unquote: %s", got)
	}
	if got := Unquote("rm 269: x"); got != "rm 269: x" {
		t.Errorf("Unquote of an unquoted string: %s", got)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	r, err := Run(context.Background(), Cmd{Shell: "/bin/sh", Script: "pwd; echo err >&2; echo $X", Dir: dir, Env: []string{"X=y"}})
	if err != nil || r.Output != dir+"\nerr\ny\n" || r.Status != "" {
		t.Fatalf("Run: %q %q %v", r.Output, r.Status, err)
	}
	r, err = Run(context.Background(), Cmd{Shell: "/bin/sh", Script: "exit 3"})
	if err != nil || r.Status != "exit 3" {
		t.Fatalf("status: %q %v", r.Status, err)
	}
}

func TestRunTimeoutKillsGroup(t *testing.T) {
	start := time.Now()
	r, err := Run(context.Background(), Cmd{Shell: "/bin/sh", Script: "echo before; sleep 30 & sleep 30", Timeout: time.Second})
	if !errors.Is(err, ErrTimeout) || r.Output != "before\n" {
		t.Fatalf("timeout: %q %v", r.Output, err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("timeout took %v: the background sleep was not killed", d)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(200 * time.Millisecond); cancel() }()
	if _, err := Run(ctx, Cmd{Shell: "/bin/sh", Script: "sleep 30"}); !errors.Is(err, ErrCancelled) {
		t.Fatalf("cancel: %v", err)
	}
}

// A program left in the background outside the group (rc's & on Plan 9;
// setsid here) holds the output open; Run returns at the shell's exit.
func TestRunBackgroundOutsideGroup(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no setsid")
	}
	start := time.Now()
	r, err := Run(context.Background(), Cmd{Shell: "/bin/sh", Script: "echo a; setsid sleep 5 & echo b"})
	if err != nil || r.Output != "a\nb\n" {
		t.Fatalf("Run: %q %v", r.Output, err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("Run took %v: it waited for the background program", d)
	}
}

func TestRunCapsOutput(t *testing.T) {
	r, err := Run(context.Background(), Cmd{Shell: "/bin/sh", Script: "head -c 1000000 /dev/zero | tr '\\0' x"})
	if err != nil || !strings.Contains(r.Output, "bytes cut") || len(r.Output) > 2*capHalf+100 {
		t.Fatalf("cap: %d bytes, %v", len(r.Output), err)
	}
}
