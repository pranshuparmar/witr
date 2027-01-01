package proc

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestOthersMounts(t *testing.T) {
	const mountinfo = `22 1 259:2 / / rw,relatime shared:1 - ext4 /dev/root rw
90 22 0:45 / /home/ann/my\040disk rw,nosuid,nodev shared:9 - fuse.sshfs ann@host:/x\040y rw,user_id=1001,group_id=1001,allow_other
91 22 0:46 / /home/bob/.git rw,nosuid,nodev - fuse x rw,user_id=1002,group_id=1002,allow_other
92 22 0:47 / /mnt/s3 rw,relatime shared:3 - fuse.s3fs s3fs rw,user_id=0,group_id=0,allow_other
93 22 259:5 / /mnt/win rw,relatime - fuseblk /dev/sdb1 rw,user_id=0,group_id=0,blksize=4096
94 22 0:48 / /sys/fs/fuse/connections rw - fusectl fusectl rw
95 22 0:49 / /mnt/fuse rw - ext4 fuse rw
96 22 0:50 / /net/home rw,relatime shared:4 - nfs4 nas:/home rw,vers=4.2,hard
97 22 0:51 / /mnt/share rw - cifs //nas/share rw,username=ann
98 22 0:52 / /proc/fs/nfsd rw - nfsd nfsd rw
`
	if got := networkMounts(mountinfo); !slices.Equal(got, []string{"/net/home", "/mnt/share"}) {
		t.Errorf("of the network: %q", got)
	}
	if got := othersMounts(mountinfo, 1002); !slices.Equal(got, []string{"/home/ann/my disk"}) {
		t.Errorf("as bob: got %q", got)
	}
	if got := silentMounts(mountinfo); !slices.Equal(got, []string{"/home/ann/my disk", "/home/bob/.git", "/mnt/s3"}) {
		t.Errorf("that may not answer: %q", got)
	}
	if got := othersMounts(mountinfo, 0); !slices.Equal(got, []string{"/home/ann/my disk", "/home/bob/.git"}) {
		t.Errorf("as root: got %q", got)
	}
}

// othersDisk has dir count as another user's FUSE disk for the test.
func othersDisk(t *testing.T, dir string) {
	t.Helper()
	set := func(points []string, read time.Time) (oldPoints []string, oldRead time.Time) {
		ownView.Lock()
		defer ownView.Unlock()
		oldPoints, oldRead = ownView.points, ownView.read
		ownView.points, ownView.read = points, read
		return oldPoints, oldRead
	}
	points, read := set([]string{dir}, time.Now().Add(time.Hour))
	silent, network := ownView.silent, ownView.network
	t.Cleanup(func() { set(points, read); ownView.silent, ownView.network = silent, network })
}

// Where a user's disk doesn't answer, looking for what a name may be a path of
// would keep witr from ending: on witr's own user's too, and from a folder on it.
func TestOnSilentMount(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	othersDisk(t, "/nowhere")
	ownView.Lock()
	ownView.silent = []string{dir}
	ownView.Unlock()
	way := filepath.Join(t.TempDir(), "way")
	if err := os.Symlink(dir, way); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{dir: true, filepath.Join(way, "a"): true, filepath.Join(dir, "a", "b"): true, dir + "x": false, "/": false, "app.py": false} {
		if got := OnSilentMount(path); got != want {
			t.Errorf("OnSilentMount(%q) = %v", path, got)
		}
	}
	t.Chdir(dir)
	if !OnSilentMount("app.py") || !OnSilentMount("../app.py") {
		t.Error("a path from the folder witr runs in")
	}
	t.Chdir(filepath.Dir(way))
	if !OnSilentMount("way/../b") || OnSilentMount("b") {
		t.Error("a path that leads over a link")
	}
	if !MayLook(dir) {
		t.Error("witr may not look at its own user's disk")
	}
}

