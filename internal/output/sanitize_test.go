package output

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
)

func FuzzAppendEscapedRune(f *testing.F) {
	f.Add(uint32(0x00))
	f.Add(uint32(0x1b))
	f.Add(uint32(0x7f))
	f.Add(uint32(0x80))
	f.Add(uint32(0xff))
	f.Add(uint32(0x100))
	f.Add(uint32(0x20ac))
	f.Add(uint32(0xffff))
	f.Add(uint32(0x10000))
	f.Add(uint32(0x10ffff))

	f.Fuzz(func(t *testing.T, raw uint32) {
		// keep this within the valid Unicode scalar range
		r := rune(raw % (unicode.MaxRune + 1))

		var b strings.Builder
		appendEscapedRune(&b, r)
		got := b.String()

		var want string
		switch {
		case r <= 0xFF:
			want = fmt.Sprintf(`\x%02x`, r)
		case r <= 0xFFFF:
			want = fmt.Sprintf(`\u%04x`, r)
		default:
			want = fmt.Sprintf(`\U%08x`, r)
		}

		if got != want {
			t.Fatalf("appendEscapedRune(%#x) = %q, want %q", r, got, want)
		}

		// output must be visible ascii
		for i := 0; i < len(got); i++ {
			if got[i] >= 0x80 {
				t.Fatalf("appendEscapedRune(%#x) produced non-ASCII byte 0x%02x in %q", r, got[i], got)
			}
		}
	})
}

// TestSanitizeTerminalEscapesControlBytes pins the human-readable contract: a
// raw ESC renders as the visible escape \x1b (a single backslash), with the
// surrounding printable bytes left intact.
func TestSanitizeTerminalEscapesControlBytes(t *testing.T) {
	in := "a\x1b[31mb"
	want := `a\x1b[31mb`
	if got := SanitizeTerminal(in); got != want {
		t.Fatalf("SanitizeTerminal(%q) = %q, want %q", in, got, want)
	}
}

// Characters that hide or reorder text are escaped, so a process named
// "x\u202egpj.exe" can't show as "xexe.jpg"; the format characters emoji,
// flags and scripts need (ZWJ, ZWNJ, tag sequences, bidi marks, number signs)
// and other non-ASCII text are left alone.
func TestSanitizeTerminalEscapesHiddenFormatCharacters(t *testing.T) {
	cases := map[string]string{
		"witre2e-xrlo\u202egpj.exe":         `witre2e-xrlo\u202egpj.exe`,
		"a\u200bb":                          `a\u200bb`,
		"\ufeffbom":                         `\ufeffbom`,
		"soft\u00adhyphen":                  `soft\xadhyphen`,
		"isolate\u2066x\u2069":              `isolate\u2066x\u2069`,
		"tag\U000e0041":                     `tag\U000e0041`,
		"family \U0001f468\u200d\U0001f469": "family \U0001f468\u200d\U0001f469",
		"\u0915\u094d\u200c\u0937":          "\u0915\u094d\u200c\u0937",
		"witre2e-\u00fcn\u00ef":             "witre2e-\u00fcn\u00ef",
		// Format characters that writing systems need stay as they are.
		"\U0001f3f4\U000e0067\U000e0062\U000e0073\U000e0063\U000e0074\U000e007f": "\U0001f3f4\U000e0067\U000e0062\U000e0073\U000e0063\U000e0074\U000e007f",
		"\u05e9\u05dc\u05d5\u05dd\u200f-1":                                       "\u05e9\u05dc\u05d5\u05dd\u200f-1",
		"\u0600\u0661\u0662":                                                     "\u0600\u0661\u0662",
		"\u1820\u180e\u1820":                                                     "\u1820\u180e\u1820",
		// Tag characters outside a complete flag hide text.
		"\U0001f3f4\U000e0067\U000e0062": "\U0001f3f4" + `\U000e0067\U000e0062`,
		"\U0001f3f4\U000e007f":           "\U0001f3f4" + `\U000e007f`,
		"x\U000e0067\U000e007f":          `x\U000e0067\U000e007f`,
		// A flag's tags spell a short lowercase code; anything else after
		// the black flag is a hidden message, not a flag.
		"\U0001f3f4\U000e0049\U000e0047\U000e004e\U000e007f":                                                   "\U0001f3f4" + `\U000e0049\U000e0047\U000e004e\U000e007f`,
		"\U0001f3f4\U000e0061\U000e0020\U000e0062\U000e0063\U000e007f":                                         "\U0001f3f4" + `\U000e0061\U000e0020\U000e0062\U000e0063\U000e007f`,
		"\U0001f3f4\U000e0061\U000e0062\U000e0063\U000e0064\U000e0065\U000e0066\U000e0067\U000e0068\U000e007f": "\U0001f3f4" + `\U000e0061\U000e0062\U000e0063\U000e0064\U000e0065\U000e0066\U000e0067\U000e0068\U000e007f`,
	}
	for in, want := range cases {
		if got := SanitizeTerminal(in); got != want {
			t.Errorf("SanitizeTerminal(%q) = %q, want %q", in, got, want)
		}
		if got := SanitizeTerminalLine(in); got != want {
			t.Errorf("SanitizeTerminalLine(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSanitizeTerminalLineEscapesLineBreakers verifies the single-line variant
// neutralizes the two characters SanitizeTerminal preserves (newline and tab)
// and the Unicode line and paragraph separators (U+2028, U+2029), so an
// attacker-controlled field can't forge extra lines or shift columns, while
// still escaping ESC like the base sanitizer.
func TestSanitizeTerminalLineEscapesLineBreakers(t *testing.T) {
	cases := map[string]string{
		"cmd\nWarnings : none": `cmd\nWarnings : none`,
		"a\tb":                 `a\tb`,
		"x\x1b[2Jy":            `x\x1b[2Jy`,
		"a\u2028b":             `a\u2028b`,
		"a\u2029b":             `a\u2029b`,
		"\u2028header":         `\u2028header`,
		"a\nb\u2028c":          `a\nb\u2028c`,
		"plain":                "plain",
	}
	for in, want := range cases {
		if got := SanitizeTerminalLine(in); got != want {
			t.Errorf("SanitizeTerminalLine(%q) = %q, want %q", in, got, want)
		}
	}
}
