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

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ListLockedFiles lists the files that processes hold locks on. macOS has no
// /proc/locks, and its lsof prints no lock flags, so this reads each
// process's descriptors from the kernel (proc_info), opens every regular file
// they have open, and asks the kernel (F_GETLKPID), for each process that has
// it open, which locks that process holds on it:
//
//   - fcntl() byte-range locks leave no mark on the open file or on the
//     process, so only asking finds them.
//   - FHASLOCK marks an open file that holds or has held a flock() lock:
//     LOCK_UN doesn't clear it. The kernel reports a flock lock too, without
//     a pid, so a marked file it finds unlocked is left out, and when more
//     than one process's open file is marked witr can't tell which holds the
//     lock: each is listed without a mode, as one that may be released.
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
		addOpenFiles(pid, files, &order, vbuf)
	}

	guard := newLockProbeGuard()
	fullNames := lazyCommNames(names)
	var locks []*model.LockedFile
	unchecked, unsure, shared := 0, 0, 0
	for _, k := range order {
		f := files[k]
		var probe fileLocks
		probed := false
		if f.regular {
			if probe, probed = guard.probe(f.path, k, f.openers); !probed {
				unchecked++
			}
		}
		if len(f.flock) > 0 {
			// Unprobed, the flag is all there is, and it may have outlived
			// the lock.
			mode, maybe := "", true
			switch {
			case !probed:
				unsure += len(f.flock)
			case len(f.flock) > 1:
				// Each open file that took the lock keeps the flag, unless
				// the processes share one open file (a parent and the
				// child it passed the file to): that holds one lock.
				if mode, maybe = flockOf(probe); maybe && !f.oneOpenFile() {
					mode = ""
					shared += len(f.flock)
				}
			default:
				mode, maybe = flockOf(probe)
			}
			if maybe {
				for _, pid := range sortedPIDs(f.flock) {
					locks = append(locks, &model.LockedFile{PID: pid, Process: fullNames(pid), Path: f.path, Type: "FLOCK", Mode: mode})
				}
			}
		}
		if !probed {
			continue
		}
		write := make(map[int]bool)
		for _, h := range probe.held {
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
	setLockNote(darwinLockNote(os.Geteuid() == 0, unchecked, unsure, shared))
	return locks
}

// lockedPathsOf lists the files pid holds a lock on: an fcntl lock when
// F_GETLKPID finds one of pid's, a flock lock when pid's open file is marked,
// the kernel finds the lock, and no other process's open file of it is
// marked, unless they all share open files (else witr can't tell which holds
// it). A marked file the guard
// doesn't let witr open is listed, since the mark is all there is.
func lockedPathsOf(pid int, guard *lockProbeGuard) []string {
	files := make(map[fileKey]*lockedFile)
	var order []fileKey
	if !addOpenFiles(pid, files, &order, make([]byte, sizeofVnodeFDInfoWithPath)) {
		return nil
	}
	var marks map[fileKey]*lockedFile // read when needed
	var paths []string
	for _, k := range order {
		f := files[k]
		var probe fileLocks
		probed := false
		if f.regular {
			probe, probed = guard.probe(f.path, k, f.openers)
		}
		locked := false
		for _, h := range probe.held {
			locked = locked || h.pid == pid
		}
		if !locked && len(f.flock) > 0 {
			locked = true
			if probed {
				if _, locked = flockOf(probe); locked {
					if marks == nil {
						marks = flockMarks()
					}
					m := marks[k]
					locked = m == nil || len(m.flock) <= 1 || m.oneOpenFile()
				}
			}
		}
		if locked {
			paths = append(paths, f.path)
		}
	}
	return paths
}

// addOpenFiles adds the files pid has open that witr can ask about to files,
// in order: regular files, and others its open file is marked for a flock
// lock on. It reports whether pid's descriptors could be read.
func addOpenFiles(pid int, files map[fileKey]*lockedFile, order *[]fileKey, vbuf []byte) bool {
	fds, err := listFDs(pid)
	if err != nil {
		return false
	}
	for _, e := range fds {
		if e.fdType != fdTypeVnode {
			continue
		}
		v, err := readVnodeInfo(pid, e.fd, vbuf)
		if err != nil || v.path == "" {
			continue
		}
		flagged := v.openFlags&openFlagHasLock != 0
		if v.vtype != vnodeTypeRegular && !flagged {
			continue
		}
		k := fileKey{v.dev, v.ino}
		f := files[k]
		if f == nil {
			f = &lockedFile{path: v.path, regular: v.vtype == vnodeTypeRegular, flock: make(map[int]bool), unshared: make(map[int]bool)}
			files[k] = f
			*order = append(*order, k)
		}
		if n := len(f.openers); n == 0 || f.openers[n-1] != pid {
			f.openers = append(f.openers, pid)
		}
		if flagged {
			f.flock[pid] = true
			if v.status&fileStatusShared == 0 {
				f.unshared[pid] = true
			}
		}
	}
	return true
}

// flockMarks lists, for each file, the processes whose open file of it is
// marked for a flock lock (see lockedFile). A run, where each process that holds
// a lock needs it, reads it once.
func flockMarks() map[fileKey]*lockedFile {
	return allFlockMarks.Get(struct{}{}, readFlockMarks)
}

var allFlockMarks batch.Memo[struct{}, map[fileKey]*lockedFile]

func readFlockMarks() map[fileKey]*lockedFile {
	pids, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil
	}
	files := make(map[fileKey]*lockedFile)
	var order []fileKey
	vbuf := make([]byte, sizeofVnodeFDInfoWithPath)
	for i := range pids {
		if pid := int(pids[i].Proc.P_pid); pid > 0 {
			addOpenFiles(pid, files, &order, vbuf)
		}
	}
	marks := make(map[fileKey]*lockedFile, len(files))
	for k, f := range files {
		if len(f.flock) > 0 {
			marks[k] = f
		}
	}
	return marks
}

