package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

// sized returns a model laid out at the given window size with a little data in
// every tab, so the view functions have something real to render.
func sized(t *testing.T, w, h int) MainModel {
	t.Helper()
	m := InitialModel("v1.2.3")
	m, _ = step(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	m.processes = []model.Process{{PID: 1, Command: "nginx", User: "root"}}
	m.filterProcesses()
	m.ports = []model.OpenPort{{Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"}}
	m.updatePortTable()
	m.containers = []*model.ContainerMatch{{ID: "abc123", Name: "web", Runtime: "docker"}}
	m.updateContainerTable()
	m.locks = []*model.LockedFile{{PID: 1, Process: "nginx", Path: "/var/run/nginx.pid"}}
	m.updateLockTable()
	m.down = []model.Ending{{Name: "web.service", State: model.EndFailed, Chain: []model.EndStep{{Program: "caddy", What: "exited with code 1"}}}}
	m.updateDownTable()
	return m
}

func TestViewListRendersEveryTab(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		for _, tabName := range []tab{tabProcesses, tabPorts, tabContainers, tabLocks, tabDown} {
			m := sized(t, sz[0], sz[1])
			m.activeTab = tabName
			out := m.render()
			if out == "" {
				t.Errorf("View() empty at %dx%d tab %d", sz[0], sz[1], tabName)
			}
			if !strings.Contains(out, "witr") {
				t.Errorf("View() missing title at %dx%d tab %d", sz[0], sz[1], tabName)
			}
		}
	}
}

func TestViewListSearchAndStatus(t *testing.T) {
	// A transient status message takes over the status line.
	m := sized(t, 120, 40)
	m.statusMsg = "Error: nope"
	if out := m.render(); !strings.Contains(out, "nope") {
		t.Errorf("status message not rendered:\n%s", out)
	}

	// With the filter focused, the help line switches to search mode.
	m = sized(t, 120, 40)
	m.input.Focus()
	if out := m.render(); !strings.Contains(out, "Searching") {
		t.Errorf("focused filter should render search-mode status:\n%s", out)
	}
}

func TestViewProcessDetail(t *testing.T) {
	m := sized(t, 120, 40)
	m.state = stateDetail
	m.selectedDetail = &model.Result{
		Process:  model.Process{PID: 42, Command: "nginx"},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 42, Command: "nginx"}},
	}
	m.updateDetailViewport()
	m.updateEnvViewport()

	out := m.render()
	if !strings.Contains(out, "witr") || !strings.Contains(out, "PID 42") {
		t.Errorf("process detail view missing expected chrome:\n%s", out)
	}
}

func TestViewProcessDetailFooterStates(t *testing.T) {
	base := func() MainModel {
		m := sized(t, 120, 40)
		m.state = stateDetail
		m.selectedDetail = &model.Result{Process: model.Process{PID: 7, Command: "x"}}
		m.actionTarget = &m.selectedDetail.Process
		m.updateDetailViewport()
		return m
	}

	tests := []struct {
		name    string
		mutate  func(*MainModel)
		wantSub string
	}{
		{"action menu", func(m *MainModel) { m.actionMenuOpen = true }, "x (PID 7) → [k]ill"},
		{"confirm kill", func(m *MainModel) { m.pendingAction = actionKill }, "Kill x (PID 7)?"},
		{"confirm hangup", func(m *MainModel) { m.pendingAction = actionHangup }, "Send hangup (SIGHUP) to x (PID 7)?"},
		{"confirm interrupt", func(m *MainModel) { m.pendingAction = actionInterrupt }, "Send interrupt (SIGINT, as Ctrl+C) to x (PID 7)?"},
		{"confirm pause", func(m *MainModel) { m.pendingAction = actionPause }, "Pause x (PID 7)?"},
		{"renice prompt", func(m *MainModel) { m.pendingAction = actionRenice }, "Nice value for x (PID 7)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := base()
			tt.mutate(&m)
			if out := m.render(); !strings.Contains(out, tt.wantSub) {
				t.Errorf("footer for %s missing %q:\n%s", tt.name, tt.wantSub, out)
			}
		})
	}
}

func TestViewListActionShowsTarget(t *testing.T) {
	m := sized(t, 160, 40)
	m.actionTarget = &model.Process{
		PID: 2516, Command: "firefox", User: "alice",
		StartedAt: time.Now().Add(-3 * time.Hour), Cmdline: "/usr/lib/firefox/firefox -contentproc",
	}
	m.pendingAction = actionKill

	out := m.render()
	for _, want := range []string{
		"Target: firefox (PID 2516) · user alice · started 3 hours ago · /usr/lib/firefox/firefox -contentproc",
		"Kill firefox (PID 2516)? [y]es / [n]o",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("list view missing %q:\n%s", want, out)
		}
	}

	// The extra line replaces the spacer, so the screen height is unchanged.
	m.pendingAction = actionNone
	if got, want := lipgloss.Height(out), lipgloss.Height(m.render()); got != want {
		t.Errorf("action prompt changed view height: %d, want %d", got, want)
	}
}

