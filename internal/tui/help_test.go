package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

// detailOf is sized with the report on a process open.
func detailOf(t *testing.T, w, h int) MainModel {
	t.Helper()
	m := sized(t, w, h)
	m.state = stateDetail
	m.selectedDetail = &model.Result{Process: model.Process{PID: 42, Command: "nginx"}}
	m.updateDetailViewport()
	m.updateEnvViewport()
	return m
}

func openHelp(t *testing.T, m MainModel) MainModel {
	t.Helper()
	m, _ = step(t, m, keyRunes("?"))
	if !m.helpOpen {
		t.Fatal("? didn't open the help")
	}
	return m
}

// The help has every letter that does something on its screen, and no other:
// each letter is pressed there, and what it changed is compared.
func TestHelpHasTheKeysThatWork(t *testing.T) {
	screens := map[string]MainModel{"report": detailOf(t, 120, 40)}
	container := detailOf(t, 120, 40)
	container.selectedDetail, container.selectedContainer = nil, &model.ContainerMatch{ID: "abc", Name: "web"}
	screens["container"] = container
	ending := detailOf(t, 120, 40)
	ending.selectedDetail, ending.selectedEnding = nil, &model.Ending{Name: "web"}
	screens["ending"] = ending
	for tb, name := range tabNames {
		if tb == tabLocks && !locksTabEnabled {
			continue
		}
		m := sized(t, 120, 40)
		m.activeTab = tb
		screens[name] = m
	}
	does := func(m MainModel) string {
		return fmt.Sprint(m.sortCol, m.sortDesc, m.sortPortCol, m.sortPortDesc, m.sortContainerCol, m.sortContainerDesc,
			m.sortLockCol, m.sortLockDesc, m.sortDownCol, m.sortDownDesc, m.showAllPorts, m.showAllFiles, m.actionMenuOpen, m.listFocus, m.detailFocus,
			m.state, m.searchFocused(), m.quitting, m.helpOpen, m.activeTab)
	}
	for name, m := range screens {
		listed := map[string]bool{}
		for _, s := range m.helpSections() {
			for _, k := range append(slices.Clone(s.keys), s.sorts...) {
				for _, key := range strings.FieldsFunc(k.keys, func(r rune) bool { return r == '/' || r == ',' || r == ' ' }) {
					listed[key] = true
				}
				if k.keys == "/" {
					listed["/"] = true
				}
			}
		}
		for _, key := range strings.Split("abcdefghijklmnopqrstuvwxyz/?", "") {
			moves := strings.Contains("bdfgjku", key) // the lists' and the report's own scrolling keys
			before := does(m)
			// Some keys show nothing the first time: the list is sorted that way.
			after, _ := step(t, m, keyRunes(key))
			works := does(after) != before
			if !works {
				after, _ = step(t, after, tea.KeyPressMsg{Code: tea.KeyTab})
				before = does(after)
				after, _ = step(t, after, keyRunes(key))
				works = does(after) != before
			}
			if works && !listed[key] {
				t.Errorf("%s: %q does something the help doesn't say", name, key)
			}
			if !works && !moves && listed[key] {
				t.Errorf("%s: the help has %q, which does nothing", name, key)
			}
		}
	}
}

func TestHelpOpensAndCloses(t *testing.T) {
	list := sized(t, 100, 30)
	for name, m := range map[string]MainModel{"list": list, "report": detailOf(t, 100, 30)} {
		for _, key := range []tea.KeyPressMsg{keyRunes("?"), keyRunes("q"), {Code: tea.KeyEscape}, {Code: tea.KeyEnter}} {
			open := openHelp(t, m)
			if out := stripAnsi(open.render()); !strings.Contains(out, "Everywhere") || !strings.Contains(out, "Ctrl+C") {
				t.Errorf("%s: no help on the screen:\n%s", name, out)
			}
			closed, _ := step(t, open, key)
			if closed.helpOpen || closed.quitting || closed.state != m.state {
				t.Errorf("%s: %s: help open %v, quitting %v, state %v", name, key, closed.helpOpen, closed.quitting, closed.state)
			}
		}
	}

	// What the keys do elsewhere waits until the help is closed.
	open := openHelp(t, list)
	for _, key := range []string{"a", "/", "u", "n"} {
		after, _ := step(t, open, keyRunes(key))
		if !after.helpOpen || after.actionActive() || after.searchFocused() || after.sortCol != list.sortCol {
			t.Errorf("%q acted behind the help", key)
		}
	}
	if after, _ := step(t, open, click(20, 8)); !after.helpOpen || after.state != stateList {
		t.Error("a click acted behind the help")
	}

	if ports, _ := step(t, open, keyRunes("2")); ports.helpOpen || ports.activeTab != tabPorts {
		t.Errorf("2 in the help: tab %v, help open %v", ports.activeTab, ports.helpOpen)
	}
	if down, _ := step(t, open, keyRunes(downKey)); down.helpOpen || down.activeTab != tabDown {
		t.Errorf("%s in the help: tab %v, help open %v", downKey, down.activeTab, down.helpOpen)
	}
	if after, _ := step(t, open, ctrl('c')); !after.quitting {
		t.Error("Ctrl+C doesn't quit from the help")
	}
}

