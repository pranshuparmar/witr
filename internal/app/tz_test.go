package app

import (
	"testing"
	"time"
)

// A POSIX offset counts west of UTC, as date reads it: UTC+3 is three hours
// behind UTC.
func TestPOSIXFixedZone(t *testing.T) {
	for tz, want := range map[string]int{
		"UTC+3":        -3 * 3600,
		"UTC-5:30":     5*3600 + 30*60,
		"EST5":         -5 * 3600,
		"<+0530>-5:30": 5*3600 + 30*60,
		"JST-9":        9 * 3600,
	} {
		loc := posixFixedZone(tz)
		if loc == nil {
			t.Errorf("%q: not parsed", tz)
			continue
		}
		if _, off := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Zone(); off != want {
			t.Errorf("%q: offset %d, want %d", tz, off, want)
		}
	}
	for _, tz := range []string{"CET-1CEST,M3.5.0,M10.5.0/3", "Europe/Paris", "U3", "UTC+99"} {
		if loc := posixFixedZone(tz); loc != nil {
			t.Errorf("%q: parsed as %v, want nil", tz, loc)
		}
	}
}
