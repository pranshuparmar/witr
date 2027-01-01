//go:build !linux && !darwin

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// adopts reports whether orphans can be re-parented to p. On FreeBSD,
// procctl reapers are left out.
func adopts(p model.Process) bool {
	return p.PID == 1
}

// launchdAdopted is launchd.Adopted on macOS.
func launchdAdopted(int) bool { return false }
