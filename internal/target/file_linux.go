package target

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveFile finds the processes that have the file open or run it as their
// program (what "Text file busy" is about). A Unix socket's are the processes
// with a socket bound to it: a socket's descriptor links to "socket:[inode]",
// not to its file.
//
// A file on another user's FUSE file system goes by its name alone: witr could
// hang for good if it looked at the file (see procpkg.MayLook). So a holder that
// has it open under another name of its own (a hard link) isn't found. The same
// goes for a file whose disk doesn't answer, such as a network disk that is gone.
func ResolveFile(path string) ([]int, error) {
	absPath, err := procpkg.KernelPath(path)
	if err != nil {
		return nil, err
	}

	realPath, byName, err := onOthersMount(absPath)
	silent := err != nil || !byName && !diskAnswers(absPath)
	if silent {
		realPath = absPath
	}
	if byName || silent {
		want, ok := wantedByName(realPath)
		pids, err := fileHolders(realPath, absPath, want, ok)
		if err == nil && len(pids) == 0 && !silent {
			pids, _ = unixSocketHolders(absPath)
		}
		switch {
		case err != nil || len(pids) > 0:
		case silent:
			err = silentDisk(absPath)
		default:
			err = noHolderByName(absPath)
		}
		return pids, err
	}

	if absPath, err = procpkg.AbsPath(path); err != nil {
		return nil, err
	}
	if fi, err := os.Stat(absPath); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		pids, err := unixSocketHolders(absPath)
		if err != nil || len(pids) == 0 {
			return nil, noHolderError(absPath)
		}
		return pids, nil
	}

	realPath, err = filepath.EvalSymlinks(absPath)
	if err != nil {
		realPath = absPath
	}
	want, wantOK := wantedFile(realPath)
	pids, err := fileHolders(realPath, absPath, want, wantOK)
	if err == nil && len(pids) == 0 {
		err = noHolderError(absPath)
	}
	return pids, err
}

// onOthersMount and unixSocketHolders, which looks at the file, are variables for
// tests.
var (
	onOthersMount     = procpkg.OnOthersMount
	unixSocketHolders = procpkg.UnixSocketHolders
)

// noHolderByName is noHolderError for a file that only its name was looked for:
// it's on another user's FUSE disk, which may never answer.
func noHolderByName(path string) error {
	if os.Geteuid() != 0 || rootLacksPtrace() {
		return fmt.Errorf("%w: %s", ErrFileHolderHidden, path)
	}
	return NotFound("no process found holding file: %s (it's on another user's FUSE disk, so witr went by its name and didn't check that it exists)", path)
}

// fileHolders finds the processes that have want open or run it. Where want
// has no stat, or wantOK is false, the file's two names decide.
func fileHolders(realPath, absPath string, want wanted, wantOK bool) ([]int, error) {
	var views mountViews
	held, err := ofEachProcess(func(pid int) bool {
		return runsFile(pid, realPath, absPath, want, wantOK) || hasOpen(pid, realPath, absPath, want, wantOK, &views)
	})
	if err != nil {
		return nil, err
	}
	var pids []int
	for _, h := range held {
		if h.answer {
			pids = append(pids, h.pid)
		}
	}
	return pids, nil
}

type answered[T any] struct {
	pid    int
	answer T
}

// ofEachProcess calls ask for each process that runs, several at once, and
// returns the answers in the order /proc lists the processes.
func ofEachProcess[T any](ask func(pid int) T) ([]answered[T], error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc: %w", err)
	}
	var all []answered[T]
	for _, e := range entries {
		if pid, err := strconv.Atoi(e.Name()); err == nil {
			all = append(all, answered[T]{pid: pid})
		}
	}
	procpkg.Together(len(all), func(i int) { all[i].answer = ask(all[i].pid) })
	return all, nil
}