// The end of a prompt has its keys: a long name, or a narrow terminal, must not
// push them off the one line the footer has.
func TestActionPromptsKeepTheirKeys(t *testing.T) {
	long := "com.example.a-program-with-a-very-long-name-that-goes-on.helper"
	for _, tc := range []struct {
		width   int
		command string
		pending actionKind
		want    []string
	}{
		{80, "firefox", actionNone, []string{"[k]ill", "Esc/q: cancel"}},
		{80, long, actionNone, []string{"[k]ill", "Esc/q: cancel"}},
		{80, long, actionKill, []string{"Kill com.example.", "(PID 1234567)? [y]es / [n]o"}},
		{80, long, actionInterrupt, []string{"(PID 1234567)? [y]es / [n]o"}},
		{74, "firefox", actionInterrupt, []string{"to PID 1234567? [y]es / [n]o"}},
		{80, long, actionRenice, []string{"(PID 1234567) (−20…19): "}},
		{160, long, actionNone, []string{long + " (PID 1234567) → [k]ill", "Esc/q: cancel"}},
	} {
		m := sized(t, tc.width, 24)
		m.actionTarget = &model.Process{PID: 1234567, Command: tc.command, User: "alice", StartedAt: time.Now()}
		m.pendingAction, m.actionMenuOpen = tc.pending, true
		m.reniceInput.SetValue("-20")
		out := m.render()
		for _, want := range append(tc.want, map[bool]string{true: "-20"}[tc.pending == actionRenice]) {
			if !strings.Contains(out, want) {
				t.Errorf("%d columns, %s, %v: no %q in\n%s", tc.width, tc.command, tc.pending, want, out)
			}
		}
	}
}

// Every search box spans the window.
func TestSearchBoxesFollowTheWindow(t *testing.T) {
	m := sized(t, 160, 40)
	for i, in := range []textInput{m.input, m.portInput, m.containerInput, m.lockInput, m.downInput} {
		if in.Width != 152 {
			t.Errorf("box %d is %d columns wide", i+1, in.Width)
		}
	}
}

func TestActionTargetLineFitsWidth(t *testing.T) {
	p := model.Process{PID: 1, Command: "node", User: "u", Cmdline: strings.Repeat("x", 300)}
	if got := lipgloss.Width(actionTargetLine(p, 60)); got > 60 {
		t.Errorf("target line width = %d, want <= 60", got)
	}
}

func TestViewContainerDetail(t *testing.T) {
	m := sized(t, 120, 40)
	m.state = stateDetail
	m.selectedContainer = &model.ContainerMatch{ID: "abc123def456", Name: "web", Runtime: "docker"}
	m.selectedDetail = nil
	m.updateDetailViewport()

	if out := m.render(); !strings.Contains(out, "witr") {
		t.Errorf("container detail view missing title:\n%s", out)
	}
}

func TestViewDetailLoading(t *testing.T) {
	m := sized(t, 120, 40)
	m.state = stateDetail
	m.selectedDetail = nil
	m.selectedContainer = nil

	if out := m.render(); !strings.Contains(out, "Loading") {
		t.Errorf("detail view with no data should show a loading placeholder:\n%s", out)
	}
}

func TestViewQuittingIsBlank(t *testing.T) {
	m := sized(t, 120, 40)
	m.quitting = true
	if out := m.render(); out != "" {
		t.Errorf("a quitting model should render nothing, got %q", out)
	}
}

// The layout reserves one footer line, so a footer too long for the terminal
// is cut instead of wrapping onto a second line and pushing the title off
// screen.
func TestFooterStaysOneLine(t *testing.T) {
	long := strings.Repeat("Esc/q: Quit | ", 20)
	if got := lipgloss.Height(footerStyle.Width(76).Render(long)); got != 2 {
		t.Errorf("footer height = %d, want its rule plus one line", got)
	}
}

