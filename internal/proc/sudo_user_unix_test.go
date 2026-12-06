//go:build !windows

package proc

import (
	"context"
	"os"
	"os/user"
	"strconv"
	"testing"
)

// A command run as a user takes that user's record's IDs, and a uid past 32
// bits names no one rather than the user it would wrap around to.
func TestCommandAsUIDUsesTheUsersOwnIDs(t *testing.T) {
	uid := os.Getuid()
	cmd := CommandAsUID(context.Background(), uid, "sh")
	if cmd == nil {
		t.Skip("no sh that only root can change, or this user can't be looked up")
	}
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		t.Skip("this user can't be looked up through os/user")
	}
	if c := cmd.SysProcAttr.Credential; strconv.FormatUint(uint64(c.Uid), 10) != u.Uid || strconv.FormatUint(uint64(c.Gid), 10) != u.Gid {
		t.Errorf("credential = %d:%d, want %s:%s", c.Uid, c.Gid, u.Uid, u.Gid)
	}
	if strconv.IntSize == 64 {
		past := uint64(1) << 32
		if cmd := CommandAsUID(context.Background(), uid+int(past), "sh"); cmd != nil {
			t.Errorf("uid %d+2^32 ran as %d", uid, cmd.SysProcAttr.Credential.Uid)
		}
	}
	if cmd := CommandAsUID(context.Background(), -1, "sh"); cmd != nil {
		t.Errorf("uid -1 ran as %d", cmd.SysProcAttr.Credential.Uid)
	}
}