// fileKey identifies a file by device and inode.
type fileKey struct{ dev, ino uint64 }

// lockedFile is a file processes have open: a regular file, which witr can
// ask about its locks, or another kind marked for a flock lock.
type lockedFile struct {
	path     string
	regular  bool
	openers  []int        // processes that have it open
	flock    map[int]bool // processes whose open file holds or has held a flock lock
	unshared map[int]bool // those of them with such an open file no other descriptor refers to
}

// oneOpenFile reports whether the processes marked for a flock lock on the
// file may all hold it through open files they share, as a parent and the
// child it passed the file to do: one lock, held by each. Two processes that
// each opened the file have one open file each, and one may have let go.
// (Two that each also dup'd theirs look shared too; that's rare.)
func (f *lockedFile) oneOpenFile() bool { return len(f.unshared) == 0 }

// heldLock is one lock the kernel reported: pid -1 for a flock lock, which
// belongs to an open file rather than a process.
type heldLock struct {
	pid   int
	write bool
}

// fileLocks is what the kernel reported about the locks on a file.
type fileLocks struct {
	held     []heldLock
	unlocked bool // some range witr asked about had no lock on it
}

// probeFile is probeLocks; a variable for tests.
var probeFile = probeLocks

// maxProbedRanges bounds the F_GETLKPID calls for one process's locks on a
// file.
const maxProbedRanges = 64

