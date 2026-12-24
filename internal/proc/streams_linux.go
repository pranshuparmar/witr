//go:build linux

package proc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func readStreams(pid int, env []string) Streams {
	journal := ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "JOURNAL_STREAM="); ok {
			journal = v
		}
	}
	return Streams{Stdout: readStream(pid, 1, journal), Stderr: readStream(pid, 2, journal)}
}

// ptsMajor is the first of the eight device numbers of /dev/pts terminals
// (UNIX98_PTY_SLAVE_MAJOR).
const ptsMajor = 136

// readStream reads descriptor fd of pid. Its stat takes what the kernel holds
// (AT_STATX_DONT_SYNC), so a log on a dead network mount can't block it; a
// file is its stream only when it's open for writing. journal is systemd's
// JOURNAL_STREAM, "<device>:<inode>" of the socket it connected the
// process's output to.
func readStream(pid, fd int, journal string) Stream {
	fdPath := fmt.Sprintf("/proc/%d/fd/%d", pid, fd)
	link, err := os.Readlink(fdPath)
	switch {
	case errors.Is(err, fs.ErrNotExist) && processRuns(pid):
		return Stream{Kind: StreamOther} // closed
	case err != nil:
		return Stream{}
	}
	var stx unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, fdPath, unix.AT_STATX_DONT_SYNC, unix.STATX_TYPE|unix.STATX_INO, &stx) != nil {
		return Stream{}
	}
	dev := unix.Mkdev(stx.Dev_major, stx.Dev_minor)
	s := Stream{Kind: StreamOther, ID: strconv.FormatUint(dev, 10) + ":" + strconv.FormatUint(stx.Ino, 10)}
	switch {
	case journal != "" && journal == s.ID:
		s.Kind = StreamJournal
	case stx.Mode&unix.S_IFMT == unix.S_IFIFO:
		s.Kind = StreamPipe
	case stx.Mode&unix.S_IFMT == unix.S_IFCHR && stx.Rdev_major >= ptsMajor && stx.Rdev_major < ptsMajor+8:
		s.Kind = StreamTerminal
	case stx.Mode&unix.S_IFMT == unix.S_IFREG && openForWriting(pid, fd):
		s.Kind = StreamFile
		if namesFile(link, dev, stx.Ino) { // even one named "x (deleted)"
			s.Path = link
			break
		}
		s.Path, s.Deleted = strings.CutSuffix(link, " (deleted)")
		s.Via = fdPath
	}
	return s
}

// openForWriting reports whether pid's descriptor fd was opened for writing,
// from its fdinfo's flags (octal; O_WRONLY or O_RDWR in the access mode).
func openForWriting(pid, fd int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/fdinfo/%d", pid, fd))
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		if v, ok := strings.CutPrefix(line, "flags:"); ok {
			flags, err := strconv.ParseUint(strings.TrimSpace(v), 8, 64)
			return err == nil && flags&unix.O_ACCMODE != unix.O_RDONLY
		}
	}
	return false
}

// namesFile reports whether path names the file with device dev and inode
// ino here: a path in another mount namespace may name another file, or none.
func namesFile(path string, dev, ino uint64) bool {
	var stx unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, path, unix.AT_STATX_DONT_SYNC, unix.STATX_INO, &stx) != nil {
		return false
	}
	return unix.Mkdev(stx.Dev_major, stx.Dev_minor) == dev && stx.Ino == ino
}

// processRuns reports whether pid's descriptor folder can still be read, so
// a descriptor missing from it is closed rather than the process gone.
func processRuns(pid int) bool {
	_, err := os.ReadDir(fmt.Sprintf("/proc/%d/fd", pid))
	return err == nil
}
