//go:build unix

package source

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"syscall"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// tmuxClient is the tmux command that asks the server on socket, or nil when
// witr shouldn't connect to it. A tmux client sends the server its whole
// environment and runs what the server tells it to, and the socket's path
// comes from a variable anyone can set, so witr connects only to a socket
// that is one, and only as its owner: a user's own socket, and as root
// another user's socket as that user, with none of root's environment. Root
// runs only a tmux only root can change as another user, or the sudo user's
// own tmux for that user's socket.
func tmuxClient(ctx context.Context, socket string, args ...string) *exec.Cmd {
	fi, err := os.Lstat(socket)
	if err != nil || fi.Mode()&fs.ModeSocket == 0 {
		return nil
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	owner, euid := int(st.Uid), os.Geteuid()
	switch {
	case euid != 0 && owner != euid:
		return nil
	case euid != 0, owner == 0:
		return sysbin.Tool(ctx, "tmux", args...)
	}
	if cmd := procpkg.CommandAsUID(ctx, owner, "tmux", args...); cmd != nil {
		return cmd
	}
	if uid, ok := sysbin.SudoUID(); ok && uid == owner {
		if _, trusted := sysbin.Find("tmux"); !trusted {
			return sysbin.Tool(ctx, "tmux", args...) // runs as the sudo user
		}
	}
	return nil
}
