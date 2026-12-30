package tui

import (
	"image/color"
	"os"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/pranshuparmar/witr/internal/output"
)

// Terminal color support, detected with the same rule as the CLI palette
// (internal/output/colors.go). Terminals below 256 colors can ignore 256-color
// and 24-bit codes entirely, leaving the TUI with no color and no visible
// selection, so there the theme falls back to the 8 standard colors and the
// selection to reverse video.
var (
	colorProfile colorprofile.Profile
	basicColors  bool
	// NO_COLOR is set, or the terminal has no colors: none at all, but bold
	// and reverse video still render, so the selection stays visible.
	noColor bool
)

// detectProfile returns the terminal's color profile, or ASCII when color is
// turned off: by NO_COLOR with any non-empty value (https://no-color.org), as
// the CLI reads it, by --no-color, or by a terminal without colors (TERM=dumb).
// --force-color wins over all of them. The theme is built when the package
// loads, before cobra parses flags, so the flags are read from the arguments.
func detectProfile(environ, args []string) colorprofile.Profile {
	if boolArg(args, "--force-color") {
		return max(output.DetectColorProfile(output.WithoutNoColor(environ)), colorprofile.ANSI)
	}
	for _, e := range environ {
		if v, ok := strings.CutPrefix(e, "NO_COLOR="); ok && v != "" {
			return colorprofile.ASCII
		}
	}
	if boolArg(args, "--no-color") {
		return colorprofile.ASCII
	}
	return max(output.DetectColorProfile(environ), colorprofile.ASCII)
}

// boolArg reports whether args turn the boolean flag name on, before any "--".
func boolArg(args []string, name string) bool {
	on := false
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == name {
			on = true
		} else if v, ok := strings.CutPrefix(a, name+"="); ok {
			on, _ = strconv.ParseBool(v)
		}
	}
	return on
}

// pick returns full, basic on terminals below 256 colors, or no color at all
// under NO_COLOR.
func pick(full, basic color.Color) color.Color {
	switch {
	case noColor:
		return lipgloss.NoColor{}
	case basicColors:
		return basic
	}
	return full
}

// renderProfile is the profile the TUI renders with. Anything below 256 colors
// renders as ANSI, which the basic palette fits in. That includes NO_COLOR,
// where the palette is colorless: the ASCII profile would also drop the reverse
// video that marks the selection. Passing it to the program also keeps
// bubbletea from detecting one itself, which runs `tmux info` inside tmux.
func renderProfile(p colorprofile.Profile) colorprofile.Profile {
	switch p {
	case colorprofile.TrueColor, colorprofile.ANSI256:
		return p
	}
	return colorprofile.ANSI
}

// Theme palette.
//
// Foreground, text, and border colors have a light and a dark variant, and are
// then made lighter or darker until they can be read on the terminal's own
// background (readableText), so the TUI stays readable on light and dark
// terminals and on those in between, such as a blue or green window. The TUI
// asks the terminal for its background when it starts and assumes a dark one
// until the answer comes (or if none does).
//
// Colors that paint their own background (title bar, selected row, tabs) read
// the same on any terminal, so they stay fixed.
//
// The basic fallbacks use the standard colors 0-7 only, never the bright 8-15,
// and only where they are readable on black as on white: red and magenta for
// text (bold, which many terminals draw brighter), black on green for the active
// tab. Everything else is drawn in the terminal's own color, bold, plain or in
// reverse video, never faint: that is hard to read on every second terminal,
// and black on black on Linux's text console.
var (
	// Accent — table/pane headers, prompts, active borders.
	colorAccent color.Color
	// Inactive borders.
	colorBorderDim color.Color
	// Inactive panel header text.
	colorHeaderDim color.Color
	// Secondary / muted text (footer, placeholders, empty states).
	colorMuted color.Color
	// Error text.
	colorError color.Color
	// Action-menu text.
	colorAmber color.Color
	// Confirmation prompt text.
	colorConfirm color.Color
	// Ancestry-tree connectors.
	colorTreeConn color.Color
	// Ancestry-tree target node.
	colorTreeTarget color.Color
	// Section labels in the detail / tree panes.
	colorSectionLabel color.Color
	// The report's cyan labels in the detail view.
	colorReportCyan color.Color

	// Fixed colors — painted over their own background, so they need no
	// adaptation to the terminal background. The basic title and selection
	// colors are unset: those styles switch to reverse video instead.
	colorBrandFg, colorBrandBg                  color.Color
	colorOnAccent, colorGreenBg, colorIdleTabBg color.Color
	colorSelectFg, colorSelectBg                color.Color
)

