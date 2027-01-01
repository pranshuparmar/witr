package tui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		s    string
		n    int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello", 3, "he…"},
		{"hello", 1, "…"},
		{"hello", 0, "…"},
		{"Ωμέγα-δοκιμή", 6, "Ωμέγα…"},
		{"日本語テキスト", 7, "日本語…"}, // each character is two cells wide
		{"日本語", 6, "日本語"},
	}
	for _, tt := range tests {
		if got := truncate(tt.s, tt.n); got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.s, tt.n, got, tt.want)
		}
	}
}

// Plain ASCII is cut without a look at each character's width, and comes out as
// it would with one.
func TestPlainTextIsCutAsAnyOther(t *testing.T) {
	var all strings.Builder
	for c := ' '; c <= '~'; c++ {
		all.WriteRune(c)
	}
	for _, s := range []string{"", "a", "/usr/local/bin/witr", "node server.js  ", all.String()} {
		if got, want := textWidth(s), ansi.StringWidth(s); got != want {
			t.Errorf("textWidth(%q) = %d, want %d", s, got, want)
		}
		for n := 2; n <= len(s)+1; n++ {
			if got, want := truncate(s, n), ansi.Truncate(s, n, "…"); got != want {
				t.Errorf("truncate(%q, %d) = %q, want %q", s, n, got, want)
			}
			want := ansi.Truncate(s, n, "…")
			if head := (n - 1) / 2; n >= 8 && n < len(s) {
				want = ansi.Truncate(s, head, "") + "…" + ansi.TruncateLeft(s, len(s)-(n-1-head), "")
			}
			if got := truncateMiddle(s, n); got != want {
				t.Errorf("truncateMiddle(%q, %d) = %q, want %q", s, n, got, want)
			}
		}
	}
}

