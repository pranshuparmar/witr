package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

// withDown returns a model on the Down tab, showing three endings.
func withDown(t *testing.T, w, h int) MainModel {
	t.Helper()
	at := time.Now()
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: w, Height: h})
	m, _ = step(t, m, press(downKey))
	if m.activeTab != tabDown {
		t.Fatalf("%s opens tab %d", downKey, m.activeTab)
	}
	if s := ansi.Strip(m.render()); !strings.Contains(s, "Loading...") {
		t.Errorf("before its list the tab doesn't say it's loading:\n%s", s)
	}
	m, _ = step(t, m, downListMsg{scan: m.scans[tabDown].started, report: ending.Report{Endings: []model.Ending{
		{Name: "web.service", Type: model.SourceSystemd, State: model.EndFailed, PID: 812, EndedAt: at.Add(-3 * time.Minute),
			Chain: []model.EndStep{{Program: "caddy", PID: 812, What: "exited with code 1"}}, LastOutput: []string{"no config"}},
		{Name: "cache", Type: model.SourceContainer, Manager: "docker", State: model.EndKilled, EndedAt: at.Add(-90 * time.Minute),
			Chain: []model.EndStep{{What: "it ran out of memory"}}},
		{Name: "app", Type: model.SourceUnknown, State: model.EndCrashed, PID: 99, EndedAt: at.Add(-30 * time.Second),
			Chain: []model.EndStep{{Program: "app", PID: 99, What: "crashed with SIGSEGV"}}},
	}}})
	return m
}

// press is a key press of a character, or of Tab.
func press(key string) tea.KeyPressMsg {
	if key == "tab" {
		return tea.KeyPressMsg{Code: tea.KeyTab}
	}
	return keyRunes(key)
}

func downNames(m MainModel) string {
	var names []string
	for _, r := range m.downTable.Rows() {
		names = append(names, r[1])
	}
	return strings.Join(names, " ")
}

func TestDownTab(t *testing.T) {
	m := withDown(t, 120, 30)
	if got := downNames(m); got != "app web.service cache" || m.downTable.Cursor() != 0 {
		t.Errorf("the last to end isn't first, or not selected: %s, row %d", got, m.downTable.Cursor())
	}
	screen := ansi.Strip(m.render())
	for _, want := range []string{downKey + ". Down", "Total: 3", "caddy (pid 812) exited with code 1", "docker"} {
		if !strings.Contains(screen, want) {
			t.Errorf("missing %q:\n%s", want, screen)
		}
	}
	for key, want := range map[string]string{"n": "app cache web.service", "r": "app cache web.service", "s": "app web.service cache", "t": "cache web.service app"} {
		n, _ := step(t, m, press(key))
		if got := downNames(n); got != want {
			t.Errorf("sorted by %s: %s, want %s", key, got, want)
		}
	}

	m, _ = step(t, m, press("/"))
	for _, k := range strings.Split("memory", "") {
		m, _ = step(t, m, press(k))
	}
	if got := downNames(m); got != "cache" {
		t.Errorf("searching the reason: %s", got)
	}
}

// The selection stays on its row when a new list comes in, and the row's age
// has changed meanwhile.
func TestDownTabKeepsSelection(t *testing.T) {
	m := withDown(t, 120, 30)
	m, _ = step(t, m, press("n"))
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = step(t, m, arrowFlushMsg{})
	was := m.filteredDown[m.downTable.Cursor()].Name
	list := append([]model.Ending{{Name: "aaa", State: model.EndFailed, EndedAt: time.Now()}}, m.down...)
	m.scans[tabDown].started++
	m, _ = step(t, m, downListMsg{scan: m.scans[tabDown].started, report: ending.Report{Endings: list}})
	if got := m.filteredDown[m.downTable.Cursor()].Name; got != was || len(m.filteredDown) != 4 {
		t.Errorf("%s is selected, was %s", got, was)
	}
}

