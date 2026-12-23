//go:build linux

package target

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A port free here that processes in networks of their own listen on stays
// not found, and the message names them.
func TestInOwnNetworks(t *testing.T) {
	defer func(p func() []model.OpenPort, l func(int) string) { ownNetworkPorts, processLabel = p, l }(ownNetworkPorts, processLabel)
	processLabel = func(pid int) string { return fmt.Sprintf("app (pid %d)", pid) }
	listener := func(pid int, user string) model.OpenPort {
		return model.OpenPort{PID: pid, Port: 80, State: "LISTEN", Protocol: "TCP", User: user, OwnNetwork: true}
	}
	miss := NotFound("no process listening on port 80")
	const none = "no process listening on port 80"
	// PIDs past the kernel's limit, so none has a parent.
	const a = 1 << 30
	tests := []struct {
		name  string
		ports []model.OpenPort
		want  string
	}{
		{"none", nil, none},
		{"another port", []model.OpenPort{{PID: a, Port: 81, State: "LISTEN"}}, none},
		{"a connection from the port", []model.OpenPort{{PID: a, Port: 80, State: "ESTABLISHED", RemotePort: 9}}, none},
		{"one, on two sockets", []model.OpenPort{listener(a, ""), listener(a, "")},
			none + "; app (pid 1073741824) listens on it in a network of its own, such as a container's (witr --pid 1073741824)"},
		{"several", []model.OpenPort{listener(a, ""), listener(a+1, ""), listener(a+2, ""), listener(a+3, "")},
			none + "; app (pid 1073741824), app (pid 1073741825), app (pid 1073741826) and 1 more listen on it, each in a network of its own, such as a container's (witr --pid <pid>)"},
	}
	ownNetworkPorts = func() []model.OpenPort { return []model.OpenPort{listener(a, "")} }
	if err := inOwnNetworks(80, nil); err != nil {
		t.Errorf("a port found here: %v", err)
	}
	if err := inOwnNetworks(80, ErrSocketOwnerUnknown); err != ErrSocketOwnerUnknown {
		t.Errorf("a port held out of sight here: %v", err)
	}
	for _, tt := range tests {
		ownNetworkPorts = func() []model.OpenPort { return tt.ports }
		err := inOwnNetworks(80, miss)
		if !errors.Is(err, ErrNotFound) || err.Error() != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, err, tt.want)
		}
	}

	// Listeners whose process is out of sight are named by their owner, and
	// never left out for one that isn't.
	hidden := []struct {
		ports          []model.OpenPort
		want, wantSudo string
	}{
		{[]model.OpenPort{listener(0, "root"), listener(0, "root")},
			"; a process of root listens on it in a network of its own, such as a container's", " (sudo may show root's)"},
		{[]model.OpenPort{listener(a, ""), listener(0, "root")},
			"; app (pid 1073741824) and a process of root listen on it, each in a network of its own, such as a container's (witr --pid 1073741824", "; sudo may show root's)"},
	}
	for _, tt := range hidden {
		ownNetworkPorts = func() []model.OpenPort { return tt.ports }
		want := none + tt.want
		if os.Geteuid() != 0 {
			want += tt.wantSudo
		} else if strings.Contains(tt.want, "--pid") {
			want += ")"
		}
		if got := inOwnNetworks(80, miss).Error(); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
