package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// PID 1 named init (FreeBSD, SysV-init Linux) is the init system, not a
// supervisor above every daemon (B12 in the FreeBSD regression).
func TestPID1InitIsNotASupervisor(t *testing.T) {
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 700, PPID: 1, Command: "witre2e-daemon"}}
	if src := detectSupervisor(chain); src != nil {
		t.Errorf("detectSupervisor = %+v, want nil for PID 1's own name", src)
	}
	if src := detect(chain); src.Type == model.SourceSupervisor {
		t.Errorf("detect = %+v, want init's answer, not a supervisor", src)
	}
	// An init that isn't PID 1 (a container's) still counts.
	inner := []model.Process{{PID: 1, Command: "witre2e-root"}, {PID: 40, PPID: 1, Command: "init"}, {PID: 41, PPID: 40, Command: "app"}}
	if src := detectSupervisor(inner); src == nil || src.Name != "init" {
		t.Errorf("detectSupervisor = %+v, want supervisor init for a non-PID-1 init", src)
	}
}

// A jailed process's source is its jail (B13).
func TestJailedProcessIsContainer(t *testing.T) {
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 90, PPID: 1, Command: "sleep", ContainerRuntime: "jail", ContainerID: "3", Container: "jail: web"}}
	src := detectContainer(chain)
	if src == nil || src.Type != model.SourceContainer || src.Name != "jail" {
		t.Errorf("detectContainer = %+v, want container jail", src)
	}
}

// B5 in the FreeBSD regression: an rc.d service runs its program under a name
// with "_" for the program's "-".
func TestServiceNameUnderscoreDash(t *testing.T) {
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 70, PPID: 1, Command: "local-unbound", Service: "local_unbound"}}
	for _, w := range Warnings(chain, 0, model.SourceBsdRc) {
		if w == "Service name and process name do not match" {
			t.Errorf("warning %q for local_unbound running local-unbound", w)
		}
	}
	chain[1].Service = "sshd"
	found := false
	for _, w := range Warnings(chain, 0, model.SourceBsdRc) {
		found = found || w == "Service name and process name do not match"
	}
	if !found {
		t.Error("no warning for service sshd running local-unbound")
	}
}
