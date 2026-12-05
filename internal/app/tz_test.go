package app

import (
	"testing"
	"time"
)

// POSIX TZ rules, offsets counting west of UTC as date reads them, with or
// without daylight saving.
func TestPOSIXZone(t *testing.T) {
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	type want struct{ winter, summer int }
	for rule, w := range map[string]want{
		"UTC+3":                            {-3 * 3600, -3 * 3600},
		"UTC-5:30":                         {5*3600 + 30*60, 5*3600 + 30*60},
		"EST5":                             {-5 * 3600, -5 * 3600},
		"<+0530>-5:30":                     {5*3600 + 30*60, 5*3600 + 30*60},
		"JST-9":                            {9 * 3600, 9 * 3600},
		"CET-1CEST,M3.5.0,M10.5.0/3":       {3600, 2 * 3600},
		"EST5EDT,M3.2.0,M11.1.0":           {-5 * 3600, -4 * 3600},
		"AEST-10AEDT,M10.1.0,M4.1.0/3":     {11 * 3600, 10 * 3600}, // January is summer in the south
		"<-03>3<-02>,M3.5.0/-2,M10.5.0/-1": {-3 * 3600, -2 * 3600},
	} {
		loc := posixZone(rule, now)
		if loc == nil {
			t.Errorf("%q: not parsed", rule)
			continue
		}
		if _, off := time.Date(2026, 1, 15, 12, 0, 0, 0, loc).Zone(); off != w.winter {
			t.Errorf("%q in January: offset %d, want %d", rule, off, w.winter)
		}
		if _, off := time.Date(2026, 7, 15, 12, 0, 0, 0, loc).Zone(); off != w.summer {
			t.Errorf("%q in July: offset %d, want %d", rule, off, w.summer)
		}
	}
	if name, _ := time.Date(2026, 7, 15, 12, 0, 0, 0, posixZone("CET-1CEST,M3.5.0,M10.5.0/3", now)).Zone(); name != "CEST" {
		t.Errorf("CET's summer name = %q, want CEST", name)
	}
	for _, rule := range []string{"Europe/Paris", "U3", "UTC+99", "", "garbage rule", "UTC+3\nX"} {
		if loc := posixZone(rule, now); loc != nil {
			t.Errorf("%q: parsed as %v, want nil", rule, loc)
		}
	}
}
