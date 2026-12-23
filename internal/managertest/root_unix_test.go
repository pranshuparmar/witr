//go:build !windows

package managertest

import (
	"os"
	"os/exec"
	"sync"
)

func isRoot() bool { return os.Geteuid() == 0 }

// canRoot reports whether commands can run as root without asking anyone.
var canRoot = sync.OnceValue(func() bool {
	return isRoot() || exec.Command("sudo", "-n", "true").Run() == nil
})

func rootCommand(args ...string) *exec.Cmd {
	if isRoot() {
		return exec.Command(args[0], args[1:]...)
	}
	return exec.Command("sudo", append([]string{"-n"}, args...)...)
}
