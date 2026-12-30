package ending

import (
	"strings"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func dead(name string, set func(*procpkg.EndedContainer)) procpkg.EndedContainer {
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	c := procpkg.EndedContainer{ContainerMatch: &model.ContainerMatch{ID: strings.Repeat("0123456789ab", 6)[:64], Name: name, Runtime: "docker",
		Image: "docker.io/library/redis:7", Command: "/usr/bin/redis-server /etc/redis.conf", State: "exited", StartedAt: at}, Inspected: true, FinishedAt: at.Add(time.Minute)}
	if set != nil {
		set(&c)
	}
	return c
}

func TestContainerEnding(t *testing.T) {
	tests := []struct {
		name  string
		set   func(*procpkg.EndedContainer)
		state model.EndState
		want  string
	}{
		{"finished", nil, model.EndExited, "redis-server finished, with exit code 0"},
		{"failed", func(c *procpkg.EndedContainer) { c.ExitCode = 3 }, model.EndFailed, "redis-server exited with code 3"},
		{"crashed", func(c *procpkg.EndedContainer) { c.ExitCode = 139 }, model.EndCrashed, "redis-server crashed with SIGSEGV (exit code 139)"},
		{"killed", func(c *procpkg.EndedContainer) { c.ExitCode = 137 }, model.EndKilled, "redis-server was ended by SIGKILL (exit code 137)"},
		{"out of memory", func(c *procpkg.EndedContainer) { c.ExitCode, c.OOMKilled, c.Memory = 137, true, 32<<20 }, model.EndKilled,
			"it went over its memory limit of 32 MB → the kernel killed redis-server"},
		{"a helper out of memory", func(c *procpkg.EndedContainer) { c.OOMKilled = true }, model.EndExited, "redis-server finished, with exit code 0"},
		{"created", func(c *procpkg.EndedContainer) { c.StartedAt, c.FinishedAt = time.Time{}, time.Time{} }, model.EndNotStarted, "it was created, but nothing has started it"},
		{"couldn't start", func(c *procpkg.EndedContainer) {
			c.StartedAt, c.FinishedAt, c.Error = time.Time{}, time.Time{}, "endpoint x ("+strings.Repeat("ab", 32)+"): port is already allocated"
		}, model.EndFailed, "docker couldn't start it: endpoint x (abababababab): port is already allocated"},
		{"restarting", func(c *procpkg.EndedContainer) { c.ExitCode, c.State = 1, "restarting" }, model.EndRestarting,
			"redis-server exited with code 1 → docker waits before it starts it again"},
		{"not inspected", func(c *procpkg.EndedContainer) { c.Inspected, c.Runtime, c.Status = false, "lxc", "STOPPED" }, model.EndStopped, "lxc says it's stopped"},
	}
	for _, tt := range tests {
		e := containerEnding(dead("cache", tt.set))
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
	}
}

func TestContainerStoppedBy(t *testing.T) {
	kill := func(sig string) procpkg.ContainerEvent { return procpkg.ContainerEvent{Action: "kill", Signal: sig} }
	tests := []struct {
		name   string
		code   int
		events []procpkg.ContainerEvent
		state  model.EndState
		want   string
	}{
		{"nobody", 1, []procpkg.ContainerEvent{{Action: "die"}}, model.EndFailed, "redis-server exited with code 1"},
		{"stop", 0, []procpkg.ContainerEvent{kill("15"), {Action: "die"}, {Action: "stop"}}, model.EndStopped, "docker was asked to stop it → redis-server exited with code 0"},
		{"stop, too slow", 137, []procpkg.ContainerEvent{kill("15"), kill("9"), {Action: "stop"}}, model.EndStopped,
			"docker was asked to stop it → redis-server didn't stop in time, and was killed"},
		{"kill", 137, []procpkg.ContainerEvent{kill("9"), {Action: "die"}}, model.EndKilled, "docker was asked to send it SIGKILL → redis-server exited with code 137, as after SIGKILL"},
		{"kill with a name", 143, []procpkg.ContainerEvent{kill("SIGTERM")}, model.EndStopped, "docker was asked to send it SIGTERM → redis-server exited with code 143, as after SIGTERM"},
		{"memory", 1, []procpkg.ContainerEvent{{Action: "oom"}, {Action: "die"}}, model.EndFailed, "something in it ran out of memory → redis-server exited with code 1"},
		{"memory, but it finished", 0, []procpkg.ContainerEvent{{Action: "oom"}, {Action: "die"}}, model.EndExited, "redis-server finished, with exit code 0"},
		{"asked to read its settings", 139, []procpkg.ContainerEvent{kill("1"), {Action: "die"}}, model.EndCrashed, "redis-server crashed with SIGSEGV (exit code 139)"},
		{"ended by such a signal", 129, []procpkg.ContainerEvent{kill("SIGHUP"), {Action: "die"}}, model.EndStopped, "docker was asked to send it SIGHUP → redis-server exited with code 129, as after SIGHUP"},
	}
	for _, tt := range tests {
		c := dead("cache", func(c *procpkg.EndedContainer) { c.ExitCode = tt.code })
		e := containerEnding(c)
		stoppedBy(&e, c, tt.events)
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
	}
}

func TestContainerSearch(t *testing.T) {
	old := endedContainers
	defer func() { endedContainers = old }()
	list := []procpkg.EndedContainer{
		dead("shop-cache-1", func(c *procpkg.EndedContainer) { c.ExitCode, c.ComposeService, c.HostPorts = 1, "cache", []int{6379} }),
		dead("job", func(c *procpkg.EndedContainer) { c.Image = "example.com/tools/backup@sha256:12" }),
	}
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) {
		return list, &procpkg.RuntimeDeniedError{Runtimes: []string{"docker"}}
	}

	r := containerEndings(search{name: "cache"})
	if len(r.notes) != 1 || !strings.HasPrefix(r.notes[0], "Some containers weren't read: no access to docker") {
		t.Errorf("notes: %q", r.notes)
	}
	if r.found[0].match != matchExact || r.found[1].match != matchPart {
		t.Errorf("matches: %d, %d", r.found[0].match, r.found[1].match)
	}
	if r := containerEndings(search{name: "backup"}); r.found[1].match != matchExact {
		t.Errorf("an image's name: %d", r.found[1].match)
	}
	if r := containerEndings(search{since: list[0].StartedAt}); len(r.found) != 1 || r.found[0].Name != "shop-cache-1" {
		t.Errorf("what is down: %+v", r.found)
	}
	// What the kernel killed in "job", which ended without an error, or was
	// stopped, isn't down either; what it killed in a container that is up is.
	list[0].ID, list[1].ID = strings.Repeat("a", 64), strings.Repeat("b", 64)
	killed := func(id string) found { return found{Ending: model.Ending{Name: "worker"}, inside: id} }
	up := strings.Repeat("c", 64)
	in := results{found: []found{killed(list[0].ID), killed(list[1].ID), killed(up), killed("")}}
	if r := in.with(containerEndings(search{since: list[0].StartedAt})); len(r.found) != 3 || r.found[0].inside != up || r.found[1].inside != "" || r.found[2].Name != "shop-cache-1" {
		t.Errorf("killed in containers: %+v", r.found)
	}
	if r := containerEndings(search{since: list[0].FinishedAt.Add(time.Hour)}); len(r.found) != 0 {
		t.Errorf("what is down since later: %+v", r.found)
	}
	if r := containerEndings(search{pid: 5}); len(r.found) != 0 {
		t.Errorf("a PID: %+v", r.found)
	}
	p := containerPorts(6379)
	if len(p.found) != 1 || p.found[0].Notes[0] != "It publishes port 6379 when it runs" {
		t.Errorf("a port: %+v", p.found)
	}
}
