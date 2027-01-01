package target

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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
	here := map[int]mount{7: {dev: wantA.mountDev}}
	// The stat decides even where fdinfo's inode agrees: btrfs subvolumes
	// share a filesystem and inode numbers, so a stat device that differs is
	// another file.
	otherSubvol := wanted{st: &syscall.Stat_t{Dev: wantA.st.Dev + 1, Ino: wantA.st.Ino}, mountDev: wantA.mountDev}
	for _, tc := range []struct {
		name        string
		info        string
		mounts      map[int]mount
		want        wanted
		same, known bool
	}{
		{"its inode", ino(wantA), here, wantA, true, true},
		{"no inode (before 5.14)", "mnt_id:\t7\n", here, wantA, true, true},
		{"another file's inode", ino(wantB), here, wantA, false, true},
		{"no inode, another file", "mnt_id:\t7\n", here, wantB, false, true},
		{"another filesystem (a container's own file)", ino(wantA), map[int]mount{7: {dev: wantA.mountDev + 1}}, wantA, false, true},
		{"another subvolume, same inode number", ino(wantA), here, otherSubvol, false, true},
		{"unknown mount", ino(wantA), map[int]mount{}, wantA, false, false},
		{"no fdinfo", "", here, wantA, false, false},
	} {
		same, known := sameOpenFile(fdPath, a, []byte(tc.info), tc.mounts, tc.want)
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

	var views mountViews
	chrooted := views.of(child.Process.Pid)
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		t.Fatal(err)
	}
	all := parseMountinfo(data)
	if len(chrooted) >= len(all) {
		t.Skipf("the chroot sees all %d mounts here", len(all))
	}
	if got := views.of(os.Getpid()); len(got) != len(all) {
		t.Errorf("the mounts of this process after a chrooted process = %d mounts, want %d", len(got), len(all))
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
		"50 1 259:2 / / rw shared:1 - ext4 /dev/root rw\n" +
		"51 50 0:45 / /home/ann/my\\040disk rw shared:9 - fuse.sshfs h:/x rw,user_id=1001\n" +
		"52 50 0:46 / /home/ann/my\\040disk rw shared:9 - fuse.sshfs h:/y rw,user_id=1001\n" +
		"bad line\n" +
		"40 36 x:1 / /x rw - tmpfs tmpfs rw\n"
	got := parseMountinfo([]byte(in))
	want := map[int]mount{
		36: {unix.Mkdev(98, 0), "/mnt1", "/mnt2"}, 1234: {unix.Mkdev(259, 3), "/srv/pgdata", "/var/lib/postgresql/data"},
		50: {unix.Mkdev(259, 2), "", ""}, 51: {unix.Mkdev(0, 45), "", "/home/ann/my disk"}, 52: {unix.Mkdev(0, 46), "", "/home/ann/my disk"},
	}
	if !maps.Equal(got, want) {
		t.Errorf("parseMountinfo = %v, want %v", got, want)
	}

	// Which mount holds a file, and where on its filesystem the file is.
	for path, want := range map[string]struct {
		dev    uint64
		inside string
	}{
		"/mnt2/a/b":              {unix.Mkdev(98, 0), "/mnt1/a/b"},
		"/mnt2":                  {unix.Mkdev(98, 0), "/mnt1/"},
		"/mnt20/a":               {unix.Mkdev(259, 2), "/mnt20/a"},
		"/":                      {unix.Mkdev(259, 2), "/"},
		"/home/ann/my disk/file": {unix.Mkdev(0, 46), "/file"}, // of two on one folder, the one on top
	} {
		if m, ok := mountOf([]byte(in), path); !ok || m.dev != want.dev || m.inside(path) != want.inside {
			t.Errorf("mountOf(%s) = %v, %v, inside %q; want device %d, %q", path, m, ok, m.inside(path), want.dev, want.inside)
		}
	}
}

// A file on another user's FUSE disk is found by its name alone: a look at it
// could hold witr for good. The path asked for doesn't exist here, so a look
// at it finds nothing.
func TestResolveFileOthersDisk(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "held"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		t.Skip(err)
	}
	orig := onOthersMount
	t.Cleanup(func() { onOthersMount = orig })
	leadsTo := func(path string) { onOthersMount = func(string) (string, bool, error) { return path, true, nil } }

	for _, path := range []string{f.Name(), exe} {
		leadsTo(path)
		if pids, err := ResolveFile("/no/such/link"); err != nil || !slices.Contains(pids, os.Getpid()) {
			t.Errorf("a link to %s: %v, %v; want this process (%d)", path, pids, err, os.Getpid())
		}
	}
	leadsTo(filepath.Join(dir, "other"))
	pids, err := ResolveFile("/no/such/link")
	if len(pids) != 0 || err == nil || strings.Contains(err.Error(), "does not exist") {
		t.Errorf("a file nobody has open: %v, %v; want an error that doesn't say it's missing, which witr can't know", pids, err)
	}
	if hidden := os.Geteuid() != 0 || rootLacksPtrace(); errors.Is(err, ErrFileHolderHidden) != hidden || errors.Is(err, ErrNotFound) == hidden {
		t.Errorf("a file nobody has open: %v; want its holder called hidden: %v", err, hidden)
	}
}

