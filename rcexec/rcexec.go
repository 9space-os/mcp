// Package rcexec runs a command line in rc(1) the way a tool of an agent
// needs it on Plan 9: in a note group and a name space of its own, so that a
// timeout kills everything it started and its binds stay its own; with
// stdout and stderr together, kept to the first and the last 256 KB; and with
// the exit status as rc's $status shows it.
//
// Used by 9front-mcp's rc tool and by keen's (tools/keen). On other systems
// (tests) the command gets a process group instead of a note group.
package rcexec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ErrTimeout and ErrCancelled: the command was killed, with its whole group.
var (
	ErrTimeout   = errors.New("timed out: note group killed")
	ErrCancelled = errors.New("cancelled: note group killed")
)

// Cmd is one command line.
type Cmd struct {
	Shell   string        // the shell; DefaultShell when empty
	Script  string        // the command line, run as Shell -c Script
	Dir     string        // the directory it runs in
	Env     []string      // added to the environment (name=value)
	Timeout time.Duration // 0: none beyond the context's
}

// Result is what the command printed (stdout and stderr in the order they
// came, with the middle cut out past 512 KB) and its exit status: "" when it
// succeeded, else the exit string ("rm 123: x: file does not exist").
type Result struct {
	Output string
	Status string
}

// Run runs c and waits for it. A program left in the background keeps the
// output open: Run stops waiting for it 5 seconds after the shell exits.
// When the timeout or the context ends the run, the error is ErrTimeout or
// ErrCancelled and Result holds what came until then.
func Run(ctx context.Context, c Cmd) (Result, error) {
	shell := c.Shell
	if shell == "" {
		shell = DefaultShell
	}
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, shell, "-c", c.Script)
	cmd.Dir = c.Dir
	var out capBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	newGroup(cmd)
	if len(c.Env) > 0 {
		if cmd.Env == nil {
			cmd.Env = os.Environ()
		}
		cmd.Env = append(cmd.Env, c.Env...)
	}
	cmd.Cancel = func() error { return killGroup(cmd) }
	cmd.WaitDelay = 5 * time.Second
	err := cmd.Run()
	r := Result{Output: out.String()}
	switch ctx.Err() {
	case context.DeadlineExceeded:
		return r, ErrTimeout
	case context.Canceled:
		return r, ErrCancelled
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			r.Status = exitStatus(ee)
		} else if !errors.Is(err, exec.ErrWaitDelay) {
			return r, err
		}
	}
	return r, nil
}

// Quote quotes s for rc: in single quotes, a quote inside doubled.
func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// Unquote undoes Quote on a string that is quoted as a whole.
func Unquote(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

// capBuffer keeps the first and the last 256 KB of what is written to it.
type capBuffer struct {
	mu    sync.Mutex
	head  []byte
	tail  []byte
	total int
}

const capHalf = 256 << 10

func (b *capBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n0 := len(p)
	b.total += n0
	if n := capHalf - len(b.head); n > 0 {
		k := min(n, len(p))
		b.head = append(b.head, p[:k]...)
		p = p[k:]
	}
	if len(p) > 0 {
		b.tail = append(b.tail, p...)
		if len(b.tail) > capHalf {
			b.tail = append(b.tail[:0:0], b.tail[len(b.tail)-capHalf:]...)
		}
	}
	return n0, nil
}

func (b *capBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	cut := b.total - len(b.head) - len(b.tail)
	if cut > 0 {
		return fmt.Sprintf("%s\n[... %d bytes cut ...]\n%s", b.head, cut, b.tail)
	}
	return string(b.head) + string(b.tail)
}