// A question mark in a search is a letter like any other.
func TestQuestionMarkInSearch(t *testing.T) {
	m := sized(t, 100, 30)
	m, _ = step(t, m, keyRunes("/"))
	m, _ = step(t, m, keyRunes("?"))
	if m.helpOpen || m.input.Value() != "?" {
		t.Errorf("help open %v, search %q", m.helpOpen, m.input.Value())
	}
}

// An error that comes while the help is open is still there after it.
func TestHelpKeepsTheStatus(t *testing.T) {
	m := openHelp(t, sized(t, 100, 30))
	m.statusMsg = "Error: nope"
	m, _ = step(t, m, keyRunes("j"))
	m, _ = step(t, m, keyRunes("?"))
	if !strings.Contains(m.render(), "Error: nope") {
		t.Error("the error is gone")
	}
}

func TestHelpFitsAndScrolls(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{80, 24}, {120, 40}, {40, 12}, {20, 8}} {
		for _, m := range []MainModel{sized(t, size[0], size[1]), detailOf(t, size[0], size[1])} {
			m = openHelp(t, m)
			want := len(helpLines(m.helpSections(), size[0]-4))
			seen := map[string]bool{}
			for range want {
				lines := strings.Split(stripAnsi(m.render()), "\n")
				if len(lines) != size[1] {
					t.Fatalf("%v: %d lines", size, len(lines))
				}
				for _, l := range lines {
					if ansi.StringWidth(l) != size[0] {
						t.Fatalf("%v: %q is %d wide", size, l, ansi.StringWidth(l))
					}
					seen[strings.TrimSpace(strings.Trim(l, "│"))] = true
				}
				m.scrollHelp(1)
			}
			for _, l := range helpLines(m.helpSections(), size[0]-4) {
				if l = strings.TrimSpace(ansi.Truncate(stripAnsi(l), size[0]-4, "")); !seen[l] {
					t.Errorf("%v: %q never comes into view", size, l)
				}
			}
		}
	}

	// At 80x24, a list's help needs no scrolling.
	for tb := range maps.Keys(tabNames) {
		m := sized(t, 80, 24)
		m.activeTab = tb
		if n, room := len(helpLines(m.helpSections(), 76)), m.helpRoom(); n > room {
			t.Errorf("%s: %d lines of help in %d", tabNames[tb], n, room)
		}
	}

	m := openHelp(t, sized(t, 60, 12))
	m, _ = step(t, m, tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelDown})
	if m.helpTop != 1 {
		t.Errorf("a wheel turn scrolled to line %d", m.helpTop)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	if m.helpTop != 2 {
		t.Errorf("the down arrow scrolled to line %d", m.helpTop)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	end := m.helpTop
	m, _ = step(t, m, keyRunes("j"))
	if m.helpTop != end || end == 0 {
		t.Errorf("End went to line %d, j from there to %d", end, m.helpTop)
	}
	taller, _ := step(t, m, tea.WindowSizeMsg{Width: 60, Height: 16})
	if want := end - 4; taller.helpTop != want {
		t.Errorf("four lines more left the help at line %d, want %d", taller.helpTop, want)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyHome})
	if m.helpTop != 0 {
		t.Errorf("Home went to line %d", m.helpTop)
	}
}
