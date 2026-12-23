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
	colorProfile = detectProfile(os.Environ(), os.Args[1:])
	basicColors  = colorProfile < colorprofile.ANSI256
	// NO_COLOR is set: no colors at all, but bold, faint and reverse video
	// still render, so the selection stays visible.
	noColor = colorProfile == colorprofile.ASCII
)

// detectProfile returns the terminal's color profile, or ASCII when color is
// turned off: by NO_COLOR with any non-empty value (https://no-color.org), as
// the CLI reads it, or by --no-color. --force-color ignores NO_COLOR. The theme
// is built when the package loads, before cobra parses flags, so the flags are
// read from the arguments.
func detectProfile(environ, args []string) colorprofile.Profile {
	if boolArg(args, "--force-color") {
		return colorprofile.Env(output.WithoutNoColor(environ))
	}
	for _, e := range environ {
		if v, ok := strings.CutPrefix(e, "NO_COLOR="); ok && v != "" {
			return colorprofile.ASCII
		}
	}
	if boolArg(args, "--no-color") {
		return colorprofile.ASCII
	}
	return colorprofile.Env(environ)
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
// Foreground, text, and border colors have a light and a dark variant so the
// TUI stays readable on both light and dark terminals. The TUI asks the
// terminal for its background when it starts and renders the dark variants
// until the answer comes (or if none does). The Dark values match the original
// scheme; the Light values are darker equivalents chosen for contrast on a
// light background.
//
// Colors that paint their own background (title bar, selected row, tabs) read
// the same on any terminal, so they stay fixed.
//
// The basic fallbacks use the standard colors 0-7 only, never the bright
// 8-15, and leave dim colors at the terminal default; muted text is drawn
// faint instead.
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

	// Fixed colors — painted over their own background, so they need no
	// adaptation to the terminal background. The basic selection colors are
	// unset: the selected styles switch to reverse video instead.
	colorBrandFg   = pick(lipgloss.Color("#FAFAFA"), lipgloss.Color("7"))
	colorBrandBg   = pick(lipgloss.Color("#7D56F4"), lipgloss.Color("5"))
	colorOnAccent  = pick(lipgloss.Color("#ffffff"), lipgloss.Color("0"))
	colorGreenBg   = pick(lipgloss.Color("#22aa22"), lipgloss.Color("2"))
	colorIdleTabBg = pick(lipgloss.Color("#767676"), lipgloss.Color("7"))
	colorSelectFg  = pick(lipgloss.Color("#ffffaf"), lipgloss.NoColor{})
	colorSelectBg  = pick(lipgloss.Color("#5f00d7"), lipgloss.NoColor{})
)

func init() {
	setTheme(true)
}

// setTheme picks the palette's variants for a dark or light terminal
// background and rebuilds the styles made from it.
func setTheme(dark bool) {
	c := func(light, darkHex, basic string) color.Color {
		return pick(lipgloss.LightDark(dark)(lipgloss.Color(light), lipgloss.Color(darkHex)), basicColor(basic))
	}
	colorAccent = c("#4338ca", "#5f5fd7", "4")
	colorBorderDim = c("#c2c2c2", "#585858", "")
	colorHeaderDim = c("#5b616e", "#bcbcbc", "")
	colorMuted = c("#6e6e6e", "#767676", "")
	colorError = c("#c0271d", "#ff5f5f", "1")
	colorAmber = c("#9a6700", "#ffdf87", "3")
	colorConfirm = c("#b45309", "#ffaf5f", "3")
	colorTreeConn = c("#9333ea", "#d787ff", "5")
	colorTreeTarget = c("#15803d", "#00d700", "2")
	colorSectionLabel = c("#7c3aed", "#af87ff", "5")
	buildStyles()
	themeVersion++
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
