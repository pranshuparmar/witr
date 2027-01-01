package systemzone

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestParseKeepsTheSystemsZone(t *testing.T) {
	data, err := os.ReadFile("/etc/localtime")
	if err != nil {
		t.Skip("no /etc/localtime")
	}
	system, err := time.LoadLocationFromTZData("system", data)
	if err != nil {
		t.Skip(err)
	}
	t.Setenv("TZ", "Pacific/Kiritimati")
	got, err := Parse(time.DateTime, "2026-06-01 12:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 6, 1, 12, 0, 0, 0, system); !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got.Location() != time.Local {
		t.Errorf("in %v, want witr's own zone", got.Location())
	}
}

// Without a zone, a Unix system's is UTC, whatever TZ says.
func TestNoZoneIsUTC(t *testing.T) {
	want := time.UTC
	if runtime.GOOS == "windows" {
		want = time.Local
	}
	if got := zoneOf(filepath.Join(t.TempDir(), "localtime")); got != want {
		t.Errorf("%v, want %v", got, want)
	}
}
