//go:build unix

package sysbin

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// Hooks for tests.
var (
	geteuid    = os.Geteuid
	lstat      = os.Lstat
	stat       = os.Stat
	readlink   = os.Readlink
	lookupUser = user.Lookup
)

// maxLinks bounds the symlinks Trusted follows, as the kernel does.
const maxLinks = 40

// Find returns where to run the program name from. For root it searches PATH
// for the first match that only root can change (trusted). Failing that, it
// returns the first match at all, untrusted, which root mustn't run: sudo
// keeps the caller's PATH on macOS and FreeBSD, so a folder the user can
// write to may come first. "" when nothing matches. For other users it
// returns name itself, trusted, for exec to find through PATH as usual.
func Find(name string) (path string, trusted bool) {
	if geteuid() != 0 {
		return name, true
	}
	if strings.ContainsRune(name, '/') {
		if !executable(name) {
			return "", false
		}
		return name, Trusted(name)
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		p := filepath.Join(dir, name)
		if !executable(p) {
			continue
		}
		if Trusted(p) {
			return p, true
		}
		if path == "" {
			path = p
		}
	}
	return path, false
}

func executable(p string) bool {
	fi, err := stat(p)
	return err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0
}

// Trusted reports whether only root can change the program at path: the file
// itself, every folder on the way to it, and every symlink followed there.
func Trusted(path string) bool {
	return trustedFrom(path, 0)
}

func trustedFrom(path string, links int) bool {
	if !filepath.IsAbs(path) || links > maxLinks {
		return false
	}
	cur := "/"
	if fi, err := lstat(cur); err != nil || !rootOnly(fi) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(filepath.Clean(path), "/"), "/")
	for i, part := range parts {
		next := filepath.Join(cur, part)
		fi, err := lstat(next)
		if err != nil {
			return false
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			// The link sits in a folder only root can change, so it can't be
			// repointed; what it points to must pass the same test.
			target, err := readlink(next)
			if err != nil {
				return false
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(cur, target)
			}
			return trustedFrom(filepath.Join(append([]string{target}, parts[i+1:]...)...), links+1)
		}
		if !rootOnly(fi) {
			return false
		}
		if i == len(parts)-1 {
			return fi.Mode().IsRegular()
		}
		if !fi.IsDir() {
			return false
		}
		cur = next
	}
	return false
}

// rootOnly reports whether only root can change fi: root owns it, and no
// one else may write to it (members of root's own group aside).
func rootOnly(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	perm := fi.Mode().Perm()
	return st.Uid == 0 && perm&0o002 == 0 && (perm&0o020 == 0 || st.Gid == 0)
}

// systemPath is where to run the operating system's tool name from: as root,
// only a copy that only root can change ("" when there's just another one).
func systemPath(name string) string {
	p, trusted := Find(name)
	switch {
	case p == "":
		return name // not found: exec reports it
	case trusted:
		return p
	}
	return ""
}

// Tool runs a program that isn't the operating system's own, such as a
// container runtime or tmux. As root, a copy that only root can change runs
// as root. One that others could have changed runs as the user who ran sudo,
// whose own program it may be (Homebrew's, or one in their home folder);
// without sudo, it doesn't run at all.
func Tool(ctx context.Context, name string, args ...string) *exec.Cmd {
	if geteuid() != 0 {
		return exec.CommandContext(ctx, name, args...)
	}
	path, trusted := Find(name)
	switch {
	case path == "":
		return exec.CommandContext(ctx, name, args...)
	case trusted:
		return exec.CommandContext(ctx, path, args...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	if AsSudoUser(cmd) {
		return cmd
	}
	return refused(name, args)
}

// Available reports whether Tool would run the program name.
func Available(name string) bool {
	if geteuid() != 0 {
		_, err := exec.LookPath(name)
		return err == nil
	}
	path, trusted := Find(name)
	if path == "" {
		return false
	}
	if trusted {
		return true
	}
	_, ok := sudoUser()
	return ok
}

// account is a user to run a program as.
type account struct {
	uid, gid   uint32
	name, home string
}

// sudoUser is the user who ran sudo, when witr runs as root through it.
func sudoUser() (account, bool) {
	if geteuid() != 0 {
		return account{}, false
	}
	uidStr, gidStr, name := os.Getenv("SUDO_UID"), os.Getenv("SUDO_GID"), os.Getenv("SUDO_USER")
	if uidStr == "" || gidStr == "" || name == "" {
		return account{}, false
	}
	uid, err1 := strconv.ParseUint(uidStr, 10, 32)
	gid, err2 := strconv.ParseUint(gidStr, 10, 32)
	if err1 != nil || err2 != nil || uid == 0 {
		return account{}, false
	}
	u, err := lookupUser(name)
	if err != nil {
		return account{}, false
	}
	return account{uint32(uid), uint32(gid), name, u.HomeDir}, true
}

// AsSudoUser makes cmd run as the user who ran sudo. It reports false, and
// leaves cmd alone, when witr isn't running as root through sudo.
func AsSudoUser(cmd *exec.Cmd) bool {
	a, ok := sudoUser()
	if ok {
		RunAs(cmd, a.uid, a.gid, a.name, a.home)
	}
	return ok
}

// RunAs makes cmd run as the user, in the user's groups, with the HOME and
// XDG_RUNTIME_DIR that rootless container tools resolve their sockets and
// state under, not root's.
func RunAs(cmd *exec.Cmd, uid, gid uint32, name, home string) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{Uid: uid, Gid: gid, Groups: groupsOf(name, gid)},
	}
	cmd.Env = runAsEnv(os.Environ(), runtime.GOOS, uid, name, home)
}

// userGroups lists the IDs of the groups the user name belongs to. A variable
// for tests.
var userGroups = func(name string) ([]string, error) {
	u, err := lookupUser(name)
	if err != nil {
		return nil, err
	}
	return u.GroupIds()
}

// groupsOf is the groups a program run as the user name gets, as sudo -u
// gives them: its primary group gid and the others it belongs to, which may
// be what lets it reach a socket (docker's group). Only gid when the others
// can't be read.
func groupsOf(name string, gid uint32) []uint32 {
	groups := []uint32{gid}
	ids, err := userGroups(name)
	if err != nil {
		return groups
	}
	for _, id := range ids {
		if g, err := strconv.ParseUint(id, 10, 32); err == nil && uint32(g) != gid {
			groups = append(groups, uint32(g))
		}
	}
	return groups
}

// runAsEnv is the environment RunAs gives a program it runs as the user.
// macOS has no /run/user: Podman there reaches its machine through the
// connection saved in the user's home, and fails outright ("lstat /run")
// when XDG_RUNTIME_DIR names a folder that doesn't exist, so on darwin the
// variable is left out, along with any value root inherited.
func runAsEnv(base []string, goos string, uid uint32, name, home string) []string {
	env := make([]string, 0, len(base)+4)
	for _, kv := range base {
		if goos == "darwin" && strings.HasPrefix(kv, "XDG_RUNTIME_DIR=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+home, "USER="+name, "LOGNAME="+name)
	if goos != "darwin" {
		env = append(env, "XDG_RUNTIME_DIR=/run/user/"+strconv.FormatUint(uint64(uid), 10))
	}
	return env
}
