package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// helpKey is one entry of the help: a key, or several that do the same, and
// what it does.
type helpKey struct{ keys, does string }

// helpSection is a group of the help's entries. sorts are the keys that sort
// the tab's list, which share one entry.
type helpSection struct {
	title string
	keys  []helpKey
	sorts []helpKey
}

// tabHelp is what each tab's own keys do.
func tabHelp(t tab) helpSection {
	open := func(what string) helpKey { return helpKey{"Enter", what} }
	search := helpKey{"/", "search: rows with every word typed; Esc ends typing"}
	s := helpSection{title: tabNames[t]}
	switch t {
	case tabPorts:
		s.keys = []helpKey{
			open("open the report on the process, or container, that has it"),
			{"a", "show every socket, or only the listening ones"},
			{"Tab, ←/→, h/l", "go to the processes beside the list, and back"},
			search,
		}
		s.sorts = []helpKey{{"p", "port"}, {"t", "protocol"}, {"n", "address"}, {"s", "state"}}
	case tabContainers:
		s.keys = []helpKey{open("open the container's details"), search}
		s.sorts = []helpKey{{"i", "ID"}, {"n", "name"}, {"r", "runtime"}, {"g", "image"}, {"s", "status"}}
	case tabLocks:
		s.keys = []helpKey{
			open("open the report on the process that has the file"),
			{"a", "show every open file, or only the locked ones"},
			search,
		}
		s.sorts = []helpKey{{"p", "PID"}, {"n", "process"}, {"t", "type"}, {"m", "mode"}, {"f", "path"}}
	case tabDown:
		s.keys = []helpKey{open("show why it isn't running, and what would start it"), search}
		s.sorts = []helpKey{{"t", "time"}, {"n", "name"}, {"s", "state"}, {"r", "source"}}
	default:
		s.keys = []helpKey{open("open the report on the process")}
		if actionsSupported {
			s.keys = append(s.keys, actionsHelp())
		}
		s.keys = append(s.keys,
			helpKey{"Tab, ←/→, h/l", "go to its ancestry beside the list, and back"},
			search)
		s.sorts = []helpKey{{"p", "PID"}, {"n", "name"}, {"u", "user"}, {"c", "CPU"}, {"m", "memory"}, {"t", "start time"}}
	}
	return s
}

func actionsHelp() helpKey {
	return helpKey{"a", "kill, terminate, pause, renice and more; asks first"}
}

// helpSections is the help for what the screen shows: the keys of its tab or
// report, and those that work everywhere.
func (m MainModel) helpSections() []helpSection {
	tabs := "go to Processes, Ports, Containers or Down"
	if locksTabEnabled {
		tabs = "go to Processes, Ports, Containers, Locks or Down"
	}
	everywhere := helpSection{title: "Everywhere", keys: []helpKey{
		{"1–" + downKey, tabs},
		{"↑/↓, j/k", "move, or scroll"},
		{"PgUp/PgDn", "move or scroll by a page"},
		{"?", "open or close this help"},
		{"Esc, q", "go back; in a list, quit"},
		{"Ctrl+C", "quit"},
	}}
	if m.state != stateDetail {
		everywhere.keys = append(everywhere.keys[:3:3], append([]helpKey{{"Home/End", "go to the first or the last row"}}, everywhere.keys[3:]...)...)
		everywhere.keys = append(everywhere.keys, helpKey{"Mouse", "click selects, double-click opens, a column's header sorts"})
		return []helpSection{tabHelp(m.activeTab), everywhere}
	}
	if m.onePane() {
		return []helpSection{everywhere}
	}
	report := helpSection{title: "Process report", keys: []helpKey{
		{"Tab, ←/→, h/l", "go to the environment variables, and back"},
	}}
	if actionsSupported {
		report.keys = append(report.keys, actionsHelp())
	}
	return []helpSection{report, everywhere}
}

