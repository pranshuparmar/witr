package output

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const hexDigits = "0123456789abcdef"

// SanitizeTerminal makes a string safe to print to an interactive terminal
// by just replacing control characters with visible escape sequences (e.g. "\x1b")
// Examples:
//   - "hi\x1b[31mred" -> "hi\x1b[31mred" (ESC becomes visible)
//   - "nul:\x00"      -> "nul:\x00"
//   - "bad:\xff"      -> "bad:\xff" (invalid UTF-8 byte)
//   - "a\tb\nc"        -> "a\tb\nc" (tabs/newlines are untouched)
//   - "x\u202egpj.exe" -> "x\u202egpj.exe" (a hidden format character, see hiddenFormat)
func SanitizeTerminal(s string) string {
	if PlainASCII(s) {
		return s
	}
	idx := 0
	// fast path: scan until we find a control rune / invalid UTF-8 byte
	for idx < len(s) {
		r, size := utf8.DecodeRuneInString(s[idx:])
		if r == utf8.RuneError && size == 1 {
			break
		}
		if r == '\n' || r == '\t' {
			idx += size
			continue
		}
		if r == blackFlag {
			idx += size + emojiTagRun(s[idx+size:])
			continue
		}
		if unicode.IsControl(r) || hiddenFormat(r) {
			break
		}
		idx += size
	}
	if idx == len(s) {
		return s
	}

	var b strings.Builder
	b.Grow(len(s) + 8)
	b.WriteString(s[:idx])

	// slow path: walk the remainder and rewrite any control bytes/runes
	for idx < len(s) {
		r, size := utf8.DecodeRuneInString(s[idx:])
		if r == utf8.RuneError && size == 1 {
			// preserve invalid bytes without letting them act as controls just in case
			appendEscapedByte(&b, s[idx])
			idx++
			continue
		}

		if r == '\n' || r == '\t' {
			b.WriteRune(r)
			idx += size
			continue
		}
		if r == blackFlag {
			n := size + emojiTagRun(s[idx+size:])
			b.WriteString(s[idx : idx+n])
			idx += n
			continue
		}

		if unicode.IsControl(r) || hiddenFormat(r) {
			appendEscapedRune(&b, r)
			idx += size
			continue
		}
		b.WriteString(s[idx : idx+size])
		idx += size
	}

	return b.String()
}

// PlainASCII reports whether s is printable ASCII throughout, as nearly every
// name and path is: nothing in it needs escaping, and each byte takes one
// column.
func PlainASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}

// hiddenFormat reports whether r is a Unicode format character (Cf) that
// hides or reorders text: bidi overrides and isolates (U+202E shows
// "x\u202egpj.exe" as "xexe.jpg"), zero-width spaces, the BOM, the soft
// hyphen, tag characters outside a flag. A name holding one could read as
// something it isn't, so it is escaped like a control character. The format
// characters that writing systems need, which hide and reorder nothing, are
// left alone (visibleFormat).
func hiddenFormat(r rune) bool {
	return r > 0x7f && unicode.Is(unicode.Cf, r) && !visibleFormat(r)
}

// visibleFormat reports whether r is a format character that ordinary text
// needs: ZWNJ and ZWJ (emoji sequences, Indic scripts), the left-to-right,
// right-to-left and Arabic letter marks of right-to-left names, and the
// number signs and joining controls that Arabic, Syriac, Mongolian, Kaithi,
// Egyptian hieroglyphs, Duployan shorthand and music notation draw with.
func visibleFormat(r rune) bool {
	switch {
	case r == 0x200c, r == 0x200d, r == 0x200e, r == 0x200f, r == 0x061c:
		return true
	case r >= 0x0600 && r <= 0x0605, r == 0x06dd, r == 0x070f, r == 0x0890, r == 0x0891, r == 0x08e2:
		return true
	case r == 0x180e, r == 0x110bd, r == 0x110cd:
		return true
	case r >= 0x13430 && r <= 0x1343f, r >= 0x1bca0 && r <= 0x1bca3, r >= 0x1d173 && r <= 0x1d17a:
		return true
	}
	return false
}

