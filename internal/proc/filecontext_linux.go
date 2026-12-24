//go:build linux

package proc

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

// GetFileContext returns file descriptor and lock info for a process
// Will return nil if the context could not be gathered.
func GetFileContext(pid int) *model.FileContext {
	var fileContext model.FileContext

	fdDir := fmt.Sprintf("/proc/%v/fd", pid)
	fdFiles, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}

	fileContext.OpenFiles = len(fdFiles)
	fileContext.FileLimit = getFileLimit(pid)
	fileContext.LockedFiles = getLockedFiles(pid)

	return &fileContext
}

func getFileLimit(pid int) int {
	var linuxDefaultMaxOpenFile = getDefaultMaxOpenFiles()

	// Read /proc/<pid>/limits for file limit
	data, err := os.ReadFile(fmt.Sprintf("/proc/%v/limits", pid))
	if err != nil {
		return linuxDefaultMaxOpenFile
	}

	dataString := string(data)
	for line := range strings.Lines(dataString) {
		if !strings.HasPrefix(line, "Max open files") {
			continue
		}

		// Data in format: "Max open files $SOFT_LOCK_NUMBER $HARD_LOCK_NUMBER files"
		fields := strings.Fields(line)
		if len(fields) < 4 {
			return linuxDefaultMaxOpenFile
		}
		softLimitString := fields[3]

		if softLimitString == "unlimited" {
			return 0
		}

		softLimit, err := strconv.Atoi(softLimitString)
		if err != nil {
			return linuxDefaultMaxOpenFile
		}

		return softLimit
	}

	return linuxDefaultMaxOpenFile
}

func getDefaultMaxOpenFiles() int {
	// This seems to be a common default for many systems.
	const reasonableDefault int = 1024

	// https://www.man7.org/linux/man-pages/man2/getrlimit.2.html
	var rlimit syscall.Rlimit
	err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rlimit)
	if err != nil {
		return reasonableDefault
	}

	return int(rlimit.Max)
}

// getLockedFiles returns the files locked by the process, read from
// /proc/locks. Paths are resolved by matching each lock's device:inode against
// the process's own open fds, keeping the work bounded to this one process.
// (lslocks resolves every lock on the system and blocks on slow mounts.)
func getLockedFiles(pid int) []string {
	data, err := os.ReadFile("/proc/locks")
	if err != nil {
		return nil
	}

	// /proc/locks line: "<id>: <TYPE> <KIND> <ACCESS> <PID> <MAJOR:MINOR:INODE>
	// <START> <END>", with MAJOR:MINOR in hex and INODE in decimal.
	ids := map[lockFileID]string{} // -> raw "major:minor:inode" identifier for fallback
	pidStr := strconv.Itoa(pid)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 8 || fields[4] != pidStr {
			continue
		}
		parts := strings.Split(fields[5], ":")
		if len(parts) != 3 {
			continue
		}
		major, err1 := strconv.ParseUint(parts[0], 16, 32)
		minor, err2 := strconv.ParseUint(parts[1], 16, 32)
		ino, err3 := strconv.ParseUint(parts[2], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		ids[lockFileID{unix.Mkdev(uint32(major), uint32(minor)), ino}] = fields[5]
	}
	if len(ids) == 0 {
		return nil
	}
	inodes := map[uint64]bool{}
	for id := range ids {
		inodes[id.ino] = true
	}

	// The process's own open files with a locked inode.
	var fds []lockFD
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	if entries, err := os.ReadDir(fdDir); err == nil {
		for _, e := range entries {
			fdPath := fdDir + "/" + e.Name()
			info, err := os.Stat(fdPath)
			if err != nil {
				continue
			}
			st, ok := info.Sys().(*syscall.Stat_t)
			if !ok || !inodes[uint64(st.Ino)] {
				continue
			}
			if target, err := os.Readlink(fdPath); err == nil {
				fds = append(fds, lockFD{lockFileID{uint64(st.Dev), uint64(st.Ino)}, target})
			}
		}
	}
	return lockPaths(ids, fds)
}

// lockFileID is a file as /proc/locks names it: device and inode.
type lockFileID struct{ dev, ino uint64 }

// lockFD is one of a process's open files: its device and inode, and path.
type lockFD struct {
	id   lockFileID
	path string
}

// lockPaths names each lock by the open file it's on: the one with its
// device and inode, else the only one with its inode, since on btrfs
// /proc/locks gives the filesystem's device and stat the subvolume's (as the
// TUI's Locks tab matches by inode alone). A lock on no open file (an
// unlinked one) keeps its raw "major:minor:inode".
func lockPaths(ids map[lockFileID]string, fds []lockFD) []string {
	exact := map[lockFileID]string{}
	byInode := map[uint64]map[string]bool{}
	for _, fd := range fds {
		exact[fd.id] = fd.path
		if byInode[fd.id.ino] == nil {
			byInode[fd.id.ino] = map[string]bool{}
		}
		byInode[fd.id.ino][fd.path] = true
	}
	out := make([]string, 0, len(ids))
	for id, raw := range ids {
		path := exact[id]
		if path == "" && len(byInode[id.ino]) == 1 {
			for p := range byInode[id.ino] {
				path = p
			}
		}
		if path == "" {
			path = raw
		}
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}
