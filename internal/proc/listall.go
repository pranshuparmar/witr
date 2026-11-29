package proc

import (
	"slices"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

type snapshotResult struct {
	list []model.Process
	err  error
}

var snapshotMemo batch.Memo[struct{}, snapshotResult]

// SharedProcessSnapshot is ListProcessSnapshot, listed once per batch run so
// that every process's children come from the same listing.
func SharedProcessSnapshot() ([]model.Process, error) {
	r := snapshotMemo.Get(struct{}{}, func() snapshotResult {
		list, err := ListProcessSnapshot()
		return snapshotResult{list, err}
	})
	return r.list, r.err
}

// ListAll lists the processes a whole-machine run explains, by PID: every
// process except the kernel's own (Linux kernel threads, FreeBSD kernel
// processes, PID 0), whose answer is always "the kernel".
func ListAll() ([]model.Process, error) {
	list, err := SharedProcessSnapshot()
	if err != nil {
		return nil, err
	}
	out := make([]model.Process, 0, len(list))
	for _, p := range list {
		if p.PID <= 0 || kernelProcess(p) {
			continue
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b model.Process) int { return a.PID - b.PID })
	return out, nil
}

// BootTime is when the system started, or the zero time if unknown.
func BootTime() time.Time { return bootTime() }
