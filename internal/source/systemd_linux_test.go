//go:build linux

package source

import (
	"context"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sd "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestTimerSchedule(t *testing.T) {
	usec := func(d time.Duration) uint64 { return uint64(d / time.Microsecond) }
	now := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	mono := 5 * time.Hour
	tests := []struct {
		name string
		tp   map[string]interface{}
		want string
	}{
		// systemd-tmpfiles-clean.timer: D-Bus lists the settings last first.
		{"boot and unit", map[string]interface{}{
			"TimersMonotonic":         [][]interface{}{{"OnUnitActiveUSec", usec(24 * time.Hour), uint64(0)}, {"OnBootUSec", usec(15 * time.Minute), uint64(0)}},
			"LastTriggerUSec":         uint64(now.Add(-3 * time.Hour).UnixMicro()),
			"NextElapseUSecMonotonic": usec(mono + 21*time.Hour),
		}, "OnBootSec=15min; OnUnitActiveSec=1d, last: 3h ago, next: in 21h"},
		// A one-shot timer isn't "every" anything.
		{"once", map[string]interface{}{
			"TimersMonotonic":         [][]interface{}{{"OnActiveUSec", usec(time.Second), uint64(0)}},
			"LastTriggerUSec":         uint64(now.Add(-time.Minute).UnixMicro()),
			"NextElapseUSecMonotonic": uint64(math.MaxUint64),
		}, "OnActiveSec=1s, last: 1 min ago"},
		{"switched off", map[string]interface{}{
			"TimersMonotonic": [][]interface{}{{"OnActiveUSec", uint64(math.MaxUint64), uint64(0)}},
		}, "OnActiveSec=infinity"},
		{"calendars", map[string]interface{}{
			"TimersCalendar":         [][]interface{}{{"OnCalendar", "*-*-* 18:00:00", uint64(0)}, {"OnCalendar", "*-*-* 06:00:00", uint64(0)}},
			"NextElapseUSecRealtime": uint64(now.Add(3 * time.Hour).UnixMicro()),
		}, "OnCalendar=*-*-* 06:00:00; OnCalendar=*-*-* 18:00:00, next: in 3h"},
		// The sooner of the two next times.
		{"both clocks", map[string]interface{}{
			"TimersMonotonic":         [][]interface{}{{"OnUnitActiveUSec", usec(time.Hour), uint64(0)}},
			"TimersCalendar":          [][]interface{}{{"OnCalendar", "*-*-* 16:00:00", uint64(0)}},
			"NextElapseUSecRealtime":  uint64(now.Add(time.Hour).UnixMicro()),
			"NextElapseUSecMonotonic": usec(mono + 30*time.Minute),
		}, "OnUnitActiveSec=1h; OnCalendar=*-*-* 16:00:00, next: in 30 min"},
		{"no settings", map[string]interface{}{}, ""},
	}
	for _, tt := range tests {
		if got := timerSchedule(tt.tp, now, mono); got != tt.want {
			t.Errorf("%s: timerSchedule = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestNextElapse(t *testing.T) {
	now := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	mono := 5 * time.Hour
	at := func(m time.Duration) map[string]interface{} {
		return map[string]interface{}{"NextElapseUSecMonotonic": uint64(m / time.Microsecond)}
	}
	if got, want := nextElapse(at(mono+21*time.Hour), now, mono), now.Add(21*time.Hour); !got.Equal(want) {
		t.Errorf("monotonic next = %v, want %v", got, want)
	}
	if got := nextElapse(at(mono), now, 0); !got.IsZero() {
		t.Errorf("unknown clock: next = %v, want none", got)
	}
	if got := nextElapse(map[string]interface{}{"NextElapseUSecMonotonic": uint64(math.MaxUint64)}, now, mono); !got.IsZero() {
		t.Errorf("infinity: next = %v, want none", got)
	}
}

func TestTimeSpan(t *testing.T) {
	cases := map[time.Duration]string{
		25 * time.Hour:                "1d 1h",
		24 * time.Hour:                "1d",
		26*time.Hour + 30*time.Minute: "1d 2h 30min",
		7 * 24 * time.Hour:            "1w",
		90 * time.Minute:              "1h 30min",
		90 * time.Second:              "1min 30s",
		5 * time.Second:               "5s",
		1500 * time.Millisecond:       "1s 500ms",
		time.Microsecond:              "1us",
		0:                             "0",
		31557600*time.Second + 2629800*time.Second: "1y 1month",
	}
	for d, want := range cases {
		if got := timeSpan(d); got != want {
			t.Errorf("timeSpan(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestUsecToTime(t *testing.T) {
	if !usecToTime(0).IsZero() {
		t.Error("usecToTime(0) should be the zero time")
	}
	if !usecToTime(math.MaxUint64).IsZero() {
		t.Error("usecToTime(MaxUint64) should be the zero time (systemd 'n/a' sentinel)")
	}
	got := usecToTime(uint64(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC).UnixMicro()))
	if got.IsZero() || got.UTC().Year() != 2024 {
		t.Errorf("usecToTime(real value) = %v, want a 2024 time", got)
	}
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Now()
	// Durations are buffered off the truncation boundaries so sub-second drift
	// between now and the time.Since() call inside the function can't flip an
	// "N min" bucket to "N-1".
	cases := []struct {
		d    time.Duration // offset from now; negative = past, positive = future
		want string
	}{
		{-30 * time.Second, "<1 min ago"},
		{-(5*time.Minute + 30*time.Second), "5 min ago"},
		{-(3*time.Hour + 30*time.Minute), "3h ago"},
		{-50 * time.Hour, "2d ago"},
		{30 * time.Second, "in <1 min"},
		{5*time.Minute + 30*time.Second, "in 5 min"},
		{3*time.Hour + 30*time.Minute, "in 3h"},
		{50 * time.Hour, "in 2d"},
	}
	for _, tc := range cases {
		if got := formatRelativeTime(now.Add(tc.d), now); got != tc.want {
			t.Errorf("formatRelativeTime(now%+v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

// A process in the root cgroup (the LXD snap's daemon moves itself there) is
// credited to the unit systemd tracks it or its nearest ancestor by; one
// still in a unit's cgroup never needs to ask.
func TestUnitOfEscapedProcess(t *testing.T) {
	defer func(r func(int) (string, error), u func(int) string) { readCgroup, trackedUnit = r, u }(readCgroup, trackedUnit)
	cgroups := map[int]string{
		8178: "0::/\n", 8473: "0::/\n", 8634: "0::/\n", 8707: "0::/\n",
		500: "0::/system.slice/foo.service\n", 600: "0::/\n",
		700: "0::/user.slice/user-1000.slice/session-3.scope\n", 800: "0::/system.slice\n",
	}
	readCgroup = func(pid int) (string, error) {
		if c, ok := cgroups[pid]; ok {
			return c, nil
		}
		return "", os.ErrNotExist
	}
	var asked []int
	trackedUnit = func(pid int) string {
		asked = append(asked, pid)
		if pid == 8178 {
			return "snap.lxd.daemon.service"
		}
		return ""
	}
	chain := func(pids ...int) []model.Process {
		ps := []model.Process{{PID: 1}}
		for _, p := range pids {
			ps = append(ps, model.Process{PID: p})
		}
		return ps
	}
	tests := []struct {
		name  string
		chain []model.Process
		unit  string
		asked int
	}{
		{"lxd's dnsmasq", chain(8178, 8473, 8634), "snap.lxd.daemon.service", 3},
		{"service main process", chain(8178), "snap.lxd.daemon.service", 1},
		{"adopted by init", chain(8707), "", 1},
		{"parent still in its unit", chain(500, 600), "foo.service", 1},
		{"session scope", chain(700), "session-3.scope", 0},
		{"slice without a unit", chain(800), "", 0},
		{"unreadable", chain(999), "", 0},
	}
	for _, tt := range tests {
		asked = nil
		unit, manager := unitOf(tt.chain)
		if unit != tt.unit || manager != -1 || len(asked) != tt.asked {
			t.Errorf("%s: unitOf = %q, %d after asking %v; want %q, -1 after %d", tt.name, unit, manager, asked, tt.unit, tt.asked)
		}
	}
	if !inSnapService(chain(8178, 8473)) || inSnapService(chain(500)) {
		t.Error("inSnapService: want lxd in its snap service, foo.service not")
	}
}

func TestInRootCgroup(t *testing.T) {
	for data, want := range map[string]bool{
		"0::/\n":                                   true,
		"0::/init.scope\n":                         false,
		"12:cpu:/\n1:name=systemd:/\n0::/\n":       true,
		"1:name=systemd:/system.slice/a.service\n": false,
		"": false,
	} {
		if got := inRootCgroup(data); got != want {
			t.Errorf("inRootCgroup(%q) = %v, want %v", data, got, want)
		}
	}
}

func TestUnitFromCgroupAndJournalLogs(t *testing.T) {
	tests := []struct {
		cgroup, unit string
		manager      int
		logs         string
	}{
		{"0::/system.slice/cron.service\n", "cron.service", -1, "journalctl -u cron.service"},
		{"0::/user.slice/user-1000.slice/user@1000.service/app.slice/myapp.service\n", "myapp.service", 1000, "journalctl --user -u myapp.service"},
		{"0::/user.slice/user-1000.slice/user@1000.service\n", "user@1000.service", -1, "journalctl -u user@1000.service"},
		{"0::/user.slice/user-1000.slice/session-3.scope\n", "session-3.scope", -1, "journalctl -u session-3.scope"},
		{"0::/init.scope\n", "init.scope", -1, ""},
		{"0::/system.slice/snap-core22-2955.mount\n", "snap-core22-2955.mount", -1, "journalctl -u snap-core22-2955.mount"},
		{"0::/system.slice/dev-zram0.swap\n", "dev-zram0.swap", -1, "journalctl -u dev-zram0.swap"},
		{"0::/user.slice/user-1000.slice/user@1000.service/app.slice/home-u-remote.mount\n", "home-u-remote.mount", 1000, "journalctl --user -u home-u-remote.mount"},
		{"0::/system.slice/system-getty.slice\n", "", -1, ""},
		{"12:pids:/\n0::/\n", "", -1, ""},
	}
	for _, tt := range tests {
		unit, manager := unitFromCgroup(tt.cgroup)
		if unit != tt.unit || manager != tt.manager {
			t.Errorf("unitFromCgroup(%q) = %q, %d; want %q, %d", tt.cgroup, unit, manager, tt.unit, tt.manager)
		}
		if got := journalLogs(unit, manager >= 0); got != tt.logs {
			t.Errorf("journalLogs(%q, %v) = %q, want %q", unit, manager >= 0, got, tt.logs)
		}
	}
}

func TestApplyUnitProperties(t *testing.T) {
	tests := []struct {
		name               string
		unit               map[string]interface{}
		wantDesc, wantFile string
	}{
		{"description and unit file", map[string]interface{}{"Description": "A high performance web server", "FragmentPath": "/lib/systemd/system/nginx.service", "SourcePath": "/etc/init.d/nginx"}, "A high performance web server", "/lib/systemd/system/nginx.service"},
		{"generated from an init script", map[string]interface{}{"Description": "LSB: web server", "SourcePath": "/etc/init.d/nginx"}, "LSB: web server", "/etc/init.d/nginx"},
		{"no description of its own", map[string]interface{}{"Description": "nginx.service"}, "", ""},
		{"unexpected types", map[string]interface{}{"Description": 7, "FragmentPath": []byte("x")}, "", ""},
	}
	for _, tt := range tests {
		src := &model.Source{}
		applyUnitProperties(src, "nginx.service", tt.unit)
		if src.Description != tt.wantDesc || src.UnitFile != tt.wantFile {
			t.Errorf("%s: description %q, unit file %q; want %q, %q", tt.name, src.Description, src.UnitFile, tt.wantDesc, tt.wantFile)
		}
	}
}

func TestRestartCount(t *testing.T) {
	if got := restartCount(map[string]interface{}{"NRestarts": uint32(7)}); got != "7" {
		t.Errorf("restartCount = %q, want 7", got)
	}
	if got := restartCount(map[string]interface{}{}); got != "0" {
		t.Errorf("restartCount without the property = %q, want 0", got)
	}
}

// Root reads another user's units through a systemd-stdio-bridge run as that
// user. The bridge is checked here as the current user, against its own bus;
// running it as another user is CommandAsUID's part.
func TestBridgedUserManager(t *testing.T) {
	path := fmt.Sprintf("/run/user/%d/bus", os.Getuid())
	bin, err := exec.LookPath("systemd-stdio-bridge")
	if _, statErr := os.Stat(path); statErr != nil || err != nil {
		t.Skip("needs a user bus and systemd-stdio-bridge")
	}
	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()
	conn, err := sd.NewConnection(func() (*dbus.Conn, error) {
		c, err := dialBridge(ctx, exec.CommandContext(ctx, bin, "--bus-path=unix:path="+path))
		if err != nil {
			return nil, err
		}
		return c, greet(c, true)
	})
	if err != nil {
		t.Fatalf("connect through the bridge: %v", err)
	}
	defer conn.Close()
	props, err := conn.GetUnitPropertiesContext(ctx, "default.target")
	if err != nil || stringProp(props, "Id") != "default.target" {
		t.Errorf("read a unit through the bridge: %v %v", err, props["Id"])
	}
}

// --user reads the reader's own journal, so another user's unit is named by
// that user's ID, whoever reads it; the unit's name is one shell word.
func TestUnitLogs(t *testing.T) {
	defer func(f func() int) { geteuid = f }(geteuid)
	other := "journalctl _UID=1000 _SYSTEMD_USER_UNIT=app.service + _UID=1000 USER_UNIT=app.service"
	for _, tt := range []struct {
		euid    int
		unit    string
		manager int
		want    string
	}{
		{1000, "app.service", 1000, "journalctl --user -u app.service"},
		{0, "app.service", 1000, other},
		{1001, "app.service", 1000, other},
		{0, "app.service", 0, "journalctl --user -u app.service"},
		{1000, "app.service", 0, "journalctl _UID=0 _SYSTEMD_USER_UNIT=app.service + _UID=0 USER_UNIT=app.service"},
		{1000, "cron.service", -1, "journalctl -u cron.service"},
		{1000, "init.scope", -1, ""},
		{1000, "init.scope", 1000, ""}, // the reader's own systemd --user
		{1000, "init.scope", 1001, ""}, // another user's systemd --user
		{0, "init.scope", 1001, ""},
		{1000, "", 1001, ""},
		{1000, `myapp@foo\x2dbar.service`, -1, `journalctl -u 'myapp@foo\x2dbar.service'`},
		{1000, `myapp@foo\x2dbar.service`, 1000, `journalctl --user -u 'myapp@foo\x2dbar.service'`},
		{0, `myapp@foo\x2dbar.service`, 1000, `journalctl _UID=1000 '_SYSTEMD_USER_UNIT=myapp@foo\x2dbar.service' + _UID=1000 'USER_UNIT=myapp@foo\x2dbar.service'`},
	} {
		geteuid = func() int { return tt.euid }
		if got := unitLogs(tt.unit, tt.manager); got != tt.want {
			t.Errorf("euid %d, unitLogs(%q, %d) = %q, want %q", tt.euid, tt.unit, tt.manager, got, tt.want)
		}
	}
}

func TestInNamespace(t *testing.T) {
	for _, tt := range []struct{ logs, ns, want string }{
		{"journalctl -u app.service", "", "journalctl -u app.service"},
		{"journalctl -u app.service", "audit", "journalctl --namespace=audit -u app.service"},
		{"journalctl -u app.service", "a b", "journalctl --namespace='a b' -u app.service"},
		{"", "audit", ""},
	} {
		if got := inNamespace(tt.logs, tt.ns); got != tt.want {
			t.Errorf("inNamespace(%q, %q) = %q, want %q", tt.logs, tt.ns, got, tt.want)
		}
	}
}

// The user manager's private socket is used only when it is a socket the user
// owns: not a link, another user's socket or a plain file put in its place.
func TestOwnSocket(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "private")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Skipf("cannot listen on a unix socket: %v", err)
	}
	defer func() { _ = l.Close() }()
	me := os.Getuid()
	if !ownSocket(sock, me) {
		t.Errorf("ownSocket(own socket, %d) = false", me)
	}
	if ownSocket(sock, me+1) {
		t.Errorf("ownSocket(own socket, %d) = true for another uid", me+1)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(sock, link); err != nil {
		t.Fatal(err)
	}
	if ownSocket(link, me) {
		t.Error("ownSocket follows a link")
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if ownSocket(file, me) {
		t.Error("ownSocket accepts a plain file")
	}
	if ownSocket(filepath.Join(dir, "missing"), me) {
		t.Error("ownSocket accepts a missing path")
	}
}

// ExecStart's first command and the process it started come from the
// a(sasbttttuii) property, as godbus decodes it.
func TestExecStart(t *testing.T) {
	cmd := func(path string, pid uint32, exited uint64) []interface{} {
		return []interface{}{path, []string{path, "-f"}, false, uint64(1), uint64(2), exited, uint64(0), pid, int32(0), int32(0)}
	}
	run := execStart(map[string]interface{}{"ExecStart": [][]interface{}{cmd("/usr/sbin/cron", 274, 0)}})
	if run == nil || run.path != "/usr/sbin/cron" || run.pid != 274 || !run.running || len(run.argv) != 2 {
		t.Fatalf("execStart = %+v", run)
	}
	if run := execStart(map[string]interface{}{"ExecStart": [][]interface{}{cmd("/usr/sbin/cron", 274, 99)}}); run == nil || run.running {
		t.Errorf("an exited command counts as running: %+v", run)
	}
	for _, svc := range []map[string]interface{}{{}, {"ExecStart": [][]interface{}{}}, {"ExecStart": "x"}, {"ExecStart": [][]interface{}{{"/bin/x"}}}} {
		if run := execStart(svc); run != nil {
			t.Errorf("execStart(%v) = %+v, want nil", svc, run)
		}
	}
}

// What a unit started a process as is known only for the process ExecStart
// started, while it runs, and not for a script.
func TestStartedAs(t *testing.T) {
	defer func(f func(string) bool) { runsAsAnother = f }(runsAsAnother)
	runsAsAnother = func(path string) bool { return strings.HasSuffix(path, "/start.sh") }
	script := filepath.Join(t.TempDir(), "start.sh")
	if err := os.WriteFile(script, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	run := &execRun{path: "/usr/sbin/nginx", argv: []string{"/usr/sbin/nginx", "-g", "daemon off;"}, pid: 700, running: true}
	if got := run.startedAs(700); len(got) != 4 || got[0] != "/usr/sbin/nginx" || got[3] != "daemon off;" {
		t.Errorf("startedAs(700) = %q", got)
	}
	for name, tc := range map[string]struct {
		run *execRun
		pid int
	}{
		"another process (a forked daemon, a MAINPID)": {run, 701},
		"exited":   {&execRun{path: "/usr/sbin/nginx", pid: 700}, 700},
		"no pid":   {&execRun{path: "/usr/sbin/nginx", running: true}, 0},
		"a script": {&execRun{path: "/srv/start.sh", pid: 700, running: true}, 700},
		// A shell, interpreter or snap given a script that can exec anything.
		"a shell given a script": {&execRun{path: "/bin/bash", argv: []string{"/bin/bash", "/opt/app/start.sh"}, pid: 700, running: true}, 700},
		"sh -c":                  {&execRun{path: "/bin/sh", argv: []string{"/bin/sh", "-c", "/opt/kafka/bin/kafka-server-start.sh"}, pid: 700, running: true}, 700},
		"env and an interpreter": {&execRun{path: "/usr/bin/env", argv: []string{"/usr/bin/env", "python3", "run.py"}, pid: 700, running: true}, 700},
		"snap run":               {&execRun{path: "/usr/bin/snap", argv: []string{"/usr/bin/snap", "run", "docker.dockerd"}, pid: 700, running: true}, 700},
		"a wrapper and a script": {&execRun{path: "/usr/bin/nice", argv: []string{"/usr/bin/nice", "-n", "5", script}, pid: 700, running: true}, 700},
		"no ExecStart":           {nil, 700},
	} {
		if got := tc.run.startedAs(tc.pid); got != nil {
			t.Errorf("%s: startedAs = %q, want nil", name, got)
		}
	}
}

// Starting a file runs that very program only when it's an ELF file for this
// machine and no AppImage; a file that can't be read could be anything.
func TestRunsAsAnother(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, body []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, body, 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	own := ownELF()
	if own == nil {
		t.Fatal("no ELF header in /proc/self/exe")
	}
	edited := func(at int, b ...byte) []byte {
		h := slices.Clone(own)
		copy(h[at:], b)
		return h
	}
	for p, want := range map[string]bool{
		write("prog", own): false,
		write("app.AppImage", edited(8, 'A', 'I', 2)):                              true,
		write("foreign", edited(18, own[18]^0xff)):                                 true, // run by qemu
		write("start.sh", []byte("#!/bin/sh\nexec sleep 1\n")):                     true,
		write("tool.exe", []byte("MZ\x90\x00\x03 a Windows program, run by Wine")): true,
		write("empty", nil):           true,
		filepath.Join(dir, "missing"): true,
	} {
		if got := runsAsAnother(p); got != want {
			t.Errorf("runsAsAnother(%s) = %v, want %v", filepath.Base(p), got, want)
		}
	}
}

// Only an executable regular file can be what a wrapper starts.
func TestIsExecutable(t *testing.T) {
	dir := t.TempDir()
	run, data := filepath.Join(dir, "run"), filepath.Join(dir, "data")
	if os.WriteFile(run, nil, 0o755) != nil || os.WriteFile(data, nil, 0o644) != nil {
		t.Fatal("can't write test files")
	}
	for p, want := range map[string]bool{run: true, data: false, dir: false, "run": false, "-n": false, "": false} {
		if got := isExecutable(p); got != want {
			t.Errorf("isExecutable(%q) = %v, want %v", p, got, want)
		}
	}
}
