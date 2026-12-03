//go:build darwin

package proc

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ListLockedFiles lists the files that processes hold locks on. macOS has no
// /proc/locks, and its lsof prints no lock flags, so this reads each
// process's descriptors from the kernel (proc_info):
//
//   - FHASLOCK marks an open file that holds a flock() lock now. That is
//     exact, and needs no file opened.
//   - FWASLOCKED marks one that has used fcntl() byte-range locks, now or
//     before. For those, witr opens the file and asks the kernel (F_GETLK)
//     who holds a lock on it. The answer also gives a flock lock's mode.
//
// witr opens no file in a folder macOS guards with a privacy prompt (Desktop,
// Documents, Downloads, iCloud, other apps' data), on another volume, or on a
// network file system, unless it has Full Disk Access. LockNote counts the
// files that left unchecked. Without root, only the user's own processes can
// be read.
func ListLockedFiles() []*model.LockedFile {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		setLockNote("")
		return nil
	}

	files := make(map[fileKey]*lockedFile)
	var order []fileKey
	names := make(map[int]string, len(procs))
	vbuf := make([]byte, sizeofVnodeFDInfoWithPath)
	for i := range procs {
		pid := int(procs[i].Proc.P_pid)
		if pid <= 0 {
			continue // the kernel itself
		}
		names[pid] = cString(procs[i].Proc.P_comm[:])
		fds, err := listFDs(pid)
		if err != nil {
			continue
		}
		for _, e := range fds {
			if e.fdType != fdTypeVnode {
				continue
			}
			v, err := readVnodeInfo(pid, e.fd, vbuf)
			if err != nil || v.openFlags&(openFlagHasLock|openFlagWasLocked) == 0 || v.path == "" {
				continue
			}
			k := fileKey{v.dev, v.ino}
			f := files[k]
			if f == nil {
				f = &lockedFile{path: v.path, regular: v.vtype == vnodeTypeRegular, flock: make(map[int]bool)}
				files[k] = f
				order = append(order, k)
			}
			if v.openFlags&openFlagHasLock != 0 {
				f.flock[pid] = true
			}
			if v.openFlags&openFlagWasLocked != 0 {
				f.fcntl = true
			}
		}
	}

	guard := newLockProbeGuard()
	fullNames := lazyCommNames(names)
	var locks []*model.LockedFile
	unchecked := 0
	for _, k := range order {
		f := files[k]
		var held []heldLock
		probed := false
		if f.regular {
			held, probed = guard.probe(f.path, k)
		}
		flockMode := ""
		if probed {
			flockMode = flockModeOf(held)
		}
		for _, pid := range sortedPIDs(f.flock) {
			locks = append(locks, &model.LockedFile{PID: pid, Process: fullNames(pid), Path: f.path, Type: "FLOCK", Mode: flockMode})
		}
		if !f.fcntl {
			continue
		}
		if !probed {
			unchecked++
			continue
		}
		write := make(map[int]bool)
		for _, h := range held {
			if h.pid > 0 {
				write[h.pid] = write[h.pid] || h.write
			}
		}
		for _, pid := range sortedPIDs(write) {
			mode := "READ"
			if write[pid] {
				mode = "WRITE"
			}
			locks = append(locks, &model.LockedFile{PID: pid, Process: fullNames(pid), Path: f.path, Type: "POSIX", Mode: mode})
		}
	}
	sort.SliceStable(locks, func(i, j int) bool {
		if locks[i].PID != locks[j].PID {
			return locks[i].PID < locks[j].PID
		}
		return locks[i].Path < locks[j].Path
	})
	setLockNote(darwinLockNote(os.Geteuid() == 0, unchecked))
	return locks
}

// lockedPathsOf lists the files pid holds a lock on: a flock lock from the
// open file's flags, an fcntl lock when F_GETLK names pid as its holder.
// Files the guard doesn't let witr open are left out when only an fcntl
// lock could be held there.
func lockedPathsOf(pid int, guard *lockProbeGuard) []string {
	fds, err := listFDs(pid)
	if err != nil {
		return nil
	}
	var paths []string
	seen := make(map[fileKey]bool)
	vbuf := make([]byte, sizeofVnodeFDInfoWithPath)
	for _, e := range fds {
		if e.fdType != fdTypeVnode {
			continue
		}
		v, err := readVnodeInfo(pid, e.fd, vbuf)
		if err != nil || v.path == "" || v.openFlags&(openFlagHasLock|openFlagWasLocked) == 0 {
			continue
		}
		k := fileKey{v.dev, v.ino}
		if seen[k] {
			continue
		}
		locked := v.openFlags&openFlagHasLock != 0
		if !locked && v.vtype == vnodeTypeRegular {
			held, _ := guard.probe(v.path, k)
			for _, h := range held {
				if h.pid == pid {
					locked = true
					break
				}
			}
		}
		if locked {
			seen[k] = true
			paths = append(paths, v.path)
		}
	}
	return paths
}

