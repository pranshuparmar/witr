package tui

import (
	"os"
	"testing"
	"time"
)

// The clock that times double clicks stands still in the tests, so two clicks
// sent back to back are one double click however slowly a busy machine runs
// them.
func TestMain(m *testing.M) {
	stopped := time.Now()
	clickNow = func() time.Time { return stopped }
	os.Exit(m.Run())
}
