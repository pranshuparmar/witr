//go:build freebsd

package proc

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

const sizeofKinfoLockf = 1088

func lockfRecord(typ, rw, pid int, fsid, fileid uint64, path string) []byte {
	b := make([]byte, sizeofKinfoLockf)
	ne := binary.NativeEndian
	ne.PutUint32(b[klStructSizeOff:], sizeofKinfoLockf)
	ne.PutUint32(b[klRWOff:], uint32(rw))
	ne.PutUint32(b[klTypeOff:], uint32(typ))
	ne.PutUint32(b[klPIDOff:], uint32(int32(pid)))
	ne.PutUint64(b[klFSIDOff:], fsid)
	ne.PutUint64(b[klFileIDOff:], fileid)
	copy(b[klPathOff:], path)
	return b
}

// filedescRecord packs a record as the kernel does: cut after the path's
// NUL, rounded up to 8 bytes.
func filedescRecord(typ, flags int, fsid, fileid uint64, path string) []byte {
	size := (kfPathOff + len(path) + 1 + 7) &^ 7
	b := make([]byte, size)
	ne := binary.NativeEndian
	ne.PutUint32(b[kfStructSizeOff:], uint32(size))
	ne.PutUint32(b[kfTypeOff:], uint32(typ))
	ne.PutUint32(b[kfFlagsOff:], uint32(flags))
	ne.PutUint64(b[kfFileFSIDOff:], fsid)
	ne.PutUint64(b[kfFileIDOff:], fileid)
	copy(b[kfPathOff:], path)
	return b
}

const (
	rwRead     = 0x01
	rwWrite    = klockfRWWrite
	typeRemote = 0x03
)

func TestParseLockf(t *testing.T) {
	buf := slices.Concat(
		lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 10, "/var/run/cron.pid"),
		lockfRecord(klockfTypePID, rwRead, 42, 1, 11, ""),
		lockfRecord(typeRemote, rwWrite, 7, 1, 12, "/nfs/x"),
		[]byte{1, 2, 3},
	)
	want := []kernelLock{
		{key: fileKey{1, 10}, path: "/var/run/cron.pid", pid: -1, flock: true, write: true},
		{key: fileKey{1, 11}, path: "", pid: 42},
	}
	if got := parseLockf(buf); !reflect.DeepEqual(got, want) {
		t.Errorf("parseLockf = %+v, want %+v", got, want)
	}
	if got := parseLockf(lockfRecord(klockfTypePID, rwRead, 42, 1, 11, "/x")[:500]); got != nil {
		t.Errorf("a cut record should end the list: %+v", got)
	}
}

func TestParseFiledesc(t *testing.T) {
	buf := slices.Concat(
		filedescRecord(kfTypeVnode, kfFlagHasLock|0x3, 1, 10, "/var/run/cron.pid"),
		filedescRecord(kfTypeSocket, 0, 0, 0, ""),
		filedescRecord(kfTypeVnode, 0x1, 1, 20, "/etc/passwd"),
		// A named pipe is a file too: its record names its file the same way.
		filedescRecord(kfTypeFifo, 0x3, 1, 30, "/var/run/x.fifo"),
	)
	want := []openFile{
		{key: fileKey{1, 10}, path: "/var/run/cron.pid", hasLock: true},
		{key: fileKey{1, 20}, path: "/etc/passwd"},
		{key: fileKey{1, 30}, path: "/var/run/x.fifo"},
	}
	if got := parseFiledesc(buf); !reflect.DeepEqual(got, want) {
		t.Errorf("parseFiledesc = %+v, want %+v", got, want)
	}
}

