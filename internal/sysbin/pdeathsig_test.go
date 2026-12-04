//go:build linux || freebsd

package sysbin

import (
	"os/exec"
	"syscall"
	"testing"
)

// Out of witr's process group, a program run as a user ends with witr, as a
// Ctrl-C would have ended it.
func TestRunAsDiesWithWitr(t *testing.T) {
	cmd := exec.Command("true")
	RunAs(cmd, 1000, 1000, "pat", "/home/pat")
	if cmd.SysProcAttr.Pdeathsig != syscall.SIGKILL {
		t.Errorf("Pdeathsig = %v, want SIGKILL", cmd.SysProcAttr.Pdeathsig)
	}
}
