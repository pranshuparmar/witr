package target

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveFile finds the processes that have the file open or run it as their
// program (what "Text file busy" is about). A Unix socket's are the processes
// with a socket bound to it: a socket's descriptor links to "socket:[inode]",
// not to its file.
func ResolveFile(path string) ([]int, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if fi, err := os.Stat(absPath); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		pids, err := procpkg.UnixSocketHolders(absPath)
		if err != nil || len(pids) == 0 {
			return nil, noHolderError(absPath)
		}
		return pids, nil
	}

	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		realPath = absPath
	}
	want, wantOK := wantedFile(realPath)
	mountsByView := map[string]map[int]uint64{}
	// mnt_id and ino are in fdinfo's first lines: one buffer, reused, keeps
	// a lookup over many descriptors cheap.
	fdinfoBuf := make([]byte, 512)

	var pids []int

	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc: %w", err)
	}

	for _, d := range procDirs {
		if !d.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		if runsFile(pid, realPath, absPath, want, wantOK) {
			pids = append(pids, pid)
			continue
		}

		fdDir := filepath.Join("/proc", d.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}

		var mounts map[int]uint64
		for _, fd := range fds {
			fdPath := filepath.Join(fdDir, fd.Name())
			linkPath, err := os.Readlink(fdPath)
			if err != nil {
				continue
			}
			pathMatch := linkPath == realPath || linkPath == absPath
			// The link names the file as its process sees it: a container's
			// path, or another name of the file (a bind mount, a hard link).
			// Where the kernel says which mount the file is on, the file
			// decides; otherwise the name does. Sockets and pipes aren't
			// paths.
			match := pathMatch
			if wantOK && strings.HasPrefix(linkPath, "/") {
				if mounts == nil {
					mounts = processMounts(pid, mountsByView)
				}
				info := readFdinfo("/proc/"+d.Name()+"/fdinfo/"+fd.Name(), fdinfoBuf)
				if same, known := sameOpenFile(fdPath, info, mounts, want); known {
					match = same
				}
			}
			if match {
				pids = append(pids, pid)
				break
			}
		}
	}

	if len(pids) == 0 {
		return nil, noHolderError(absPath)
	}

	return pids, nil
}

// runsFile reports whether pid's executable is the file. The link names it as
// its process sees it, so a container's program can share the path of
// another file here: where the file's device and inode can be read, they
// decide, which also finds it under another name (a hard link, a bind
// mount); otherwise the name does. The stat takes the attributes the kernel
// holds (AT_STATX_DONT_SYNC), so a dead network mount can't block it.
func runsFile(pid int, realPath, absPath string, want wanted, wantOK bool) bool {
	exe := "/proc/" + strconv.Itoa(pid) + "/exe"
	link, err := os.Readlink(exe)
	if err != nil {
		return false
	}
	if wantOK {
		var stx unix.Statx_t
		if unix.Statx(unix.AT_FDCWD, exe, unix.AT_STATX_DONT_SYNC, unix.STATX_INO, &stx) == nil {
			return unix.Mkdev(stx.Dev_major, stx.Dev_minor) == uint64(want.st.Dev) && stx.Ino == uint64(want.st.Ino)
		}
	}
	return link == realPath || link == absPath
}

// wanted is the file ResolveFile looks for: its stat, and the device of the
// filesystem holding it as /proc's mountinfo names it. On btrfs and overlayfs
// stat can name another device than the filesystem's own (a btrfs subvolume's
// anonymous one), so mountinfo's devices are only compared with each other.
type wanted struct {
	st       *syscall.Stat_t
	mountDev uint64
}

// wantedFile stats path, and reads its filesystem's device from witr's own
// fdinfo and mountinfo, through an O_PATH descriptor: it opens nothing (a
// FIFO doesn't block it) and needs no read permission.
func wantedFile(path string) (wanted, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return wanted{}, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return wanted{}, false
	}
	fd, err := unix.Open(path, unix.O_PATH|unix.O_CLOEXEC, 0)
	if err != nil {
		return wanted{}, false
	}
	defer func() { _ = unix.Close(fd) }()
	info, err := os.ReadFile(fmt.Sprintf("/proc/self/fdinfo/%d", fd))
	if err != nil {
		return wanted{}, false
	}
	mntID, _, _, ok := parseFdinfo(info)
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if !ok || err != nil {
		return wanted{}, false
	}
	dev, ok := parseMountinfo(mounts)[mntID]
	return wanted{st: st, mountDev: dev}, ok
}