// Lines break between any two characters, spaces at a break are dropped, and
// colors and wide characters are counted as they show.
func TestWrapText(t *testing.T) {
	for _, tt := range []struct{ s, want string }{
		{"short\n  indented", "short\n  indent\ned"},
		{"/srv/app/bin", "/srv/app\n/bin"},
		{"node app  --port 80", "node app\n--port 8\n0"},
		{"\x1b[1mCommand:\x1b[0m\nx", "\x1b[1mCommand:\x1b[0m\nx"},
		{"数据库服务", "数据库服\n务"},
		{"a\tb", "a    b"},
	} {
		if got := wrapText(tt.s, 8); got != tt.want {
			t.Errorf("wrapText(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestNumbersAreAlignedRight(t *testing.T) {
	for f, want := range map[float64]string{0: "     0.0%", 0.05: "     0.1%", 9.96: "    10.0%", 1234.56: "  1234.6%", 12345678: "12345678.0%"} {
		if got := alignRight(percent(f), 9); got != want || got != fmt.Sprintf("%9s", fmt.Sprintf("%.1f%%", f)) {
			t.Errorf("%v is written %q, want %q", f, got, want)
		}
	}
}

func TestTruncateMiddle(t *testing.T) {
	tests := []struct {
		s    string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"/usr/local/bin/witr", 11, "/usr/…/witr"},
		{"abcdefgh", 5, "abcd…"}, // n < 8 falls back to head truncation
		{"abc", 1, "…"},
		// Widths are screen cells: a CJK character or an emoji takes two.
		{"数据库服务器进程", 16, "数据库服务器进程"},
		{"数据库服务器进程", 11, "数据…进程"},
		{"数据库服务器进程", 5, "数据…"},
		{"🚀🚀🚀🚀🚀🚀", 9, "🚀🚀…🚀🚀"},
	}
	for _, tt := range tests {
		if got := truncateMiddle(tt.s, tt.n); got != tt.want {
			t.Errorf("truncateMiddle(%q, %d) = %q, want %q", tt.s, tt.n, got, tt.want)
		}
	}
	// Whatever the text, the result fits the cells given.
	for _, s := range []string{"/usr/local/bin/witr", "数据库服务器进程名称", "a数b据c库d服e务", "🚀x🚀y🚀z🚀", "e\u0301e\u0301e\u0301e\u0301e\u0301e\u0301e\u0301e\u0301e\u0301"} {
		for n := 1; n <= ansi.StringWidth(s)+1; n++ {
			if got := truncateMiddle(s, n); ansi.StringWidth(got) > n {
				t.Errorf("truncateMiddle(%q, %d) = %q, %d cells", s, n, got, ansi.StringWidth(got))
			}
		}
	}
}

func TestCenterHeader(t *testing.T) {
	tests := []struct {
		title string
		width int
		want  string
	}{
		{"PID", 9, "   PID"}, // 6 pad, 3 left
		{"PID", 3, "PID"},    // width == title width: no pad
		{"toolong", 3, "toolong"},
		{"X", 2, "X"}, // 1 pad, 0 left
	}
	for _, tt := range tests {
		if got := centerHeader(tt.title, tt.width); got != tt.want {
			t.Errorf("centerHeader(%q, %d) = %q, want %q", tt.title, tt.width, got, tt.want)
		}
	}
}

func TestMergeLocksAndOpenFiles(t *testing.T) {
	locks := []*model.LockedFile{{PID: 1, Path: "/a"}, {PID: 2, Path: "/b"}}
	opens := []*model.LockedFile{{PID: 1, Path: "/a"}, {PID: 3, Path: "/c"}}

	merged := mergeLocksAndOpenFiles(locks, opens)
	// {1,/a} is in both; it must appear once. {3,/c} is open-only and added.
	if len(merged) != 3 {
		t.Fatalf("merged length = %d, want 3 (got %v)", len(merged), merged)
	}
	// Locks come first and verbatim; the duplicate open is dropped, /c kept.
	want := []struct {
		pid  int
		path string
	}{{1, "/a"}, {2, "/b"}, {3, "/c"}}
	for i, w := range want {
		if merged[i].PID != w.pid || merged[i].Path != w.path {
			t.Errorf("merged[%d] = {%d,%q}, want {%d,%q}", i, merged[i].PID, merged[i].Path, w.pid, w.path)
		}
	}
}

func TestProcessMatches(t *testing.T) {
	p := model.Process{Command: "nginx", PID: 1234, User: "root", Cmdline: "nginx -g daemon off"}
	tests := []struct {
		search string
		want   bool
	}{
		{"nginx", true},  // command
		{"1234", true},   // pid
		{"root", true},   // user
		{"daemon", true}, // cmdline
		{"redis", false}, // no match
		{"NGINX", true},  // case doesn't matter
		{"", true},
		{"  ", true},
		{"off nginx", true},      // both words, in any order
		{"  root   1234 ", true}, // each in a column of its own
		{"nginx redis", false},   // every word has to match
	}
	for _, tt := range tests {
		if got := processMatches(p, searchWords(tt.search)); got != tt.want {
			t.Errorf("processMatches(p, %q) = %v, want %v", tt.search, got, tt.want)
		}
	}
}

func TestComparePorts(t *testing.T) {
	a := model.OpenPort{Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"}
	b := model.OpenPort{Port: 443, Protocol: "udp", Address: "127.0.0.1", State: "ESTABLISHED"}
	tests := []struct {
		col  string
		want int // comparePorts(a, b, col)
	}{
		{"port", -1},    // 80 < 443
		{"proto", -1},   // "tcp" < "udp"
		{"addr", -1},    // "0.0.0.0" < "127.0.0.1"
		{"state", 1},    // "listen" > "established"
		{"unknown", -1}, // falls back to port: 80 < 443
	}
	for _, tt := range tests {
		if got := comparePorts(a, b, tt.col); got != tt.want {
			t.Errorf("comparePorts(a, b, %q) = %d, want %d", tt.col, got, tt.want)
		}
	}
}

// W16: one listener's IPv4 and IPv6 sockets share a port. However the lister
// returns them, they sort the same way, both directions, so the rows don't
// swap places between refreshes.
func TestSortPortsBreaksTies(t *testing.T) {
	v4 := model.OpenPort{PID: 7, Port: 8080, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"}
	v6 := model.OpenPort{PID: 7, Port: 8080, Protocol: "TCP", Address: "::", State: "LISTEN"}
	other := model.OpenPort{PID: 9, Port: 22, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"}
	for _, desc := range []bool{false, true} {
		var orders []string
		for _, in := range [][]model.OpenPort{{v4, v6, other}, {v6, v4, other}, {other, v6, v4}} {
			m := MainModel{ports: slices.Clone(in), sortPortCol: "port", sortPortDesc: desc}
			m.sortPorts()
			var addrs []string
			for _, p := range m.ports {
				addrs = append(addrs, fmt.Sprintf("%d %s", p.Port, p.Address))
			}
			orders = append(orders, strings.Join(addrs, ", "))
		}
		if orders[0] != orders[1] || orders[0] != orders[2] {
			t.Errorf("desc=%v: the order depends on the input order: %q", desc, orders)
		}
	}
}

func TestSortProcessesBreaksTies(t *testing.T) {
	procs := []model.Process{
		{PID: 30, CPUPercent: 5.0, MemoryRSS: 100},
		{PID: 10, CPUPercent: 9.0, MemoryRSS: 300},
		{PID: 20, CPUPercent: 5.0, MemoryRSS: 200},
	}

	pidsAfter := func(col string, desc bool) []int {
		m := MainModel{processes: slices.Clone(procs), sortCol: col, sortDesc: desc}
		m.sortProcesses()
		return pids(m.processes)
	}

	if got := pidsAfter("pid", false); !equalInts(got, []int{10, 20, 30}) {
		t.Errorf("pid asc = %v, want [10 20 30]", got)
	}
	if got := pidsAfter("cpu", true); !equalInts(got, []int{10, 30, 20}) {
		// CPU desc: 9.0 first; the two 5.0 tie, and desc inverts the PID
		// tiebreak too, so 30 precedes 20.
		t.Errorf("cpu desc = %v, want [10 30 20]", got)
	}
	if got := pidsAfter("mem", false); !equalInts(got, []int{30, 20, 10}) {
		t.Errorf("mem asc = %v, want [30 20 10]", got)
	}
}

func TestAdjustRefreshInterval(t *testing.T) {
	s := time.Second
	type step struct {
		took     time.Duration
		interval time.Duration
		slow     int
		fast     int
	}
	// Start at the base 3s; walk a slow spell up, then a fast spell back down.
	steps := []step{
		{2 * s, 3 * s, 1, 0}, // 67% of 3s -> slow, streak 1 (no change yet)
		{2 * s, 6 * s, 0, 0}, // slow again -> grow to 6s, reset
		{2 * s, 6 * s, 0, 0}, // 33% of 6s -> stable band, reset
		{1 * s, 6 * s, 0, 1}, // 17% of 6s -> fast, streak 1
		{1 * s, 3 * s, 0, 0}, // fast again -> shrink to 3s (floor), reset
		{1 * s, 3 * s, 0, 0}, // 33% of 3s -> stable, already at floor
	}
	interval, slow, fast := 3*s, 0, 0
	for i, st := range steps {
		interval, slow, fast = adjustRefreshInterval(interval, st.took, slow, fast)
		if interval != st.interval || slow != st.slow || fast != st.fast {
			t.Errorf("step %d (took %v): got (%v, %d, %d), want (%v, %d, %d)",
				i, st.took, interval, slow, fast, st.interval, st.slow, st.fast)
		}
	}

	// Ceiling: a second slow sample at the cap stays at the cap.
	if got, _, _ := adjustRefreshInterval(maxRefreshInterval, 25*s, 1, 0); got != maxRefreshInterval {
		t.Errorf("ceiling: got %v, want %v", got, maxRefreshInterval)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// -i -x names a process as `witr -x` does: case ignored, on Linux also by
// the 15 characters ps shows of a longer name, on Windows also without .exe.
func TestNamedExactly(t *testing.T) {
	tests := []struct {
		command, name string
		want          bool
	}{
		{"nginx", "NGINX", true},
		{"nginx", "ngin", false},
		{"systemd-resolved", "systemd-resolve", runtime.GOOS == "linux"},
		{"systemd-resolved", "systemd-resolv", false},
		{"notepad.exe", "notepad", runtime.GOOS == "windows"},
	}
	for _, tt := range tests {
		if got := namedExactly(tt.command, tt.name); got != tt.want {
			t.Errorf("namedExactly(%q, %q) = %v, want %v", tt.command, tt.name, got, tt.want)
		}
	}
}

// The Ports tab's default view lists what accepts connections or datagrams,
// as witr all --listening does: not a program's outgoing UDP socket.
func TestPortListListeningOnly(t *testing.T) {
	m := listWith(t)
	m.ports = []model.OpenPort{
		{PID: 1, Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{PID: 2, Port: 53, Protocol: "udp", Address: "0.0.0.0", State: "OPEN"},
		{PID: 3, Port: 5353, Protocol: "udp", Address: "192.168.1.5", State: "OPEN", RemoteAddress: "192.168.1.1", RemotePort: 53},
		{PID: 4, Port: 40000, Protocol: "tcp", Address: "192.168.1.5", State: "ESTABLISHED", RemoteAddress: "1.1.1.1", RemotePort: 443},
	}
	m.updatePortTable()
	var got []string
	for _, r := range m.portTable.Rows() {
		got = append(got, strings.TrimSpace(r[0]))
	}
	if want := []string{"53", "80"}; !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf("default view lists ports %v, want %v", got, want)
	}
	m.showAllPorts = true
	m.updatePortTable()
	if n := len(m.portTable.Rows()); n != 4 {
		t.Errorf("the all view lists %d rows, want 4", n)
	}
}

// An exact port (-i --port) with no listener shows its sockets, as --port
// finds them: a connected UDP socket, or one Windows doesn't count. With a
// listener, the default view stays the listeners, owners included.
func TestExactPortWithoutListener(t *testing.T) {
	m := listWith(t)
	m.ports = []model.OpenPort{
		{PID: 1, Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{PID: 5, Port: 80, Protocol: "tcp", Address: "10.0.0.2", State: "ESTABLISHED", RemoteAddress: "10.0.0.9", RemotePort: 5000},
		{PID: 3, Port: 5353, Protocol: "udp", Address: "192.168.1.5", State: "OPEN", RemoteAddress: "192.168.1.1", RemotePort: 53},
	}
	m.exactPort = true
	m.portInput.SetValue("5353")
	m.updatePortTable()
	if rows := m.portTable.Rows(); len(rows) != 1 || strings.TrimSpace(rows[0][0]) != "5353" {
		t.Fatalf("exact port 5353 rows = %v, want its socket", rows)
	}
	m.updatePortDetails()
	if rows := m.portDetailTable.Rows(); len(rows) != 1 || strings.TrimSpace(rows[0][0]) != "3" {
		t.Errorf("exact port 5353 owners = %v, want pid 3", rows)
	}
	m.activeTab = tabPorts
	if v := m.View().Content; !strings.Contains(v, "[ALL]") {
		t.Error("the footer doesn't say the list has sockets that aren't listening")
	}
	m.portInput.SetValue("80")
	m.updatePortTable()
	if rows := m.portTable.Rows(); len(rows) != 1 || rows[0][3] != "LISTEN" {
		t.Errorf("exact port 80 rows = %v, want its listener only", rows)
	}
}

// Every tab's search finds the rows that have all of its words, wherever in
// the row they are.
func TestSearchWordsOnEveryTab(t *testing.T) {
	m := listWith(t,
		model.Process{PID: 10, Command: "python3", User: "ann", Cmdline: "python3 -m http.server 8000"},
		model.Process{PID: 11, Command: "python3", User: "bob", Cmdline: "python3 app.py"},
	)
	m.ports = []model.OpenPort{
		{PID: 10, Port: 8000, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{PID: 11, Port: 8000, Protocol: "tcp", Address: "127.0.0.1", State: "LISTEN"},
	}
	m.containers = []*model.ContainerMatch{
		{ID: "a1", Name: "web", Runtime: "docker", Image: "nginx"},
		{ID: "b2", Name: "web", Runtime: "podman", Image: "nginx"},
	}
	m.locks = []*model.LockedFile{
		{PID: 10, Process: "python3", Type: "FLOCK", Mode: "WRITE", Path: "/run/a.lock"},
		{PID: 11, Process: "python3", Type: "POSIX", Mode: "WRITE", Path: "/run/b.lock"},
	}
	m.input.SetValue("8000 Python")
	m.portInput.SetValue("127.0 8000")
	m.containerInput.SetValue("podman web")
	m.lockInput.SetValue("write posix")
	m.filterProcesses()
	m.updatePortTable()
	m.updateContainerTable()
	m.updateLockTable()

	if len(m.filtered) != 1 || m.filtered[0].PID != 10 {
		t.Errorf("Processes: found %v, want pid 10", m.filtered)
	}
	if rows := m.portTable.Rows(); len(rows) != 1 || rows[0][2] != "127.0.0.1" {
		t.Errorf("Ports: found %v, want the one on 127.0.0.1", rows)
	}
	if len(m.filteredContainers) != 1 || m.filteredContainers[0].ID != "b2" {
		t.Errorf("Containers: found %d, want podman's", len(m.filteredContainers))
	}
	if len(m.filteredLocks) != 1 || m.filteredLocks[0].PID != 11 {
		t.Errorf("Locks: found %d, want the POSIX lock", len(m.filteredLocks))
	}
}