// A file a process has open on another user's FUSE disk is named by the
// kernel's word alone: looking for it there could hold witr for good.
func TestNamesFileOthersDisk(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app.log")
	mustWrite(t, path, "")
	pid, other := os.Getpid(), fileID{} // no file is this one, which only a look would tell
	if id, ok := statID(path); !ok || !namesFile(pid, path, id) || namesFile(pid, path, other) {
		t.Error("a file witr may look at isn't told by its device and inode")
	}
	othersDisk(t, dir)
	if !namesFile(pid, path, other) {
		t.Error("witr looked at the file")
	}
	if namesFile(pid, path+" (deleted)", other) {
		t.Error("a file marked as deleted is taken to be there")
	}

	// In a view of its own, the same path can be another file.
	cmd := exec.Command("unshare", "-rm", "sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skip("no unshare")
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	own, _ := os.Readlink("/proc/self/ns/mnt")
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if ns, err := os.Readlink(fmt.Sprintf("/proc/%d/ns/mnt", cmd.Process.Pid)); err == nil && ns != own {
			break
		}
		if time.Now().After(deadline) {
			t.Skip("no mount namespace (unprivileged user namespaces off?)")
		}
	}
	if namesFile(cmd.Process.Pid, path, other) {
		t.Error("a path in another mount namespace is taken to name the file here")
	}
}

// Nothing on another user's FUSE disk is looked at for the Git line, whichever
// way a folder leads there: a disk that doesn't answer would hold witr for good.
func TestDetectGitInfoOthersDisk(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// The disk holds a repository, which would be named if it was looked at.
	disk := filepath.Join(root, "disk")
	repo := filepath.Join(disk, "repo")
	mustMkdir(t, filepath.Join(repo, ".git"))
	mustWrite(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	mustMkdir(t, filepath.Join(root, ".git")) // one above, which isn't theirs
	mustWrite(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/above\n")

	link, pointer, head := filepath.Join(root, "link"), filepath.Join(root, "pointer"), filepath.Join(root, "head")
	for _, dir := range []string{link, pointer, filepath.Join(head, ".git")} {
		mustMkdir(t, dir)
	}
	symlink := func(to, at string) {
		t.Helper()
		if err := os.Symlink(to, at); err != nil {
			t.Fatal(err)
		}
	}
	symlink("../disk/repo/.git", filepath.Join(link, ".git"))
	symlink(disk, filepath.Join(root, "way"))
	mustWrite(t, filepath.Join(pointer, ".git"), "gitdir: ../way/repo/.git\n")
	symlink(filepath.Join(repo, ".git"), filepath.Join(head, ".git", "refs"))
	mustWrite(t, filepath.Join(head, ".git", "HEAD"), "ref: refs/heads/own\n")

	tests := []struct{ cwd, repo, branch string }{
		{repo, "", ""},
		{disk, "", ""},
		{link, "", ""},
		{pointer, "pointer", ""},
		{head, "head", "own"},
		{root, filepath.Base(root), "above"},
	}
	othersDisk(t, disk)
	for _, tt := range tests {
		if repo, branch, _ := detectGitInfo(tt.cwd); repo != tt.repo || branch != tt.branch {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tt.cwd, repo, branch, tt.repo, tt.branch)
		}
	}
}

// Where a path leads on another user's FUSE disk is told without a look there:
// links before the disk are followed, and those on it stay as they are.
func TestOnOthersMount(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	disk := filepath.Join(root, "disk")
	mustMkdir(t, disk)
	for at, to := range map[string]string{"link": "disk/sub", "far": "link", filepath.Join("disk", "inner"): "/etc"} {
		if err := os.Symlink(to, filepath.Join(root, at)); err != nil {
			t.Fatal(err)
		}
	}
	if there, theirs, _ := OnOthersMount(filepath.Join(disk, "file")); theirs {
		t.Errorf("no such disk: got %q", there)
	}
	othersDisk(t, disk)
	for path, want := range map[string]string{
		"disk": "disk", "disk/a/b": "disk/a/b", "link/a": "disk/sub/a", "far/a/../b": "disk/sub/b", "disk/inner/hosts": "disk/inner/hosts", "disk2": "", "x/y": "",
	} {
		if want != "" {
			want = filepath.Join(root, want)
		}
		if there, theirs, _ := OnOthersMount(root + "/" + path); there != want || theirs != (want != "") {
			t.Errorf("OnOthersMount(%s) = %q, %v; want %q", path, there, theirs, want)
		}
	}
}

// A relative path is made absolute without a look at a working directory on
// another user's FUSE disk. PWD names it by a link, which only a look confirms.
func TestAbsPathOthersDisk(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	disk, link := filepath.Join(root, "disk"), filepath.Join(root, "link")
	mustMkdir(t, disk)
	if err := os.Symlink(disk, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(link) // sets PWD too
	for _, tc := range []struct{ path, want string }{{"a", link + "/a"}, {"/b/../c", "/c"}} {
		if got, err := AbsPath(tc.path); err != nil || got != tc.want {
			t.Errorf("AbsPath(%s) = %q, %v; want %q", tc.path, got, err, tc.want)
		}
	}
	othersDisk(t, disk)
	for _, tc := range []struct{ path, want string }{{"a", disk + "/a"}, {"../x", root + "/x"}, {"/b/../c", "/c"}} {
		if got, err := AbsPath(tc.path); err != nil || got != tc.want {
			t.Errorf("on the disk, AbsPath(%s) = %q, %v; want %q", tc.path, got, err, tc.want)
		}
	}
}

// A socket on another user's FUSE disk is told by the name it was bound to, and
// one there is never taken for a file elsewhere: neither is looked at.
func TestUnixSocketHoldersOthersDisk(t *testing.T) {
	dir, err := os.MkdirTemp("", "w") // a socket's path has to be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		t.Fatal(err)
	}
	disk, own := filepath.Join(dir, "disk"), filepath.Join(dir, "own")
	mustMkdir(t, disk)
	mustMkdir(t, own)
	bound := filepath.Join(disk, "s")
	l, err := net.Listen("unix", bound)
	if err != nil {
		t.Skipf("can't make a socket here: %v", err)
	}
	defer l.Close()
	elsewhere := filepath.Join(own, "s")
	if err := os.Link(bound, elsewhere); err != nil {
		t.Skipf("can't hard-link a socket here: %v", err)
	}
	if pids, err := UnixSocketHolders(elsewhere); err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Fatalf("before: %v, %v; want this process", pids, err)
	}
	othersDisk(t, disk)
	if pids, err := UnixSocketHolders(elsewhere); err != nil || len(pids) != 0 {
		t.Errorf("a file elsewhere: %v, %v; the socket on the disk was looked at", pids, err)
	}
	if pids, err := UnixSocketHolders(bound); err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Errorf("the socket on the disk: %v, %v; want this process", pids, err)
	}
}

