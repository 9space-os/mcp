package rcexec

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// DefaultShell is rc.
const DefaultShell = "/bin/rc"

// newGroup gives the command a note group of its own, so that a timeout
// kills everything it started, and a copy of the name space, so that its
// binds and mounts stay its own.
//
// The environment goes without rc's functions (fn#name): they are the
// caller's shell's (sigexit & co.), not the command's. (Go before
// 9space's Go's patch 0006 (toolchain/go) also wrote them back to /env with a NUL at the
// end, which rc cannot parse: "/env/fn#sigexit:1: syntax error".)
func newGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Rfork: syscall.RFNOTEG | syscall.RFNAMEG}
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "fn#") {
			env = append(env, e)
		}
	}
	cmd.Env = env
}

func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := os.WriteFile("/proc/"+strconv.Itoa(cmd.Process.Pid)+"/notepg", []byte("kill"), 0)
	if err != nil {
		return cmd.Process.Kill()
	}
	return nil
}

// exitStatus is the process's exit string, as rc's $status shows it. Go
// before 9space's Go's patch 0006 (toolchain/go) leaves the wait message's quoting on it
// (in single quotes, a quote inside doubled); a message itself starts with
// the program's name, never with a quote.
func exitStatus(ee *exec.ExitError) string {
	if w, ok := ee.Sys().(*syscall.Waitmsg); ok && w.Msg != "" {
		return Unquote(w.Msg)
	}
	return ee.String()
}