// fileKey identifies a file by device and inode.
type fileKey struct{ dev, ino uint64 }

// lockedFile is a file some descriptor marks as locked.
type lockedFile struct {
	path    string
	regular bool
	flock   map[int]bool // processes whose open file holds a flock lock
	fcntl   bool         // some open file has used fcntl locks
}

// heldLock is one lock F_GETLK reported: pid -1 for a flock lock, which
// belongs to an open file rather than a process.
type heldLock struct {
	pid   int
	write bool
}

// probeFile is probeLocks; a variable for tests.
var probeFile = probeLocks

// maxProbedRanges bounds the F_GETLK walk over one file's locks.
const maxProbedRanges = 64

// probeLocks asks the kernel which locks are held on the file at path, which
// must still be the file k names. F_GETLK reports the first lock that would
// block a write lock from witr, which holds none, so each call yields the next
// lock in the file, until one reaches the end. Locks that overlap one another
// (shared locks on the same bytes) show only the first.
func probeLocks(path string, k fileKey) ([]heldLock, bool) {
	same := func(st *unix.Stat_t) bool {
		return st.Mode&unix.S_IFMT == unix.S_IFREG && uint64(uint32(st.Dev)) == k.dev && st.Ino == k.ino
	}
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil || !same(&st) {
		return nil, false
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, false
	}
	// Closing a file drops the fcntl locks the closing process holds on it;
	// witr holds none.
	defer func() { _ = unix.Close(fd) }()
	if err := unix.Fstat(fd, &st); err != nil || !same(&st) {
		return nil, false
	}
	var held []heldLock
	var start int64
	for range maxProbedRanges {
		lk := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0, Start: start}
		if err := unix.FcntlFlock(uintptr(fd), unix.F_GETLK, &lk); err != nil {
			return held, len(held) > 0
		}
		if lk.Type == unix.F_UNLCK {
			break
		}
		held = append(held, heldLock{pid: int(lk.Pid), write: lk.Type == unix.F_WRLCK})
		if lk.Len <= 0 {
			break // to the end of the file
		}
		start = lk.Start + lk.Len
	}
	return held, true
}

// flockModeOf is the mode of a file's flock lock from what F_GETLK reported.
func flockModeOf(held []heldLock) string {
	mode := ""
	for _, h := range held {
		if h.pid != -1 {
			continue
		}
		if h.write {
			return "WRITE"
		}
		mode = "READ"
	}
	return mode
}

func sortedPIDs(m map[int]bool) []int {
	pids := make([]int, 0, len(m))
	for pid := range m {
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}

// lazyCommNames names lock holders the way the process list does, from the
// executable, reading ps only once there's a holder to name. The kernel's
// 16-byte name is the fallback.
func lazyCommNames(short map[int]string) func(int) string {
	var full map[int]string
	return func(pid int) string {
		if full == nil {
			full = readPIDCommMap()
			if full == nil {
				full = map[int]string{}
			}
		}
		if name := binaryBasename(full[pid]); name != "" {
			return name
		}
		return short[pid]
	}
}

func darwinLockNote(root bool, unchecked int) string {
	var parts []string
	if !root {
		parts = append(parts, "Your processes only; sudo shows every user's locks.")
	}
	// The TUI shows this on one line, cut to fit: keep it short.
	switch unchecked {
	case 0:
	case 1:
		parts = append(parts, "1 file not checked for fcntl locks (privacy-guarded folder or other volume).")
	default:
		parts = append(parts, fmt.Sprintf("%d files not checked for fcntl locks (privacy-guarded folders, other volumes).", unchecked))
	}
	return strings.Join(parts, " ")
}

// lockProbeGuard decides which files witr may open to ask about their locks.
type lockProbeGuard struct {
	fullDiskAccess bool
	mounts         []probeMount // longest mount point first
	stopped        bool         // an open was slow: stop opening files
}

// slowProbe is how long an open may take before witr stops opening files:
// macOS holds an open while it asks the user for privacy access, so a slow
// one means a prompt witr's checks didn't foresee.
const slowProbe = 300 * time.Millisecond

// probe asks about the locks on path, which must still be the file k names,
// when the guard lets witr open it.
func (g *lockProbeGuard) probe(path string, k fileKey) ([]heldLock, bool) {
	if g.stopped || !g.allows(path) {
		return nil, false
	}
	start := time.Now()
	held, ok := probeFile(path, k)
	if time.Since(start) > slowProbe {
		g.stopped = true
	}
	return held, ok
}

type probeMount struct {
	dir string
	ok  bool // local, and not under /Volumes
}

func newLockProbeGuard() *lockProbeGuard {
	return &lockProbeGuard{fullDiskAccess: hasFullDiskAccess(), mounts: readProbeMounts()}
}

// hasFullDiskAccess reports whether witr can read a TCC database, which only
// Full Disk Access allows. Without it the open fails at once; macOS never
// asks the user for this one.
func hasFullDiskAccess() bool {
	paths := []string{"/Library/Application Support/com.apple.TCC/TCC.db"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, "Library/Application Support/com.apple.TCC/TCC.db"))
	}
	for _, p := range paths {
		fd, err := unix.Open(p, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		if err == nil {
			_ = unix.Close(fd)
			return true
		}
	}
	return false
}