// probeLocks asks the kernel which locks the processes pids hold on the file
// at path, which must still be the file k names. F_GETLKPID reports one lock
// in the range asked about that would block a write lock from witr, which
// holds none: the first in the kernel's list that belongs to the process
// asked about, or a flock lock, which belongs to no process. So after each
// lock it's told of, witr asks again about the bytes before and after it,
// until every range comes back unlocked or covered by a lock. Behind a flock
// lock, which covers the whole file, nothing more is seen.
func probeLocks(path string, k fileKey, pids []int) (fileLocks, bool) {
	same := func(st *unix.Stat_t) bool {
		return st.Mode&unix.S_IFMT == unix.S_IFREG && uint64(uint32(st.Dev)) == k.dev && st.Ino == k.ino
	}
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil || !same(&st) {
		return fileLocks{}, false
	}
	if st.Flags&unix.SF_DATALESS != 0 {
		return fileLocks{}, false // opening it would download it (iCloud, File Provider)
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return fileLocks{}, false
	}
	// Closing a file drops the fcntl locks the closing process holds on it;
	// witr holds none.
	defer func() { _ = unix.Close(fd) }()
	if err := unix.Fstat(fd, &st); err != nil || !same(&st) {
		return fileLocks{}, false
	}
	type span struct{ start, end int64 } // end -1: to the end of the file
	var locks fileLocks
	for _, pid := range pids {
		todo := []span{{0, -1}}
		for n := 0; len(todo) > 0 && n < maxProbedRanges; n++ {
			r := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			lk := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0, Start: r.start, Pid: int32(pid)}
			if r.end >= 0 {
				lk.Len = r.end - r.start + 1
			}
			if err := unix.FcntlFlock(uintptr(fd), unix.F_GETLKPID, &lk); err != nil {
				break
			}
			if lk.Type == unix.F_UNLCK {
				locks.unlocked = true
				continue
			}
			locks.held = append(locks.held, heldLock{pid: int(lk.Pid), write: lk.Type == unix.F_WRLCK})
			if lk.Start > r.start {
				todo = append(todo, span{r.start, lk.Start - 1})
			}
			if lk.Len > 0 && (r.end < 0 || lk.Start+lk.Len-1 < r.end) {
				todo = append(todo, span{lk.Start + lk.Len, r.end})
			}
		}
	}
	return locks, len(locks.held) > 0 || locks.unlocked
}

// flockOf says from what the kernel reported whether a file may hold a flock
// lock, and in which mode. A flock lock covers the whole file, so it would
// block witr's write lock over any range: one range that came back unlocked
// means there's none. When none did (the processes' own locks cover every
// byte witr asked about, or it stopped early), one may be hidden behind them,
// in a mode witr can't tell.
func flockOf(l fileLocks) (mode string, maybe bool) {
	for _, h := range l.held {
		if h.pid != -1 {
			continue
		}
		if h.write {
			return "WRITE", true
		}
		mode = "READ"
	}
	if mode != "" {
		return mode, true
	}
	return "", !l.unlocked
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

func darwinLockNote(root bool, unchecked, unsure, shared int) string {
	var parts []string
	if !root {
		parts = append(parts, "Your processes only; sudo shows every user's locks.")
	}
	// The TUI wraps this onto up to three lines and cuts the rest: the sudo
	// hint goes first.
	switch unchecked {
	case 0:
	case 1:
		parts = append(parts, "1 file not checked for fcntl locks (privacy-guarded folder or other volume).")
	default:
		parts = append(parts, fmt.Sprintf("%d files not checked for fcntl locks (privacy-guarded folders, other volumes).", unchecked))
	}
	switch unsure {
	case 0:
	case 1:
		parts = append(parts, "1 flock lock on an unchecked file may be released.")
	default:
		parts = append(parts, fmt.Sprintf("%d flock locks on unchecked files may be released.", unsure))
	}
	if shared > 0 {
		parts = append(parts, fmt.Sprintf("%d flock locks may be released: other processes locked their files too.", shared))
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

// probe asks about the locks pids hold on path, which must still be the file
// k names, when the guard lets witr open it.
func (g *lockProbeGuard) probe(path string, k fileKey, pids []int) (fileLocks, bool) {
	if g.stopped || !g.allows(path) {
		return fileLocks{}, false
	}
	start := time.Now()
	locks, ok := probeFile(path, k, pids)
	if time.Since(start) > slowProbe {
		g.stopped = true
	}
	return locks, ok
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
