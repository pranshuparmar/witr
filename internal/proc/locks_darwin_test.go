//go:build darwin

package proc

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestLockHelperProcess isn't a test: TestListLockedFilesFindsHeldLocks runs
// the test binary again with WITR_LOCK_HELPER set, to hold locks from another
// process (F_GETLK doesn't report a process's own locks to it).
func TestLockHelperProcess(t *testing.T) {
	dir := os.Getenv("WITR_LOCK_HELPER")
	if dir == "" {
		t.Skip("helper process only")
	}
	if os.Getenv("WITR_LOCK_HELPER_CHILD") != "" {
		holdLocks() // holds the open file it was passed
	}
	if os.Getenv("WITR_LOCK_HELPER_SECOND") != "" {
		secondLockHelper(t, dir)
		return
	}
	open := func(name string) *os.File {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(strings.Repeat("x", 4096)); err != nil {
			t.Fatal(err)
		}
		return f
	}
	flk := open("flock.dat")
	if err := syscall.Flock(int(flk.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	wr := open("fcntl-write.dat")
	if err := syscall.FcntlFlock(wr.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_WRLCK}); err != nil {
		t.Fatal(err)
	}
	rd, err := os.Open(open("fcntl-read.dat").Name())
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.FcntlFlock(rd.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_RDLCK, Start: 100, Len: 50}); err != nil {
		t.Fatal(err)
	}
	unlocked := open("unlocked.dat")
	defer unlocked.Close()

	// Locks taken without writing first: fcntl locks mark nothing, only
	// writing does, so these are found only by asking about every file.
	create := func(name string, flag int) *os.File {
		f, err := os.OpenFile(filepath.Join(dir, name), flag|os.O_CREATE, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	ro := create("fcntl-ro.dat", os.O_RDONLY)
	if err := syscall.FcntlFlock(ro.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_RDLCK}); err != nil {
		t.Fatal(err)
	}
	nw := create("fcntl-nowrite.dat", os.O_RDWR)
	if err := syscall.FcntlFlock(nw.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_WRLCK, Len: 10}); err != nil {
		t.Fatal(err)
	}
	// A flock lock let go: its open file keeps the kernel's flock mark.
	released := create("flock-released.dat", os.O_RDONLY)
	if err := syscall.Flock(int(released.Fd()), syscall.LOCK_SH); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(released.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}

	// The kernel keeps other processes' locks in the order they were taken,
	// and F_GETLK reports the first: secondLockHelper's locks come after
	// these. A released flock beside an fcntl lock from the first byte is no
	// flock.
	fcntlLock := func(name string, typ int16, start, length int64) {
		f := create(name, os.O_RDWR)
		if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: typ, Start: start, Len: length}); err != nil {
			t.Fatal(err)
		}
	}
	fcntlLock("order.dat", syscall.F_RDLCK, 50, 11)       // the second helper locks bytes 0-9
	fcntlLock("flock-after.dat", syscall.F_RDLCK, 5, 0)   // the second helper takes a flock lock
	fcntlLock("flock-covered.dat", syscall.F_RDLCK, 0, 0) // the second helper takes a flock lock
	fcntlLock("fcntl-and-released.dat", syscall.F_RDLCK, 0, 10)
	rel := create("fcntl-and-released.dat", os.O_RDONLY)
	if err := syscall.Flock(int(rel.Fd()), syscall.LOCK_SH); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(rel.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	// A flock lock let go of on a file the second helper then locks: both
	// open files keep the mark.
	shared := create("flock-shared.dat", os.O_RDWR)
	if err := syscall.Flock(int(shared.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(shared.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	// Two readers of the same byte, as SQLite's are: F_GETLK reports only
	// the first.
	fcntlLock("readers.dat", syscall.F_RDLCK, 100, 1)
	// A flock lock passed on to a child, which shares the open file: one
	// lock, held by both. The child ends with this helper's stdin.
	inherited := create("inherited.dat", os.O_RDWR)
	if err := syscall.Flock(int(inherited.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestLockHelperProcess$")
	child.Env = append(os.Environ(), "WITR_LOCK_HELPER_CHILD=1")
	child.Stdin = os.Stdin
	child.ExtraFiles = []*os.File{inherited}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "child.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	holdLocks()
}

// secondLockHelper takes its locks after the first helper's.
func secondLockHelper(t *testing.T, dir string) {
	open := func(name string) *os.File {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if err := syscall.FcntlFlock(open("order.dat").Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_RDLCK, Len: 10}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"flock-after.dat", "flock-covered.dat"} {
		if err := syscall.Flock(int(open(name).Fd()), syscall.LOCK_SH); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Flock(int(open("flock-shared.dat").Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if err := syscall.FcntlFlock(open("readers.dat").Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_RDLCK, Start: 100, Len: 1}); err != nil {
		t.Fatal(err)
	}
	holdLocks()
}

// holdLocks tells the test the locks are taken and keeps them until it
// closes stdin.
func holdLocks() {
	if _, err := os.Stdout.WriteString("ready\n"); err != nil {
		os.Exit(1)
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

// startLockHelper runs TestLockHelperProcess and waits until its locks are
// held.
func startLockHelper(t *testing.T, dir string, env ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelperProcess$")
	cmd.Env = append(append(os.Environ(), "WITR_LOCK_HELPER="+dir), env...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	})
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || line != "ready\n" {
		t.Fatalf("helper didn't start: %q %v", line, err)
	}
	return cmd
}

func TestListLockedFilesFindsHeldLocks(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := startLockHelper(t, dir)
	second := startLockHelper(t, dir, "WITR_LOCK_HELPER_SECOND=1")
	data, err := os.ReadFile(filepath.Join(dir, "child.pid"))
	if err != nil {
		t.Fatal(err)
	}
	child, err := strconv.Atoi(string(data))
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]string{} // "pid file" -> "TYPE MODE" (several rows: joined)
	for _, l := range ListLockedFiles() {
		if (l.PID == cmd.Process.Pid || l.PID == second.Process.Pid || l.PID == child) && filepath.Dir(l.Path) == dir {
			who := "first "
			switch l.PID {
			case second.Process.Pid:
				who = "second "
			case child:
				who = "child "
			}
			key := who + filepath.Base(l.Path)
			if got[key] != "" {
				got[key] += ", "
			}
			got[key] += l.Type + " " + l.Mode
		}
	}
	want := map[string]string{
		"first flock.dat":         "FLOCK WRITE",
		"first fcntl-write.dat":   "POSIX WRITE",
		"first fcntl-read.dat":    "POSIX READ",
		"first fcntl-ro.dat":      "POSIX READ",
		"first fcntl-nowrite.dat": "POSIX WRITE",
		// Locks taken after another process's that starts further in.
		"first order.dat":        "POSIX READ",
		"second order.dat":       "POSIX READ",
		"first flock-after.dat":  "POSIX READ",
		"second flock-after.dat": "FLOCK READ",
		// Every byte is under the first helper's lock, which F_GETLKPID
		// looks past when asking about the second's.
		"first flock-covered.dat":       "POSIX READ",
		"second flock-covered.dat":      "FLOCK READ",
		"first fcntl-and-released.dat":  "POSIX READ",
		"first unlocked.dat":            "",
		"first flock-released.dat":      "",
		"second fcntl-and-released.dat": "",
		// Both open files are marked: witr can't tell which holds the lock.
		"first flock-shared.dat":  "FLOCK ",
		"second flock-shared.dat": "FLOCK ",
		"first readers.dat":       "POSIX READ",
		"second readers.dat":      "POSIX READ",
		// One open file, shared with the child: one lock, both hold it.
		"first inherited.dat": "FLOCK WRITE",
		"child inherited.dat": "FLOCK WRITE",
	}
	for key, w := range want {
		if got[key] != w {
			t.Errorf("%s: got %q, want %q", key, got[key], w)
		}
	}
	if note := LockNote(); !strings.Contains(note, "flock locks may be released: other processes locked their files too.") {
		t.Errorf("LockNote() = %q, want the flock locks other processes also took", note)
	}

	// The per-process Locks line reads the same source.
	held := map[string]bool{}
	for _, p := range getLockedFiles(cmd.Process.Pid) {
		held[filepath.Base(p)] = true
	}
	for _, name := range []string{"flock.dat", "fcntl-write.dat", "fcntl-read.dat", "fcntl-ro.dat", "fcntl-nowrite.dat", "order.dat", "fcntl-and-released.dat", "readers.dat", "inherited.dat"} {
		if !held[name] {
			t.Errorf("getLockedFiles misses %s: %v", name, held)
		}
	}
	for _, name := range []string{"unlocked.dat", "flock-released.dat", "flock-shared.dat"} {
		if held[name] {
			t.Errorf("getLockedFiles lists %s", name)
		}
	}
	held = map[string]bool{}
	for _, p := range getLockedFiles(second.Process.Pid) {
		held[filepath.Base(p)] = true
	}
	for _, name := range []string{"order.dat", "flock-after.dat", "flock-covered.dat", "readers.dat"} {
		if !held[name] {
			t.Errorf("getLockedFiles(second helper) misses %s: %v", name, held)
		}
	}
	if held["flock-shared.dat"] {
		t.Error("getLockedFiles(second helper) lists flock-shared.dat, which either helper may hold")
	}
	if got := getLockedFiles(child); !slices.ContainsFunc(got, func(p string) bool { return filepath.Base(p) == "inherited.dat" }) {
		t.Errorf("getLockedFiles(child) = %q, want the file it was passed", got)
	}
	if n, _ := getOpenFileCount(cmd.Process.Pid); n < 7 {
		t.Errorf("getOpenFileCount = %d, want at least the helper's 7 files", n)
	}
}

// Opening a file macOS guards can show the user a privacy prompt (the root
// check on 2026-12-03 showed one for ~/Library/Photos), so in a home folder
// only apps' own working files are opened.
func TestMayPrompt(t *testing.T) {
	for path, want := range map[string]bool{
		"/Users/ann/Documents/a.db":                     true,
		"/Users/ann/Desktop":                            true,
		"/Users/ann/Library/Containers/com.x/Data/a.db": true,
		"/Users/ann/Library/Group Containers/g/a.db":    true,
		"/Users/ann/Library/Photos/Libraries/Syndication.photoslibrary/database/Photos.sqlite": true,
		"/Users/ann/Library/Weather/weather-data.db":                                           true,
		"/Users/ann/Library/Keychains/x/keychain-2.db":                                         true,
		"/Users/ann/Library/Application Support/AddressBook/a.db":                              true,
		"/Users/ann/Library/Application Support/com.apple.controlcenter/a.db":                  true,
		"/Users/ann/Library/Caches/CloudKit/a.db":                                              true,
		"/Users/ann/Library/Caches/a.lock":                                                     true,
		"/Users/ann/a.lock":                                                                    true,
		"/Users/ann":                                                                           true,
		"/System/Volumes/Data/Users/ann/Downloads/a":                                           true,
		"/private/var/root/Documents/a":                                                        true,
		"/Library/Application Support/com.apple.TCC/TCC.db":                                    true,
		"/private/tmp/x/Old.photoslibrary/database/Photos.sqlite":                              true,
		"/Users/ann/Library/Application Support/Code/a.lock":                                   false,
		"/Users/ann/Library/Caches/com.microsoft.VSCode/a.db":                                  false,
		"/Users/ann/Library/Logs/Claude/main.log":                                              false,
		"/Users/ann/.config/x.lock":                                                            false,
		"/Users/ann/.docker/run/a.lock":                                                        false,
		"/private/var/root/.cache/a":                                                           false,
		"/private/var/folders/xy/abc/T/a.lock":                                                 false,
		"/opt/homebrew/var/postgresql@17/postmaster.pid":                                       false,
		"/private/tmp/a.lock":                                                                  false,
	} {
		if got := mayPrompt(path); got != want {
			t.Errorf("mayPrompt(%q) = %v, want %v", path, got, want)
		}
	}
}

// One slow open means macOS is holding it for a prompt witr didn't foresee:
// no more files are opened after it.
func TestLockProbeGuardStopsAfterSlowOpen(t *testing.T) {
	orig := probeFile
	defer func() { probeFile = orig }()
	calls := 0
	probeFile = func(string, fileKey, []int) (fileLocks, bool) {
		calls++
		if calls == 1 {
			time.Sleep(slowProbe + 50*time.Millisecond)
		}
		return fileLocks{unlocked: true}, true
	}
	g := &lockProbeGuard{mounts: []probeMount{{dir: "/", ok: true}}}
	if _, ok := g.probe("/private/tmp/a.lock", fileKey{}, []int{1}); !ok {
		t.Fatal("first probe should run")
	}
	if _, ok := g.probe("/private/tmp/b.lock", fileKey{}, []int{1}); ok || calls != 1 {
		t.Errorf("probe after a slow open: ran %v, calls %d; want skipped", ok, calls)
	}
}

func TestLockProbeGuardAllows(t *testing.T) {
	g := lockProbeGuard{mounts: []probeMount{
		{dir: "/Volumes/Backup", ok: false},
		{dir: "/System/Volumes/Data", ok: true},
		{dir: "/Users/ann/nfs", ok: false},
		{dir: "/", ok: true},
	}}
	// Longest mount point first, as readProbeMounts sorts them.
	g.mounts[1], g.mounts[2] = g.mounts[2], g.mounts[1]
	for path, want := range map[string]bool{
		"/private/tmp/a.lock":                          true,
		"/System/Volumes/Data/opt/a.lock":              true,
		"/Volumes/Backup/a.lock":                       false,
		"/Users/ann/nfs/a.lock":                        false,
		"/Users/ann/Documents/a.lock":                  false,
		"relative/a.lock":                              false,
		"/private/tmp/../etc/a.lock":                   false,
		"/Users/ann/Library/Caches/org.example/a.lock": true,
		"/Users/ann/Library/Caches/a.lock":             false,
	} {
		if got := g.allows(path); got != want {
			t.Errorf("allows(%q) = %v, want %v", path, got, want)
		}
	}
	g.fullDiskAccess = true
	if !g.allows("/Users/ann/Documents/a.lock") {
		t.Error("with Full Disk Access, a protected folder should be checked")
	}
	if g.allows("/Volumes/Backup/a.lock") {
		t.Error("Full Disk Access shouldn't open files on other volumes")
	}
	if g.allows("/Users/ann/Library/Photos/Libraries/Syndication.photoslibrary/database/Photos.sqlite") {
		t.Error("Full Disk Access shouldn't open files in a photo library")
	}
}

// A flock lock covers the whole file: one range F_GETLK found unlocked rules
// it out (an fcntl lock from the first byte used to keep a released flock's
// row), and only locks over every byte asked about can hide one.
func TestFlockOf(t *testing.T) {
	cases := []struct {
		locks fileLocks
		mode  string
		maybe bool
	}{
		{fileLocks{unlocked: true}, "", false},
		{fileLocks{held: []heldLock{{pid: 42, write: true}}, unlocked: true}, "", false},
		{fileLocks{held: []heldLock{{pid: 42, write: true}}}, "", true},
		{fileLocks{held: []heldLock{{pid: -1}}}, "READ", true},
		{fileLocks{held: []heldLock{{pid: 42}, {pid: -1}}, unlocked: true}, "READ", true},
		{fileLocks{held: []heldLock{{pid: -1}, {pid: -1, write: true}}}, "WRITE", true},
	}
	for _, c := range cases {
		if mode, maybe := flockOf(c.locks); mode != c.mode || maybe != c.maybe {
			t.Errorf("flockOf(%+v) = %q, %v; want %q, %v", c.locks, mode, maybe, c.mode, c.maybe)
		}
	}
}

func TestDarwinLockNote(t *testing.T) {
	if got := darwinLockNote(true, 0, 0, 0); got != "" {
		t.Errorf("root with everything checked: %q, want empty", got)
	}
	if got := darwinLockNote(false, 0, 0, 0); !strings.Contains(got, "sudo") {
		t.Errorf("non-root note should mention sudo: %q", got)
	}
	if got := darwinLockNote(true, 3, 0, 0); !strings.HasPrefix(got, "3 files not checked") {
		t.Errorf("unchecked count note: %q", got)
	}
	if got := darwinLockNote(true, 1, 0, 0); !strings.HasPrefix(got, "1 file not checked") {
		t.Errorf("one unchecked file note: %q", got)
	}
	if got := darwinLockNote(true, 2, 1, 0); !strings.HasSuffix(got, "1 flock lock on an unchecked file may be released.") {
		t.Errorf("unsure flock note: %q", got)
	}
	if got := darwinLockNote(true, 0, 0, 2); got != "2 flock locks may be released: other processes locked their files too." {
		t.Errorf("shared flock note: %q", got)
	}
}
