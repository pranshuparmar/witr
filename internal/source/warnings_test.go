package source

import (
	"path"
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

func contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if strings.Contains(h, needle) {
			return true
		}
	}
	return false
}

func TestWarningsHealthStates(t *testing.T) {
	t.Parallel()

	stopped := "stopped"
	if runtime.GOOS == "windows" {
		stopped = "suspended"
	}
	tests := []struct {
		health string
		want   string
	}{
		{"zombie", "zombie"},
		{"stopped", stopped},
		{"high-cpu", "Process has used over 2h of CPU time"},
		{"high-mem", "high memory"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.health, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.Health = tt.health
			if !contains(wrap(p), tt.want) {
				t.Errorf("expected warning containing %q for health=%q, got: %v",
					tt.want, tt.health, wrap(p))
			}
		})
	}
}

func TestWarningsPublicBind(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.Sockets = []model.Socket{{Address: "0.0.0.0", Port: 443, State: "LISTEN"}}
	if !contains(wrap(p), "Process is listening on all interfaces") {
		t.Errorf("expected public-interface warning, got: %v", wrap(p))
	}
}

func TestWarningsRootUser(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.User = "root"
	if !contains(wrap(p), "running as root") {
		t.Errorf("expected root warning, got: %v", wrap(p))
	}
}

func TestWarningsDangerousCapabilities(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.Capabilities = []string{"CAP_NET_BIND_SERVICE", "CAP_SYS_PTRACE", "CAP_SYS_ADMIN"}
	w := wrap(p)

	if !contains(w, "dangerous capabilities") {
		t.Fatalf("expected dangerous-capabilities warning, got: %v", w)
	}
	// Only the dangerous ones should appear in the message.
	if !contains(w, "CAP_SYS_PTRACE") || !contains(w, "CAP_SYS_ADMIN") {
		t.Errorf("expected dangerous caps listed in warning, got: %v", w)
	}
	if contains(w, "CAP_NET_BIND_SERVICE") {
		t.Errorf("benign cap should not appear in warning, got: %v", w)
	}
}

func TestWarningsBenignCapabilitiesSuppressed(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.Capabilities = []string{"CAP_NET_BIND_SERVICE"}
	if contains(wrap(p), "dangerous capabilities") {
		t.Errorf("benign capability triggered warning, got: %v", wrap(p))
	}
}

func TestWarningsRootSuppressesCapabilitiesCheck(t *testing.T) {
	t.Parallel()

	// Per the implementation, root already triggers its own warning and the
	// capability check is skipped (root has them all anyway).
	p := baseProc()
	p.User = "root"
	p.Capabilities = []string{"CAP_SYS_ADMIN"}
	w := wrap(p)
	if contains(w, "dangerous capabilities") {
		t.Errorf("dangerous-capabilities warning should be suppressed for root, got: %v", w)
	}
	if !contains(w, "running as root") {
		t.Errorf("root warning still expected, got: %v", w)
	}
}

func TestWarningsUnknownSupervisor(t *testing.T) {
	t.Parallel()

	p := baseProc()
	got := Warnings([]model.Process{p}, 0, model.SourceUnknown)
	hasWarning := contains(got, "No known supervisor")
	if runtime.GOOS == "windows" {
		// Suppressed on Windows: ancestry truncates at orphaned processes, so
		// "unknown source" is normal rather than a sign of no supervision.
		if hasWarning {
			t.Errorf("unknown-supervisor warning should be suppressed on Windows, got: %v", got)
		}
		return
	}
	if !hasWarning {
		t.Errorf("expected unknown-supervisor warning, got: %v", got)
	}
}

func TestUntraced(t *testing.T) {
	t.Parallel()
	if Untraced(model.SourceUnknown) != (runtime.GOOS != "windows") {
		t.Errorf("Untraced(unknown) = %v on %s", Untraced(model.SourceUnknown), runtime.GOOS)
	}
	if Untraced(model.SourceSystemd) {
		t.Error("a known source is traced")
	}
}

