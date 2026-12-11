//go:build !plan9

package rcexec

// For testing on Unix: the command in a process group of its own, killed as
// a whole.

import (
	"os/exec"
	"strconv"
	"syscall"
)

// DefaultShell is rc from the PATH (plan9port's).
const DefaultShell = "rc"

func newGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

func exitStatus(ee *exec.ExitError) string {
	return "exit " + strconv.Itoa(ee.ExitCode())
}
