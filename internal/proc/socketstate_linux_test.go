//go:build linux

package proc

import (
	"strings"
	"testing"
)

func TestMapTCPState(t *testing.T) {
	known := map[int]string{
		1: "ESTABLISHED", 2: "SYN_SENT", 6: "TIME_WAIT", 10: "LISTEN", 11: "CLOSING",
	}
	for in, want := range known {
		if got := mapTCPState(in); got != want {
			t.Errorf("mapTCPState(%d) = %q, want %q", in, got, want)
		}
	}
	if got := mapTCPState(99); !strings.HasPrefix(got, "UNKNOWN") {
		t.Errorf("mapTCPState(99) = %q, want an UNKNOWN fallback", got)
	}
}
