package source

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// baseProc returns a benign process record that produces no warnings by
// itself. Tests mutate one field at a time to exercise individual rules.
func baseProc() model.Process {
	return model.Process{
		PID:        1234,
		Command:    "nginx",
		User:       "www-data",
		StartedAt:  time.Now().Add(-1 * time.Hour),
		WorkingDir: "/var/www",
		Health:     "healthy",
	}
}

// wrap forces Warnings to use a known source type so we don't depend on
// the platform-specific Detect() and its real-system probing.
func wrap(p model.Process) []string {
	parent := baseProc()
	parent.PID = 1
	parent.Command = "systemd"
	return Warnings([]model.Process{parent, p}, 0, model.SourceSystemd)
}

// notes is wrap for Notes.
func notes(p model.Process) []string {
	return Notes([]model.Process{p}, model.SourceSystemd)
}

func contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if strings.Contains(h, needle) {
			return true
		}
	}
	return false
}

// What is wrong is a warning; what is normal for many healthy processes is a
// note, so it doesn't make witr exit 1.
func TestWarningsAndNotes(t *testing.T) {
	t.Parallel()

	with := func(change func(*model.Process)) model.Process {
		p := baseProc()
		change(&p)
		return p
	}
	stopped := with(func(p *model.Process) { p.Health = "stopped" })
	stoppedWarning, stoppedNote := "Process is stopped (T state)", ""
	if runtime.GOOS == "windows" { // Windows suspends its own background apps
		stoppedWarning, stoppedNote = "", "suspended (all its threads are paused)"
	}
	listener := []model.Socket{{Address: "0.0.0.0", Port: 443, State: "LISTEN"}}
	tests := []struct {
		name          string
		p             model.Process
		warning, note string
	}{
		{"nothing", baseProc(), "", ""},
		{"zombie", with(func(p *model.Process) { p.Health = "zombie" }), "Process is a zombie (defunct)", ""},
		{"stopped", stopped, stoppedWarning, stoppedNote},
		{"deleted binary", with(func(p *model.Process) { p.ExeDeleted = true }), "Process is running from a deleted binary (potential library injection or pending update)", ""},
		{"CPU time", with(func(p *model.Process) { p.Health = "high-cpu" }), "", "over 2h of CPU time used"},
		{"memory", with(func(p *model.Process) { p.Health = "high-mem" }), "", "over 1 GB of memory in use"},
		{"root", with(func(p *model.Process) { p.User = "root" }), "", "running as root"},
		// Root has every capability anyway.
		{"root's capabilities", with(func(p *model.Process) { p.User = "root"; p.Capabilities = []string{"CAP_SYS_ADMIN"} }), "", "running as root"},
		{"capabilities", with(func(p *model.Process) {
			p.Capabilities = []string{"CAP_NET_BIND_SERVICE", "CAP_SYS_PTRACE", "CAP_SYS_ADMIN"}
		}), "", "elevated capabilities (CAP_SYS_PTRACE, CAP_SYS_ADMIN)"},
		{"ordinary capability", with(func(p *model.Process) { p.Capabilities = []string{"CAP_NET_BIND_SERVICE"} }), "", ""},
		{"all interfaces", with(func(p *model.Process) { p.Sockets = listener }), "", "listening on all interfaces"},
		{"a normal sshd", with(func(p *model.Process) { p.Command, p.User, p.WorkingDir, p.Sockets = "sshd", "root", "/", listener }), "", "running as root, listening on all interfaces"},
		{"age", with(func(p *model.Process) { p.StartedAt = time.Now().Add(-100 * 24 * time.Hour) }), "", "running for over 90 days"},
		// Unreadable (a protected Windows process), not ancient: issue #205.
		{"unknown start time", with(func(p *model.Process) { p.StartedAt = time.Time{} }), "", ""},
		{"no healthcheck", with(func(p *model.Process) { p.ContainerHealthcheck = "absent" }), "", "no container healthcheck"},
		{"a healthcheck", with(func(p *model.Process) { p.ContainerHealthcheck = "present" }), "", ""},
	}
	for _, tt := range tests {
		if got := strings.Join(wrap(tt.p), ", "); got != tt.warning {
			t.Errorf("%s: warnings %q, want %q", tt.name, got, tt.warning)
		}
		if got := strings.Join(notes(tt.p), ", "); got != tt.note {
			t.Errorf("%s: notes %q, want %q", tt.name, got, tt.note)
		}
	}
}

