//go:build freebsd

package proc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

// FreeBSD 13.2 and later keep every advisory lock in one kernel table,
// kern.lockf, which any user can read. An fcntl or lockf lock there names
// the process that owns it. A flock lock belongs to an open file instead and
// shows pid -1; its holders are the processes whose descriptor table
// (kern.proc.filedesc) has that file open with KF_FLAG_HASLOCK. Reading
// another user's table takes root.
//
// flock(2) sets that flag before it takes the lock and leaves it set when
// the call fails or while it waits, so a process that only tried can look
// like a holder. A file's flock locks are shown only when witr read every
// process's table (a holder may be among those it couldn't) and no more
// descriptors are marked than the kernel lists locks for; otherwise they're
// counted in the note. Descriptors sharing one open file (a parent and its
// child, or dup) land there too. Only root can tell: a user may not see other
// users' processes at all (security.bsd.see_other_uids=0, see_other_gids=0),
// so a holder can be missing from the list without a table to fail on, and
// a process that only tried would be named. Root in a jail can't tell
// either: it sees no process outside the jail, and a lock on a file the jail
// shares with the host may be a host process's. Above securelevel 0 not even
// root may read init's table; init takes no flock locks, so it's passed over.
//
// Through nullfs (a jail's mounts, say), a lock names the file system below,
// while a descriptor names the nullfs mount: witr maps one to the other.
//
// Both tables name a file from the kernel's name cache. A file created and
// not looked up since has no name there (procstat shows "-"), so witr
// describes it as fstat does: its inode and the file system it's on.
//
// In a jail, kern.lockf leaves out the locks on file systems the jail can't
// see (enforce_statfs): at 2, the usual setting, every one but the jail's
// root; at 1, those mounted outside it. The jail can't tell which locks
// those are, only that it may miss some, so the notes say that.

// struct kinfo_lockf (sys/user.h), the same on every architecture.
const (
	klStructSizeOff = 0
	klRWOff         = 4
	klTypeOff       = 8
	klPIDOff        = 12
	klFSIDOff       = 24
	klFileIDOff     = 40
	klPathOff       = 64

	klockfRWWrite   = 0x02
	klockfTypeFlock = 0x01
	klockfTypePID   = 0x02 // KLOCKF_TYPE_REMOTE (3) is held for an NFS client
)

// struct kinfo_file (sys/user.h), packed: each record is kf_structsize long
// and ends after its path's NUL.
const (
	kfStructSizeOff = 0
	kfTypeOff       = 4
	kfFlagsOff      = 16
	kfFileFSIDOff   = 288
	kfFileIDOff     = 304
	kfPathOff       = 368

	kfTypeVnode   = 1
	kfTypeFifo    = 4 // a named pipe: its record names its file as a vnode's does
	kfFlagHasLock = 0x80
)

// fileKey names a file by its file system and file id, as both tables do.
type fileKey struct{ fsid, fileid uint64 }

// kernelLock is one lock in kern.lockf.
type kernelLock struct {
	key   fileKey
	path  string // "" when the kernel couldn't name the file
	pid   int    // -1 for a flock lock
	flock bool
	write bool
}

// openFile is a file in a process's descriptor table.
type openFile struct {
	key     fileKey
	path    string
	hasLock bool
	regular bool // a regular file on a descriptor, not the program or a folder
}

// Variables for tests.
var (
	readLockTable = func() ([]byte, error) { return sysctlTable("kern.lockf") }
	readFiledesc  = func(pid int) ([]byte, error) { return sysctlTable("kern.proc.filedesc", pid) }
	listPIDNames  = readPIDCommMap
	runningAsRoot = func() bool { return unix.Geteuid() == 0 }
	jailed        = func() bool {
		v, err := unix.SysctlUint32("security.jail.jailed")
		return err == nil && v != 0
	}
	// statfsLevel is how much of the mounted file systems the jail hides
	// (security.jail.enforce_statfs, which gives a jail its own setting).
	statfsLevel = func() int {
		v, err := unix.SysctlUint32("security.jail.enforce_statfs")
		if err != nil {
			return 2 // the kernel's default
		}
		return int(v)
	}
	readJailMounts = jailMounts
	readMounts     = localMounts
	readNullMounts = nullMounts
	securelevel    = func() int {
		v, err := unix.SysctlUint32("kern.securelevel")
		if err != nil {
			return 0
		}
		return int(int32(v))
	}
)