// A system with five locks, seen by a user who can't read the tables of 400
// and 600:
//
//	cron.pid  flock, exclusive, 100's: unclear, as 400 or 600 may hold it
//	b.lock    flock, exclusive: 200 holds it and 201 tried, so it's unclear
//	c.dat     fcntl, 300 holds a write and a read range; the kernel has no path
//	d.dat     fcntl read lock of 400, whose table witr can't read; no path
//	e.lock    flock of a process witr can't read: unclear
//
// plus an NFS client's lock, which isn't shown.
func stubFreeBSDLocks(t *testing.T) (filedescReads *int) {
	t.Helper()
	origLock, origFD, origNames, origRoot, origMounts, origNull, origJailed := readLockTable, readFiledesc, listPIDNames, runningAsRoot, readMounts, readNullMounts, jailed
	t.Cleanup(func() {
		readLockTable, readFiledesc, listPIDNames, runningAsRoot, readMounts, readNullMounts, jailed = origLock, origFD, origNames, origRoot, origMounts, origNull, origJailed
		setLockNote("")
	})
	jailed = func() bool { return false }
	readMounts = func() map[uint64]string { return map[uint64]string{1: "/"} }
	readNullMounts = func() map[uint64]uint64 { return nil }
	readLockTable = func() ([]byte, error) {
		return slices.Concat(
			lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 10, "/var/run/cron.pid"),
			lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 20, "/tmp/b.lock"),
			lockfRecord(klockfTypePID, rwWrite, 300, 1, 30, ""),
			lockfRecord(klockfTypePID, rwRead, 300, 1, 30, ""),
			lockfRecord(klockfTypePID, rwRead, 400, 1, 40, ""),
			lockfRecord(klockfTypeFlock, rwRead, -1, 1, 50, "/tmp/e.lock"),
			lockfRecord(typeRemote, rwWrite, 9, 1, 60, "/nfs/x"),
		), nil
	}
	tables := map[int][]byte{
		100: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 10, "/var/run/cron.pid"),
		200: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 20, "/tmp/b.lock"),
		201: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 20, "/tmp/b.lock"),
		300: slices.Concat(
			filedescRecord(kfTypeVnode, 0, 1, 30, "/db/c.dat"),
			filedescRecord(kfTypeVnode, 0, 1, 30, "/db/c.dat"),
		),
		500: filedescRecord(kfTypeVnode, 0, 1, 99, "/etc/hosts"),
	}
	reads := 0
	readFiledesc = func(pid int) ([]byte, error) {
		reads++
		if b, ok := tables[pid]; ok {
			return b, nil
		}
		return nil, unix.EPERM
	}
	listPIDNames = func() map[int]string {
		return map[int]string{100: "cron", 200: "a", 201: "b", 300: "postgres", 400: "other", 500: "idle", 600: "e-holder"}
	}
	runningAsRoot = func() bool { return false }
	return &reads
}

func TestListLockedFilesFreeBSD(t *testing.T) {
	stubFreeBSDLocks(t)
	want := []*model.LockedFile{
		{PID: 300, Process: "postgres", Path: "/db/c.dat", Type: "POSIX", Mode: "WRITE"},
		{PID: 400, Process: "other", Path: "inode 40 on /", Type: "POSIX", Mode: "READ"},
	}
	got := ListLockedFiles()
	if !reflect.DeepEqual(got, want) {
		for _, l := range got {
			t.Logf("got %+v", *l)
		}
		t.Fatalf("ListLockedFiles: want %d rows as above", len(want))
	}
	if note, want := LockNote(), "3 flock locks not shown: witr couldn't tell who holds them (sudo may)."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
}

// With every table read (root), a flock lock's holder is named when no more
// descriptors are marked than there are locks. flock marks a descriptor
// before it waits, and a process can open a file twice: 700 holds a shared
// lock through one open and waits for an exclusive one through the other,
// so f.lock's two marked descriptors of 700 and one of 701 are too many for
// its two locks.
func TestFlockHoldersWithEveryTable(t *testing.T) {
	stubFreeBSDLocks(t)
	readLockTable = func() ([]byte, error) {
		return slices.Concat(
			lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 10, "/var/run/cron.pid"),
			lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 20, "/tmp/b.lock"),
			lockfRecord(klockfTypeFlock, rwRead, -1, 1, 50, "/tmp/e.lock"),
			lockfRecord(klockfTypeFlock, rwRead, -1, 1, 70, "/tmp/f.lock"),
			lockfRecord(klockfTypeFlock, rwRead, -1, 1, 70, "/tmp/f.lock"),
		), nil
	}
	tables := map[int][]byte{
		100: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 10, "/var/run/cron.pid"),
		200: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 20, "/tmp/b.lock"),
		201: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 20, "/tmp/b.lock"),
		600: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 50, "/tmp/e.lock"),
		700: slices.Concat(
			filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 70, "/tmp/f.lock"),
			filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 70, "/tmp/f.lock"),
		),
		701: filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 70, "/tmp/f.lock"),
	}
	readFiledesc = func(pid int) ([]byte, error) {
		if b, ok := tables[pid]; ok {
			return b, nil
		}
		return nil, unix.ESRCH // exited: holds nothing
	}
	listPIDNames = func() map[int]string {
		return map[int]string{100: "cron", 200: "a", 201: "b", 600: "e-holder", 700: "f2", 701: "f1", 800: "gone"}
	}
	runningAsRoot = func() bool { return true }
	want := []*model.LockedFile{
		{PID: 600, Process: "e-holder", Path: "/tmp/e.lock", Type: "FLOCK", Mode: "READ"},
		{PID: 100, Process: "cron", Path: "/var/run/cron.pid", Type: "FLOCK", Mode: "WRITE"},
	}
	got := ListLockedFiles()
	if !reflect.DeepEqual(got, want) {
		for _, l := range got {
			t.Logf("got %+v", *l)
		}
		t.Fatalf("ListLockedFiles: want %d rows as above", len(want))
	}
	if note, want := LockNote(), "2 flock locks not shown: witr couldn't tell who holds them."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
}

