//go:build linux

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ListAllOpenFiles walks /proc/<pid>/fd for every visible process and
// returns one LockedFile entry per open fd that resolves to a real file
// path. Kernel-internal fds (sockets, pipes, anon_inodes, /proc, /sys,
// /dev/null, /memfd) are dropped — they're virtually never what a user is
// searching for and dominate the raw count.
//
// Type is set to "OPEN" and Mode is how the file was opened (fdMode), empty
// when that can't be read. The program a process
// runs is listed too, with no mode, as lsof lists it on macOS: it's the
// file a "Text file busy" error is about.
func ListAllOpenFiles() []*model.LockedFile {
	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}

	commCache := make(map[int]string)
	var out []*model.LockedFile

	for _, d := range procDirs {
		if !d.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(d.Name())
		if err != nil || pid <= 0 {
			continue
		}

		if exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil && isInterestingFile(exe) {
			out = append(out, &model.LockedFile{PID: pid, Process: lockProcessName(pid, commCache), Path: exe, Type: "OPEN"})
		}

		fdDir := fmt.Sprintf("/proc/%d/fd", pid)
		entries, err := os.ReadDir(fdDir)
		if err != nil {
			continue // permission denied or process gone
		}

		for _, fd := range entries {
			link := fdDir + "/" + fd.Name()
			target, err := os.Readlink(link)
			if err != nil {
				continue
			}
			if !isInterestingFile(target) {
				continue
			}
			out = append(out, &model.LockedFile{
				PID:     pid,
				Process: lockProcessName(pid, commCache),
				Path:    target,
				Type:    "OPEN",
				Mode:    fdMode(pid, fd.Name(), link),
			})
		}
	}
	return out
}

// isInterestingFile returns false for fd link targets that are virtually
// never what users are looking for when asking "who has this file open?".
func isInterestingFile(target string) bool {
	switch {
	case strings.HasPrefix(target, "socket:["):
	case strings.HasPrefix(target, "pipe:["):
	case strings.HasPrefix(target, "anon_inode:"):
	case strings.HasPrefix(target, "/memfd:"):
	case strings.HasPrefix(target, "/proc/"):
	case strings.HasPrefix(target, "/sys/"):
	case target == "/dev/null":
	case strings.HasPrefix(target, "/dev/tty"):
	case strings.HasPrefix(target, "/dev/pts/"):
	default:
		return true
	}
	return false
}

// fdMode returns how pid has the file open: "R", "W" or "RW", or "" when that
// can't be read. link is its /proc/<pid>/fd entry.
func fdMode(pid int, fd, link string) string {
	if info, err := os.Lstat(link); err == nil {
		if mode := linkMode(info.Mode().Perm()); mode != "" {
			return mode
		}
	}
	return fdinfoMode(pid, fd)
}

// linkMode reads the mode from the permissions of a /proc/<pid>/fd entry: the
// kernel gives its owner r for a file open for reading, w for writing, and x.
// Any others, such as none at all for a file opened with O_PATH, say nothing.
func linkMode(perm os.FileMode) string {
	switch perm {
	case 0o500:
		return "R"
	case 0o300:
		return "W"
	case 0o700:
		return "RW"
	}
	return ""
}

// fdinfoMode reads it from the flags in /proc/<pid>/fdinfo/<fd>, several times
// slower than the entry's permissions.
func fdinfoMode(pid int, fd string) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/fdinfo/%s", pid, fd))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "flags:") {
			continue
		}
		flags, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "flags:")), 8, 64)
		if err != nil {
			return ""
		}
		switch flags & 3 { // O_ACCMODE = 3; 0=RDONLY, 1=WRONLY, 2=RDWR
		case 0:
			return "R"
		case 1:
			return "W"
		case 2:
			return "RW"
		}
	}
	return ""
}
