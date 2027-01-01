package tui

import (
	"image/color"
	"os"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
)

// onTerminal draws the test's screens as on a terminal with the profile p.
func onTerminal(t *testing.T, p colorprofile.Profile) {
	t.Helper()
	t.Cleanup(func() {
		useProfile(detectProfile(os.Environ(), nil))
		output.SetColorProfile(output.DetectColorProfile(os.Environ()))
	})
	useProfile(p)
	output.SetColorProfile(p)
}

// Text can be read on any background, dark, light or in between (#295).
func TestThemeIsReadable(t *testing.T) {
	for _, p := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256} {
		onTerminal(t, p)
		for _, hex := range []string{"#000000", "#0c0c0c", "#1e1e1e", "#262626", "#300a24", "#012456", "#002b36", "#212734",
			"#13773d", "#2b66c9", "#8e3527", "#929292", "#dfdbc3", "#fef49c", "#fdf6e3", "#ffffff"} {
			bg := lipgloss.Color(hex)
			setTheme(bg)
			for name, c := range map[string]color.Color{"accent": colorAccent, "header": colorHeaderDim, "muted": colorMuted, "error": colorError, "amber": colorAmber,
				"confirm": colorConfirm, "connector": colorTreeConn, "target": colorTreeTarget, "label": colorSectionLabel, "cyan": colorReportCyan} {
				if got := output.Contrast(p.Convert(c), bg); got < readableText {
					t.Errorf("%v, %s on %s: contrast %.2f", p, name, hex, got)
				}
			}
			if got := output.Contrast(p.Convert(colorBorderDim), bg); got < visibleLine {
				t.Errorf("%v, border on %s: contrast %.2f", p, hex, got)
			}
		}
		for name, s := range map[string]lipgloss.Style{"title": titleStyle, "active tab": activeTabStyle, "tab": inactiveTabStyle, "pid": pidStyle, "target": actionTargetStyle} {
			if got := output.Contrast(p.Convert(s.GetForeground()), p.Convert(s.GetBackground())); got < 4 {
				t.Errorf("%v, %s: contrast %.2f", p, name, got)
			}
		}
	}
}

// Bold black is grey in many terminals, unreadable on green (#295).
func TestBasicBadgesAreReadable(t *testing.T) {
	onTerminal(t, colorprofile.ANSI)
	if activeTabStyle.GetBold() || pidStyle.GetBold() {
		t.Error("the active tab or the PID badge is bold with 8 colors")
	}
	if !titleStyle.GetReverse() {
		t.Error("the title isn't in reverse video with 8 colors")
	}
	onTerminal(t, colorprofile.ASCII)
	if !activeTabStyle.GetBold() || !pidStyle.GetBold() || titleStyle.GetReverse() {
		t.Error("without colors the badges should be bold, and the title not reversed")
	}
}

var faintCode = regexp.MustCompile(`\x1b\[(\d+;)*2(;\d+)*m`)

// Faint text is hard to read on every second terminal, and black on black on
// Linux's text console: nothing is faint, least of all the question before a
// signal.
func TestNothingIsFaint(t *testing.T) {
	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.ASCII} {
		onTerminal(t, p)
		screens := []string{themedList(t).View().Content}
		m := themedList(t)
		m.actionTarget, m.pendingAction = &model.Process{PID: 7, Command: "web"}, actionKill
		screens = append(screens, m.View().Content)
		if !strings.Contains(screens[1], "[y]es / [n]o") {
			t.Errorf("%v: no question", p)
		}
		for _, s := range screens {
			if faintCode.MatchString(s) {
				t.Errorf("%v: faint text: %q", p, faintCode.FindString(s))
			}
		}
	}
}

// What an action did isn't drawn as an error.
func TestDoneIsNoError(t *testing.T) {
	onTerminal(t, colorprofile.TrueColor)
	m := themedList(t)
	m.done("web (PID 7) reniced to 5")
	if got := m.renderStatus(); got != doneStyle.Render(m.statusMsg) || got == errorStyle.Render(m.statusMsg) {
		t.Errorf("done is drawn as %q", got)
	}
	m.statusMsg = "Renice failed: no"
	if got := m.renderStatus(); got != errorStyle.Render(m.statusMsg) {
		t.Errorf("an error after it is drawn as %q", got)
	}
}