// A process in a chroot has the disk under another folder than witr does, in
// its list of mounts though not in the kernel's links to its files.
func TestResolveFileOthersDiskChroot(t *testing.T) {
	if os.Getenv("WITR_TEST_CHROOTED") == "1" {
		_, _ = os.Stdin.Read(make([]byte, 1))
		os.Exit(0)
	}
	if os.Geteuid() != 0 {
		t.Skip("chroot and mount need root")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.Mount(dir, dir, "", unix.MS_BIND, ""); err != nil {
		t.Skipf("can't mount here: %v", err)
	}
	t.Cleanup(func() { _ = unix.Unmount(dir, unix.MNT_DETACH) })
	// The disk itself as the root, and a folder on it, from where the process
	// doesn't see the disk's mount.
	for _, root := range []string{dir, filepath.Join(dir, "jail")} {
		t.Run(filepath.Base(root), func(t *testing.T) { othersDiskChroot(t, root, bin) })
	}
}

func othersDiskChroot(t *testing.T, dir string, bin []byte) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	prog, held := filepath.Join(dir, "t"), filepath.Join(dir, "held")
	if err := os.WriteFile(prog, bin, 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(held)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stdin, release, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	defer release.Close()
	child := &exec.Cmd{
		Path:        "/t",
		Args:        []string{"/t", "-test.run=^TestResolveFileOthersDiskChroot$"},
		Env:         []string{"WITR_TEST_CHROOTED=1"},
		Stdin:       stdin,
		ExtraFiles:  []*os.File{f},
		SysProcAttr: &syscall.SysProcAttr{Chroot: dir},
	}
	if err := child.Start(); err != nil {
		t.Skipf("can't start a chrooted process (a static test binary is needed): %v", err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()

	orig := onOthersMount
	t.Cleanup(func() { onOthersMount = orig })
	for _, path := range []string{held, prog} {
		onOthersMount = func(string) (string, bool, error) { return path, true, nil }
		if pids, err := ResolveFile("/no/such/link"); err != nil || !slices.Contains(pids, child.Process.Pid) {
			t.Errorf("%s: %v, %v; want the process in the chroot (%d)", path, pids, err, child.Process.Pid)
		}
	}
}

func TestUnderRoot(t *testing.T) {
	for _, tc := range []struct{ path, root, want string }{
		{"/srv/jail/data/f", "/srv/jail", "/data/f"},
		{"/data/f", "/", "/data/f"},
		{"/data/f", "", "/data/f"},                    // its root can't be read
		{"/srv/jail2/f", "/srv/jail", "/srv/jail2/f"}, // opened before the chroot
	} {
		if got := underRoot(tc.path, tc.root); got != tc.want {
			t.Errorf("underRoot(%s, %s) = %s, want %s", tc.path, tc.root, got, tc.want)
		}
	}
}

// Without a stat of the file, its place on its filesystem decides: a container
// has the disk under another folder, and another file under the same path.
func TestSameOpenFileByName(t *testing.T) {
	disk, other := unix.Mkdev(0, 45), unix.Mkdev(0, 99)
	want := wanted{mountDev: disk, inside: "/films/a.mkv"}
	for _, tc := range []struct {
		name, link  string
		mounts      map[int]mount
		same, known bool
	}{
		{"where witr sees it", "/mnt/cloud/films/a.mkv", map[int]mount{7: {disk, "", "/mnt/cloud"}}, true, true},
		{"in a container, the disk under /data", "/data/films/a.mkv", map[int]mount{7: {disk, "", "/data"}}, true, true},
		{"in a container, one folder of it", "/a.mkv", map[int]mount{7: {disk, "/films", ""}}, true, true},
		{"another file of it", "/mnt/cloud/films/b.mkv", map[int]mount{7: {disk, "", "/mnt/cloud"}}, false, true},
		{"the same path on another disk", "/mnt/cloud/films/a.mkv", map[int]mount{7: {other, "", "/mnt/cloud"}}, false, true},
		{"an unknown mount", "/mnt/cloud/films/a.mkv", nil, false, false},
	} {
		if same, known := sameOpenFile("/no/such/fd", tc.link, []byte("mnt_id:\t7\nino:\t5\n"), tc.mounts, want); same != tc.same || known != tc.known {
			t.Errorf("%s: sameOpenFile = %v, %v; want %v, %v", tc.name, same, known, tc.same, tc.known)
		}
	}
}

// Processes are asked several at once; the answers stay each process's own, in
// the order /proc lists them.
func TestOfEachProcessKeepsOrder(t *testing.T) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		t.Fatal(err)
	}
	all, err := ofEachProcess(func(pid int) int { return -pid })
	if err != nil {
		t.Fatal(err)
	}
	place := map[string]int{}
	for i, e := range entries {
		place[e.Name()] = i
	}
	last, self := -1, false
	for _, a := range all {
		if a.answer != -a.pid {
			t.Errorf("pid %d got the answer of %d", a.pid, -a.answer)
		}
		self = self || a.pid == os.Getpid()
		if at, ok := place[strconv.Itoa(a.pid)]; ok { // else it began since
			if at < last {
				t.Errorf("pid %d is out of order", a.pid)
			}
			last = at
		}
	}
	if !self {
		t.Error("this process is missing")
	}
}
