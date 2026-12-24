//go:build !linux

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// adopts reports whether orphans can be re-parented to p. Only init adopts
// them on macOS; on FreeBSD, procctl reapers are left out.
func adopts(p model.Process) bool {
	return p.PID == 1
}
