package output

import (
	"image/color"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

// A terminal that advertises only 16 colors ignores the 256 and the bright
// foregrounds, so a plain TERM=xterm would render with no color at all (#232).
func TestPaletteSelectsCodesByColorProfile(t *testing.T) {
	fixed := regexp.MustCompile(`^\x1b\[38;5;\d+m$`)
	basic := regexp.MustCompile(`^\x1b\[1(;31|;35)?m$`)
	for profile, codes := range map[colorprofile.Profile]*regexp.Regexp{
		colorprofile.NoTTY:     basic,
		colorprofile.ASCII:     basic,
		colorprofile.ANSI:      basic,
		colorprofile.ANSI256:   fixed,
		colorprofile.TrueColor: fixed,
	} {
		r, g, b, c, m, y := palette(profile)
		for i, code := range []ansiString{r, g, b, c, m, y} {
			if !codes.MatchString(string(code)) {
				t.Errorf("palette(%v)[%d] = %q", profile, i, code)
			}
		}
	}
}

// Every color of the fixed palette is readable on the backgrounds terminals
// have, dark and light.
func TestPaletteIsReadable(t *testing.T) {
	r, g, b, c, m, y := palette(colorprofile.ANSI256)
	for _, bg := range []string{
		"#000000", "#0c0c0c", "#121212", "#14191f", "#181818", "#191a1c", "#1e1e1e", "#202020", "#232627", "#262626", "#012456", "#002b36", "#212734",
		"#ffffff", "#fafafa", "#fafafd", "#fdf6e3", "#f2f2f2", "#fef49c",
	} {
		for _, code := range []ansiString{r, g, b, c, m, y} {
			n := strings.TrimSuffix(strings.TrimPrefix(string(code), "\x1b[38;5;"), "m")
			if got := Contrast(lipgloss.Color(n), lipgloss.Color(bg)); got < 2.95 {
				t.Errorf("color %s on %s: contrast %.2f", n, bg, got)
			}
		}
	}
}

func TestReadable(t *testing.T) {
	for _, bg := range []string{"#000000", "#212734", "#13773d", "#2b66c9", "#8e3527", "#929292", "#dfdbc3", "#ffffff"} {
		back := lipgloss.Color(bg)
		for _, c := range []string{"#000000", "#ffffff", "#5f5fd7", "#767676", "#008700", "#ff0000", bg} {
			for _, p := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256} {
				if got := Contrast(p.Convert(Readable(lipgloss.Color(c), back, 4.5, p)), back); got < 4.5 {
					t.Errorf("%s on %s, %v: contrast %.2f", c, bg, p, got)
				}
			}
		}
	}
	// The nearest of the 256 to this cyan is a grey, which says less.
	if c := Readable(lipgloss.Color("#0e7490"), color.White, 4.5, colorprofile.ANSI256); greyish(c) {
		t.Errorf("the cyan became the grey %v", c)
	}
	// A color that is readable as it is stays.
	if c := color.Color(lipgloss.Color("#15803d")); Readable(c, color.White, 4.5, colorprofile.TrueColor) != c {
		t.Error("a readable color was changed")
	}
	if got := Contrast(color.Black, color.White); got < 20.99 || got > 21.01 {
		t.Errorf("black on white: %.2f, want 21", got)
	}
}

func TestDetectColorProfile(t *testing.T) {
	for _, c := range []struct {
		goos, env string
		want      colorprofile.Profile
	}{
		{"linux", "TERM=xterm-256color", colorprofile.ANSI256},
		{"linux", "TERM=xterm", colorprofile.ANSI},
		{"linux", "TERM=dumb", colorprofile.NoTTY},
		{"linux", "TERM=dumb COLORTERM=truecolor", colorprofile.NoTTY},
		{"linux", "TERM=screen.xterm-256color STY=1.a", colorprofile.ANSI256},
		{"darwin", "TERM=screen.xterm-256color STY=1.a", colorprofile.ANSI},
		{"darwin", "TERM=screen.xterm-256color STY=", colorprofile.ANSI256},
		{"darwin", "TERM=screen-256color STY=1.a", colorprofile.ANSI},
		{"darwin", "TERM=screen-256color STY=1.a TMUX=/tmp/t,1,0", colorprofile.ANSI},
		{"darwin", "TERM=tmux-256color STY=1.a TMUX=/tmp/t,1,0", colorprofile.ANSI},
		{"darwin", "TERM=tmux-256color TMUX=/tmp/t,1,0", colorprofile.ANSI256},
		{"darwin", "TERM=xterm-256color STY=1.a", colorprofile.ANSI256},
		{"darwin", "TERM=dumb STY=1.a", colorprofile.NoTTY},
	} {
		if got := detectColorProfile(c.goos, strings.Fields(c.env)); got != c.want {
			t.Errorf("%s, %s: %v, want %v", c.goos, c.env, got, c.want)
		}
	}
}

