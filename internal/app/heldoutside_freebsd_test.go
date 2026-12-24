//go:build freebsd

package app

import (
	"strings"
	"testing"
)

// FreeBSD has no PID namespaces: a socket no process holds is the kernel's.
func TestHeldOutsideHintFreeBSD(t *testing.T) {
	if got := heldOutsideHint(); strings.Contains(got, "namespace") || !strings.Contains(got, "kernel") {
		t.Errorf("heldOutsideHint() = %q", got)
	}
}