// A lock on a file opened through nullfs names the file system below, the
// descriptor the nullfs mount (device 77 shows device 1 here).
func TestFlockHolderThroughNullfs(t *testing.T) {
	stubFreeBSDLocks(t)
	readLockTable = func() ([]byte, error) {
		return lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 80, ""), nil
	}
	readFiledesc = func(pid int) ([]byte, error) {
		if pid == 900 {
			return filedescRecord(kfTypeVnode, kfFlagHasLock, 77, 80, "/jails/j/var/run/x.lock"), nil
		}
		return nil, unix.ESRCH
	}
	listPIDNames = func() map[int]string { return map[int]string{900: "jailed"} }
	readNullMounts = func() map[uint64]uint64 { return map[uint64]uint64{77: 1} }
	runningAsRoot = func() bool { return true }
	want := []*model.LockedFile{{PID: 900, Process: "jailed", Path: "/jails/j/var/run/x.lock", Type: "FLOCK", Mode: "WRITE"}}
	if got := ListLockedFiles(); !reflect.DeepEqual(got, want) {
		t.Errorf("ListLockedFiles = %+v, want %+v", got, want)
	}
	if got := getLockedFiles(900); !slices.Equal(got, []string{"/jails/j/var/run/x.lock"}) {
		t.Errorf("getLockedFiles(900) = %q", got)
	}
}

func TestListLockedFilesWithoutLockTable(t *testing.T) {
	stubFreeBSDLocks(t)
	readLockTable = func() ([]byte, error) { return nil, unix.ENOENT }
	if got := ListLockedFiles(); got != nil {
		t.Errorf("no kern.lockf: %v, want nil", got)
	}
	if note := LockNote(); note == "" {
		t.Error("no kern.lockf should leave a note")
	}
}

func TestGetLockedFilesFreeBSD(t *testing.T) {
	reads := stubFreeBSDLocks(t)
	for pid, want := range map[int]struct {
		paths   []string
		unclear int
	}{
		100: {nil, 1}, // cron.pid is unclear: 400 or 600 may hold it
		200: {nil, 1}, // b.lock is unclear
		300: {[]string{"/db/c.dat"}, 0},
		400: {[]string{"inode 40 on /"}, 0},
	} {
		if got, unclear := pidLocks(pid); !slices.Equal(got, want.paths) || unclear != want.unclear {
			t.Errorf("pidLocks(%d) = %q, %d unclear, want %q, %d", pid, got, unclear, want.paths, want.unclear)
		}
		if got := getLockedFiles(pid); !slices.Equal(got, want.paths) {
			t.Errorf("getLockedFiles(%d) = %q, want %q", pid, got, want.paths)
		}
	}
	*reads = 0
	if got := getLockedFiles(500); got != nil {
		t.Errorf("getLockedFiles(500) = %q, want none", got)
	}
	if *reads != 1 {
		t.Errorf("a process with no flock read %d tables, want only its own", *reads)
	}
}

func TestUnnamedFile(t *testing.T) {
	mounts := map[uint64]string{73: "/", 90: "/var"}
	for key, want := range map[fileKey]string{
		{73, 160535}: "inode 160535 on /",
		{90, 12}:     "inode 12 on /var",
		{5, 7}:       "inode 7 on device 5",
	} {
		if got := unnamedFile(key, mounts); got != want {
			t.Errorf("unnamedFile(%v) = %q, want %q", key, got, want)
		}
	}
}

