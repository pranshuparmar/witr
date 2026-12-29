package systemzone

import (
	"os"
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
