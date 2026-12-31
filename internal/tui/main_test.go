package tui

import (
	"os"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/target"
)

// The clock that times double clicks stands still in the tests, so two clicks
// sent back to back are one double click however slowly a busy machine runs
// them.
func TestMain(m *testing.M) {
	stopped := time.Now()
	clickNow = func() time.Time { return stopped }
	services = func(func(string) bool) []target.Service { return nil } // not this machine's
	os.Exit(m.Run())
}