func TestFreeBSDLockNote(t *testing.T) {
	for _, c := range []struct {
		root, inJail bool
		unclear      int
		want, pid    string
	}{
		{false, false, 0, "", ""},
		{true, false, 1, "1 flock lock not shown: witr couldn't tell who holds it.",
			"1 flock lock not shown: witr couldn't tell whether this process holds it."},
		{false, false, 3, "3 flock locks not shown: witr couldn't tell who holds them (sudo may).",
			"3 flock locks not shown: witr couldn't tell whether this process holds them (sudo may)."},
		{true, true, 2, "2 flock locks not shown: witr couldn't tell who holds them (root outside the jail may).",
			"2 flock locks not shown: witr couldn't tell whether this process holds them (root outside the jail may)."},
	} {
		if got := freebsdLockNote(c.root, c.inJail, c.unclear); got != c.want {
			t.Errorf("freebsdLockNote(%v, %v, %d) = %q, want %q", c.root, c.inJail, c.unclear, got, c.want)
		}
		if got := pidLockNote(c.root, c.inJail, c.unclear); got != c.pid {
			t.Errorf("pidLockNote(%v, %v, %d) = %q, want %q", c.root, c.inJail, c.unclear, got, c.pid)
		}
	}
}

// On a real FreeBSD: this process's own flock and fcntl locks come back from
// the kernel's tables, and a file it only has open doesn't. In a jail,
// kern.lockf leaves out locks on file systems the jail can't see
// (enforce_statfs): a poudriere builder's tmpfs work directory, say.
func TestLockedFilesOfSelf(t *testing.T) {
	if _, err := readLockTable(); errors.Is(err, unix.ENOENT) {
		t.Skip("no kern.lockf (FreeBSD before 13.2)")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	open := func(name string) *os.File {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	fl, fc, plain := open("flock.dat"), open("fcntl.dat"), open("plain.dat")
	if err := unix.Flock(int(fl.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	lk := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0}
	if err := unix.FcntlFlock(fc.Fd(), unix.F_SETLK, &lk); err != nil {
		t.Fatal(err)
	}
	inJail := jailed()
	if inJail {
		buf, err := readLockTable()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(parseLockf(buf), func(l kernelLock) bool { return l.pid == os.Getpid() }) {
			t.Skipf("kern.lockf leaves out the locks in %s: this jail can't see its file system", dir)
		}
	}
	// The kernel names a file from its name cache, which creating the file
	// doesn't fill, so a file may come back as its inode.
	mounts := localMounts()
	is := func(name string, f *os.File) bool {
		var st unix.Stat_t
		if err := unix.Fstat(int(f.Fd()), &st); err != nil {
			t.Fatal(err)
		}
		return name == f.Name() || name == unnamedFile(fileKey{uint64(st.Dev), st.Ino}, mounts)
	}
	lists := func(names []string, f *os.File) bool {
		return slices.ContainsFunc(names, func(n string) bool { return is(n, f) })
	}

	// A flock lock's holder is named only by root outside a jail, who can
	// read every process's table: a user can't rule out other users'
	// processes, nor root in a jail the host's.
	root := runningAsRoot()
	named := root && !inJail
	got := getLockedFiles(os.Getpid())
	for f, want := range map[*os.File]bool{fl: named, fc: true, plain: false} {
		if lists(got, f) != want {
			t.Errorf("getLockedFiles(self) = %q: listing %s is %v, want %v", got, f.Name(), !want, want)
		}
	}

	want := map[*os.File]string{fc: "POSIX WRITE"}
	if named {
		want[fl] = "FLOCK WRITE"
	}
	for _, l := range ListLockedFiles() {
		if l.PID != os.Getpid() {
			continue
		}
		for f, w := range want {
			if is(l.Path, f) && w == l.Type+" "+l.Mode {
				delete(want, f)
			}
		}
	}
	for f, w := range want {
		t.Errorf("ListLockedFiles has no %s row for %s", w, f.Name())
	}
	if hint := lockHint(root, inJail); !named && !strings.Contains(LockNote(), hint) {
		t.Errorf("the note should count the flock lock witr can't place, saying%s: %q", hint, LockNote())
	}
}

// A user who can't see other users' processes (see_other_uids=0) reads every
// table it's shown, but root's process holding the lock isn't among them;
// the user's own process that only tried is marked too. It isn't named.
func TestFlockHoldersHiddenFromUser(t *testing.T) {
	stubFreeBSDLocks(t)
	readLockTable = func() ([]byte, error) {
		return lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 90, "/tmp/s.lck"), nil
	}
	readFiledesc = func(pid int) ([]byte, error) {
		if pid == 1000 {
			return filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 90, "/tmp/s.lck"), nil
		}
		return nil, unix.ESRCH
	}
	listPIDNames = func() map[int]string { return map[int]string{1000: "tried"} }
	runningAsRoot = func() bool { return false }
	if got := ListLockedFiles(); len(got) != 0 {
		t.Errorf("ListLockedFiles = %+v, want none", got)
	}
	if note, want := LockNote(), "1 flock lock not shown: witr couldn't tell who holds it (sudo may)."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
	if got := getLockedFiles(1000); got != nil {
		t.Errorf("getLockedFiles(1000) = %q, want none", got)
	}
	// The process's own view says so too, rather than show no lock at all.
	ctx := GetFileContext(1000)
	if want := "1 flock lock not shown: witr couldn't tell whether this process holds it (sudo may)."; ctx == nil || ctx.LockNote != want {
		t.Errorf("GetFileContext(1000) = %+v, want LockNote %q", ctx, want)
	}
}

// Root in a jail sees no process outside it, so a host process holding a
// flock lock on a file the jail shares would be missing without a table to
// fail on, and a jailed process that only tried would be named.
func TestFlockHoldersHiddenFromJailedRoot(t *testing.T) {
	stubFreeBSDLocks(t)
	readLockTable = func() ([]byte, error) {
		return lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 90, "/tmp/s.lck"), nil
	}
	readFiledesc = func(pid int) ([]byte, error) {
		if pid == 1000 {
			return filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 90, "/tmp/s.lck"), nil
		}
		return nil, unix.ESRCH
	}
	listPIDNames = func() map[int]string { return map[int]string{1000: "waiter"} }
	runningAsRoot = func() bool { return true }
	jailed = func() bool { return true }
	if got := ListLockedFiles(); len(got) != 0 {
		t.Errorf("ListLockedFiles = %+v, want none", got)
	}
	if note, want := LockNote(), "1 flock lock not shown: witr couldn't tell who holds it (root outside the jail may)."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
	if got, unclear := pidLocks(1000); got != nil || unclear != 1 {
		t.Errorf("pidLocks(1000) = %q, %d unclear, want none, 1", got, unclear)
	}
}

