package output

import (
	"fmt"
	"image/color"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/charmbracelet/colorprofile"
)

// The CLI palette. Only labels, arrows and tree lines are colored. What a
// line says is never told by color, nor drawn dim: names, states and other
// values that should stand out are bold, and the rest is normal text, which is
// readable whatever the terminal's colors are. witr can't know them here: only
// asking the terminal would tell, which would make every run wait.
var (
	ColorReset   = ansiString("\033[0m")
	ColorBold    = ansiString("\033[1m")
	ColorRed     ansiString
	ColorGreen   ansiString
	ColorBlue    ansiString
	ColorCyan    ansiString
	ColorMagenta ansiString
	ColorYellow  ansiString
)

// noColorTerminal is set for a terminal that has no colors.
var noColorTerminal bool

func init() {
	SetColorProfile(DetectColorProfile(os.Environ()))
}

// DetectColorProfile returns the color profile of the terminal environ
// describes: NoTTY for one without colors, as TERM=dumb says. It reads the
// environment only ($TERM, $COLORTERM, $NO_COLOR and $CLICOLOR*), never the
// terminfo files, so it works the same on every system.
func DetectColorProfile(environ []string) colorprofile.Profile {
	return detectColorProfile(runtime.GOOS, environ)
}

func detectColorProfile(goos string, environ []string) colorprofile.Profile {
	p := colorprofile.Env(environ)
	// macOS's own screen says it has 256 colors but turns them into the
	// nearest of the 16, some of them into another color: yellow comes out
	// red.
	if goos == "darwin" && p > colorprofile.ANSI && inScreen(environ) {
		return colorprofile.ANSI
	}
	return p
}

// inScreen reports whether what is drawn goes through GNU screen, a tmux
// started inside it included: tmux passes its colors on to that screen. $STY
// alone doesn't say, since another terminal started from inside screen, such
// as an editor's, inherits it.
func inScreen(environ []string) bool {
	var sty, term string
	for _, e := range environ {
		switch name, value, _ := strings.Cut(e, "="); name {
		case "STY":
			sty = value
		case "TERM":
			term = value
		}
	}
	return sty != "" && (strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux"))
}

// SetColorProfile selects the palette for p. It is detected from the
// environment at startup; renderers that target a known terminal, like the
// playground fixtures, pin it instead.
func SetColorProfile(p colorprofile.Profile) {
	noColorTerminal = p == colorprofile.NoTTY
	ColorRed, ColorGreen, ColorBlue, ColorCyan, ColorMagenta, ColorYellow = palette(p)
}

// TerminalHasColors reports whether the terminal takes colors at all.
func TerminalHasColors() bool { return !noColorTerminal }

// IgnoreNoColor selects the palette again as if NO_COLOR weren't set, for
// --force-color.
func IgnoreNoColor() {
	SetColorProfile(DetectColorProfile(WithoutNoColor(os.Environ())))
}

// WithoutNoColor returns environ without NO_COLOR.
func WithoutNoColor(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(e string) bool { return strings.HasPrefix(e, "NO_COLOR=") })
}

// palette returns the codes for a terminal with the given color profile.
//
// With 256 colors they are fixed ones, which the terminal's theme can't
// change, chosen to be readable (a contrast of 3 or more) on a dark
// background as on a light one. The codes 30-37 and 90-97 aren't: each theme
// has its own idea of them, and on most light ones yellow and cyan can hardly
// be seen.
//
// With fewer colors only red and magenta are readable on dark and light
// alike, and bold, since many terminals draw that brighter and the plain ones
// can be too dark on black; blue is too dark there anyway, and cyan, green and
// yellow are too pale on white. The labels in those are bold instead.
func palette(p colorprofile.Profile) (red, green, blue, cyan, magenta, yellow ansiString) {
	if p >= colorprofile.ANSI256 {
		return "\033[38;5;196m", "\033[38;5;28m", "\033[38;5;67m", "\033[38;5;31m", "\033[38;5;134m", "\033[38;5;136m"
	}
	return "\033[1;31m", ColorBold, ColorBold, ColorBold, "\033[1;35m", ColorBold
}

// SetColors replaces the palette's colors, for a caller that knows the
// terminal's background and has 24-bit colors, or a renderer that turns them
// into what the terminal has.
func SetColors(red, green, blue, cyan, magenta, yellow color.Color) {
	code := func(c color.Color) ansiString {
		r, g, b, _ := c.RGBA()
		return ansiString(fmt.Sprintf("\033[38;2;%d;%d;%dm", r>>8, g>>8, b>>8))
	}
	ColorRed, ColorGreen, ColorBlue, ColorCyan, ColorMagenta, ColorYellow = code(red), code(green), code(blue), code(cyan), code(magenta), code(yellow)
}