// Only labels, arrows and tree lines are colored, and nothing is dim: what a
// line says has to be readable on any background (#295).
func TestOnlyLabelsAreColored(t *testing.T) {
	SetColorProfile(colorprofile.ANSI256)
	t.Cleanup(func() { SetColorProfile(DetectColorProfile(os.Environ())) })

	full := fixedFixture()
	full.Ancestry[0].ParentExited, full.Ancestry[0].PPID = true, 77
	last := &full.Ancestry[1]
	last.Health, last.FDCount, last.FileDescs, last.ThreadCount = "stopped", 1, []string{"3 -> /var/log/x"}, 4
	last.Memory, last.IO = &model.MemoryInfo{VMS: 1 << 30, RSS: 1 << 20}, &model.IOStats{ReadBytes: 1 << 20}
	full.Process = *last
	full.Children = []model.Process{{PID: 9, Command: "kid"}}
	full.Warnings, full.Notes = []string{"is stopped"}, []string{"running as root"}
	full.Source.Details = map[string]string{"type": "Launch Daemon", "keepalive": "true"}
	full.Clues = []model.Clue{{Name: "tmux", PID: 1234}}
	full.ResourceContext = &model.ResourceContext{CPUUsage: 90, PreventsSleep: true, ThermalState: "hot"}
	full.FileContext = &model.FileContext{OpenFiles: 90, FileLimit: 100, LockedFiles: []string{"/run/x"}}
	full.SocketInfo = &model.SocketInfo{State: "TIME_WAIT", Explanation: "closed", Workaround: "SO_REUSEADDR"}
	ended := failedUnit()
	full.LastExit = &ended
	match := &model.ContainerMatch{Runtime: "docker", ID: "abc123def456", Name: "web", Image: "nginx", Command: "nginx", Networks: "bridge", Ports: "0.0.0.0:80->80/tcp", Health: "healthy", Mounts: "/a"}
	program := failedUnit()
	program.Type, program.Under = model.SourceUnknown, "tmux"

	labels := regexp.MustCompile(`^( *[A-Z][A-Za-z/' ]*( \(avg\))?|command|ran under|note|systemd|unknown|[ │├└─]+|\s*(→|->)\s*|⚠|----- \[[^\]]+\] -----)$`)
	span := regexp.MustCompile(`\x1b\[([\d;]*)m([^\x1b]*)`)
	for name, render := range map[string]func(*strings.Builder){
		"report":             func(b *strings.Builder) { RenderStandard(b, full, true, true) },
		"warnings":           func(b *strings.Builder) { RenderWarnings(b, full, true) },
		"env":                func(b *strings.Builder) { RenderEnvOnly(b, full, true) },
		"short":              func(b *strings.Builder) { RenderShort(b, full, true) },
		"tree":               func(b *strings.Builder) { RenderTree(b, full, true) },
		"container":          func(b *strings.Builder) { RenderContainerFallback(b, "x", match, nil, []string{"a"}, true, true) },
		"container short":    func(b *strings.Builder) { RenderContainerFallbackShort(b, "x", match, true) },
		"container tree":     func(b *strings.Builder) { RenderContainerFallbackTree(b, match, true) },
		"container warnings": func(b *strings.Builder) { RenderContainerFallbackWarnings(b, match, nil, nil, true) },
		"not running": func(b *strings.Builder) {
			RenderEnding(b, model.Target{Type: model.TargetName, Value: "web"}, ending.Report{Endings: []model.Ending{ended, program}}, true, true)
		},
		"not running short": func(b *strings.Builder) { RenderEndingShort(b, ended, true) },
		"down": func(b *strings.Builder) {
			RenderDown(b, model.DownReport{CapturedAt: time.Now(), Down: []model.Ending{ended, program}, Notes: []string{"n"}}, true, true)
		},
		"down with names": func(b *strings.Builder) {
			RenderDownNamed(b, model.DownReport{CapturedAt: time.Now(), Names: []string{"web"}, Down: []model.Ending{ended, program}, Notes: []string{"n"},
				Running: []model.NearMatch{{PID: 7, Command: "web"}}, Errors: []model.SnapshotError{{Target: &model.Target{Type: model.TargetName, Value: "x"}, Error: "e"}}}, true, true)
		},
		"all":         func(b *strings.Builder) { RenderAll(b, allSnapshot(), AllOptions{Color: true}) },
		"all summary": func(b *strings.Builder) { RenderAll(b, allSnapshot(), AllOptions{View: AllSummary, Color: true}) },
		"all tree":    func(b *strings.Builder) { RenderAll(b, allSnapshot(), AllOptions{View: AllSummaryTree, Color: true}) },
		"listening": func(b *strings.Builder) {
			snap := listeningSnapshot()
			snap.HiddenPorts = []model.ListeningPort{{Port: 22, Protocol: "TCP", Addresses: []string{"::"}, User: "root"}}
			RenderAll(b, snap, AllOptions{View: AllSummaryTree, Color: true, Access: "sudo"})
		},
	} {
		var b strings.Builder
		render(&b)
		colored, bold := 0, 0
		for _, m := range span.FindAllStringSubmatch(b.String(), -1) {
			switch code, text := m[1], m[2]; {
			case code == "0", text == "":
			case code == "1":
				bold++
			case !strings.HasPrefix(code, "38;5;"):
				t.Errorf("%s: %q is drawn with %s", name, text, code)
			case !labels.MatchString(text):
				t.Errorf("%s: %q is colored, and isn't a label", name, text)
			default:
				colored++
			}
		}
		if bold == 0 || colored == 0 && !strings.HasPrefix(name, "container short") {
			t.Errorf("%s: %d bold and %d colored spans:\n%s", name, bold, colored, b.String())
		}
	}
}

// The codes of colors a caller sets are the colors' own.
func TestSetColors(t *testing.T) {
	t.Cleanup(func() { SetColorProfile(DetectColorProfile(os.Environ())) })
	c := color.RGBA{1, 2, 3, 255}
	SetColors(c, c, c, c, c, color.White)
	if ColorRed != "\x1b[38;2;1;2;3m" || ColorYellow != ansiString("\x1b[38;2;"+strings.Repeat(strconv.Itoa(255)+";", 2)+"255m") {
		t.Errorf("red %q, yellow %q", ColorRed, ColorYellow)
	}
}
