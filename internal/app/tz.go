package app

import (
	"bytes"
	"encoding/binary"
	"os"
	"runtime"
	"strings"
	"time"
)

// applyPOSIXTZ sets the local time zone from TZ when it's a POSIX rule
// ("UTC+3", west of UTC as date reads it, or one with daylight saving such as
// "CET-1CEST,M3.5.0,M10.5.0/3"). Go reads TZ only as a zone name and falls
// back to UTC otherwise; Windows doesn't use TZ.
func applyPOSIXTZ() {
	if runtime.GOOS == "windows" {
		return
	}
	tz := os.Getenv("TZ")
	if tz == "" || tz[0] == ':' {
		return
	}
	if _, err := time.LoadLocation(tz); err == nil {
		return
	}
	if loc := posixZone(tz, time.Now()); loc != nil {
		time.Local = loc
	}
}

// placeholderZone names the zone a rule replaces; it can't be a POSIX zone
// name, so finding it in force means the rule wasn't one.
const placeholderZone = "TZ?"

// posixZone reads a POSIX TZ rule with Go's own parser for the rule a zone
// file ends with, by wrapping it in a minimal zone file. nil when it isn't a
// rule.
func posixZone(rule string, now time.Time) *time.Location {
	if strings.ContainsAny(rule, "\n\x00") {
		return nil
	}
	loc, err := time.LoadLocationFromTZData(rule, zoneFileWithRule(rule))
	if err != nil {
		return nil
	}
	// The footer grammar allows offsets up to 167 hours; date doesn't honour
	// more than 24, and nothing real is that far from UTC.
	for _, month := range []time.Month{time.January, time.July} {
		name, offset := time.Date(now.Year(), month, 15, 12, 0, 0, 0, loc).Zone()
		if name == placeholderZone || offset > 24*3600 || offset < -24*3600 {
			return nil
		}
	}
	return loc
}

// zoneFileWithRule is a TZif file (RFC 8536) with one zone, the placeholder,
// from a transition long before any process started, and rule as its footer:
// time zones apply the footer's rule after their last transition.
func zoneFileWithRule(rule string) []byte {
	abbr := placeholderZone + "\x00"
	ttinfo := []byte{0, 0, 0, 0, 0, 0} // UTC offset 0, not daylight saving, abbreviation at 0
	var b bytes.Buffer
	header := func(transitions uint32) {
		b.WriteString("TZif2")
		b.Write(make([]byte, 15))
		// isutcnt, isstdcnt, leapcnt, timecnt, typecnt, charcnt
		for _, n := range []uint32{0, 0, 0, transitions, 1, uint32(len(abbr))} {
			_ = binary.Write(&b, binary.BigEndian, n)
		}
	}
	// Version 1 data, which readers of version 2 skip.
	header(0)
	b.Write(ttinfo)
	b.WriteString(abbr)
	// Version 2 data, with 64-bit times.
	header(1)
	_ = binary.Write(&b, binary.BigEndian, int64(-1<<59))
	b.WriteByte(0)
	b.Write(ttinfo)
	b.WriteString(abbr)
	b.WriteString("\n" + rule + "\n")
	return b.Bytes()
}