// blackFlag (U+1F3F4) starts an emoji tag sequence: the flags of England,
// Scotland and Wales are it followed by tag characters naming the region
// and the cancel tag.
const blackFlag = 0x1f3f4

// emojiTagRun returns the length in bytes of the tag characters that complete
// a flag at the start of s, or 0 when s doesn't start with such a run. A
// flag's tags spell a subdivision code (gbeng, gbsct, usca): 3 to 7 tag
// digits and lowercase letters (U+E0030–U+E0039, U+E0061–U+E007A), then the
// cancel tag U+E007F. Any other tag characters are invisible text, and
// escaped, so a flag can't carry a hidden message.
func emojiTagRun(s string) int {
	n, tags := 0, 0
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		switch {
		case r == 0xe007f && tags >= minFlagTags:
			return n + size
		case tags < maxFlagTags && (r >= 0xe0030 && r <= 0xe0039 || r >= 0xe0061 && r <= 0xe007a):
			n += size
			tags++
		default:
			return 0
		}
	}
	return 0
}

// A subdivision code is a region (2 letters, or 3 digits) and 1 to 4 more.
const minFlagTags, maxFlagTags = 3, 7

// SanitizeTerminalLine is SanitizeTerminal for values rendered as a single line
// or table cell (process names, command lines, env entries, paths).
// SanitizeTerminal intentionally preserves \n and \t for multi-line layout; in a
// single-line field those let an embedded value forge extra output lines or
// shift columns, so they are escaped here too. Unicode line and paragraph
// separators can break a single-line field the same way, so they are escaped
// to visible sequences as well.
func SanitizeTerminalLine(s string) string {
	if PlainASCII(s) {
		return s
	}
	if strings.ContainsAny(s, "\n\t\u2028\u2029") {
		s = strings.NewReplacer(
			"\n", `\n`,
			"\t", `\t`,
			"\u2028", `\u2028`,
			"\u2029", `\u2029`,
		).Replace(s)
	}
	return SanitizeTerminal(s)
}

func appendEscapedByte(b *strings.Builder, bt byte) {
	b.WriteString(`\x`)
	b.WriteByte(hexDigits[bt>>4])
	b.WriteByte(hexDigits[bt&0x0f])
}

// while this looks extremely bad, it just outputs this:
//   - r = 0x1b     -> "\x1b"
//   - r = 0x2028   -> "\u2028"
//   - r = 0x1f600  -> "\U0001f600"
func appendEscapedRune(b *strings.Builder, r rune) {
	// 0xFF: "\xHH" (simple byte escape)
	if r <= 0xFF {
		appendEscapedByte(b, byte(r))
		return
	}

	// <= 0xFFFF: "\uHHHH" (BMP escape)
	if r <= 0xFFFF {
		b.WriteString(`\u`)
		b.WriteByte(hexDigits[(r>>12)&0x0f])
		b.WriteByte(hexDigits[(r>>8)&0x0f])
		b.WriteByte(hexDigits[(r>>4)&0x0f])
		b.WriteByte(hexDigits[r&0x0f])
		return
	}

	// otherwise: "\UHHHHHHHH" (full 32-bit escape)
	b.WriteString(`\U`)
	b.WriteByte(hexDigits[(r>>28)&0x0f])
	b.WriteByte(hexDigits[(r>>24)&0x0f])
	b.WriteByte(hexDigits[(r>>20)&0x0f])
	b.WriteByte(hexDigits[(r>>16)&0x0f])
	b.WriteByte(hexDigits[(r>>12)&0x0f])
	b.WriteByte(hexDigits[(r>>8)&0x0f])
	b.WriteByte(hexDigits[(r>>4)&0x0f])
	b.WriteByte(hexDigits[r&0x0f])
}