// The Locks tab shows what the scan couldn't cover on the line above the
// footer, cut to one line.
func TestViewLocksNote(t *testing.T) {
	m := sized(t, 120, 40)
	m.activeTab = tabLocks
	m.lockNote = "Your processes only; sudo shows every user's locks. " + strings.Repeat("x", 300)
	out := m.render()
	if !strings.Contains(out, "Your processes only") {
		t.Error("lock note missing from the Locks tab")
	}
	if strings.Contains(out, "use sudo for full paths") {
		t.Error("the generic sudo hint should give way to the note")
	}
	if !strings.Contains(ansi.Strip(out), "xxx…") {
		t.Error("the note is cut without a sign")
	}
	if got := lipgloss.Height(out); got > 40 {
		t.Errorf("view height %d with a long note, want at most 40", got)
	}
	m.activeTab = tabProcesses
	if strings.Contains(m.render(), "Your processes only") {
		t.Error("lock note shown outside the Locks tab")
	}
}

// layoutModel is a model with enough data in every tab to fill it, and long
// text that a narrow window can't show whole.
func layoutModel(t *testing.T, w, h int) MainModel {
	t.Helper()
	m, _ := step(t, InitialModel("v1.2.3"), tea.WindowSizeMsg{Width: w, Height: h})
	var procs []model.Process
	for i := range 40 {
		procs = append(procs, model.Process{
			PID: 100 + i, Command: fmt.Sprintf("a-rather-long-process-name-%02d", i), User: "someuser",
			Cmdline:   fmt.Sprintf("/usr/local/bin/proc-%02d --config /etc/proc.conf --a-long-option-value", i),
			MemoryRSS: uint64(40-i) << 20, StartedAt: time.Unix(1_700_000_000, 0),
		})
	}
	m, _ = step(t, m, procs)
	m, _ = step(t, m, treeMsg{Result: model.Result{Process: procs[0], Ancestry: []model.Process{{PID: 1, Command: "init"}, procs[0]}}})
	m, _ = step(t, m, portListMsg{ports: []model.OpenPort{
		{PID: 100, Port: 8080, Protocol: "TCP6", Address: "fe80::1234:5678:9abc:def0", State: "LISTEN"},
		{PID: 101, Port: 52000, Protocol: "TCP", Address: "192.168.100.200", State: "ESTABLISHED"},
	}})
	m, _ = step(t, m, containerListMsg{containers: []*model.ContainerMatch{{
		ID: "0123456789abcdef", Name: "a-container-with-a-long-name", Runtime: "docker", Image: "registry.example.com/team/image:1.2.3",
		Status: "Up 2 hours (healthy)", Ports: "0.0.0.0:8080->80/tcp", Command: "nginx -g 'daemon off;'",
	}}})
	m.activeTab = tabLocks
	m, _ = step(t, m, lockListMsg{
		locks: []*model.LockedFile{{PID: 100, Process: "a-rather-long-process-name-00", Type: "POSIX", Mode: "WRITE",
			Path: "/Users/someone/Library/Application Support/Some App/a/very/long/path/to/database.sqlite-wal"}},
		note: "a note long enough that a narrow window has to wrap it onto a second line, or cut it short",
	})
	m, _ = step(t, m, downListMsg{scan: m.scans[tabDown].started, report: ending.Report{Endings: []model.Ending{{
		Type: model.SourceSystemd, Manager: "systemd", Name: "a-service-with-a-long-name.service", State: model.EndRestarting, EndedAt: time.Now().Add(-23 * time.Hour),
		Chain: []model.EndStep{{Program: "a-service", PID: 100, What: "exited with code 1"}, {Program: "systemd", PID: 1, What: "waits before it starts it again: 10 s"}},
	}}}})
	m.activeTab = tabProcesses
	return m
}

// L23: every screen is exactly the window's size. Nothing wraps or runs past
// the last line, so the terminal doesn't scroll the title and tabs off the
// top, and the footer stays on screen.
func TestScreensFitTheWindow(t *testing.T) {
	sizes := [][2]int{{40, 12}, {60, 16}, {80, 24}, {100, 30}, {120, 30}, {120, 35}, {138, 40}, {140, 40}, {160, 45}, {220, 50}}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		base := layoutModel(t, w, h)
		screens := map[string]MainModel{}
		for _, tb := range []tab{tabProcesses, tabPorts, tabContainers, tabLocks, tabDown} {
			m := base
			m.activeTab = tb
			screens[fmt.Sprintf("tab %d", tb)] = m
		}
		screens["action menu"], _ = step(t, base, keyRunes("a"))
		loading := base
		loading.state = stateDetail
		screens["loading"] = loading
		screens["process detail"] = openedWith(t, base, model.Result{Process: base.processes[0], Ancestry: base.processes[:1]})
		screens["container detail"] = openedWith(t, base, base.containers[0])
		for name, m := range screens {
			lines := strings.Split(ansi.Strip(m.render()), "\n")
			wide := 0
			for _, l := range lines {
				wide = max(wide, ansi.StringWidth(l))
			}
			if len(lines) != h || wide != w {
				t.Errorf("%dx%d %s: the screen is %dx%d", w, h, name, wide, len(lines))
				continue
			}
			if !strings.HasPrefix(lines[1], "│  witr") || !strings.HasPrefix(lines[h-1], "└") {
				t.Errorf("%dx%d %s: the title or the bottom edge is off screen:\n%s", w, h, name, strings.Join(lines, "\n"))
			}
		}
	}
}

