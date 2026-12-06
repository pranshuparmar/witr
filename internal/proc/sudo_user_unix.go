//go:build !windows

package proc

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// commandAsOriginalUser builds an *exec.Cmd that, when invoked under sudo,
// runs as the original (non-root) user. This matters for tools like rootless
// podman and nerdctl whose state lives in $HOME/.local — invisible to root.
//
// When not running as root it behaves identically to exec.CommandContext.
// As root without sudo, bin runs as sysbin.Tool runs it: only a copy that only
// root can change.
func commandAsOriginalUser(ctx context.Context, bin string, args ...string) *exec.Cmd {
	if os.Geteuid() != 0 {
		return exec.CommandContext(ctx, bin, args...)
	}
	if path, _ := sysbin.Find(bin); path != "" {
		cmd := exec.CommandContext(ctx, path, args...)
		if sysbin.AsSudoUser(cmd) {
			return cmd
		}
	}
	return sysbin.Tool(ctx, bin, args...)
}

// rootWithoutSudo reports whether witr runs as root other than through sudo (a
// root shell, su -, root's cron), where nothing names the user whose rootless
// containers to look at.
func rootWithoutSudo() bool {
	return os.Geteuid() == 0 && !sysbin.UnderSudo()
}

// rootStoreVisible reports whether witr, under sudo, should also list root's
// own containers of bin, which the sudo user's rootless runtime doesn't see:
// only when root has a store of them. A variable for tests.
var rootStoreVisible = func(bin string) bool {
	return os.Geteuid() == 0 && sysbin.UnderSudo() && rootfulStoreExists(bin)
}

// rootCommand runs bin as root itself, for root's own containers; nil when
// someone other than root could have changed bin. XDG_RUNTIME_DIR, which sudo
// may pass on from the user, is left out so the runtime uses root's paths. A
// variable for tests.
var rootCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
	path, trusted := sysbin.Find(bin)
	if path == "" || !trusted {
		return nil
	}
	cmd := exec.CommandContext(ctx, path, args...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "XDG_RUNTIME_DIR=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	return cmd
}

// CommandAsUID builds a command that runs as the user with uid, in that user's
// environment, for root to reach what only that user can: rootless containers,
// the user's own service manager. It is nil when the user can't be looked up,
// or when bin could have been changed by someone other than root (it would
// then run as this user on their behalf).
func CommandAsUID(ctx context.Context, uid int, bin string, args ...string) *exec.Cmd {
	path, trusted := sysbin.Find(bin)
	if path == "" || !trusted {
		return nil
	}
	u, err := sysbin.LookupUserID(strconv.Itoa(uid))
	if err != nil {
		return nil
	}
	// The record's own IDs, read as the 32-bit values they are. The record
	// must be uid's: os/user can cut a uid past 32 bits down to another
	// user's (2^32 to root's).
	id, err1 := strconv.ParseUint(u.Uid, 10, 32)
	gid, err2 := strconv.ParseUint(u.Gid, 10, 32)
	if err1 != nil || err2 != nil || uint64(uid) != id {
		return nil
	}
	cmd := exec.CommandContext(ctx, path, args...)
	sysbin.RunAs(cmd, uint32(id), uint32(gid), u.Username, u.HomeDir)
	return cmd
}
