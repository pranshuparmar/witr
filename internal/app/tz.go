package app

import (
	"os"
	"regexp"
	"runtime"
	"strconv"
	"time"
)

// posixFixedTZ is a POSIX TZ rule without daylight saving: a name ("UTC",
// "<+0530>") and its offset west of UTC ("+3", "-5:30").
var posixFixedTZ = regexp.MustCompile(`^(<[A-Za-z0-9+-]+>|[A-Za-z]{3,})([+-]?)(\d{1,2})(?::(\d{2}))?(?::(\d{2}))?$`)

// applyPOSIXTZ sets the local time zone from TZ when it's such a rule
// ("UTC+3", as date reads it). Go reads TZ only as a zone name and falls back
// to UTC otherwise; Windows doesn't use TZ.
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
	if loc := posixFixedZone(tz); loc != nil {
		time.Local = loc
	}
}

// posixFixedZone parses a POSIX TZ rule without daylight saving, or returns
// nil.
func posixFixedZone(tz string) *time.Location {
	m := posixFixedTZ.FindStringSubmatch(tz)
	if m == nil {
		return nil
	}
	hours, _ := strconv.Atoi(m[3])
	minutes, _ := strconv.Atoi(m[4])
	seconds, _ := strconv.Atoi(m[5])
	if hours > 24 || minutes > 59 || seconds > 59 {
		return nil
	}
	west := hours*3600 + minutes*60 + seconds
	if m[2] == "-" {
		west = -west
	}
	name := m[1]
	if name[0] == '<' {
		name = name[1 : len(name)-1]
	}
	return time.FixedZone(name, -west)
}
