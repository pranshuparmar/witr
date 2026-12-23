package proc

import (
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

const conmonTestID = "939294844d39b96682dc8dc61e510fe4fe0f013c2946ed96bc0bac3a316e26b6"

// Podman's conmon names the container it watches; CRI-O's isn't Podman's, and
// another program with such words isn't conmon.
func TestConmonContainer(t *testing.T) {
	podman := "/usr/bin/conmon --api-version 1 -c " + conmonTestID + " -u " + conmonTestID + " -r /usr/bin/crun --exit-dir /run/user/1000/libpod/tmp/exits --exit-command /usr/bin/podman"
	for _, c := range []struct{ command, cmdline, want string }{
		{"conmon", podman, conmonTestID},
		{"/usr/bin/conmon", podman, conmonTestID},
		{"conmon", "/usr/bin/conmon -b /run/containers/storage/x -c " + conmonTestID + " --exit-dir /var/run/crio/exits", ""},
		{"conmon", "/usr/bin/conmon --exit-dir /run/libpod/exits -c short", ""},
		{"conmon", "conmon --version libpod", ""},
		{"vim", podman, ""},
	} {
		if got := conmonContainer(c.command, c.cmdline); got != c.want {
			t.Errorf("conmonContainer(%q, %.40q) = %q, want %q", c.command, c.cmdline, got, c.want)
		}
	}
}

// What runs below conmon is in its container though no cgroup says so; conmon
// itself and what is above it aren't, and a container a cgroup named stays.
func TestMarkConmonContainers(t *testing.T) {
	inspectMu.Lock()
	inspectCache["podman|"+conmonTestID] = cachedInspect{at: time.Now()} // Podman has no such container
	inspectMu.Unlock()
	defer func() {
		inspectMu.Lock()
		delete(inspectCache, "podman|"+conmonTestID)
		inspectMu.Unlock()
	}()
	chain := []model.Process{
		{PID: 1, Command: "systemd"},
		{PID: 10, Command: "conmon", Cmdline: "conmon -c " + conmonTestID + " --exit-dir /run/libpod/exits"},
		{PID: 11, Command: "sh"},
		{PID: 12, Command: "app"},
		{PID: 13, Command: "inner", Container: "docker: inner", ContainerID: "abc", ContainerRuntime: "docker"},
	}
	markConmonContainers(chain)
	for i, want := range []string{"", "", conmonTestID, conmonTestID, "abc"} {
		if chain[i].ContainerID != want {
			t.Errorf("%s: container %q, want %q", chain[i].Command, chain[i].ContainerID, want)
		}
	}
	if p := chain[3]; p.ContainerRuntime != "podman" || p.Container == "" {
		t.Errorf("app: runtime %q, container %q", p.ContainerRuntime, p.Container)
	}
	if p := chain[4]; p.Container != "docker: inner" || p.ContainerRuntime != "docker" {
		t.Errorf("inner: %q (%s), want it left alone", p.Container, p.ContainerRuntime)
	}
}

// A pod's placeholder is known by its name when Podman's inspect fails.
func TestInfraName(t *testing.T) {
	for name, want := range map[string]bool{"2df5b13c4ec3-infra": true, "my-infra": false, "2df5b13c4ec3-infra-2": false, "web": false} {
		if got := infraName.MatchString(name); got != want {
			t.Errorf("infraName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestConmonContainerName(t *testing.T) {
	for _, tt := range []struct {
		cmdline  string
		id, name string
		exec     bool
	}{
		{"/usr/bin/conmon --api-version 1 -c 92a1 -u 92a1 -r /usr/bin/crun -n web --exit-command /usr/bin/podman", "92a1", "web", false},
		{"/usr/bin/conmon --api-version 1 -c 92a1 -u aa58 -r /usr/bin/crun -n web -e --exec-attach", "92a1", "web", true},
		{"/usr/bin/conmon --cid=92a1 --name=web", "92a1", "web", false},
		{"/usr/bin/conmon --version", "", "", false},
	} {
		if id, name, exec := ConmonContainer(tt.cmdline); id != tt.id || name != tt.name || exec != tt.exec {
			t.Errorf("ConmonContainer(%q) = %q, %q, %v, want %q, %q, %v", tt.cmdline, id, name, exec, tt.id, tt.name, tt.exec)
		}
	}
}
