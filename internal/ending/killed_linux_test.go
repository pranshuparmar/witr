//go:build linux

package ending

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// What the kernel killed in a container is that container's, by its name, and
// is over when that container runs it again, not when another one runs a
// program of the same name.
func TestKilledInContainer(t *testing.T) {
	oldList, oldIn, oldAny, oldNamed := listProcesses, containerProcesses, inContainer, listedContainer
	t.Cleanup(func() {
		listProcesses, containerProcesses, inContainer, listedContainer = oldList, oldIn, oldAny, oldNamed
	})
	inContainer = func(pid int) bool { return pid != 8 }
	web, shop := strings.Repeat("ab12", 16), strings.Repeat("cd34", 16)
	at := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	proc := func(pid int, name string, after time.Duration) model.Process {
		return model.Process{PID: pid, Command: name, Cmdline: "/usr/bin/" + name, StartedAt: at.Add(after)}
	}
	listedContainer = func(id string) *model.ContainerMatch {
		if id == web {
			return &model.ContainerMatch{ID: web, Name: "web", Runtime: "docker"}
		}
		return nil
	}
	short := "container " + web[:12]
	for _, tt := range []struct {
		name  string
		id    string
		in    []model.Process // the processes of the container
		other []model.Process // and those of others
		under string          // "" when it's over
	}{
		{"another container's runs", web, []model.Process{proc(1, "main", -time.Hour)}, []model.Process{proc(9, "worker", time.Minute)}, "container web (docker)"},
		{"it runs again", web, []model.Process{proc(1, "main", -time.Hour), proc(2, "worker", time.Minute)}, nil, ""},
		{"the container runs again", web, []model.Process{proc(1, "main", time.Minute)}, nil, ""},
		{"the container is gone, nothing else runs it", web, nil, nil, "container web (docker)"},
		{"the container is gone, a new one runs it", web, nil, []model.Process{proc(9, "worker", time.Minute)}, ""},
		{"the container is gone, a program outside containers has the name", web, nil, []model.Process{proc(8, "worker", time.Minute)}, "container web (docker)"},
		{"a container nobody lists", shop, []model.Process{proc(1, "main", -time.Hour)}, nil, "container " + shop[:12]},
	} {
		listProcesses = func() ([]model.Process, error) { return slices.Concat(tt.in, tt.other), nil }
		containerProcesses = func(inside string, _ []model.Process) []model.Process {
			if inside != tt.id {
				t.Errorf("%s: asked for the processes of %q", tt.name, inside)
			}
			return tt.in
		}
		group := "/system.slice/docker-" + tt.id + ".scope"
		m := machine{oom: []oomKill{{pid: 500, name: "worker", group: group, limit: group, at: at}}}
		found := results{found: m.processes(search{since: at.Add(-time.Hour)}, nil, map[int]bool{}, false)}.nameContainers().found
		if len(found) == 0 {
			if tt.under != "" {
				t.Errorf("%s: it isn't listed", tt.name)
			}
			continue
		}
		e := found[0].Ending
		if tt.under == "" || e.Under != tt.under || chainText(e.Chain) != tt.under+" went over its memory limit → the kernel killed worker (pid 500)" {
			t.Errorf("%s: under %q, %s; want %q", tt.name, e.Under, chainText(e.Chain), tt.under)
		}
	}
	// A crash has its container from systemd-coredump.
	listProcesses = func() ([]model.Process, error) { return nil, nil }
	containerProcesses = func(string, []model.Process) []model.Process { return nil }
	m := machine{faults: []fault{{pid: 7, name: "app", signal: "SIGSEGV", unit: "docker-" + web + ".scope", at: at, fromCoredumpctl: true}}}
	if f := m.processes(search{since: at.Add(-time.Hour)}, nil, map[int]bool{}, false); len(f) != 1 || f[0].Under != short || f[0].inside != web {
		t.Errorf("a crash: %+v", f)
	}
}

func TestInContainer(t *testing.T) {
	old := readCgroup
	t.Cleanup(func() { readCgroup = old })
	id := strings.Repeat("ab12", 16)
	for group, want := range map[string]bool{
		"0::/system.slice/docker-" + id + ".scope\n":                           true,
		"12:pids:/docker/" + id + "\n11:cpu:/docker/" + id + "\n0::/\n":        true,
		"0::/lxc.payload.web/system.slice/cron.service\n":                      true,
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/x.scope\n": false,
		"0::/machine.slice/libpod-conmon-" + id + ".scope\n":                   false,
		"0::/\n": false,
		"":       false,
	} {
		readCgroup = func(int) (string, error) { return group, nil }
		if got := inContainer(1); got != want {
			t.Errorf("%q: %v, want %v", group, got, want)
		}
	}
}
