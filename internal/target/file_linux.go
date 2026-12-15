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

// ResolveFile finds the processes that have the file open. A Unix socket's
// are the processes with a socket bound to it: a socket's descriptor links
// to "socket:[inode]", not to its file.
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
	mountsByNS := map[string]map[int]uint64{}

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
			// Where the kernel says which file it is, that decides; sockets
			// and pipes aren't paths.
			if !wantOK || !strings.HasPrefix(linkPath, "/") {
				if pathMatch {
					pids = append(pids, pid)
					break
				}
				continue
			}
			if mounts == nil {
				mounts = processMounts(pid, mountsByNS)
			}
			info, _ := os.ReadFile(filepath.Join("/proc", d.Name(), "fdinfo", fd.Name()))
			if pathMatch && !otherFile(info, mounts, want) || !pathMatch && sameOpenFile(fdPath, info, mounts, want) {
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
// info, is want under another name. It stats the descriptor only when the
// kernel's own records (fdinfo's mount, through the process's mountinfo, and
// since Linux 5.14 its inode) put it on want's filesystem with want's inode:
// that filesystem has just answered want's stat, so a dead network mount
// elsewhere can't block it. The stat tells btrfs subvolumes apart, which
// share a filesystem and their inode numbers.
func sameOpenFile(fdPath string, info []byte, mounts map[int]uint64, want wanted) bool {
	mntID, ino, hasIno, ok := parseFdinfo(info)
	if !ok {
		return false
	}
	if dev, known := mounts[mntID]; !known || dev != want.mountDev {
		return false
	}
	if hasIno && ino != uint64(want.st.Ino) {
		return false
	}
	fi, err := os.Stat(fdPath)
	if err != nil {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Dev == want.st.Dev && st.Ino == want.st.Ino
}

// otherFile reports whether the kernel's records show that a descriptor whose
// link names want's path is another file of that name: one on another
// filesystem (a container's own /var/lib/dpkg/lock), or with another inode.
// Without the records the name stands, as before.
func otherFile(info []byte, mounts map[int]uint64, want wanted) bool {
	mntID, ino, hasIno, ok := parseFdinfo(info)
	if !ok {
		return false
	}
	if dev, known := mounts[mntID]; known && dev != want.mountDev {
		return true
	}
	return hasIno && ino != uint64(want.st.Ino)
}

// processMounts maps pid's mount IDs to their devices, read once per mount
// namespace: a container's processes share one.
func processMounts(pid int, byNS map[string]map[int]uint64) map[int]uint64 {
	ns, nsErr := os.Readlink(fmt.Sprintf("/proc/%d/ns/mnt", pid))
	if m, ok := byNS[ns]; ok && nsErr == nil {
		return m
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/mountinfo", pid))
	if err != nil {
		return map[int]uint64{}
	}
	m := parseMountinfo(data)
	if nsErr == nil {
		byNS[ns] = m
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
