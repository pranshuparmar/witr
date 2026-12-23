//go:build !windows

package managertest

import (
	"fmt"
	"testing"
)

// probeLine is a command line that runs the probe.
func (h *harness) probeLine(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("%s -pidfile %s", h.probe, h.path(t, "pid"))
}

// wrapper is a script that runs the probe and waits for it, as services'
// start scripts do.
func (h *harness) wrapper(t *testing.T) string {
	t.Helper()
	return h.write(t, "run.sh", 0o755, "#!/bin/sh\ntrap 'kill $!' TERM\n"+h.probeLine(t)+" &\nwait $!\n")
}
