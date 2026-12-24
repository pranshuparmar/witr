//go:build linux

package proc

import (
	"slices"
	"testing"
)

// A lock is named by the open file with its device and inode, else by the
// only one with its inode: on btrfs /proc/locks gives the filesystem's
// device and stat the subvolume's.
func TestLockPaths(t *testing.T) {
	ids := map[lockFileID]string{
		{dev: 40, ino: 7}:  "00:28:7",
		{dev: 40, ino: 9}:  "00:28:9",
		{dev: 40, ino: 11}: "00:28:11",
		{dev: 40, ino: 13}: "00:28:13",
	}
	fds := []lockFD{
		{lockFileID{40, 7}, "/srv/exact.lock"},
		{lockFileID{52, 9}, "/home/me/btrfs.lock"}, // another device, same inode
		{lockFileID{52, 11}, "/a/one"},             // two files with the inode: ambiguous
		{lockFileID{53, 11}, "/b/two"},
		{lockFileID{52, 9}, "/home/me/btrfs.lock"}, // the same file twice
	}
	want := []string{"/home/me/btrfs.lock", "/srv/exact.lock", "00:28:11", "00:28:13"}
	if got := lockPaths(ids, fds); !slices.Equal(got, want) {
		t.Errorf("lockPaths = %q, want %q", got, want)
	}
}
