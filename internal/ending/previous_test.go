package ending

import (
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

func TestRunStarted(t *testing.T) {
	at := func(s int) time.Time { return time.Date(2026, 12, 24, 18, 0, s, 0, time.UTC) }
	ev := func(action string, s int) procpkg.ContainerEvent {
		return procpkg.ContainerEvent{Action: action, At: at(s)}
	}
	for _, tt := range []struct {
		name   string
		events []procpkg.ContainerEvent
		want   time.Time
	}{
		{"after the end before it", []procpkg.ContainerEvent{ev("start", 5), ev("die", 10), ev("start", 11)}, at(10)},
		{"the first run", []procpkg.ContainerEvent{ev("create", 5), ev("start", 7)}, at(6)},
		{"a long run", nil, at(0)},
	} {
		if got := runStarted(tt.events, at(0)); !got.Equal(tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