func TestWarningsUnknownSupervisor(t *testing.T) {
	t.Parallel()

	p := baseProc()
	got := Warnings([]model.Process{p}, 0, model.SourceUnknown)
	if !contains(got, "No known supervisor") {
		t.Errorf("expected unknown-supervisor warning, got: %v", got)
	}
}

func TestUntraced(t *testing.T) {
	t.Parallel()
	if !Untraced(model.SourceUnknown) {
		t.Errorf("Untraced(unknown) = %v on %s", Untraced(model.SourceUnknown), runtime.GOOS)
	}
	if Untraced(model.SourceSystemd) {
		t.Error("a known source is traced")
	}
}

func TestNotesTemporaryWorkingDirs(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{"/tmp", "/var/tmp", "/private/tmp", "/private/var/tmp"} {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.WorkingDir = dir
			if !contains(notes(p), "working directory") {
				t.Errorf("expected a note for %q, got: %v", dir, notes(p))
			}
		})
	}
}

// "/" is where service managers start jobs and daemons settle, so it is only
// unusual for something started by hand.
func TestNotesRootWorkingDir(t *testing.T) {
	t.Parallel()

	parent := baseProc()
	parent.PID = 1
	p := baseProc()
	p.WorkingDir = "/"
	for st, want := range map[model.SourceType]bool{
		model.SourceSystemd: false, model.SourceLaunchd: false, model.SourceBsdRc: false,
		model.SourceInit: false, model.SourceWindowsService: false,
		model.SourceShell: true, model.SourceSSH: true, model.SourceCron: true,
	} {
		got := contains(Notes([]model.Process{parent, p}, st), "working directory")
		if got != want {
			t.Errorf("source %s, working dir /: noted %v, want %v", st, got, want)
		}
	}
	// sshd's own processes for a session stay in "/"; what the login runs
	// there is still worth a note, and so is an sshd run from /tmp.
	for command, want := range map[string]bool{"sshd": false, "sshd-session": false, "sshd-session: alice@pts/0": false, "sshd-auth": false, "bash": true} {
		p.Command, p.WorkingDir = command, "/"
		got := contains(Notes([]model.Process{parent, p}, model.SourceSSH), "working directory")
		if got != want {
			t.Errorf("%s in /: noted %v, want %v", command, got, want)
		}
		p.WorkingDir = "/tmp"
		if !contains(Notes([]model.Process{parent, p}, model.SourceSSH), "working directory") {
			t.Errorf("%s in /tmp: no note", command)
		}
	}
	p = baseProc()
	for _, dir := range []string{"/private", "/srv/tmp", ""} {
		p.WorkingDir = dir
		if contains(notes(p), "working directory") {
			t.Errorf("working dir %q should have no note", dir)
		}
	}
}

func TestWarningsOrphaned(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("unknown sources are not warned about on Windows")
	}

	parent := baseProc()
	parent.PID = 1
	p := baseProc()
	p.ParentExited = true
	got := Warnings([]model.Process{parent, p}, 0, model.SourceUnknown)
	if !contains(got, "Original parent process has exited") || contains(got, "No known supervisor") {
		t.Errorf("an orphan with no traceable source should get the orphan warning only, got: %v", got)
	}
}