func TestDownDetail(t *testing.T) {
	m := withDown(t, 120, 30)
	m, _ = step(t, m, press("n"))
	m.downTable.SetCursor(2)
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	screen := ansi.Strip(m.render())
	if m.state != stateDetail || m.selectedEnding == nil || !strings.Contains(screen, "Not Running : web.service [failed]") || !strings.Contains(screen, "no config") {
		t.Fatalf("the report isn't shown:\n%s", screen)
	}
	// There's no environment pane to move to, and no process to act on.
	for _, k := range []string{"tab", "l", "a"} {
		if m, _ = step(t, m, press(k)); m.envFocused() || m.actionActive() {
			t.Errorf("%s moved the focus or opened the actions", k)
		}
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.state != stateList || m.activeTab != tabDown || m.selectedEnding != nil {
		t.Error("Esc doesn't go back to the Down tab")
	}
}

func TestDownTabMouse(t *testing.T) {
	m := withDown(t, 120, 30)
	m, _ = step(t, m, press("1"))
	x := 47 + locksTabWidth
	m, _ = step(t, m, tea.MouseClickMsg{X: x + 2, Y: 1, Button: tea.MouseLeft})
	if m.activeTab != tabDown {
		t.Fatalf("a click on the tab opens tab %d", m.activeTab)
	}
	m, _ = step(t, m, tea.MouseClickMsg{X: 6, Y: 7, Button: tea.MouseLeft})
	if got := downNames(m); got != "cache web.service app" {
		t.Errorf("a click on the Ended header: %s", got)
	}
	for range 2 {
		m, _ = step(t, m, tea.MouseClickMsg{X: 6, Y: 10, Button: tea.MouseLeft})
	}
	if m.state != stateDetail || m.selectedEnding.Name != "web.service" {
		t.Errorf("a double click on the second row: state %d, %+v", m.state, m.selectedEnding)
	}
}

// The note about jobs that aren't listed names as many as there is room for, so
// that what it says of them can be read.
func TestDownNoteFits(t *testing.T) {
	t.Parallel()
	const why = "Only launchd's log tells whether somebody asked for that, and any user can add lines there"
	other := "launchd didn't answer, so some of its jobs may be missing"
	for _, width := range []int{60, 80, 150, 220} {
		for _, n := range []int{1, 2, 8, 40} {
			for _, more := range []bool{false, true} {
				var jobs []string
				for i := range n {
					jobs = append(jobs, fmt.Sprintf("com.example.job-%02d (ended by SIGKILL)", i))
				}
				notes := []string{ending.NotListed(jobs, n)}
				if more {
					notes = append([]string{other}, notes...)
				}
				m := withDown(t, width, 24)
				m, _ = step(t, m, downListMsg{scan: m.scans[tabDown].shown, report: ending.Report{Endings: m.down, Notes: notes, Unlisted: jobs}})
				screen := ansi.Strip(m.render())
				if got := strings.Count(screen, "\n") + 1; got != 24 {
					t.Errorf("%d columns, %d jobs: the screen has %d lines", width, n, got)
				}
				text := strings.Join(strings.Fields(strings.ReplaceAll(screen, "│", " ")), " ")
				named := strings.Count(text, "com.example.job-")
				if width == 60 && more { // too narrow for both, which shows
					if !strings.Contains(text, other) || !strings.Contains(text, "…") {
						t.Errorf("%d columns, %d jobs: a cut that doesn't show:\n%s", width, n, screen)
					}
					continue
				}
				if !strings.Contains(text, why) || more && !strings.Contains(text, other) {
					t.Errorf("%d columns, %d jobs: the note's end is cut off:\n%s", width, n, screen)
				}
				if rest := fmt.Sprintf(" and %d more. Only", n-named); named < n && !strings.Contains(text, rest) || named == 0 || n > 8 && named == n {
					t.Errorf("%d columns: it names %d of %d jobs:\n%s", width, named, n, screen)
				}
			}
		}
	}
}

func TestDownTabNothing(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 100, Height: 24})
	_ = m.showTab(tabDown)
	m, _ = step(t, m, downListMsg{scan: m.scans[tabDown].started})
	screen := ansi.Strip(m.render())
	if !strings.Contains(screen, "Nothing has failed, crashed or been killed") || strings.Count(screen, "\n")+1 != 24 {
		t.Errorf("%s", screen)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter}) // no row to open
	if m.state != stateList {
		t.Error("Enter opened a row of an empty list")
	}
	// The tick looks again, but not as often as it lists processes.
	m, _ = step(t, m, []model.Process{{PID: 1, Command: "init"}})
	n := m.scans[tabDown].started
	m.lastRefresh = time.Now().Add(-time.Minute)
	m, _ = step(t, m, tickMsg(time.Now()))
	if m.scans[tabDown].started != n {
		t.Error("the tick reads the logs again at once")
	}
	m, _ = step(t, m, []model.Process{{PID: 1, Command: "init"}})
	m.lastRefresh, m.downRead, m.scans[tabDown].next = time.Now().Add(-time.Minute), time.Now().Add(-time.Minute), time.Time{}
	m, _ = step(t, m, tickMsg(time.Now()))
	if m.scans[tabDown].started != n+1 {
		t.Error("the tick never reads the logs again")
	}
}