// sysctlTable reads a table sysctl, again if it grew between sizing and
// reading.
func sysctlTable(name string, args ...int) ([]byte, error) {
	var err error
	for range 3 {
		var buf []byte
		buf, err = unix.SysctlRaw(name, args...)
		if !errors.Is(err, unix.ENOMEM) {
			return buf, err
		}
	}
	return nil, err
}

func readInt32(b []byte, off int) int {
	return int(int32(binary.NativeEndian.Uint32(b[off:])))
}

func nulTerminated(b []byte) string {
	if i := slices.Index(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// parseLockf reads kern.lockf's records, leaving out NFS clients' locks.
func parseLockf(buf []byte) []kernelLock {
	var locks []kernelLock
	for len(buf) >= klPathOff {
		size := readInt32(buf, klStructSizeOff)
		if size < klPathOff || size > len(buf) {
			break
		}
		rec := buf[:size]
		buf = buf[size:]
		typ := readInt32(rec, klTypeOff)
		if typ != klockfTypeFlock && typ != klockfTypePID {
			continue
		}
		locks = append(locks, kernelLock{
			key:   fileKey{binary.NativeEndian.Uint64(rec[klFSIDOff:]), binary.NativeEndian.Uint64(rec[klFileIDOff:])},
			path:  nulTerminated(rec[klPathOff:]),
			pid:   readInt32(rec, klPIDOff),
			flock: typ == klockfTypeFlock,
			write: readInt32(rec, klRWOff)&klockfRWWrite != 0,
		})
	}
	return locks
}

// parseFiledesc reads the files (vnodes and named pipes) in
// kern.proc.filedesc's records.
func parseFiledesc(buf []byte) []openFile {
	var files []openFile
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		rec := buf[:size]
		buf = buf[size:]
		if typ := readInt32(rec, kfTypeOff); typ != kfTypeVnode && typ != kfTypeFifo {
			continue
		}
		files = append(files, openFile{
			key:     fileKey{binary.NativeEndian.Uint64(rec[kfFileFSIDOff:]), binary.NativeEndian.Uint64(rec[kfFileIDOff:])},
			path:    nulTerminated(rec[kfPathOff:]),
			hasLock: readInt32(rec, kfFlagsOff)&kfFlagHasLock != 0,
			regular: readInt32(rec, kfFDOff) >= 0 && readInt32(rec, kfFileTypeOff) == kfVTypeReg,
		})
	}
	return files
}

// mountTable lists the mounted file systems, in a jail those it may see.
func mountTable() []unix.Statfs_t {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n <= 0 {
		return nil
	}
	fss := make([]unix.Statfs_t, n)
	if n, err = unix.Getfsstat(fss, unix.MNT_NOWAIT); err != nil {
		return nil
	}
	return fss[:n]
}

// localMounts maps each local file system's device to where it's mounted.
// Network file systems are left out: stat on one can hang.
func localMounts() map[uint64]string {
	fss := mountTable()
	mounts := make(map[uint64]string)
	for _, fs := range fss {
		if fs.Flags&unix.MNT_LOCAL == 0 {
			continue
		}
		dir := unix.ByteSliceToString(fs.Mntonname[:])
		var st unix.Stat_t
		if unix.Stat(dir, &st) == nil {
			if _, ok := mounts[st.Dev]; !ok {
				mounts[st.Dev] = dir
			}
		}
	}
	return mounts
}

// pseudoFS are the kernel's own file systems. FreeBSD 15 doesn't mark devfs
// as local, but stat on one can't hang.
var pseudoFS = map[string]bool{"devfs": true, "fdescfs": true, "procfs": true, "linprocfs": true, "linsysfs": true}

// isLocal reports whether stat on the file system fs can't hang on a network.
func isLocal(fs *unix.Statfs_t) bool {
	return fs.Flags&unix.MNT_LOCAL != 0 || pseudoFS[unix.ByteSliceToString(fs.Fstypename[:])]
}

// nullMounts maps each local nullfs mount's device to the device of the
// file system it shows.
func nullMounts() map[uint64]uint64 {
	fss := mountTable()
	search := jailed() && !slices.ContainsFunc(fss, func(fs unix.Statfs_t) bool { return !isLocal(&fs) })
	lower := make(map[uint64]uint64)
	for _, fs := range fss {
		if fs.Flags&unix.MNT_LOCAL == 0 || unix.ByteSliceToString(fs.Fstypename[:]) != "nullfs" {
			continue
		}
		var up unix.Stat_t
		if unix.Stat(unix.ByteSliceToString(fs.Mntonname[:]), &up) != nil {
			continue
		}
		if dev, ok := shownDev(up, unix.ByteSliceToString(fs.Mntfromname[:]), search, unix.Stat); ok {
			lower[up.Dev] = dev
		}
	}
	return lower
}

// shownDev is the device of the folder from, which the nullfs mount whose
// mount point is up shows. The mount passes on the folder's inode and birth
// time, which tell it from another folder now at that path. A jail is given
// the host's path, so there (search) the folder is looked for by the end of
// it; one the jail can't reach isn't found.
func shownDev(up unix.Stat_t, from string, search bool, stat func(string, *unix.Stat_t) error) (dev uint64, ok bool) {
	for {
		var low unix.Stat_t
		if stat(from, &low) == nil && low.Dev != up.Dev && low.Ino == up.Ino && low.Btim == up.Btim {
			return low.Dev, true
		}
		if !search || from == "/" || from == "" {
			return 0, false
		}
		_, rest, _ := strings.Cut(strings.TrimPrefix(from, "/"), "/")
		from = "/" + rest
	}
}

// jailMounts returns the devices of the file systems this jail sees whose
// locks kern.lockf lists here. ok is false when one can't be told.
func jailMounts() (devs map[uint64]bool, ok bool) { return seenDevs(mountTable(), unix.Stat) }

// seenDevs returns the devices of the mounts fss. A nullfs mount isn't one:
// its files' locks are on the file system below, often one of the host's. ok
// is false when a device can't be told: a network file system's, as stat on
// one can hang, or that of a mount in a folder the user can't enter, a nullfs
// one too, as its files couldn't be told from hidden ones.
func seenDevs(fss []unix.Statfs_t, stat func(string, *unix.Stat_t) error) (devs map[uint64]bool, ok bool) {
	if len(fss) == 0 {
		return nil, false
	}
	devs = make(map[uint64]bool)
	for _, fs := range fss {
		nullfs := unix.ByteSliceToString(fs.Fstypename[:]) == "nullfs"
		if nullfs && !isLocal(&fs) {
			continue
		}
		var st unix.Stat_t
		if !isLocal(&fs) || stat(unix.ByteSliceToString(fs.Mntonname[:]), &st) != nil {
			return nil, false
		}
		if !nullfs {
			devs[st.Dev] = true
		}
	}
	return devs, true
}

// jailHidesLocks reports whether kern.lockf leaves out some file systems'
// locks here.
func jailHidesLocks() bool { return jailed() && statfsLevel() > 0 }

// filesOutOfSight counts the regular files pid has open whose locks
// kern.lockf may leave out, as they're on file systems the jail can't see.
func filesOutOfSight(pid int) int {
	if !jailHidesLocks() {
		return 0
	}
	seen, ok := readJailMounts()
	if !ok {
		return 0
	}
	tables := newFileTables()
	if buf, err := readLockTable(); err == nil {
		tables.tieByLocks(pid, parseLockf(buf))
	}
	hidden := make(map[fileKey]bool)
	for _, f := range tables.of(pid) {
		if f.regular && !seen[f.key.fsid] {
			hidden[f.key] = true
		}
	}
	return len(hidden)
}

// unnamedFile describes a file the kernel couldn't name, as fstat does.
// `find <mount point> -xdev -inum <inode>` finds its name.
func unnamedFile(key fileKey, mounts map[uint64]string) string {
	if dir, ok := mounts[key.fsid]; ok {
		return fmt.Sprintf("inode %d on %s", key.fileid, dir)
	}
	return fmt.Sprintf("inode %d on device %d", key.fileid, key.fsid)
}

// fileTables reads descriptor tables once each (a table witr may not read
// stays nil, and is counted), and the mount points when a file has no name.
type fileTables struct {
	files      map[int][]openFile
	unreadable int // tables witr wasn't let read
	mounts     map[uint64]string
	read       bool
	lower      map[uint64]uint64 // nullfs mounts' devices: the device below
}

func newFileTables() *fileTables {
	return &fileTables{files: make(map[int][]openFile), lower: readNullMounts()}
}

func (t *fileTables) of(pid int) []openFile {
	files, ok := t.files[pid]
	if !ok {
		buf, err := readFiledesc(pid)
		// EBUSY: the process is exiting, and is soon gone.
		for i := 0; i < 3 && errors.Is(err, unix.EBUSY); i++ {
			time.Sleep(10 * time.Millisecond)
			buf, err = readFiledesc(pid)
		}
		switch {
		case err == nil:
			files = parseFiledesc(buf)
			for i := range files {
				files[i].key.fsid = t.below(files[i].key.fsid)
			}
		case errors.Is(err, unix.ESRCH): // a process that's gone holds nothing
		case pid == 1 && errors.Is(err, unix.EPERM) && runningAsRoot() && securelevel() > 0:
			// init, which takes no flock locks (see the top of this file)
		default:
			t.unreadable++
		}
		t.files[pid] = files
	}
	return files
}

// below is the device of the file system a nullfs mount shows (through
// nullfs mounts of nullfs mounts too), which is the one kern.lockf names.
func (t *fileTables) below(dev uint64) uint64 {
	for range 8 {
		d, ok := t.lower[dev]
		if !ok {
			break
		}
		dev = d
	}
	return dev
}

// tieByLocks ties nullfs mounts to the file systems they show by pid's fcntl
// locks, where a jail can't find the folder by its path. A process has the
// files it holds such locks on open, so when none of its descriptors names a
// lock's file, one on a nullfs mount does, under the mount's device. It must
// be the only one with that inode the jail doesn't know the device of.
func (t *fileTables) tieByLocks(pid int, locks []kernelLock) {
	if !jailed() {
		return
	}
	files := t.of(pid)
	seen, _ := readJailMounts()
	for _, l := range locks {
		if l.flock || l.pid != pid || slices.ContainsFunc(files, func(f openFile) bool { return f.key == l.key }) {
			continue
		}
		devs := make(map[uint64]bool)
		for _, f := range files {
			if f.key.fileid == l.key.fileid && !seen[f.key.fsid] {
				devs[f.key.fsid] = true
			}
		}
		if len(devs) != 1 {
			continue
		}
		if t.lower == nil {
			t.lower = make(map[uint64]uint64)
		}
		for dev := range devs {
			t.lower[dev] = l.key.fsid
		}
		for i := range files {
			files[i].key.fsid = t.below(files[i].key.fsid)
		}
	}
}

// pathOf names a file the kernel couldn't: from pid's table, else by its
// inode.
func (t *fileTables) pathOf(l kernelLock, pid int) string {
	if l.path != "" {
		return l.path
	}
	if pid > 0 {
		for _, f := range t.of(pid) {
			if f.key == l.key && f.path != "" {
				return f.path
			}
		}
	}
	if !t.read {
		t.mounts, t.read = readMounts(), true
	}
	return unnamedFile(l.key, t.mounts)
}

// flockHolders names the processes holding each file's flock locks where
// that's certain (see the top of this file), with the mode; unclear counts
// the files where it isn't.
func flockHolders(locks []kernelLock, tables *fileTables, pids []int) (holders map[fileKey][]int, write map[fileKey]bool, unclear int) {
	count := make(map[fileKey]int)
	write = make(map[fileKey]bool)
	for _, l := range locks {
		if l.flock {
			count[l.key]++
			write[l.key] = write[l.key] || l.write
		}
	}
	if len(count) == 0 {
		return nil, write, 0
	}
	if !runningAsRoot() || jailed() { // see the top of this file
		return nil, write, len(count)
	}
	// One entry per marked descriptor: a process with two opens of the file
	// can hold two locks, or one and be waiting with the other.
	candidates := make(map[fileKey][]int)
	for _, pid := range pids {
		for _, f := range tables.of(pid) {
			if f.hasLock && count[f.key] > 0 {
				candidates[f.key] = append(candidates[f.key], pid)
			}
		}
	}
	holders = make(map[fileKey][]int)
	for k, n := range count {
		c := candidates[k]
		if len(c) == 0 || len(c) > n || tables.unreadable > 0 {
			unclear++
			continue
		}
		holders[k] = slices.Compact(c) // pids come in order
	}
	return holders, write, unclear
}

// lockHint says who could tell where witr couldn't: root, or for root in a
// jail, root outside it, which sees every process.
func lockHint(root, inJail bool) string {
	switch {
	case !root:
		return " (sudo may)"
	case inJail:
		return " (root outside the jail may)"
	}
	return ""
}

// freebsdLockNote is the lock list's note for the files whose flock locks
// witr couldn't name a holder for, and for a jail that hides some locks.
func freebsdLockNote(root, inJail bool, unclear int, hides bool) string {
	var notes []string
	switch unclear {
	case 0:
	case 1:
		notes = append(notes, "1 flock lock not shown: witr couldn't tell who holds it"+lockHint(root, inJail)+".")
	default:
		notes = append(notes, fmt.Sprintf("%d flock locks not shown: witr couldn't tell who holds them%s.", unclear, lockHint(root, inJail)))
	}
	if hides {
		notes = append(notes, "Locks on file systems this jail can't see aren't listed (root outside the jail may see them).")
	}
	return strings.Join(notes, " ")
}

// pidLockNote is one process's Locks note: flock locks on files it has open
// that witr couldn't tell are its, and hidden, its open files whose locks a
// jail may not be shown.
func pidLockNote(root, inJail bool, unclear, hidden int) string {
	var notes []string
	switch unclear {
	case 0:
	case 1:
		notes = append(notes, "1 flock lock not shown: witr couldn't tell whether this process holds it"+lockHint(root, inJail)+".")
	default:
		notes = append(notes, fmt.Sprintf("%d flock locks not shown: witr couldn't tell whether this process holds them%s.", unclear, lockHint(root, inJail)))
	}
	if hidden > 0 {
		notes = append(notes, fmt.Sprintf("Locks on %d of its open files may be missing: this jail can't see every file system.", hidden))
	}
	return strings.Join(notes, " ")
}

func modeName(write bool) string {
	if write {
		return "WRITE"
	}
	return "READ"
}

// ListLockedFiles returns every advisory lock on the system, from kern.lockf.
func ListLockedFiles() []*model.LockedFile {
	buf, err := readLockTable()
	if err != nil {
		note := ""
		if errors.Is(err, unix.ENOENT) {
			note = "No lock table on this FreeBSD: witr needs kern.lockf (13.2 or later)."
		}
		setLockNote(note)
		return nil
	}
	kernel := parseLockf(buf)
	names := listPIDNames()
	pids := make([]int, 0, len(names))
	for pid := range names {
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	tables := newFileTables()
	holders, flockWrite, unclear := flockHolders(kernel, tables, pids)

	type owner struct {
		pid int
		key fileKey
	}
	posixWrite := make(map[owner]bool)
	var posixOrder []owner
	paths := make(map[fileKey]kernelLock)
	for _, l := range kernel {
		if _, ok := paths[l.key]; !ok || paths[l.key].path == "" {
			paths[l.key] = l
		}
		if l.flock || l.pid <= 0 {
			continue
		}
		o := owner{l.pid, l.key}
		if _, ok := posixWrite[o]; !ok {
			posixOrder = append(posixOrder, o)
		}
		posixWrite[o] = posixWrite[o] || l.write
	}

	var out []*model.LockedFile
	for k, hs := range holders {
		for _, pid := range hs {
			out = append(out, &model.LockedFile{PID: pid, Process: names[pid], Path: tables.pathOf(paths[k], pid), Type: "FLOCK", Mode: modeName(flockWrite[k])})
		}
	}
	for _, o := range posixOrder {
		out = append(out, &model.LockedFile{PID: o.pid, Process: names[o.pid], Path: tables.pathOf(paths[o.key], o.pid), Type: "POSIX", Mode: modeName(posixWrite[o])})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.PID != b.PID {
			return a.PID < b.PID
		}
		return a.Type < b.Type
	})
	setLockNote(freebsdLockNote(runningAsRoot(), jailed(), unclear, jailHidesLocks()))
	return out
}

// getLockedFiles returns the files pid holds advisory locks on.
func getLockedFiles(pid int) []string {
	paths, _ := pidLocks(pid)
	return paths
}

// pidLocks returns the files pid holds advisory locks on, and how many files
// it has open with a flock lock witr couldn't tell is its (see the top of
// this file).
func pidLocks(pid int) (paths []string, unclear int) {
	buf, err := readLockTable()
	if err != nil {
		return nil, 0
	}
	kernel := parseLockf(buf)
	tables := newFileTables()
	tables.tieByLocks(pid, kernel)
	add := func(l kernelLock) {
		if p := tables.pathOf(l, pid); !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	flockKeys := make(map[fileKey]bool)
	for _, l := range kernel {
		switch {
		case l.flock:
			flockKeys[l.key] = true
		case l.pid == pid:
			add(l)
		}
	}
	// Other processes' tables are read only when pid may hold a flock lock.
	marked := make(map[fileKey]bool)
	for _, f := range tables.of(pid) {
		if f.hasLock && flockKeys[f.key] {
			marked[f.key] = true
		}
	}
	if len(marked) == 0 {
		return paths, 0
	}
	var pids []int
	for p := range listPIDNames() {
		pids = append(pids, p)
	}
	sort.Ints(pids)
	holders, _, _ := flockHolders(kernel, tables, pids)
	for _, l := range kernel {
		if l.flock && slices.Contains(holders[l.key], pid) {
			add(l)
		}
	}
	// A marked file with named holders has pid among them; one without is
	// a file witr couldn't tell about.
	for k := range marked {
		if _, named := holders[k]; !named {
			unclear++
		}
	}
	return paths, unclear
}