// helpLines draws the sections width columns wide.
func helpLines(sections []helpSection, width int) []string {
	keysWidth := 0
	for _, s := range sections {
		for _, k := range s.keys {
			keysWidth = max(keysWidth, lipgloss.Width(k.keys))
		}
	}
	keyStyle := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	entry := func(keys, does string) string {
		return lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(keysWidth+4).PaddingLeft(2).Render(keyStyle.Render(keys)),
			lipgloss.NewStyle().Width(max(10, width-keysWidth-4)).Render(does))
	}
	var parts []string
	for i, s := range sections {
		if i > 0 {
			parts = append(parts, "")
		}
		parts = append(parts, lipgloss.NewStyle().Foreground(colorSectionLabel).Bold(true).Render(s.title))
		for _, k := range s.keys {
			parts = append(parts, entry(k.keys, k.does))
		}
		if len(s.sorts) > 0 {
			var sorts []string
			for _, k := range s.sorts {
				sorts = append(sorts, keyStyle.Render(k.keys)+" "+k.does)
			}
			parts = append(parts, entry("Sort", strings.Join(sorts, " · ")+"; again to reverse"))
		}
	}
	return strings.Split(strings.Join(parts, "\n"), "\n")
}

// helpRoom is how many lines of the help the window shows: all but the
// border, the title, the footer with its line and the empty lines beside them.
func (m MainModel) helpRoom() int { return max(1, m.height-7) }

// scrollHelp moves the help rows lines down (up when negative).
func (m *MainModel) scrollHelp(rows int) {
	last := max(0, len(helpLines(m.helpSections(), m.width-4))-m.helpRoom())
	m.helpTop = min(max(m.helpTop+rows, 0), last)
}

// handleHelpKey answers a key press while the help is open.
func (m MainModel) handleHelpKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if step := arrowStep(msg); step != 0 {
		return m.handleArrow(step, false)
	}
	switch key := msg.String(); key {
	case "?", "esc", "q", "Q", "enter", "backspace":
		m.helpOpen = false
	case "1", "2", "3", "4", "5":
		if key == downKey {
			m.helpOpen = false
			return m.switchTab(tabDown)
		}
		if t := tab(key[0] - '1'); t < tabLocks || t == tabLocks && locksTabEnabled {
			m.helpOpen = false
			return m.switchTab(t)
		}
	case "k":
		m.scrollHelp(-1)
	case "j":
		m.scrollHelp(1)
	case "pgup", "b":
		m.scrollHelp(-m.helpRoom())
	case "pgdown", "f", "space":
		m.scrollHelp(m.helpRoom())
	case "u", "ctrl+u":
		m.scrollHelp(-m.helpRoom() / 2)
	case "d", "ctrl+d":
		m.scrollHelp(m.helpRoom() / 2)
	case "home", "g":
		m.scrollHelp(-m.helpTop)
	case "end", "G":
		m.scrollHelp(1 << 16)
	}
	return m, nil
}

func (m MainModel) viewHelp(outerStyle lipgloss.Style) string {
	lines := helpLines(m.helpSections(), m.width-4)
	top := min(m.helpTop, max(0, len(lines)-m.helpRoom()))
	footer := "?/Esc/q: Close"
	if len(lines) > m.helpRoom() {
		footer += " | Up/Down: Scroll"
	}
	body := lipgloss.NewStyle().Height(m.helpRoom()).Render(strings.Join(lines[top:], "\n"))
	return m.frame(outerStyle,
		[]string{lipgloss.JoinHorizontal(lipgloss.Center, titleStyle.Render("witr"), pidStyle.Render("Keys")), spacerStyle.Render("")},
		body,
		[]string{spacerStyle.Render(""), footerStyle.Width(m.width - 4).Render(m.withVersion(footer))},
	)
}

// withVersion puts witr's version at the right end of a footer, where there's
// room for it.
func (m MainModel) withVersion(footer string) string {
	gap := m.width - 6 - lipgloss.Width(footer) - lipgloss.Width(m.version)
	if m.version == "" || gap <= 0 {
		return footer
	}
	return footer + strings.Repeat(" ", gap) + m.version
}