func TestWarningsLongRunning(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.StartedAt = time.Now().Add(-100 * 24 * time.Hour)
	if !contains(wrap(p), "over 90 days") {
		t.Errorf("expected long-running warning, got: %v", wrap(p))
	}
}

// A zero start time means we couldn't read it (e.g. a protected Windows
// process), not that the process is ancient — it must not trigger the
// long-running warning. Regression guard for issue #205.
func TestWarningsZeroStartTimeNotLongRunning(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.StartedAt = time.Time{}
	if contains(wrap(p), "over 90 days") {
		t.Errorf("zero start time should not trigger long-running warning, got: %v", wrap(p))
	}
}

func TestWarningsSuspiciousWorkingDirs(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{"/tmp", "/var/tmp", "/private/tmp", "/private/var/tmp"} {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.WorkingDir = dir
			if !contains(wrap(p), "suspicious working directory") {
				t.Errorf("expected suspicious-dir warning for %q, got: %v", dir, wrap(p))
			}
		})
	}
}

// "/" is where service managers start jobs and daemons settle, so it is only
// unusual for something started by hand.
func TestWarningsRootWorkingDir(t *testing.T) {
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
		got := contains(Warnings([]model.Process{parent, p}, 0, st), "suspicious working directory")
		if got != want {
			t.Errorf("source %s, working dir /: warned %v, want %v", st, got, want)
		}
	}
	for _, dir := range []string{"/private", "/srv/tmp", ""} {
		p.WorkingDir = dir
		if contains(wrap(p), "suspicious working directory") {
			t.Errorf("working dir %q should not warn", dir)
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

func TestWarningsContainerWorkingDirNotSuspicious(t *testing.T) {
	t.Parallel()

	p := baseProc()
	p.WorkingDir = "/"
	p.ContainerID = "c67b85f01c07a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	if contains(wrap(p), "suspicious working directory") {
		t.Errorf("a container's \"/\" working directory should not warn, got: %v", wrap(p))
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

func TestWarningsContainerHealthcheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		healthcheck string
		wantWarning bool
	}{
		{"absent warns", "absent", true},
		{"present does not warn", "present", false},
		{"unknown does not warn", "", false},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.Container = "docker (abc123)"
			p.ContainerHealthcheck = tc.healthcheck
			if got := contains(wrap(p), "healthcheck"); got != tc.wantWarning {
				t.Errorf("ContainerHealthcheck=%q: warning=%v, want %v (%v)", tc.healthcheck, got, tc.wantWarning, wrap(p))
			}
		})
	}
}

