//go:build freebsd

package tui

import (
	"os"
	"runtime"
)

// maxTUIProcs caps the Go processors the TUI runs with on FreeBSD. With more,
// the analysis the TUI starts when a row stays selected can set the Go
// runtime's scheduler lock thrashing there: keys then take up to seconds to
// show, while witr burns CPU waiting on the lock. With two or fewer they show
// at once, and the TUI needs no more.
const maxTUIProcs = 2

// limitProcs applies maxTUIProcs when the TUI starts. A GOMAXPROCS the user
// set is kept.
func limitProcs() {
	n := runtime.GOMAXPROCS(0)
	if want := tuiProcs(os.Getenv("GOMAXPROCS"), n); want != n {
		runtime.GOMAXPROCS(want)
	}
}

// tuiProcs is how many Go processors the TUI runs with: current, capped at
// maxTUIProcs unless env, GOMAXPROCS, is set.
func tuiProcs(env string, current int) int {
	if env != "" || current <= maxTUIProcs {
		return current
	}
	return maxTUIProcs
}
