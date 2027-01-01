//go:build linux

package ending

import (
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/source"
)

// BootTime is when the system started, by the clock it had then, as its records
// have it. The kernel gives that by today's clock, which can have been set
// forward since: on a board without a clock of its own, or on a virtual machine
// that was paused. What ended before that would look older than the start.
func BootTime() time.Time { return earlier(procpkg.BootTime(), source.StartedAt()) }

// earlier is the first of two times, of which noted may be unknown.
func earlier(kernel, noted time.Time) time.Time {
	if noted.IsZero() || kernel.Before(noted) {
		return kernel
	}
	return noted
}
