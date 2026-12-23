package tui

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// `witr -i <name>` opens on the process `witr <name>` explains, wherever the
// sort puts it.
func TestNamedProcess(t *testing.T) {
	list := []model.Process{ // by memory, as the list opens
		{PID: 12, PPID: 10, Command: "nginx", Cmdline: "nginx: worker process"},
		{PID: 30, PPID: 1, Command: "mynginx-exporter"},
		{PID: 10, PPID: 1, Command: "nginx", Cmdline: "nginx: master process"},
		{PID: 41, PPID: 40, Command: "node", Cmdline: "node /app/devserver"},
		{PID: 40, PPID: 1, Command: "sh", Cmdline: "sh -c devserver"},
		{PID: 1, PPID: 0, Command: "systemd"},
	}
	for name, want := range map[string]int{"nginx": 10, "NGINX": 10, "devserver": 41, "exporter": 30, "nothing-has-this-name": 0} {
		pid, ok := namedProcess(list, list, name)
		if pid != want || ok != (want != 0) {
			t.Errorf("namedProcess(%q) = %d, %v, want %d", name, pid, ok, want)
		}
	}
}
