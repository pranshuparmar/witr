package source

import "github.com/pranshuparmar/witr/pkg/model"

// withInit returns ancestry with PID 1 at its start. Where witr can't read
// PID 1 (a FreeBSD jail, Linux's hidepid), the chain starts at a process that
// names it as its parent, and what looks for the service PID 1 started would
// take that process for one with nothing above it.
func withInit(ancestry []model.Process) []model.Process {
	if len(ancestry) == 0 || ancestry[0].PID == 1 || ancestry[0].PPID != 1 {
		return ancestry
	}
	return append([]model.Process{{PID: 1}}, ancestry...)
}

// hiddenParent reports whether first, the first process of a chain, was
// started by one other than PID 1 that still runs and that witr can't read.
func hiddenParent(first model.Process) bool {
	return first.PPID > 1 && !first.ParentExited
}