func TestExplainsOrphan(t *testing.T) {
	t.Parallel()

	shellBelow := []model.Process{{PID: 250, Command: "bash"}, {PID: 300, Command: "sleep"}}
	targetOnly := []model.Process{{PID: 300, Command: "sleep"}}
	tests := []struct {
		name  string
		src   model.Source
		below []model.Process
		want  bool
	}{
		{"container", model.Source{Type: model.SourceContainer, Name: "docker"}, targetOnly, true},
		{"systemd service", model.Source{Type: model.SourceSystemd, Name: "cron.service"}, targetOnly, true},
		{"login session scope", model.Source{Type: model.SourceSystemd, Name: "session-2.scope"}, targetOnly, true},
		{"app launch scope", model.Source{Type: model.SourceSystemd, Name: "app-gnome-firefox-4242.scope"}, targetOnly, true},
		{"init.scope", model.Source{Type: model.SourceSystemd, Name: "init.scope"}, targetOnly, false},
		{"user manager", model.Source{Type: model.SourceSystemd, Name: "user@1000.service"}, targetOnly, false},
		{"launchd job", model.Source{Type: model.SourceLaunchd, Name: "com.example.agent"}, targetOnly, true},
		{"bare launchd", model.Source{Type: model.SourceLaunchd, Name: "launchd"}, targetOnly, false},
		{"rc service from pidfile", model.Source{Type: model.SourceBsdRc, Name: "nginx", Details: map[string]string{"service": "nginx"}}, targetOnly, true},
		{"rc guess from parent", model.Source{Type: model.SourceBsdRc, Name: "sleep"}, targetOnly, false},
		{"shell that started it", model.Source{Type: model.SourceShell, Name: "bash"}, shellBelow, true},
		{"shell above the cut", model.Source{Type: model.SourceShell, Name: "bash"}, targetOnly, false},
		{"init", model.Source{Type: model.SourceInit, Name: "systemd"}, targetOnly, false},
	}
	for _, tt := range tests {
		if got := explainsOrphan(tt.src, tt.below); got != tt.want {
			t.Errorf("%s: explainsOrphan = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestForOrphan(t *testing.T) {
	t.Parallel()

	intact := []model.Process{{PID: 1}, {PID: 300, PPID: 1}}
	orphan := []model.Process{{PID: 1}, {PID: 300, PPID: 1, ParentExited: true}}
	initSrc := model.Source{Type: model.SourceInit, Name: "openrc-init"}

	if got := forOrphan(initSrc, intact); got.Description != "" {
		t.Errorf("an intact chain must keep its source unchanged, got %+v", got)
	}
	if got := forOrphan(initSrc, orphan); got.Type != model.SourceInit || got.Description != adoptedByInitDescription {
		t.Errorf("init should stay the source but say it only adopted the process, got %+v", got)
	}
	if got := forOrphan(model.Source{Type: model.SourceSystemd, Name: "init.scope"}, orphan); got.Type != model.SourceUnknown {
		t.Errorf("init.scope only adopted the process, so the source should be unknown, got %+v", got)
	}
	if got := forOrphan(model.Source{Type: model.SourceSystemd, Name: "session-2.scope"}, orphan); got.Name != "session-2.scope" {
		t.Errorf("a login session scope still says where the process came from, got %+v", got)
	}
}

// The workers a killed server left are no daemons, so init isn't their source
// as it is a lone daemon's; a source that still says where they came from is
// kept, with a warning.
func TestLeftWorkers(t *testing.T) {
	t.Parallel()

	left := []model.Process{{PID: 1, Command: "init"}, {PID: 300, PPID: 1, Command: "nginx", ParentExited: true, LeftWorkers: 3}}
	for _, name := range []string{"init", "openrc-init"} {
		if got := forOrphan(model.Source{Type: model.SourceInit, Name: name}, left); got.Type != model.SourceUnknown || got.Description != orphanedDescription {
			t.Errorf("%s only adopted the workers, so the source should be unknown, got %+v", name, got)
		}
	}
	// What one of them started since is no more init's than it is.
	child := append(slices.Clone(left), model.Process{PID: 400, PPID: 300, Command: "sh"})
	if got := forOrphan(model.Source{Type: model.SourceInit, Name: "init"}, child); got.Type != model.SourceUnknown {
		t.Errorf("a left worker's child: %+v, want an unknown source", got)
	}

	for _, tt := range []struct {
		source model.SourceType
		want   string
	}{
		{model.SourceUnknown, "Original parent process has exited, so what started this process can't be traced"},
		{model.SourceContainer, "Original parent process has exited, leaving this process and 3 more that share its socket"},
		{model.SourceBsdRc, "Original parent process has exited, leaving this process and 3 more that share its socket"},
	} {
		if got := Warnings(left, 0, tt.source); !slices.Equal(got, []string{tt.want}) {
			t.Errorf("%s: warnings %q, want only %q", tt.source, got, tt.want)
		}
	}
	alone := []model.Process{left[0], {PID: 300, PPID: 1, Command: "dnsmasq", ParentExited: true}}
	if got := Warnings(alone, 0, model.SourceInit); len(got) != 0 {
		t.Errorf("a daemon init adopted: warnings %q, want none", got)
	}
}

func TestNotesContainerWorkingDir(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.WorkingDir = "/"
	p.ContainerID = "c67b85f01c07a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	if contains(notes(p), "working directory") {
		t.Errorf("a container's \"/\" working directory should have no note, got: %v", notes(p))
	}
}

func TestIsContainerCgroup(t *testing.T) {
	t.Parallel()

	const id = "c67b85f01c07a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	tests := []struct {
		name    string
		cgroup  string
		markers []string
		want    bool
	}{
		{"docker systemd-driver scope", "0::/system.slice/docker-" + id + ".scope", []string{"docker"}, true},
		{"docker cgroupfs-driver path", "12:pids:/docker/" + id, []string{"docker"}, true},
		{"dockerd and docker-proxy", "0::/system.slice/docker.service", []string{"docker"}, false},
		{"rootless podman container", "0::/user.slice/user-1000.slice/user@1000.service/user.slice/libpod-" + id + ".scope", []string{"podman", "libpod"}, true},
		{"podman API service", "0::/system.slice/podman.service", []string{"podman", "libpod"}, false},
		{"podman conmon monitor", "0::/machine.slice/libpod-conmon-" + id + ".scope", []string{"podman", "libpod"}, false},
		{"containerd daemon and shims", "0::/system.slice/containerd.service", []string{"containerd"}, false},
		{"another runtime's container", "0::/system.slice/docker-" + id + ".scope", []string{"containerd"}, false},
	}
	for _, tt := range tests {
		if got := isContainerCgroup(tt.cgroup, tt.markers...); got != tt.want {
			t.Errorf("%s: isContainerCgroup(%q, %v) = %v, want %v", tt.name, tt.cgroup, tt.markers, got, tt.want)
		}
	}
}

func TestNotesSnapAndFlatpakSkipHealthcheck(t *testing.T) {
	t.Parallel()

	// Snap and Flatpak don't use healthchecks — they shouldn't get this
	// note even though the Container field is set.
	for _, container := range []string{"snap: discord", "flatpak: org.signal.Signal"} {
		container := container
		t.Run(container, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.Container = container
			if contains(notes(p), "healthcheck") {
				t.Errorf("healthcheck note should not show for %q, got: %v", container, notes(p))
			}
		})
	}
}

