//go:build darwin

package proc

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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
	if _, err := os.Stdout.WriteString("ready\n"); err != nil {
		os.Exit(1)
	}
	_, _ = io.Copy(io.Discard, os.Stdin) // hold the locks until the test closes stdin
	os.Exit(0)
}

func TestListLockedFilesFindsHeldLocks(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelperProcess$")
	cmd.Env = append(os.Environ(), "WITR_LOCK_HELPER="+dir)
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

	got := map[string]string{} // file -> "TYPE MODE"
	for _, l := range ListLockedFiles() {
		if l.PID == cmd.Process.Pid && filepath.Dir(l.Path) == dir {
			got[filepath.Base(l.Path)] = l.Type + " " + l.Mode
		}
	}
	want := map[string]string{
		"flock.dat":       "FLOCK WRITE",
		"fcntl-write.dat": "POSIX WRITE",
		"fcntl-read.dat":  "POSIX READ",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: got %q, want %q", name, got[name], w)
		}
	}
	if g, ok := got["unlocked.dat"]; ok {
		t.Errorf("unlocked.dat is open but not locked, yet listed as %q", g)
	}

	// The per-process Locks line reads the same source.
	held := map[string]bool{}
	for _, p := range getLockedFiles(cmd.Process.Pid) {
		held[filepath.Base(p)] = true
	}
	for _, name := range []string{"flock.dat", "fcntl-write.dat", "fcntl-read.dat"} {
		if !held[name] {
			t.Errorf("getLockedFiles misses %s: %v", name, held)
		}
	}
	if held["unlocked.dat"] {
		t.Error("getLockedFiles lists unlocked.dat")
	}
	if n, _ := getOpenFileCount(cmd.Process.Pid); n < 4 {
		t.Errorf("getOpenFileCount = %d, want at least the helper's 4 files", n)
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
	probeFile = func(string, fileKey) ([]heldLock, bool) {
		calls++
		if calls == 1 {
			time.Sleep(slowProbe + 50*time.Millisecond)
		}
		return nil, true
	}
	g := &lockProbeGuard{mounts: []probeMount{{dir: "/", ok: true}}}
	if _, ok := g.probe("/private/tmp/a.lock", fileKey{}); !ok {
		t.Fatal("first probe should run")
	}
	if _, ok := g.probe("/private/tmp/b.lock", fileKey{}); ok || calls != 1 {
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

func TestFlockModeOf(t *testing.T) {
	cases := []struct {
		held []heldLock
		want string
	}{
		{nil, ""},
		{[]heldLock{{pid: 42, write: true}}, ""},
		{[]heldLock{{pid: -1}}, "READ"},
		{[]heldLock{{pid: -1}, {pid: -1, write: true}}, "WRITE"},
	}
	for _, c := range cases {
		if got := flockModeOf(c.held); got != c.want {
			t.Errorf("flockModeOf(%v) = %q, want %q", c.held, got, c.want)
		}
	}
}

func TestDarwinLockNote(t *testing.T) {
	if got := darwinLockNote(true, 0); got != "" {
		t.Errorf("root with everything checked: %q, want empty", got)
	}
	if got := darwinLockNote(false, 0); !strings.Contains(got, "sudo") {
		t.Errorf("non-root note should mention sudo: %q", got)
	}
	if got := darwinLockNote(true, 3); !strings.HasPrefix(got, "3 files not checked") {
		t.Errorf("unchecked count note: %q", got)
	}
	if got := darwinLockNote(true, 1); !strings.HasPrefix(got, "1 file not checked") {
		t.Errorf("one unchecked file note: %q", got)
	}
}
