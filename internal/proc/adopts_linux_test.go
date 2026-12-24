//go:build linux

package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// On Linux, init, a PID namespace's init and the subreapers adopt orphans;
// an ordinary program doesn't.
func TestAdoptsLinux(t *testing.T) {
	defer func(f func(int) bool) { namespaceInit = f }(namespaceInit)
	namespaceInit = func(pid int) bool { return pid == 7000 }
	for _, tc := range []struct {
		p    model.Process
		want bool
	}{
		{model.Process{PID: 1, Command: "systemd"}, true},
		{model.Process{PID: 1500, Command: "systemd"}, true},
		{model.Process{PID: 3100, Command: "containerd-shim"}, true},
		{model.Process{PID: 3200, Command: "conmon"}, true},
		{model.Process{PID: 7000, Command: "sh"}, true},
		{model.Process{PID: 400, Command: "python3"}, false},
		{model.Process{PID: 401, Command: "bash"}, false},
		// WSL's relay for a terminal session adopts what a shell there left.
		{model.Process{PID: 6065, Command: "Relay(6066)"}, true},
		{model.Process{PID: 402, Command: "Relay(x)"}, false},
		{model.Process{PID: 403, Command: "Relay()"}, false},
	} {
		if got := adopts(tc.p); got != tc.want {
			t.Errorf("adopts(%s, pid %d) = %v, want %v", tc.p.Command, tc.p.PID, got, tc.want)
		}
	}
}
