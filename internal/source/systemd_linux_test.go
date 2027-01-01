//go:build linux

package source

import (
	"context"
	"fmt"
	"maps"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sd "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"

	"github.com/pranshuparmar/witr/internal/batch"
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
		{"0::/user.slice/user-1000.slice/user@1000.service/init.scope\n", "user@1000.service", -1, "journalctl -u user@1000.service"},
		{"1:name=systemd:/user.slice/user-1000.slice/user@1000.service/init.scope\n", "user@1000.service", -1, "journalctl -u user@1000.service"},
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

// A run asks about each unit once, several at a time, and not about those of
// containers or sessions, whose processes have another source.
func TestPrefetchUnits(t *testing.T) {
	defer func(c func(int) (string, error), r func() bool, u func(string, int) unitInfo) {
		readCgroup, systemdRuns, readUnit = c, r, u
	}(readCgroup, systemdRuns, readUnit)
	id := strings.Repeat("ab", 32)
	groups := map[int]string{
		1:  "0::/init.scope\n",
		10: "0::/system.slice/nginx.service\n",
		11: "0::/system.slice/nginx.service\n",
		12: "0::/user.slice/user-1000.slice/user@1000.service/app.slice/nginx.service\n", // another manager's unit of that name
		13: "0::/user.slice/user-1000.slice/session-3.scope\n",
		14: "0::/system.slice/docker-" + id + ".scope/system.slice/cron.service\n",
		15: "0::/system.slice/web.service/libpod-payload-" + id + "\n",
		16: "0::/\n",
		17: "12:cpu:/\n1:name=systemd:/system.slice/old.service\n",
	}
	for i := range 20 {
		groups[100+i] = fmt.Sprintf("0::/system.slice/s%d.service\n", i)
	}
	readCgroup = func(pid int) (string, error) {
		if g, ok := groups[pid]; ok {
			return g, nil
		}
		return "", os.ErrNotExist
	}
	systemdRuns = func() bool { return true }
	var mu sync.Mutex
	asked, open, most := map[string]int{}, 0, 0
	readUnit = func(unit string, manager int) unitInfo {
		mu.Lock()
		asked[fmt.Sprintf("%d/%s", manager, unit)]++
		open++
		most = max(most, open)
		mu.Unlock()
		time.Sleep(time.Millisecond)
		mu.Lock()
		open--
		mu.Unlock()
		return unitInfo{src: model.Source{Description: "about " + unit}}
	}
	pids := append(slices.Sorted(maps.Keys(groups)), 999)

	PrefetchUnits(pids)
	if len(asked) != 0 {
		t.Errorf("outside a run nothing keeps the answers, yet it asked about %v", asked)
	}

	defer batch.Begin()()
	PrefetchUnits(pids)
	want := map[string]int{"-1/nginx.service": 1, "1000/nginx.service": 1, "-1/old.service": 1}
	for i := range 20 {
		want[fmt.Sprintf("-1/s%d.service", i)] = 1
	}
	if !maps.Equal(asked, want) {
		t.Errorf("asked about %v, want %v", asked, want)
	}
	if most < 2 || most > unitsAtOnce {
		t.Errorf("%d units at a time, want several, at most %d", most, unitsAtOnce)
	}
	src := &model.Source{Details: map[string]string{}}
	enrichFromSystemd(src, "nginx.service", 1000)
	if src.Description != "about nginx.service" || asked["1000/nginx.service"] != 1 {
		t.Errorf("the process's own analysis should use what was read: %q, asked %d times", src.Description, asked["1000/nginx.service"])
	}
}

// A property an older systemd doesn't have is left out, as it is from all of a
// unit's; any other failure says nothing about the unit.
func TestProperties(t *testing.T) {
	get := func(fail error) func(string) (*sd.Property, error) {
		return func(name string) (*sd.Property, error) {
			if name == "LogNamespace" && fail != nil {
				return nil, fail
			}
			return &sd.Property{Name: name, Value: dbus.MakeVariant("its " + name)}, nil
		}
	}
	for _, tt := range []struct {
		name string
		fail error
		want map[string]any
	}{
		{"all there", nil, map[string]any{"Restart": "its Restart", "LogNamespace": "its LogNamespace"}},
		{"older systemd", dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownProperty"}, map[string]any{"Restart": "its Restart"}},
		{"refused", dbus.Error{Name: "org.freedesktop.DBus.Error.AccessDenied"}, nil},
		{"no answer", context.DeadlineExceeded, nil},
	} {
		if got := properties(get(tt.fail), "Restart", "LogNamespace"); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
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

// hidepid hides PID 1 from an ordinary user, whose own services are systemd's
// all the same: their cgroup names the unit.
func TestSystemdHiddenInit(t *testing.T) {
	if !IsSystemdRunning() {
		t.Skip("needs systemd")
	}
	defer func(f func(int) (string, error)) { readCgroup = f }(readCgroup)
	readCgroup = func(int) (string, error) { return "0::/system.slice/witr-test-none.service\n", nil }
	service := model.Process{PID: 4000, PPID: 1, Command: "app"}
	for _, chain := range [][]model.Process{{service}, {service, {PID: 4001, PPID: 4000, Command: "worker"}}} {
		if src := detectSystemd(chain); src == nil || src.Name != "witr-test-none.service" {
			t.Errorf("%s: %+v, want its unit", chain[len(chain)-1].Command, src)
		}
	}
	// The user's own manager is hidden too; what runs in a service is its.
	// Another parent that's hidden says nothing about who started a process.
	worker := model.Process{PID: 4001, PPID: 4000, Command: "worker"}
	if src := detectSystemd([]model.Process{worker}); src != nil {
		t.Errorf("below a hidden process: %+v, want none", src)
	}
	worker.Service = "witr-test-none.service"
	if src := detectSystemd([]model.Process{worker}); src == nil || src.Name != "witr-test-none.service" {
		t.Errorf("in a service, below a hidden process: %+v, want its unit", src)
	}
}
