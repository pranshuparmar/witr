//go:build darwin

package source

import (
	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
)

// launchdJob reports whether launchd has a job for pid. A variable for tests.
var launchdJob = func(pid int) bool {
	_, _, err := launchd.GetServiceLabel(pid)
	return err == nil
}

// ownService reports whether top, the top of a service's wrapper, is a
// launchd job's own process: launchd started it and has a job for it. An
// orphan launchd adopted has none. launchd is asked only then, so a shell in
// a terminal costs no launchctl call.
func ownService(ancestry []model.Process, i int) bool {
	top, starter := ancestry[i], ancestry[i-1]
	return starter.PID == 1 && top.PPID == 1 && launchdJob(top.PID)
}

// sameService is true: what a launchd job's process started belongs to it.
func sameService(_, _ model.Process) bool { return true }

// adoptedService is false: a process launchd adopted is an orphan, not a job.
func adoptedService(model.Process) bool { return false }