// readProbeMounts lists the mounted file systems without waiting on any
// (MNT_NOWAIT), so a stuck network mount can't stall witr.
func readProbeMounts() []probeMount {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n <= 0 {
		return nil
	}
	buf := make([]unix.Statfs_t, n+8)
	n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil {
		return nil
	}
	mounts := make([]probeMount, 0, n)
	for _, fs := range buf[:n] {
		dir := cString(fs.Mntonname[:])
		mounts = append(mounts, probeMount{
			dir: dir,
			ok:  fs.Flags&unix.MNT_LOCAL != 0 && dir != "/Volumes" && !strings.HasPrefix(dir, "/Volumes/"),
		})
	}
	sort.Slice(mounts, func(i, j int) bool { return len(mounts[i].dir) > len(mounts[j].dir) })
	return mounts
}

// allows reports whether witr may open path to ask about its locks: it's on
// a local file system that isn't a removable or other volume, and, without
// Full Disk Access, nowhere macOS might ask the user for privacy access.
func (g *lockProbeGuard) allows(path string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return false
	}
	ok := false
	for _, m := range g.mounts {
		if underDir(path, m.dir) {
			ok = m.ok
			break
		}
	}
	if !ok {
		return false
	}
	// Photos asks about its libraries even with Full Disk Access.
	return !inMediaLibrary(path) && (g.fullDiskAccess || !mayPrompt(path))
}

// underDir reports whether path is dir or inside it.
func underDir(path, dir string) bool {
	if dir == "/" {
		return true
	}
	return path == dir || strings.HasPrefix(path, dir+"/")
}

// mayPrompt reports whether opening path might make macOS ask the user for
// privacy access (TCC), or fail for want of Full Disk Access. What macOS
// guards in a home folder goes well past Desktop, Documents and Downloads:
// photo libraries (~/Library/Photos too), mail, messages, calendars, other
// apps' containers, and more with each release. So in a home folder witr
// opens only what is plainly an app's own working files: dot-folders, and
// third-party folders in Library's Application Support, Caches, Logs and
// HTTPStorages. Elsewhere, only media libraries and the TCC database are
// guarded; other volumes are left to the mount check.
func mayPrompt(path string) bool {
	path = strings.TrimPrefix(path, "/System/Volumes/Data")
	if underDir(path, "/Library/Application Support/com.apple.TCC") {
		return true
	}
	if inMediaLibrary(path) {
		return true
	}
	rest, inHome := homeRelative(path)
	if !inHome {
		return false
	}
	if strings.HasPrefix(rest, ".") {
		return false // ~/.config, ~/.docker, ~/.npm, ...
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 4 || parts[0] != "Library" || !openableLibraryDirs[parts[1]] {
		return true
	}
	app := parts[2]
	return strings.HasPrefix(app, "com.apple.") || appleLibraryFolders[app]
}

// homeRelative returns path relative to the home folder it's in: a folder
// in /Users, or root's.
func homeRelative(path string) (string, bool) {
	for _, root := range []string{"/private/var/root", "/var/root"} {
		if path == root {
			return "", true
		}
		if rest, ok := strings.CutPrefix(path, root+"/"); ok {
			return rest, true
		}
	}
	rest, ok := strings.CutPrefix(path, "/Users/")
	if !ok {
		return "", false
	}
	_, after, _ := strings.Cut(rest, "/")
	return after, true
}

// inMediaLibrary reports whether path is in a photo, music or TV library.
func inMediaLibrary(path string) bool {
	for _, part := range strings.Split(strings.ToLower(path), "/") {
		for _, suffix := range mediaLibrarySuffixes {
			if strings.HasSuffix(part, suffix) {
				return true
			}
		}
	}
	return false
}

// mediaLibrarySuffixes end the bundles macOS guards wherever they are.
var mediaLibrarySuffixes = []string{".photoslibrary", ".photolibrary", ".musiclibrary", ".tvlibrary", ".aplibrary"}

// openableLibraryDirs are the Library folders where apps keep working files.
var openableLibraryDirs = map[string]bool{
	"Application Support": true,
	"Caches":              true,
	"Logs":                true,
	"HTTPStorages":        true,
}

// appleLibraryFolders are Apple's folders in openableLibraryDirs that aren't
// named com.apple.*; some hold guarded data.
var appleLibraryFolders = map[string]bool{
	"AddressBook":             true,
	"AppleMediaServices":      true,
	"CallHistoryDB":           true,
	"CallHistoryTransactions": true,
	"CloudDocs":               true,
	"CloudKit":                true,
	"FileProvider":            true,
	"Knowledge":               true,
	"MobileSync":              true,
	"Photos":                  true,
	"SyncServices":            true,
	"iCloud":                  true,
}