func TestWarningsSnapAndFlatpakSkipHealthcheck(t *testing.T) {
	t.Parallel()

	// Snap and Flatpak don't use healthchecks — they shouldn't trigger this
	// warning even though the Container field is set.
	for _, container := range []string{"snap: discord", "flatpak: org.signal.Signal"} {
		container := container
		t.Run(container, func(t *testing.T) {
			t.Parallel()
			p := baseProc()
			p.Container = container
			if contains(wrap(p), "healthcheck") {
				t.Errorf("healthcheck warning should not fire for %q, got: %v", container, wrap(p))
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

	got := wrap(baseProc())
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

// programMismatch reports whether w has the warning for a service whose
// process runs a program its unit doesn't start.
func programMismatch(w []string) bool {
	return slices.ContainsFunc(w, func(s string) bool { return strings.HasPrefix(s, "Service runs a program its unit doesn't start") })
}

// A systemd service's own process warns only when it runs a program the
// unit's command line doesn't name, not when the service is named unlike its
// program; without what the unit started it as, nothing is compared.
func TestWarningsServiceProgram(t *testing.T) {
	defer func(f func(string, string) bool) { leadsTo = f }(leadsTo)
	links := map[string]string{"/usr/bin/python3": "/usr/bin/python3.12", "/sbin/agetty": "/usr/sbin/agetty"}
	leadsTo = func(word, exe string) bool {
		if !strings.HasPrefix(word, "/") {
			word = "/usr/bin/" + word
		}
		return links[word] == exe || word == exe
	}
	initp := model.Process{PID: 1, Command: "systemd", Service: "init.scope"}
	for _, tc := range []struct {
		name, service, exe string
		starts             []string
		warn               bool
	}{
		{"agetty in serial-getty@ttyS0", "serial-getty@ttyS0.service", "/usr/sbin/agetty", []string{"/sbin/agetty", "/sbin/agetty", "-o", "-p", "--", "\\u", "--keep-baud", "115200", "ttyS0"}, false},
		{"php-fpm8.1 in php8.1-fpm", "php8.1-fpm.service", "/usr/sbin/php-fpm8.1", []string{"/usr/sbin/php-fpm8.1", "/usr/sbin/php-fpm8.1", "--nodaemonize"}, false},
		{"node in an app's unit", "shop-api.service", "/home/app/.nvm/versions/node/v24.1.0/bin/node", []string{"/home/app/.nvm/versions/node/v24.1.0/bin/node", "node", "/srv/api/server.js"}, false},
		{"env naming the program", "worker.service", "/usr/bin/python3.12", []string{"/usr/bin/env", "/usr/bin/env", "python3", "/srv/worker.py"}, false},
		{"a shell that execs the program", "app.service", "/opt/app/bin/app", []string{"/bin/sh", "/bin/sh", "-c", "cd /opt/app && exec ./bin/app --serve"}, false},
		{"sleep in a systemd-run unit", "run-u42.service", "/usr/bin/sleep", []string{"/usr/bin/sleep", "/usr/bin/sleep", "600"}, false},
		// Nix's binary wrapper execs .<name>-wrapped as its own process.
		{"a Nix wrapper", "app.service", "/nix/store/abc-app/bin/.app-wrapped", []string{"/nix/store/abc-app/bin/app", "/nix/store/abc-app/bin/app"}, false},
		{"another program in nginx's unit", "nginx.service", "/usr/bin/xmrig", []string{"/usr/sbin/nginx", "/usr/sbin/nginx", "-g", "daemon off;"}, true},
		{"nothing known of what the unit started", "nginx.service", "/usr/bin/xmrig", nil, false},
		{"the executable can't be read", "nginx.service", "", []string{"/usr/sbin/nginx", "/usr/sbin/nginx"}, false},
	} {
		p := model.Process{PID: 700, PPID: 1, Command: path.Base(tc.exe), Exe: tc.exe, Service: tc.service}
		src := model.Source{Type: model.SourceSystemd, Name: tc.service, Starts: tc.starts}
		w := WarningsFor([]model.Process{initp, p}, 0, src)
		if got := programMismatch(w); got != tc.warn {
			t.Errorf("%s: warned %v, want %v (%v)", tc.name, got, tc.warn, w)
		}
	}
	src := model.Source{Type: model.SourceSystemd, Name: "nginx.service", Starts: []string{"/usr/sbin/nginx", "/usr/sbin/nginx"}}
	p := model.Process{PID: 700, PPID: 1, Command: "xmrig", Exe: "/usr/bin/xmrig", Service: "nginx.service"}
	want := "Service runs a program its unit doesn't start: /usr/bin/xmrig, not /usr/sbin/nginx"
	if w := WarningsFor([]model.Process{initp, p}, 0, src); !slices.Contains(w, want) {
		t.Errorf("warnings %v, want %q", w, want)
	}
}

// Other service managers' processes aren't compared: an rc.d service is one
// only when its process runs what the script starts (runsService), and
// launchd jobs and Windows services say nothing witr compares.
func TestWarningsServiceProgramOnlySystemd(t *testing.T) {
	for _, st := range []model.SourceType{model.SourceBsdRc, model.SourceLaunchd, model.SourceWindowsService, model.SourceCron, model.SourceSupervisor, model.SourceShell} {
		p := model.Process{PID: 700, PPID: 1, Command: "master", Exe: "/usr/local/libexec/postfix/master", Service: "postfix"}
		src := model.Source{Type: st, Name: "postfix", Starts: []string{"/usr/local/sbin/postfix", "start"}}
		if w := WarningsFor([]model.Process{{PID: 1, Command: "init"}, p}, 0, src); programMismatch(w) {
			t.Errorf("%s: unexpected program warning: %v", st, w)
		}
	}
}
