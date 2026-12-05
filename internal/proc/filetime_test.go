package proc

import (
	"testing"
	"time"
)

// A process's start time in the system's process list is a FILETIME: 100 ns
// ticks since 1601. The System Idle Process has none.
func TestFiletimeToTime(t *testing.T) {
	start := time.Date(2026, 12, 4, 9, 30, 15, 123456700, time.UTC)
	ticks := start.Unix()*10_000_000 + int64(start.Nanosecond()/100) + filetimeEpoch
	for _, c := range []struct {
		ticks int64
		want  time.Time
	}{
		{0, time.Time{}},
		{filetimeEpoch, time.Unix(0, 0)},
		{ticks, start},
	} {
		if got := filetimeToTime(c.ticks); !got.Equal(c.want) || got.IsZero() != c.want.IsZero() {
			t.Errorf("filetimeToTime(%d) = %v, want %v", c.ticks, got, c.want)
		}
	}
}