// Which pane the keys go to shows without colors too.
func TestFocusShowsWithoutColors(t *testing.T) {
	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.ASCII} {
		onTerminal(t, p)
		m := themedList(t)
		list := m.View().Content
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		side := m.View().Content
		if m.listFocus != focusSide || list == side || strings.Contains(list, "║") || !strings.Contains(side, "║") || !strings.Contains(list, "═") {
			t.Errorf("%v: the focused pane isn't marked:\n%s\n%s", p, list, side)
		}
	}
}

// The answer to the question for the background reaches everything on the
// screen: the detail view and every search box.
func TestBackgroundReachesDetailAndSearch(t *testing.T) {
	onTerminal(t, colorprofile.TrueColor)
	m := themedList(t)
	p := model.Process{PID: 7, Command: "web"}
	m.selectedDetail = &model.Result{Process: p, Ancestry: []model.Process{p}}
	m.updateDetailViewport()
	before := m.viewport.View()
	m, _ = step(t, m, tea.BackgroundColorMsg{Color: color.White})
	if m.viewport.View() == before {
		t.Error("the detail view keeps the colors for a dark background")
	}
	if got, want := m.downInput.PlaceholderStyle.GetForeground(), placeholderStyle.GetForeground(); got != want {
		t.Errorf("the Down tab's search has %v, want %v", got, want)
	}
	if output.Contrast(colorAccent, color.White) < readableText {
		t.Error("the theme didn't change")
	}
}

func themedList(t *testing.T) MainModel {
	t.Helper()
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 140, Height: 30})
	m, _ = step(t, m, []model.Process{{PID: 7, User: "alice", Command: "web", Cmdline: "web --port 80"}})
	return m
}

// Below 256 colors, and under NO_COLOR (ASCII) with its colorless palette, the
// TUI must render as ANSI so the reverse-video selection still shows (#232).
func TestRenderProfileFollowsDetectedProfile(t *testing.T) {
	want := map[colorprofile.Profile]colorprofile.Profile{
		colorprofile.NoTTY:     colorprofile.ANSI,
		colorprofile.ASCII:     colorprofile.ANSI,
		colorprofile.ANSI:      colorprofile.ANSI,
		colorprofile.ANSI256:   colorprofile.ANSI256,
		colorprofile.TrueColor: colorprofile.TrueColor,
	}
	for in, out := range want {
		if got := renderProfile(in); got != out {
			t.Errorf("renderProfile(%v) = %v, want %v", in, got, out)
		}
	}
}

func TestDetectProfileHonorsNoColor(t *testing.T) {
	color := []string{"TERM=xterm-256color"}
	tests := []struct {
		name    string
		environ []string
		args    []string
		want    bool
	}{
		{"default", color, nil, false},
		{"NO_COLOR=1", append(color, "NO_COLOR=1"), nil, true},
		{"NO_COLOR=yes", append(color, "NO_COLOR=yes"), nil, true},
		{"empty NO_COLOR", append(color, "NO_COLOR="), nil, false},
		{"--no-color", color, []string{"-i", "--no-color"}, true},
		{"--no-color=false", color, []string{"--no-color=false"}, false},
		{"after --", color, []string{"--", "--no-color"}, false},
		{"--force-color over NO_COLOR", append(color, "NO_COLOR=1"), []string{"-i", "--force-color"}, false},
		{"--force-color=false", append(color, "NO_COLOR=1"), []string{"--force-color=false"}, true},
		{"TERM=dumb", []string{"TERM=dumb"}, nil, true},
		{"--force-color over TERM=dumb", []string{"TERM=dumb"}, []string{"--force-color"}, false},
	}
	for _, tt := range tests {
		if got := detectProfile(tt.environ, tt.args) == colorprofile.ASCII; got != tt.want {
			t.Errorf("%s: colorless = %v, want %v", tt.name, got, tt.want)
		}
	}
}
