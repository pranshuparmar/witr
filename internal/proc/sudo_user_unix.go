//go:build !windows

package proc

import (
	"context"
	"os"
	"os/exec"
	"os/user"
	"strconv"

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
	return os.Geteuid() == 0 && os.Getenv("SUDO_UID") == ""
}

// commandAsUID builds a command that runs as the user with uid, in that user's
// environment, for root to reach the user's rootless containers; nil when the
// user can't be looked up, or when bin could have been changed by someone
// other than root (it would then run as this user on their behalf).
func commandAsUID(ctx context.Context, uid int, bin string, args ...string) *exec.Cmd {
	path, trusted := sysbin.Find(bin)
	if path == "" || !trusted {
		return nil
	}
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		return nil
	}
	gid, err := strconv.ParseUint(u.Gid, 10, 32)
	if err != nil {
		return nil
	}
	cmd := exec.CommandContext(ctx, path, args...)
	sysbin.RunAs(cmd, uint32(uid), uint32(gid), u.Username, u.HomeDir)
	return cmd
}
