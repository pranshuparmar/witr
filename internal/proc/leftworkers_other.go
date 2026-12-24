//go:build !linux && !freebsd

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// markLeftWorkers has nothing to add where an exited parent already leaves
// the source unknown: macOS's launchd starts each of its jobs in a session of
// its own, and Windows gives an orphan no new parent.
func markLeftWorkers([]model.Process) {}
