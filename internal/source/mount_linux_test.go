//go:build linux

package source

import "testing"

func TestMountinfoHas(t *testing.T) {
	const table = `22 1 259:2 / / rw,relatime shared:1 - ext4 /dev/nvme0n1p2 rw
61 22 0:52 / /tmp rw,nosuid,nodev shared:30 - tmpfs tmpfs rw
120 61 0:71 / /tmp/.mount_CursorAbc ro,nosuid,nodev,relatime shared:66 - fuse.Cursor Cursor ro,user_id=1000,group_id=1000
121 61 0:72 / /tmp/.mount_a\040b ro,nosuid,nodev,relatime shared:67 - fuse.x x ro,user_id=1000,group_id=1000
`
	for _, tt := range []struct {
		dir  string
		want bool
	}{
		{"/tmp/.mount_CursorAbc", true},
		{"/tmp/.mount_a b", true},
		{"/tmp/.mount_x", false},
		{"/tmp/.mount_Cursor", false},
		{"/tmp", true},
	} {
		if got := mountinfoHas(table, tt.dir); got != tt.want {
			t.Errorf("mountinfoHas(%q) = %v, want %v", tt.dir, got, tt.want)
		}
	}
	if got := unescapeMountPath(`a\134b\040c\0`); got != `a\b c\0` {
		t.Errorf("unescapeMountPath = %q", got)
	}
}

// The mount table names the root folder's mount, which any process can read.
func TestIsMountPointLive(t *testing.T) {
	if !isMountPoint("/") {
		t.Error(`isMountPoint("/") = false`)
	}
	if isMountPoint("/no/such/witre2e") {
		t.Error("isMountPoint says a missing folder is a mount point")
	}
}
