package target

import (
	"fmt"
	"os"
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
	for _, tc := range []struct {
		name   string
		info   string
		mounts map[int]uint64
		want   wanted
		same   bool
	}{
		{"its inode", ino(wantA), here, wantA, true},
		{"no inode (before 5.14)", "mnt_id:\t7\n", here, wantA, true},
		{"another file's inode", ino(wantB), here, wantA, false},
		{"no inode, another file", "mnt_id:\t7\n", here, wantB, false},
		{"another filesystem", ino(wantA), map[int]uint64{7: wantA.mountDev + 1}, wantA, false},
		{"unknown mount", ino(wantA), map[int]uint64{}, wantA, false},
		{"no fdinfo", "", here, wantA, false},
	} {
		if got := sameOpenFile(fdPath, []byte(tc.info), tc.mounts, tc.want); got != tc.same {
			t.Errorf("%s: sameOpenFile = %v, want %v", tc.name, got, tc.same)
		}
	}
}

// A descriptor named like the file is another file when the kernel puts it on
// another filesystem, or gives it another inode; without fdinfo, the name
// stands.
func TestOtherFile(t *testing.T) {
	want := wanted{st: &syscall.Stat_t{Dev: 41, Ino: 100}, mountDev: 38}
	for _, tc := range []struct {
		name   string
		info   string
		mounts map[int]uint64
		other  bool
	}{
		{"same file", "mnt_id:\t1\nino:\t100\n", map[int]uint64{1: 38}, false},
		{"another filesystem (a container's own file)", "mnt_id:\t1\nino:\t100\n", map[int]uint64{1: 39}, true},
		{"same filesystem, another inode", "mnt_id:\t1\nino:\t200\n", map[int]uint64{1: 38}, true},
		{"no inode (before 5.14)", "mnt_id:\t1\n", map[int]uint64{1: 38}, false},
		{"unknown mount", "mnt_id:\t9\nino:\t100\n", map[int]uint64{1: 39}, false},
		{"no fdinfo", "", map[int]uint64{1: 39}, false},
	} {
		if got := otherFile([]byte(tc.info), tc.mounts, want); got != tc.other {
			t.Errorf("%s: otherFile = %v, want %v", tc.name, got, tc.other)
		}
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
