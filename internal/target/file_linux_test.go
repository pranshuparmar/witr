package target

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// A file open under one name is found by another: the descriptor links to
// the name it was opened by, so only the file itself can match.
func TestResolveFileByHardLink(t *testing.T) {
	dir := t.TempDir()
	opened, asked := filepath.Join(dir, "opened"), filepath.Join(dir, "asked")
	f, err := os.Create(opened)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := os.Link(opened, asked); err != nil {
		t.Skipf("hard links unsupported here: %v", err)
	}
	pids, err := ResolveFile(asked)
	if err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Errorf("ResolveFile(%s) = %v, %v; want this process (%d), which holds it open as %s", asked, pids, err, os.Getpid(), opened)
	}
}

// A process running the file as its program holds it (the "Text file busy"
// case) without a descriptor: found by the executable's name, or by its
// inode under another name.
func TestResolveFileRunningProgram(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if pids, err := ResolveFile(exe); err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Errorf("ResolveFile(%s) = %v, %v; want this process (%d), which runs it", exe, pids, err, os.Getpid())
	}
	link := filepath.Join(t.TempDir(), "linked")
	if err := os.Link(exe, link); err != nil {
		t.Skipf("can't hard-link the test binary here: %v", err)
	}
	if pids, err := ResolveFile(link); err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Errorf("ResolveFile(%s) = %v, %v; want this process (%d), which runs it as %s", link, pids, err, os.Getpid(), exe)
	}
}

// A descriptor on want's filesystem with want's inode, or no inode before
// Linux 5.14, is stat'ed to confirm it; one elsewhere is never stat'ed.
func TestSameOpenFile(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fdPath := fmt.Sprintf("/proc/self/fd/%d", f.Fd())
	wantA, okA := wantedFile(a)
	wantB, okB := wantedFile(b)
	if !okA || !okB {
		t.Skip("fdinfo or mountinfo unreadable here")
	}
	ino := func(w wanted) string { return fmt.Sprintf("mnt_id:\t7\nino:\t%d\n", w.st.Ino) }
	here := map[int]uint64{7: wantA.mountDev}
	// The stat decides even where fdinfo's inode agrees: btrfs subvolumes
	// share a filesystem and inode numbers, so a stat device that differs is
	// another file.
	otherSubvol := wanted{st: &syscall.Stat_t{Dev: wantA.st.Dev + 1, Ino: wantA.st.Ino}, mountDev: wantA.mountDev}
	for _, tc := range []struct {
		name        string
		info        string
		mounts      map[int]uint64
		want        wanted
		same, known bool
	}{
		{"its inode", ino(wantA), here, wantA, true, true},
		{"no inode (before 5.14)", "mnt_id:\t7\n", here, wantA, true, true},
		{"another file's inode", ino(wantB), here, wantA, false, true},
		{"no inode, another file", "mnt_id:\t7\n", here, wantB, false, true},
		{"another filesystem (a container's own file)", ino(wantA), map[int]uint64{7: wantA.mountDev + 1}, wantA, false, true},
		{"another subvolume, same inode number", ino(wantA), here, otherSubvol, false, true},
		{"unknown mount", ino(wantA), map[int]uint64{}, wantA, false, false},
		{"no fdinfo", "", here, wantA, false, false},
	} {
		same, known := sameOpenFile(fdPath, []byte(tc.info), tc.mounts, tc.want)
		if same != tc.same || known != tc.known {
			t.Errorf("%s: sameOpenFile = %v, %v; want %v, %v", tc.name, same, known, tc.same, tc.known)
		}
	}
}

// A chrooted process's mountinfo lists only the mounts under its root. Read
// first, it must not stand for the rest of its mount namespace.
func TestProcessMountsChroot(t *testing.T) {
	if os.Getenv("WITR_TEST_CHROOTED") == "1" {
		_, _ = os.Stdin.Read(make([]byte, 1))
		os.Exit(0)
	}
	if os.Geteuid() != 0 {
		t.Skip("chroot needs root")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "t"), bin, 0o700); err != nil {
		t.Fatal(err)
	}
	stdin, release, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	defer release.Close()
	child := &exec.Cmd{
		Path:        "/t",
		Args:        []string{"/t", "-test.run=^TestProcessMountsChroot$"},
		Env:         []string{"WITR_TEST_CHROOTED=1"},
		Stdin:       stdin,
		SysProcAttr: &syscall.SysProcAttr{Chroot: dir},
	}
	if err := child.Start(); err != nil {
		t.Skipf("can't start a chrooted process (a static test binary is needed): %v", err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()

	byView := map[string]map[int]uint64{}
	chrooted := processMounts(child.Process.Pid, byView)
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	all := parseMountinfo(data)
	if len(chrooted) >= len(all) {
		t.Skipf("the chroot sees all %d mounts here", len(all))
	}
	if got := processMounts(os.Getpid(), byView); len(got) != len(all) {
		t.Errorf("processMounts(self) after a chrooted process = %d mounts, want %d", len(got), len(all))
	}
}

func TestParseFdinfo(t *testing.T) {
	for _, tc := range []struct {
		in             string
		mnt            int
		ino            uint64
		hasIno, wantOK bool
	}{
		{"pos:\t0\nflags:\t02\nmnt_id:\t21\nino:\t63107\n", 21, 63107, true, true},
		{"pos:\t0\nflags:\t02\nmnt_id:\t21\n", 21, 0, false, true},
		{"pos:\t0\nflags:\t02\n", 0, 0, false, false},
		{"mnt_id:\tx\nino:\t5\n", 0, 5, true, false},
	} {
		mnt, ino, hasIno, ok := parseFdinfo([]byte(tc.in))
		if mnt != tc.mnt || ino != tc.ino || hasIno != tc.hasIno || ok != tc.wantOK {
			t.Errorf("parseFdinfo(%q) = %d, %d, %v, %v; want %d, %d, %v, %v", tc.in, mnt, ino, hasIno, ok, tc.mnt, tc.ino, tc.hasIno, tc.wantOK)
		}
	}
}

func TestParseMountinfo(t *testing.T) {
	in := "36 35 98:0 /mnt1 /mnt2 rw,noatime master:1 - ext3 /dev/root rw,errors=continue\n" +
		"1234 36 259:3 /srv/pgdata /var/lib/postgresql/data rw - xfs /dev/nvme0n1p3 rw\n" +
		"bad line\n" +
		"40 36 x:1 / /x rw - tmpfs tmpfs rw\n"
	got := parseMountinfo([]byte(in))
	want := map[int]uint64{36: unix.Mkdev(98, 0), 1234: unix.Mkdev(259, 3)}
	if len(got) != len(want) || got[36] != want[36] || got[1234] != want[1234] {
		t.Errorf("parseMountinfo = %v, want %v", got, want)
	}
}