// The contrast text and the lines around panes have with the background.
const (
	readableText = 4.5
	visibleLine  = 1.7
)

// assumedBackground stands for a terminal's background until it's known: the
// lightest of the usual dark ones, so text is readable on all of them.
var assumedBackground = lipgloss.Color("#262626")

func init() {
	useProfile(detectProfile(os.Environ(), os.Args[1:]))
}

// useProfile sets the palette up for a terminal with the color profile p.
func useProfile(p colorprofile.Profile) {
	colorProfile = p
	basicColors = p < colorprofile.ANSI256
	noColor = p == colorprofile.ASCII

	colorBrandFg = pick(lipgloss.Color("#FAFAFA"), lipgloss.NoColor{})
	colorBrandBg = pick(lipgloss.Color("#7D56F4"), lipgloss.NoColor{})
	colorOnAccent = pick(lipgloss.Color("#ffffff"), lipgloss.Color("0"))
	colorGreenBg = pick(lipgloss.Color("#008700"), lipgloss.Color("2"))
	colorIdleTabBg = pick(lipgloss.Color("#767676"), lipgloss.Color("7"))
	colorSelectFg = pick(lipgloss.Color("#ffffaf"), lipgloss.NoColor{})
	colorSelectBg = pick(lipgloss.Color("#5f00d7"), lipgloss.NoColor{})
	setTheme(assumedBackground)
}

// setTheme picks the palette for a terminal with the background bg and
// rebuilds the styles made from it.
func setTheme(bg color.Color) {
	pickOn := lipgloss.LightDark(output.Dark(bg))
	fit := func(light, dark, basic string, contrast float64) color.Color {
		if basicColors {
			return pick(nil, basicColor(basic))
		}
		return output.Readable(pickOn(lipgloss.Color(light), lipgloss.Color(dark)), bg, contrast, colorProfile)
	}
	text := func(light, dark, basic string) color.Color { return fit(light, dark, basic, readableText) }
	colorAccent = text("#4338ca", "#5f5fd7", "")
	colorBorderDim = fit("#c2c2c2", "#585858", "", visibleLine)
	colorHeaderDim = text("#5b616e", "#bcbcbc", "")
	colorMuted = text("#6e6e6e", "#767676", "")
	colorError = text("#c0271d", "#ff5f5f", "1")
	colorAmber = text("#9a6700", "#ffdf87", "")
	colorConfirm = text("#b45309", "#ffaf5f", "")
	colorTreeConn = text("#9333ea", "#d787ff", "5")
	colorTreeTarget = text("#15803d", "#00d700", "")
	colorSectionLabel = text("#7c3aed", "#af87ff", "5")
	colorReportCyan = text("#0e7490", "#00afaf", "")
	buildStyles()
	themeVersion++
}

// useReportColors gives the report the detail view shows the TUI's own colors,
// which fit the terminal's background; the CLI's have to do for any. The basic
// palette is the same for both.
func useReportColors() {
	if !basicColors {
		output.SetColors(colorError, colorTreeTarget, colorAccent, colorReportCyan, colorTreeConn, colorConfirm)
	}
}

// focusRule draws a pane's rule or divider s so that it shows whether the keys
// go to that pane: in the accent color, or where there are few colors or none,
// as a double line.
func focusRule(s lipgloss.Style, focused bool) lipgloss.Style {
	if !focused {
		return s.BorderForeground(colorBorderDim)
	}
	if basicColors {
		s = s.BorderStyle(lipgloss.DoubleBorder())
	}
	return s.BorderForeground(colorAccent)
}

// themeVersion counts setTheme's palettes, so the tables can tell when theirs
// is out of date.
var themeVersion int

// basicColor is the standard color numbered s, or none for "".
func basicColor(s string) color.Color {
	if s == "" {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(s)
}