// The columns of every table fit its width from 80 columns up, so headers
// stay on one line and rows aren't cut.
func TestColumnsFitTheirTables(t *testing.T) {
	t.Parallel()
	for w := 80; w <= 220; w++ {
		m := layoutModel(t, w, 40)
		for name, tbl := range map[string]table.Model{
			"processes": m.table, "ports": m.portTable, "owners": m.portDetailTable,
			"containers": m.containerTable, "locks": m.lockTable,
		} {
			if got := tableWidth(tbl.Columns()); got > tbl.Width() {
				t.Errorf("width %d: the %s columns take %d of %d", w, name, got, tbl.Width())
			}
		}
	}
}

// Until a tab's first list arrives its footer says it's loading, not that
// it has none.
func TestFooterLoadingUntilFirstList(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 200, Height: 30})
	footer := func(m MainModel) string { return ansi.Strip(m.render()) }

	_ = m.showTab(tabContainers)
	if got := footer(m); !strings.Contains(got, "Loading...") || strings.Contains(got, "Total: 0") {
		t.Errorf("Containers before its list: footer doesn't say it's loading:\n%s", got)
	}
	m, _ = step(t, m, containerListMsg{scan: m.scans[tabContainers].started})
	if got := footer(m); !strings.Contains(got, "Total: 0") {
		t.Errorf("Containers after an empty list: want Total: 0:\n%s", got)
	}

	_ = m.showTab(tabPorts)
	if got := footer(m); !strings.Contains(got, "Loading... [LISTEN]") {
		t.Errorf("Ports before its list: footer doesn't say it's loading:\n%s", got)
	}
	m, _ = step(t, m, portListMsg{scan: m.scans[tabPorts].started})
	if got := footer(m); !strings.Contains(got, "Total: 0 [LISTEN]") {
		t.Errorf("Ports after an empty list: want Total: 0:\n%s", got)
	}

	if locksTabEnabled {
		_ = m.showTab(tabLocks)
		if got := footer(m); !strings.Contains(got, "Loading... [LOCKED]") {
			t.Errorf("Locks before its list: footer doesn't say it's loading:\n%s", got)
		}
		m, _ = step(t, m, lockListMsg{scan: m.scans[tabLocks].started})
		if got := footer(m); !strings.Contains(got, "Total: 0 [LOCKED]") {
			t.Errorf("Locks after an empty list: want Total: 0:\n%s", got)
		}
	}
}

// A Locks note too long for one line wraps onto up to three, and the table
// gives up the rows it takes, so neither the note's end nor a row is cut.
func TestLockNoteWraps(t *testing.T) {
	if !locksTabEnabled {
		t.Skip("no Locks tab here")
	}
	note := "Your processes only; sudo shows every user's locks. 832 files not checked for fcntl locks (privacy-guarded folders, other volumes). 34 flock locks on unchecked files may be released."
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 80, Height: 30})
	_ = m.showTab(tabLocks)
	var locks []*model.LockedFile
	for i := range 60 {
		locks = append(locks, &model.LockedFile{PID: 100 + i, Process: "p", Path: fmt.Sprintf("/var/lib/f%02d", i), Type: "POSIX", Mode: "W"})
	}
	full := m.lockTable.Height()
	m, _ = step(t, m, lockListMsg{scan: m.scans[tabLocks].started, locks: locks, note: note})
	screen := ansi.Strip(m.render())
	if flat := strings.Join(strings.Fields(screen), " "); !strings.Contains(flat, "may be released.") {
		t.Errorf("the note's end isn't on the screen:\n%s", screen)
	}
	if got := m.lockTable.Height(); got != full-2 {
		t.Errorf("with a three-line note the table is %d rows, want %d", got, full-2)
	}
	if got := strings.Count(screen, "\n") + 1; got != m.height {
		t.Errorf("the screen is %d lines, want %d", got, m.height)
	}
	m.lockTable.GotoBottom()
	if screen := ansi.Strip(m.render()); !strings.Contains(screen, strings.TrimSpace(m.lockTable.SelectedRow()[4])) {
		t.Errorf("the table's last row is cut:\n%s", screen)
	}

	// Without a note, the table has its rows back.
	m.dropLocks()
	if got := m.lockTable.Height(); got != full {
		t.Errorf("without a note the table is %d rows, want %d", got, full)
	}
}