// hasOpen reports whether one of pid's descriptors is the file.
func hasOpen(pid int, realPath, absPath string, want wanted, wantOK bool, views *mountViews) bool {
	proc := "/proc/" + strconv.Itoa(pid)
	fds, err := os.ReadDir(proc + "/fd")
	if err != nil {
		return false
	}
	// mnt_id and ino are in fdinfo's first lines: one buffer, reused, keeps
	// a lookup over many descriptors cheap.
	fdinfoBuf := make([]byte, 512)
	var mounts map[int]mount
	var root string
	for _, fd := range fds {
		fdPath := proc + "/fd/" + fd.Name()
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
				mounts = views.of(pid)
				root, _ = os.Readlink(proc + "/root")
			}
			info := readFdinfo(proc+"/fdinfo/"+fd.Name(), fdinfoBuf)
			if same, known := sameOpenFile(fdPath, underRoot(linkPath, root), info, mounts, want); known {
				match = same
			}
		}
		if match {
			return true
		}
	}
	return false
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
	if wantOK && want.st == nil {
		if filepath.Base(link) != filepath.Base(want.inside) {
			return false
		}
		data, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/mountinfo")
		root, _ := os.Readlink("/proc/" + strconv.Itoa(pid) + "/root")
		path := underRoot(link, root)
		m, ok := mountOf(data, path)
		if !ok { // its root is a folder on a filesystem whose mount it doesn't see: as for its open files, the name decides
			return link == realPath || link == absPath
		}
		return m.dev == want.mountDev && m.inside(path) == want.inside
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
// A file that witr may not look at has no stat, but its path inside its
// filesystem, which mountinfo tells as well.
type wanted struct {
	st       *syscall.Stat_t
	mountDev uint64
	inside   string
}

// wantedByName is the file at path, an absolute one without links, by witr's
// own mountinfo: nothing asks the filesystem.
func wantedByName(path string) (wanted, bool) {
	data, _ := os.ReadFile("/proc/self/mountinfo")
	m, ok := mountOf(data, path)
	return wanted{mountDev: m.dev, inside: m.inside(path)}, ok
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
	m, ok := parseMountinfo(mounts)[mntID]
	return wanted{st: st, mountDev: m.dev}, ok
}

// sameOpenFile reports whether the descriptor at fdPath, with its fdinfo
// info, is want, and whether the kernel's records said which mount it is on
// (known); when they don't, the caller falls back to the name. It stats the
// descriptor only when those records (fdinfo's mount, through the process's
// mountinfo, and since Linux 5.14 its inode) put it on want's filesystem with
// want's inode: that filesystem has just answered want's stat, so a dead
// network mount elsewhere can't block it. The stat tells btrfs subvolumes
// apart, which share a filesystem and their inode numbers. Without a stat of
// want, path, the kernel's name for the descriptor's file as mounts has it
// (underRoot), tells its path inside the filesystem, which a container's
// process has under another folder.
func sameOpenFile(fdPath, path string, info []byte, mounts map[int]mount, want wanted) (same, known bool) {
	mntID, ino, hasIno, ok := parseFdinfo(info)
	if !ok {
		return false, false
	}
	m, known := mounts[mntID]
	if !known {
		return false, false
	}
	if want.st == nil {
		return m.dev == want.mountDev && m.inside(path) == want.inside, true
	}
	if m.dev != want.mountDev || hasIno && ino != uint64(want.st.Ino) {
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

// mountViews keeps the mounts, by their IDs, of each view of them: a
// container's processes share one. mountinfo lists only the mounts under the
// process's root, so a chrooted process sees fewer than the rest of its mount
// namespace, and the view is the namespace and the root.
type mountViews struct {
	mu     sync.Mutex
	byView map[string]map[int]mount
}

// of is the mounts as pid sees them.
func (v *mountViews) of(pid int) map[int]mount {
	ns, nsErr := os.Readlink(fmt.Sprintf("/proc/%d/ns/mnt", pid))
	root, rootErr := os.Readlink(fmt.Sprintf("/proc/%d/root", pid))
	cache := nsErr == nil && rootErr == nil
	view := ns + "\x00" + root
	v.mu.Lock()
	defer v.mu.Unlock()
	if m, ok := v.byView[view]; ok && cache {
		return m
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/mountinfo", pid))
	if err != nil {
		return map[int]mount{}
	}
	m := parseMountinfo(data)
	if cache {
		if v.byView == nil {
			v.byView = map[string]map[int]mount{}
		}
		v.byView[view] = m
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

// mount is one line of a mountinfo file: which of a filesystem's folders is
// mounted where.
type mount struct {
	dev         uint64
	root, point string // without a slash at the end, so "" for /
}

// inside is where on its filesystem the file at path is, which m has mounted;
// "" for one that m doesn't hold.
func (m mount) inside(path string) string {
	rest, ok := strings.CutPrefix(path, m.point)
	switch {
	case ok && rest == "":
		return m.root + "/"
	case ok && rest[0] == '/':
		return m.root + rest
	}
	return ""
}

// underRoot is path, one of the kernel's links to a process's files, as that
// process's mountinfo has it: links start at witr's root, and mountinfo at the
// process's own, which is a folder of witr's for one in a chroot.
func underRoot(path, root string) string {
	if rest, ok := strings.CutPrefix(path, strings.TrimSuffix(root, "/")+"/"); ok {
		return "/" + rest
	}
	return path
}

// parseMountinfo maps each mount ID in a /proc/<pid>/mountinfo file to its
// mount.
func parseMountinfo(data []byte) map[int]mount {
	mounts := map[int]mount{}
	for line := range strings.Lines(string(data)) {
		if id, m, ok := parseMount(line); ok {
			mounts[id] = m
		}
	}
	return mounts
}

// mountOf is the mount in a mountinfo file that holds the file at path, an
// absolute one without links: the deepest, and of two on one folder the later,
// which is on top.
func mountOf(data []byte, path string) (holds mount, ok bool) {
	for line := range strings.Lines(string(data)) {
		if _, m, parsed := parseMount(line); parsed && m.inside(path) != "" && (!ok || len(m.point) >= len(holds.point)) {
			holds, ok = m, true
		}
	}
	return holds, ok
}

// parseMount reads a line of a mountinfo file: "36 35 98:0 /mnt1 /mnt2 rw ..."
// is mount 36, the folder /mnt1 of device 98:0 mounted on /mnt2.
func parseMount(line string) (id int, m mount, ok bool) {
	f := strings.Fields(line)
	if len(f) < 5 {
		return 0, mount{}, false
	}
	id, err := strconv.Atoi(f[0])
	majStr, minStr, found := strings.Cut(f[2], ":")
	if err != nil || !found {
		return 0, mount{}, false
	}
	maj, err1 := strconv.ParseUint(majStr, 10, 32)
	mnr, err2 := strconv.ParseUint(minStr, 10, 32)
	if err1 != nil || err2 != nil {
		return 0, mount{}, false
	}
	path := func(field string) string { return strings.TrimSuffix(procpkg.MountPath(field), "/") }
	return id, mount{unix.Mkdev(uint32(maj), uint32(mnr)), path(f[3]), path(f[4])}, true
}
