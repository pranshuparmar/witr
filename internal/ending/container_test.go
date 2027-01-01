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
		// Podman gives the time it was made as its start.
		{"created, by Podman", func(c *procpkg.EndedContainer) { c.Runtime, c.FinishedAt = "podman", time.Time{} }, model.EndNotStarted, "it was created, but nothing has started it"},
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
		if tt.state == model.EndNotStarted && !e.StartedAt.IsZero() {
			t.Errorf("%s: started at %v, though nothing has started it", tt.name, e.StartedAt)
		}
	}
}

// Compose on Windows and a witr in WSL, or the other way round, name the same
// container's files as their own system does.
func TestComposeFile(t *testing.T) {
	for _, tt := range []struct{ files, dir, want string }{
		{"/srv/app/compose.yml,/srv/app/compose.override.yml", "/srv/app", "/srv/app/compose.yml"},
		{"/mnt/d/app/compose.yml", "/mnt/d/app", "/mnt/d/app/compose.yml"},
		{`C:\app\compose.yml,C:\app\more.yml`, `C:\app`, `C:\app\compose.yml`},
		{"d:/app/compose.yml", `D:\app`, "d:/app/compose.yml"},
		{`\\server\share\compose.yml`, `C:\app`, `\\server\share\compose.yml`},
		{"compose.yml", "/srv/app/", "/srv/app/compose.yml"},
		{"../compose.yml", "/srv/app", "/srv/compose.yml"},
		{"compose.yml", `C:\app\`, `C:\app\compose.yml`},
		{"compose.yml", "", "compose.yml"},
		{"", "/srv/app", ""},
	} {
		c := dead("cache", func(c *procpkg.EndedContainer) { c.ComposeConfigFile, c.ComposeWorkingDir = tt.files, tt.dir })
		if got := containerEnding(c).File; got != tt.want {
			t.Errorf("%q in %q: %q, want %q", tt.files, tt.dir, got, tt.want)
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

// What a runtime says when a start failed is about that start, not about the
// run before it, whose end isn't when the container went down.
func TestContainerThatCouldNotStartAgain(t *testing.T) {
	const why = "failed to bind host port 0.0.0.0:8099/tcp: address already in use"
	c := dead("web", func(c *procpkg.EndedContainer) { c.ExitCode, c.Error = 128, why })
	e := containerEnding(c)
	if got := chainText(e.Chain); got != "docker couldn't start it: "+why || e.State != model.EndFailed || !e.StartedAt.IsZero() || !e.EndedAt.IsZero() || e.ExitCode != nil {
		t.Errorf("%s: %+v", got, e)
	}
	if len(e.Notes) != 1 || !strings.HasPrefix(e.Notes[0], "docker doesn't say when that was; its last run ended ") {
		t.Errorf("notes: %q", e.Notes)
	}

	old := endedContainers
	defer func() { endedContainers = old }()
	list := []procpkg.EndedContainer{c}
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) { return list, nil }
	down := func(since time.Time) bool { return len(containerEndings(search{since: since}).found) == 1 }
	if !down(c.FinishedAt) || down(c.FinishedAt.Add(time.Hour)) {
		t.Error("one that somebody starts is down since its last run, as far as is known")
	}
	list[0].CreatedAt = c.FinishedAt.Add(2 * time.Hour)
	if r := containerEndings(search{since: c.FinishedAt.Add(time.Hour)}); len(r.found) != 1 || !r.found[0].other.Equal(list[0].CreatedAt) {
		t.Errorf("one that was made after its last run is down since then: %+v", r.found)
	}
	list[0].CreatedAt = time.Time{}
	list[0].RestartPolicy = "always" // docker tried when it started itself
	if r := containerEndings(search{since: c.FinishedAt.Add(time.Hour)}); len(r.found) != 1 || time.Since(r.found[0].other) > time.Minute {
		t.Errorf("one that the runtime starts by itself is down since now: %+v", r.found)
	}
}

// Podman notes the errors of stopping and attaching, too, beside a run that
// ended otherwise.
func TestContainerWithAnOldError(t *testing.T) {
	const why = "given PID did not die within timeout"
	c := dead("web", func(c *procpkg.EndedContainer) { c.Runtime, c.ExitCode, c.Error = "podman", 137, why })
	e := containerEnding(c)
	if got := chainText(e.Chain); got != "redis-server was ended by SIGKILL (exit code 137)" || e.State != model.EndKilled || e.EndedAt.IsZero() {
		t.Errorf("[%s] %s", e.State, got)
	}
	if len(e.Notes) != 1 || !strings.HasSuffix(e.Notes[0], why) {
		t.Errorf("notes: %q", e.Notes)
	}
	for name, set := range map[string]func(*procpkg.EndedContainer){
		"a failed start's code": func(c *procpkg.EndedContainer) { c.ExitCode = 127 },
		"it never ran":          func(c *procpkg.EndedContainer) { c.FinishedAt = time.Time{} },
		"Docker":                func(c *procpkg.EndedContainer) { c.Runtime = "docker" },
	} {
		c := c
		if set(&c); containerEnding(c).State != model.EndFailed {
			t.Errorf("%s isn't a failed start", name)
		}
	}
}

// Of a container that couldn't be asked about, its listing has the exit code.
func TestContainerByItsListingAlone(t *testing.T) {
	for _, tt := range []struct {
		code  int
		state model.EndState
		want  string
	}{
		{1, model.EndFailed, "redis-server exited with code 1"},
		{137, model.EndStopped, "redis-server exited with code 137, as after SIGKILL"},
		{0, model.EndStopped, "docker says it's exited (0) 5 minutes ago"},
	} {
		e := containerEnding(dead("web", func(c *procpkg.EndedContainer) {
			c.Inspected, c.Exited, c.ExitCode, c.Status, c.StartedAt, c.FinishedAt = false, true, tt.code, "Exited (0) 5 minutes ago", time.Time{}, time.Time{}
		}))
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%d: [%s] %s, want [%s] %s", tt.code, e.State, got, tt.state, tt.want)
		}
	}
}

// Where a container's end has no time, witr down goes by what its listing says,
// and one that never ran by when it was made.
func TestEndedAbout(t *testing.T) {
	made := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	ended := made.Add(time.Hour)
	of := func(c procpkg.EndedContainer) procpkg.EndedContainer {
		c.ContainerMatch = &model.ContainerMatch{CreatedAt: made}
		return c
	}
	for _, tt := range []struct {
		name string
		c    procpkg.EndedContainer
		e    model.Ending
		at   time.Time
	}{
		{"known", procpkg.EndedContainer{}, model.Ending{EndedAt: ended}, ended},
		{"by its listing", procpkg.EndedContainer{EndedAbout: ended}, model.Ending{}, ended},
		{"never ran", procpkg.EndedContainer{}, model.Ending{}, made},
		{"its first start failed", procpkg.EndedContainer{Error: "no such file"}, model.Ending{}, made},
		{"waits for its next start", procpkg.EndedContainer{}, model.Ending{State: model.EndRestarting}, time.Now()},
	} {
		if at := endedAbout(of(tt.c), tt.e); at.Sub(tt.at).Abs() > time.Minute {
			t.Errorf("%s: %v, want %v", tt.name, at, tt.at)
		}
	}
}

// The kernel's messages are read only from the start of a container that they
// can explain, and not for one that ended before the time asked about.
func TestKillsFrom(t *testing.T) {
	at := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	c := func(code int, ended time.Time) procpkg.EndedContainer {
		return procpkg.EndedContainer{ContainerMatch: &model.ContainerMatch{StartedAt: ended.Add(-time.Hour)}, ExitCode: code, FinishedAt: ended}
	}
	list := []procpkg.EndedContainer{c(137, at.Add(-72*time.Hour)), c(137, at), c(1, at.Add(-3*time.Hour))}
	if got := killsFrom(list, at.Add(-24*time.Hour)); !got.Equal(at.Add(-time.Hour)) {
		t.Errorf("since yesterday: %v", got)
	}
	if got := killsFrom(list, time.Time{}); !got.Equal(at.Add(-73 * time.Hour)) {
		t.Errorf("any: %v", got)
	}
	if got := killsFrom(list, at.Add(time.Hour)); !got.IsZero() {
		t.Errorf("none: %v", got)
	}
}

// A name that is only signs is in every image and command.
func TestContainersOfSigns(t *testing.T) {
	old := endedContainers
	t.Cleanup(func() { endedContainers = old })
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) {
		return []procpkg.EndedContainer{{ContainerMatch: &model.ContainerMatch{ID: "0123456789ab", Name: "web", Image: "docker.io/library/nginx"}}}, nil
	}
	for name, want := range map[string]int{"/": 0, "./": 0, "nginx": 1} {
		if r := containerEndings(search{name: name}); len(r.found) != want {
			t.Errorf("%s: %+v", name, r.found)
		}
	}
}
