//go:build freebsd

package proc

import (
	"slices"
	"sort"

	"golang.org/x/sys/unix"
)

// FileHolders returns the processes that have the file at path open, from
// each one's descriptor table (kern.proc.filedesc), as fstat(1) <path> finds
// them: through a descriptor, or as their executable, working directory,
// root or jail directory, or ktrace file. fstat's text can't be split safely:
// a process name or a mount point with a blank in it shifts the columns.
// The file is matched by its file system and inode, through nullfs mounts
// too, not by name. A user can read only their own processes' tables.
func FileHolders(path string) ([]int, error) {
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return nil, err
	}
	tables := newFileTables()
	want := fileKey{tables.below(st.Dev), st.Ino}
	names := listPIDNames()
	pids := make([]int, 0, len(names))
	for pid := range names {
		if pid > 0 { // the kernel's own [kernel] isn't a process to show
			pids = append(pids, pid)
		}
	}
	sort.Ints(pids)
	var holders []int
	for _, pid := range pids {
		if slices.ContainsFunc(tables.of(pid), func(f openFile) bool { return f.key == want }) {
			holders = append(holders, pid)
		}
	}
	return holders, nil
}
