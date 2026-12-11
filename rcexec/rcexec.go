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

// Run runs c and waits for it. The output goes to a temporary file, not to
// a pipe: a program the command leaves in the background holds a pipe open
// past the shell's exit, and on Plan 9 nothing ends a read on it (closing
// the descriptor does not; os/exec's WaitDelay waits for the read all the
// same), while rc's & gives such a program a note group of its own, which a
// timeout does not kill. So Run returns when the shell has exited, with what
// was written until then.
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
	out, err := os.CreateTemp("", "rcexec")
	if err != nil {
		return Result{}, err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	cmd := exec.CommandContext(ctx, shell, "-c", c.Script)
	cmd.Dir = c.Dir
	cmd.Stdout = out
	cmd.Stderr = out
	newGroup(cmd)
	if len(c.Env) > 0 {
		if cmd.Env == nil {
			cmd.Env = os.Environ()
		}
		cmd.Env = append(cmd.Env, c.Env...)
	}
	cmd.Cancel = func() error { return killGroup(cmd) }
	// when the group's note does not end the shell, Kill does
	cmd.WaitDelay = 5 * time.Second
	err = cmd.Run()
	r := Result{Output: capped(out)}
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
		} else {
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

const capHalf = 256 << 10

// capped is what f holds now (a program left in the background may write
// on), with the middle cut out past 2*capHalf.
func capped(f *os.File) string {
	st, err := f.Stat()
	if err != nil {
		return ""
	}
	size := st.Size()
	if size <= 2*capHalf {
		b := make([]byte, size)
		n, _ := f.ReadAt(b, 0)
		return string(b[:n])
	}
	head := make([]byte, capHalf)
	tail := make([]byte, capHalf)
	n, _ := f.ReadAt(head, 0)
	m, _ := f.ReadAt(tail, size-capHalf)
	return fmt.Sprintf("%s\n[... %d bytes cut ...]\n%s", head[:n], size-2*capHalf, tail[:m])
}