// A process can work in a folder on a network disk that is gone. Any look at it,
// for a repository say, would hang for good, so nothing there is looked at, and
// the disk is waited for once.
func TestGoneNetworkDisk(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	disk, repo := filepath.Join(root, "disk"), filepath.Join(root, "disk", "repo")
	mustMkdir(t, filepath.Join(repo, ".git"))
	if err := os.WriteFile(filepath.Join(repo, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	othersDisk(t, filepath.Join(root, "theirs")) // with one of those, links are followed
	ownView.silent, ownView.network = nil, []string{disk}
	if name, branch, _ := detectGitInfo(link); name != "link" || branch != "main" {
		t.Errorf("while it answers: %q, %q", name, branch)
	}

	started := fakeTest(t, "case $2 in '"+disk+"'*|'"+link+"'*) exec sleep 60;; esac\n")
	start := time.Now()
	for _, dir := range []string{repo, link, disk} {
		if name, _, _ := detectGitInfo(dir); name != "" || MayLook(filepath.Join(dir, "x")) {
			t.Errorf("%s was looked at", dir)
		}
	}
	ownView.silent = []string{filepath.Join(root, "fuse")}
	if !MayLook(root) || OnSilentMount(root) || !OnSilentMount(repo) {
		t.Error("only what is on that disk is left alone")
	}
	if took := time.Since(start); took > 2*lookWait || started() != 1 {
		t.Errorf("waited %v, asked %d times", took, started())
	}
	looks.Lock()
	looks.silent[disk] = silence{time.Now(), DiskWait}
	looks.Unlock()
	if there, theirs, err := OnOthersMount(link); !errors.Is(err, ErrDiskSilent) || theirs {
		t.Errorf("OnOthersMount = %q, %v, %v", there, theirs, err)
	}
}
