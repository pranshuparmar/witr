package output

import (
	"regexp"
	"runtime"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/rivo/uniseg"
)

// DidYouMean lists suggestions as the commands to run, each with what speaks
// for it, every line after indent.
func DidYouMean(hints []model.Suggestion, indent string) string {
	commands := make([]string, len(hints))
	width := 0
	for i, h := range hints {
		words := []string{"witr"}
		for _, a := range h.Args {
			words = append(words, ShellQuote(a))
		}
		commands[i] = SanitizeTerminalLine(strings.Join(words, " "))
		width = max(width, uniseg.StringWidth(commands[i]))
	}
	var b strings.Builder
	b.WriteString(indent + "Did you mean:")
	for i, h := range hints {
		b.WriteString("\n" + indent + "  " + commands[i])
		if h.Reason != "" {
			b.WriteString(strings.Repeat(" ", width-uniseg.StringWidth(commands[i])+4) + SanitizeTerminalLine(h.Reason))
		}
	}
	return b.String()
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9._/:@%+=,-]+$`)

// ShellQuote quotes s for the system's shells when it needs it. In zsh,
// macOS's default shell, a word that starts with "=" is a command's path (=ls
// is /bin/ls), so such a word is quoted too.
func ShellQuote(s string) string {
	if runtime.GOOS == "windows" {
		return quoteWindows(s)
	}
	if shellSafe.MatchString(s) && !strings.HasPrefix(s, "=") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// CanQuote reports whether ShellQuote can write s so that every shell of the
// system reads it as it is. In a POSIX shell everything can; in Windows' two,
// cmd.exe and PowerShell, only double quotes work alike, and they leave some
// characters their meaning.
func CanQuote(s string) bool { return runtime.GOOS != "windows" || canQuoteWindows(s) }

func canQuoteWindows(s string) bool { return !strings.ContainsAny(s, "\"%$`\u201c\u201d\u201e") }

var windowsSafe = regexp.MustCompile(`^[A-Za-z0-9._/:\\+=-]+$`)

func quoteWindows(s string) string {
	// PowerShell splits an option at a dot or a colon (-a.b is -a .b).
	if windowsSafe.MatchString(s) && (!strings.HasPrefix(s, "-") || !strings.ContainsAny(s, ".:")) {
		return s
	}
	if !canQuoteWindows(s) { // PowerShell's own quotes, which cmd.exe has no match for
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	// A backslash before the closing quote would take its meaning.
	return `"` + s + strings.Repeat(`\`, len(s)-len(strings.TrimRight(s, `\`))) + `"`
}
