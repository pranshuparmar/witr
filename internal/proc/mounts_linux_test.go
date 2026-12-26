package proc

import (
	"os"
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
`
	if got := othersMounts(mountinfo, 1002); !slices.Equal(got, []string{"/home/ann/my disk"}) {
		t.Errorf("as bob: got %q", got)
	}
	if got := othersMounts(mountinfo, 0); !slices.Equal(got, []string{"/home/ann/my disk", "/home/bob/.git"}) {
		t.Errorf("as root: got %q", got)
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
	ownView.Lock()
	before, read := ownView.points, ownView.read
	ownView.points, ownView.read = []string{disk}, time.Now().Add(time.Hour)
	ownView.Unlock()
	defer func() {
		ownView.Lock()
		ownView.points, ownView.read = before, read
		ownView.Unlock()
	}()
	for _, tt := range tests {
		if repo, branch, _ := detectGitInfo(tt.cwd); repo != tt.repo || branch != tt.branch {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tt.cwd, repo, branch, tt.repo, tt.branch)
		}
	}
}