// Above securelevel 0, root may not read init's table (EPERM); init holds no
// flock locks, so the others are still named. At securelevel 0 an EPERM is
// a table witr couldn't read. An exiting process (EBUSY) is asked again.
func TestFlockHoldersInitAboveSecurelevel(t *testing.T) {
	stubFreeBSDLocks(t)
	origLevel := securelevel
	t.Cleanup(func() { securelevel = origLevel })
	readLockTable = func() ([]byte, error) {
		return lockfRecord(klockfTypeFlock, rwWrite, -1, 1, 90, "/tmp/s.lck"), nil
	}
	busy := 0
	readFiledesc = func(pid int) ([]byte, error) {
		switch pid {
		case 1:
			return nil, unix.EPERM
		case 50:
			if busy++; busy < 2 {
				return nil, unix.EBUSY
			}
			return nil, unix.ESRCH
		case 1000:
			return filedescRecord(kfTypeVnode, kfFlagHasLock, 1, 90, "/tmp/s.lck"), nil
		}
		return nil, unix.ESRCH
	}
	listPIDNames = func() map[int]string { return map[int]string{1: "init", 50: "exiting", 1000: "holder"} }
	runningAsRoot = func() bool { return true }
	for _, c := range []struct {
		level int
		want  []*model.LockedFile
		note  string
	}{
		{1, []*model.LockedFile{{PID: 1000, Process: "holder", Path: "/tmp/s.lck", Type: "FLOCK", Mode: "WRITE"}}, ""},
		{0, nil, "1 flock lock not shown: witr couldn't tell who holds it."},
	} {
		securelevel = func() int { return c.level }
		busy = 0
		if got := ListLockedFiles(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("securelevel %d: ListLockedFiles = %+v, want %+v", c.level, got, c.want)
		}
		if note := LockNote(); note != c.note {
			t.Errorf("securelevel %d: note %q, want %q", c.level, note, c.note)
		}
	}
}
