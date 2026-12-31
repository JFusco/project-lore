//go:build linux || darwin

package connection

import (
	"errors"
	"os/exec"
	"syscall"
)

// Only the two built-in file tools can run. No shell tool or delegated
// writer is available. Also require the owned process group to be gone.
func runWriter(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Run(); err != nil {
		return err
	}
	if !errors.Is(syscall.Kill(-cmd.Process.Pid, 0), syscall.ESRCH) {
		return errConnection
	}
	return nil
}