func TestWarningsRestartCount(t *testing.T) {
	t.Parallel()

	chain := []model.Process{{PID: 1, Command: "systemd"}, baseProc()}

	// The warning is driven by the real restart count (e.g. systemd NRestarts),
	// not by the shape of the ancestry.
	if got := Warnings(chain, 7, model.SourceSystemd); !contains(got, "restarted 7 times") {
		t.Errorf("expected restart warning for 7 restarts, got: %v", got)
	}
	if got := Warnings(chain, 5, model.SourceSystemd); contains(got, "restarted") {
		t.Errorf("no restart warning expected for 5 restarts, got: %v", got)
	}
}

func TestWarningsBenignProcProducesNoSpurious(t *testing.T) {
	t.Parallel()

	got := append(wrap(baseProc()), notes(baseProc())...)
	for _, w := range got {
		// The base fixture is intentionally benign; any warning here is a
		// false positive that should be investigated.
		t.Errorf("benign fixture produced warning: %q", w)
	}
}

func TestWarningsEmptyInputReturnsNil(t *testing.T) {
	t.Parallel()

	if got := Warnings(nil, 0); got != nil {
		t.Errorf("Warnings(nil) = %v, want nil", got)
	}
}

// A container that keeps restarting is named as a container.
func TestWarningsContainerRestarts(t *testing.T) {
	t.Parallel()
	got := Warnings([]model.Process{baseProc()}, 9, model.SourceContainer)
	if !contains(got, "Container has restarted 9 times") {
		t.Errorf("expected the container restart warning, got: %v", got)
	}
	if got := Warnings([]model.Process{baseProc()}, 9, model.SourceSystemd); !contains(got, "Service has restarted 9 times") {
		t.Errorf("expected the service restart warning, got: %v", got)
	}
}

