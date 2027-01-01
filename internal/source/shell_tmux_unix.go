//go:build unix

package source

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
//
// tmux connects by path, after this check, so the path must keep naming the
// socket: witr resolves it once and connects by the result, and only when no
// one but root and the socket's owner can change a folder on that path.
func tmuxClient(ctx context.Context, socket string, args ...string) *exec.Cmd {
	if !mayLook(socket) {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(socket)
	if err != nil || !filepath.IsAbs(resolved) {
		return nil
	}
	fi, err := os.Lstat(resolved)
	if err != nil || fi.Mode()&fs.ModeSocket == 0 {
		return nil
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	owner, euid := int(st.Uid), os.Geteuid()
	if euid != 0 && owner != euid || !heldBy(resolved, owner) {
		return nil
	}
	args = append([]string{"-S", resolved}, args...)
	if euid != 0 || owner == 0 {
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

// heldBy reports whether only root and the user owner can change what path
// (absolute, with no links in it) names: every folder on it is a folder, not
// a link, owned by one of them, and writable by no one else, unless it is
// sticky like /tmp, where no one else can rename or remove an entry that is
// theirs.
func heldBy(path string, owner int) bool {
	_, held := openFolder(path, owner)
	return held
}

// openFolder is heldBy's walk: held reports whether only root and owner can
// change what path names, and when not, dir is the folder on it that someone
// else can change ("" when path isn't absolute and clean, or a folder on it
// can't be read).
func openFolder(path string, owner int) (dir string, held bool) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", false
	}
	theirs := func(fi fs.FileInfo) bool {
		st, ok := fi.Sys().(*syscall.Stat_t)
		return ok && (st.Uid == 0 || int(st.Uid) == owner)
	}
	dir = "/"
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		fi, err := os.Lstat(dir)
		if err != nil {
			return "", false
		}
		if !fi.IsDir() || !theirs(fi) {
			return dir, false
		}
		next := filepath.Join(dir, part)
		if fi.Mode().Perm()&0o022 != 0 {
			entry, err := os.Lstat(next)
			if err != nil {
				return "", false
			}
			if fi.Mode()&fs.ModeSticky == 0 || !theirs(entry) {
				return dir, false
			}
		}
		dir = next
	}
	return "", true
}

// tmuxOpenFolder is the folder on socket's resolved path that someone other
// than root and the socket's owner can change, which is why tmuxClient won't
// connect; "" when there's none, or socket isn't a socket witr can read.
func tmuxOpenFolder(socket string) string {
	if !mayLook(socket) {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(socket)
	if err != nil || !filepath.IsAbs(resolved) {
		return ""
	}
	fi, err := os.Lstat(resolved)
	if err != nil || fi.Mode()&fs.ModeSocket == 0 {
		return ""
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	dir, _ := openFolder(resolved, int(st.Uid))
	return dir
}
