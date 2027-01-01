package app

import (
	"os"
	"testing"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

// TestMain pins what would otherwise depend on where the tests run: as root
// without CAP_SYS_PTRACE (a container's root, by default), every sudo hint
// becomes the capability's. The tests of that case set it themselves. Nor do
// the tests look through this system's records for what isn't running.
func TestMain(m *testing.M) {
	rootLacksPtrace = func() bool { return false }
	findEnding = func(model.Target, bool) ending.Report { return ending.Report{} }
	previousEnding = func(model.Result) (*model.Ending, string) { return nil, "" }
	code := m.Run()
	if builtWitrDir != "" {
		_ = os.RemoveAll(builtWitrDir)
	}
	os.Exit(code)
}
