package ansi

import (
	"strings"
	"unicode"
)

// oscText makes s safe to put in an OSC sequence. A control character would
// end the sequence, and the terminal would take what follows for a command.
// Tabs and newlines cannot do that, so they are kept. Bytes that are not UTF-8
// become U+FFFD.
func oscText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' && r != '\n' {
			return -1
		}
		return r
	}, s)
}
