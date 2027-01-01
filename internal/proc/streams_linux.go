//go:build linux

package proc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
	stx, err := statCached(fdPath, unix.STATX_TYPE|unix.STATX_INO)
	if err != nil {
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
		if namesFile(pid, link, fileID{dev, stx.Ino}) { // even one named "x (deleted)"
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

// namesFile reports whether path, the kernel's name for a file pid has open,
// names that file here too: a path in another mount namespace may name another
// file, or none. Where witr may not look, the kernel's word is taken: the name
// is right in witr's own namespace, unless it's marked as deleted.
func namesFile(pid int, path string, file fileID) bool {
	if !MayLook(path) {
		own, err := os.Readlink("/proc/self/ns/mnt")
		theirs, err2 := os.Readlink(fmt.Sprintf("/proc/%d/ns/mnt", pid))
		return err == nil && err2 == nil && own == theirs && !strings.HasSuffix(path, " (deleted)")
	}
	id, ok := statID(path)
	return ok && id == file
}

// fileID is a file's device and inode.
type fileID struct{ dev, ino uint64 }

// statID is the file at path, from what the kernel holds (statCached).
func statID(path string) (fileID, bool) {
	stx, err := statCached(path, unix.STATX_INO)
	if err != nil {
		return fileID{}, false
	}
	return fileID{unix.Mkdev(stx.Dev_major, stx.Dev_minor), stx.Ino}, true
}

// statx is unix.Statx, a variable for tests.
var statx = unix.Statx

// statCached reads what mask says about the file at path from what the kernel
// holds (AT_STATX_DONT_SYNC): asked about a process's descriptor or executable
// under /proc, it never waits for a file system that doesn't answer. Without
// statx (Linux before 4.11, some sandboxes) it takes a plain look, unless the
// file is where witr may not look.
func statCached(path string, mask int) (stx unix.Statx_t, err error) {
	err = statx(unix.AT_FDCWD, path, unix.AT_STATX_DONT_SYNC, mask, &stx)
	if !errors.Is(err, unix.ENOSYS) && !errors.Is(err, unix.EPERM) {
		return stx, err
	}
	if link, _ := os.Readlink(path); filepath.IsAbs(link) && !MayLook(link) {
		return stx, err
	}
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return stx, err
	}
	dev, rdev := uint64(st.Dev), uint64(st.Rdev)
	return unix.Statx_t{Mode: uint16(st.Mode), Ino: uint64(st.Ino), Dev_major: unix.Major(dev), Dev_minor: unix.Minor(dev),
		Rdev_major: unix.Major(rdev), Rdev_minor: unix.Minor(rdev)}, nil
}

// ExeMode is the mode of the file pid runs, from what the kernel holds, as
// statID has it: the file can be on a disk that only pid's own mounts have, so
// its path doesn't say whether a look at it could hang (MayLook).
func ExeMode(pid int) (fs.FileMode, error) {
	stx, err := statCached(fmt.Sprintf("/proc/%d/exe", pid), unix.STATX_MODE)
	if err != nil { // no such process, or not one's own
		return 0, err
	}
	mode := fs.FileMode(stx.Mode) & fs.ModePerm
	if stx.Mode&unix.S_ISUID != 0 {
		mode |= fs.ModeSetuid
	}
	return mode, nil
}

// processRuns reports whether pid's descriptor folder can still be read, so
// a descriptor missing from it is closed rather than the process gone.
func processRuns(pid int) bool {
	_, err := os.ReadDir(fmt.Sprintf("/proc/%d/fd", pid))
	return err == nil
}