// An executable in a temporary folder warns, wherever the process runs from;
// an AppImage's mount and a container's own paths don't.
func TestWarningsTempExecutable(t *testing.T) {
	const want = "Process is running an executable from a temporary directory: "
	defer func(f func(string) bool) { isMountPoint = f }(isMountPoint)
	const translocation = "/private/var/folders/zz/zyxvpxvq6csfxvn_n0000000000000/T/AppTranslocation/0B4D3F1C-77A2-4F43-9B0D-3E1A2C5D6F70"
	isMountPoint = func(dir string) bool { return dir == "/tmp/.mount_CursorAbc" || dir == translocation }
	for _, tc := range []struct {
		p    model.Process
		warn bool
	}{
		{model.Process{PID: 9, Exe: "/tmp/payload", WorkingDir: "/home/u"}, true},
		{model.Process{PID: 9, Exe: "/private/var/tmp/x", WorkingDir: "/Users/u"}, true},
		{model.Process{PID: 9, Exe: "/dev/shm/.x", WorkingDir: "/home/u"}, true},
		{model.Process{PID: 9, Exe: "/tmp/.mount_CursorAbc/cursor", WorkingDir: "/home/u"}, false},
		// A plain folder named like an AppImage's mount is just a folder.
		{model.Process{PID: 9, Exe: "/tmp/.mount_x/miner", WorkingDir: "/home/u"}, true},
		// macOS's per-user temporary folder, not its caches beside it.
		{model.Process{PID: 9, Exe: "/private/var/folders/zz/zyxvpxvq6csfxvn_n0000000000000/T/go-build1/exe/main", WorkingDir: "/Users/u"}, true},
		{model.Process{PID: 9, Exe: "/var/folders/zz/zyxvpxvq6csfxvn_n0000000000000/C/com.apple.x/tool", WorkingDir: "/Users/u"}, false},
		// An app opened from Downloads runs from Gatekeeper's translocation
		// mount; a plain folder so named is just a folder.
		{model.Process{PID: 9, Exe: translocation + "/d/Tool.app/Contents/MacOS/Tool", WorkingDir: "/"}, false},
		{model.Process{PID: 9, Exe: "/private/var/folders/zz/zyxvpxvq6csfxvn_n0000000000000/T/AppTranslocation/FAKE/d/x.app/Contents/MacOS/x", WorkingDir: "/Users/u"}, true},
		{model.Process{PID: 9, Exe: "/usr/bin/tmp/x", WorkingDir: "/home/u"}, false},
		{model.Process{PID: 9, Exe: "/tmp/app", WorkingDir: "/srv", ContainerID: "abc"}, false},
		{model.Process{PID: 9, WorkingDir: "/home/u"}, false},
	} {
		got := false
		for _, w := range Warnings([]model.Process{{PID: 1, Command: "init"}, tc.p}, 0, model.SourceShell) {
			if strings.HasPrefix(w, want) {
				got = w == want+tc.p.Exe
			}
		}
		if got != tc.warn {
			t.Errorf("exe %q (container %q): warned %v, want %v", tc.p.Exe, tc.p.ContainerID, got, tc.warn)
		}
	}
}
