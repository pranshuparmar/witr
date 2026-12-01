//go:build !windows

package proc

import (
	"context"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"syscall"
)

// commandAsOriginalUser builds an *exec.Cmd that, when invoked under sudo,
// runs as the original (non-root) user. This matters for tools like rootless
// podman and nerdctl whose state lives in $HOME/.local — invisible to root.
//
// When not running as root, or when SUDO_UID/SUDO_GID/SUDO_USER aren't set,
// it behaves identically to exec.CommandContext.
func commandAsOriginalUser(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	if os.Geteuid() != 0 {
		return cmd
	}

	uidStr := os.Getenv("SUDO_UID")
	gidStr := os.Getenv("SUDO_GID")
	sudoUser := os.Getenv("SUDO_USER")
	if uidStr == "" || gidStr == "" || sudoUser == "" {
		return cmd
	}

	uid, err1 := strconv.ParseUint(uidStr, 10, 32)
	gid, err2 := strconv.ParseUint(gidStr, 10, 32)
	if err1 != nil || err2 != nil || uid == 0 {
		return cmd
	}

	u, err := user.Lookup(sudoUser)
	if err != nil {
		return cmd
	}
	runAs(cmd, uint32(uid), uint32(gid), sudoUser, u.HomeDir)
	return cmd
}

// rootWithoutSudo reports whether witr runs as root other than through sudo (a
// root shell, su -, root's cron), where nothing names the user whose rootless
// containers to look at.
func rootWithoutSudo() bool {
	return os.Geteuid() == 0 && os.Getenv("SUDO_UID") == ""
}

// commandAsUID builds a command that runs as the user with uid, in that user's
// environment, for root to reach the user's rootless containers; nil when the
// user can't be looked up.
func commandAsUID(ctx context.Context, uid int, bin string, args ...string) *exec.Cmd {
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		return nil
	}
	gid, err := strconv.ParseUint(u.Gid, 10, 32)
	if err != nil {
		return nil
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	runAs(cmd, uint32(uid), uint32(gid), u.Username, u.HomeDir)
	return cmd
}

// runAs makes cmd run as the user, with the HOME and XDG_RUNTIME_DIR that
// rootless container tools resolve their sockets and state under, not root's.
func runAs(cmd *exec.Cmd, uid, gid uint32, name, home string) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{Uid: uid, Gid: gid},
	}
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"USER="+name,
		"LOGNAME="+name,
		"XDG_RUNTIME_DIR=/run/user/"+strconv.FormatUint(uint64(uid), 10),
	)
}