// sameOpenFile reports whether the descriptor at fdPath, with its fdinfo
// info, is want, and whether the kernel's records said which mount it is on
// (known); when they don't, the caller falls back to the name. It stats the
// descriptor only when those records (fdinfo's mount, through the process's
// mountinfo, and since Linux 5.14 its inode) put it on want's filesystem with
// want's inode: that filesystem has just answered want's stat, so a dead
// network mount elsewhere can't block it. The stat tells btrfs subvolumes
// apart, which share a filesystem and their inode numbers.
func sameOpenFile(fdPath string, info []byte, mounts map[int]uint64, want wanted) (same, known bool) {
	mntID, ino, hasIno, ok := parseFdinfo(info)
	if !ok {
		return false, false
	}
	dev, known := mounts[mntID]
	if !known {
		return false, false
	}
	if dev != want.mountDev || hasIno && ino != uint64(want.st.Ino) {
		return false, true
	}
	fi, err := os.Stat(fdPath)
	if err != nil {
		return false, true
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Dev == want.st.Dev && st.Ino == want.st.Ino, true
}

// readFdinfo reads the start of a /proc/<pid>/fdinfo/<fd> file into buf,
// enough for its mnt_id and ino lines. It returns nil if it can't be read.
func readFdinfo(path string, buf []byte) []byte {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil
	}
	n, err := unix.Read(fd, buf)
	_ = unix.Close(fd)
	if err != nil || n <= 0 {
		return nil
	}
	return buf[:n]
}

// processMounts maps pid's mount IDs to their devices, read once per view of
// the mounts: a container's processes share one. mountinfo lists only the
// mounts under the process's root, so a chrooted process sees fewer than the
// rest of its mount namespace, and the view is the namespace and the root.
func processMounts(pid int, byView map[string]map[int]uint64) map[int]uint64 {
	ns, nsErr := os.Readlink(fmt.Sprintf("/proc/%d/ns/mnt", pid))
	root, rootErr := os.Readlink(fmt.Sprintf("/proc/%d/root", pid))
	cache := nsErr == nil && rootErr == nil
	view := ns + "\x00" + root
	if m, ok := byView[view]; ok && cache {
		return m
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/mountinfo", pid))
	if err != nil {
		return map[int]uint64{}
	}
	m := parseMountinfo(data)
	if cache {
		byView[view] = m
	}
	return m
}

// parseFdinfo reads the mnt_id and, when present, ino lines of a
// /proc/<pid>/fdinfo/<fd> file.
func parseFdinfo(data []byte) (mntID int, ino uint64, hasIno, ok bool) {
	for line := range strings.Lines(string(data)) {
		key, val, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		val = strings.TrimSpace(val)
		switch key {
		case "mnt_id":
			if n, err := strconv.Atoi(val); err == nil {
				mntID, ok = n, true
			}
		case "ino":
			if n, err := strconv.ParseUint(val, 10, 64); err == nil {
				ino, hasIno = n, true
			}
		}
	}
	return mntID, ino, hasIno, ok
}

// parseMountinfo maps each mount ID in a /proc/<pid>/mountinfo file to its
// device: "36 35 98:0 /mnt1 /mnt2 rw ..." is mount 36 on device 98:0.
func parseMountinfo(data []byte) map[int]uint64 {
	m := map[int]uint64{}
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		id, err := strconv.Atoi(f[0])
		majStr, minStr, found := strings.Cut(f[2], ":")
		if err != nil || !found {
			continue
		}
		maj, err1 := strconv.ParseUint(majStr, 10, 32)
		mnr, err2 := strconv.ParseUint(minStr, 10, 32)
		if err1 == nil && err2 == nil {
			m[id] = unix.Mkdev(uint32(maj), uint32(mnr))
		}
	}
	return m
}
