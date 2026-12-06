package app

import (
	"os"
	"testing"
)

// TestMain pins what would otherwise depend on where the tests run: as root
// without CAP_SYS_PTRACE (a container's root, by default), every sudo hint
// becomes the capability's. The tests of that case set it themselves.
func TestMain(m *testing.M) {
	rootLacksPtrace = func() bool { return false }
	os.Exit(m.Run())
}
