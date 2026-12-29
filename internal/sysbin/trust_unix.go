//go:build unix

package sysbin

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// Hooks for tests.
var (
	geteuid    = os.Geteuid
	lstat      = os.Lstat
	stat       = os.Stat
	readlink   = os.Readlink
	lookupUser = LookupUser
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
	return trustedFrom(path, 0, 0)
}

// trustedFrom is Trusted for path, whose first chosen folders are named by a
// symlink root made (none for the path first asked about).
func trustedFrom(path string, links, chosen int) bool {
	if !filepath.IsAbs(path) || links > maxLinks {
		return false
	}
	cur := "/"
	if fi, err := lstat(cur); err != nil || !rootOnly(fi) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(filepath.Clean(path), "/"), "/")
	shared := false // cur is a sticky folder its group can write to
	for i, part := range parts {
		if shared && i >= chosen {
			// Anyone can have root-owned entries made in a shared folder
			// (the Nix daemon writes every user's store paths as root), so
			// only one that a link of root's names is root's choice.
			return false
		}
		next := filepath.Join(cur, part)
		fi, err := lstat(next)
		if err != nil {
			return false
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			// The link sits in a folder only root can change, so it can't be
			// repointed; what it points to must pass the same test. In a
			// shared folder, someone else may have made it, so it must be
			// root's.
			if shared && !rootOwned(fi) {
				return false
			}
			target, err := readlink(next)
			if err != nil {
				return false
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(cur, target)
			}
			target = filepath.Clean(target)
			named := 0
			if target != "/" {
				named = strings.Count(target, "/")
			}
			return trustedFrom(filepath.Join(append([]string{target}, parts[i+1:]...)...), links+1, named)
		}
		if i == len(parts)-1 {
			return rootOnly(fi) && fi.Mode().IsRegular()
		}
		if !fi.IsDir() {
			return false
		}
		ok, sticky := rootOnlyDir(fi)
		if !ok {
			return false
		}
		shared = sticky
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

// rootOnlyDir is rootOnly for a folder, which may also be one its group can
// write to if it has the sticky bit, as NixOS's /nix/store (root:nixbld 1775)
// is. Then only root can rename or remove root's entries in it, and the caller
// must check that each entry it follows there is root's and named by a link of
// root's (shared). A folder anyone can write to (/tmp) still fails.
func rootOnlyDir(fi fs.FileInfo) (ok, shared bool) {
	if rootOnly(fi) {
		return true, false
	}
	m := fi.Mode()
	if rootOwned(fi) && m&fs.ModeSticky != 0 && m.Perm()&0o002 == 0 {
		return true, true
	}
	return false, false
}

// rootOwned reports whether root owns fi.
func rootOwned(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0
}

// systemLookup is where to run the operating system's tool name from: as
// root, only a copy that only root can change (ErrUntrusted when there's just
// another one, exec's not-found error when there's none).
func systemLookup(name string) (string, error) {
	p, trusted := Find(name)
	switch {
	case p == "":
		return "", notFound(name)
	case !trusted:
		return "", untrusted(name)
	}
	return p, nil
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
		return failed(name, args, notFound(name))
	case trusted:
		return exec.CommandContext(ctx, path, args...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	if AsSudoUser(cmd) {
		return cmd
	}
	return refused(name, args)
}

// missingTTL is how long a program that isn't there is taken to be missing.
const missingTTL = 10 * time.Second

var (
	missingMu sync.Mutex
	missing   = map[string]time.Time{} // by name and PATH, when it was looked for
)

// Available reports whether Tool would run the program name. That one isn't
// there is kept for a while: most container tools aren't, one lookup asks about
// them several times, and under WSL, whose PATH has Windows' folders too, each
// search takes a tenth of a second or more.
func Available(name string) bool {
	key := name + "\x00" + os.Getenv("PATH")
	missingMu.Lock()
	at, ok := missing[key]
	missingMu.Unlock()
	if ok && batch.Fresh(at, missingTTL) {
		return false
	}
	start := time.Now()
	path, trusted := "", true
	if geteuid() == 0 {
		path, trusted = Find(name)
	} else if p, err := exec.LookPath(name); err == nil {
		path = p
	}
	if path == "" {
		missingMu.Lock()
		maps.DeleteFunc(missing, func(_ string, at time.Time) bool { return !batch.Fresh(at, missingTTL) })
		missing[key] = start
		missingMu.Unlock()
		return false
	}
	if trusted {
		return true
	}
	_, ok = sudoUser()
	return ok
}

// account is a user to run a program as.
type account struct {
	uid, gid   uint32
	id         int // uid as an int; -1 on a 32-bit system for a uid above 2^31-1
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
	id, err := strconv.Atoi(uidStr)
	if err != nil {
		id = -1
	}
	u, err := lookupUser(name)
	if err != nil {
		return account{}, false
	}
	return account{uint32(uid), uint32(gid), id, name, u.HomeDir}, true
}

// SudoUID is the user who ran sudo, when witr runs as root through it. It
// reports false, too, for a uid an int can't hold (above 2^31-1 on a 32-bit
// system), which would otherwise read as someone else's.
func SudoUID() (uid int, ok bool) {
	a, ok := sudoUser()
	return a.id, ok && a.id >= 0
}

// UnderSudo reports whether witr runs as root through sudo, run by a user
// other than root (sudo run by root itself leaves no one else to act for).
func UnderSudo() bool {
	_, ok := sudoUser()
	return ok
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
// state under, not root's. It runs in a session of its own, away from root's
// terminal: the user owns the process, so could otherwise reach that
// terminal through it. Out of witr's process group, a Ctrl-C doesn't reach
// it, so where the kernel can, it ends with witr (dieWithParent). It starts
// in /, as Podman fails in a folder the user can't enter, such as /root.
func RunAs(cmd *exec.Cmd, uid, gid uint32, name, home string) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:     true,
		Credential: &syscall.Credential{Uid: uid, Gid: gid, Groups: groupsOf(name, gid, runtime.GOOS)},
	}
	dieWithParent(cmd.SysProcAttr)
	cmd.Env = runAsEnv(os.Environ(), runtime.GOOS, uid, name, home)
	cmd.Dir = "/"
}

// userGroups lists the IDs of the groups the user name belongs to. A variable
// for tests.
var userGroups = GroupIDs

// maxGroups is how many groups a process may have, where the kernel allows
// fewer than a user can belong to: macOS's NGROUPS (kern.ngroups) is 16, and
// it refuses a longer list (EINVAL), so the command wouldn't start at all.
var maxGroups = map[string]int{"darwin": 16}

// groupsOf is the groups a program run as the user name gets on goos, as
// sudo -u gives them: its primary group gid and the others it belongs to,
// which may be what lets it reach a socket (docker's group), as many as the
// kernel takes. Only gid when the others can't be read.
func groupsOf(name string, gid uint32, goos string) []uint32 {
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
	if n := maxGroups[goos]; n > 0 && len(groups) > n {
		groups = groups[:n]
	}
	return groups
}

// runAsEnv is the environment RunAs gives a program it runs as the user: the
// user's HOME, USER and LOGNAME, and of root's own only what says where
// programs are and how to show text. Nothing else of root's (tokens, keys)
// passes to a process the user owns, and so can read the environment of.
// macOS has no /run/user: Podman there reaches its machine through the
// connection saved in the user's home, and fails outright ("lstat /run")
// when XDG_RUNTIME_DIR names a folder that doesn't exist, so on darwin the
// variable is left out.
func runAsEnv(base []string, goos string, uid uint32, name, home string) []string {
	env := make([]string, 0, 8)
	for _, kv := range base {
		switch k, _, _ := strings.Cut(kv, "="); {
		case k == "PATH", k == "LANG", k == "TERM", k == "TZ", strings.HasPrefix(k, "LC_"):
			env = append(env, kv)
		}
	}
	env = append(env, "HOME="+home, "USER="+name, "LOGNAME="+name)
	if goos != "darwin" {
		env = append(env, "XDG_RUNTIME_DIR=/run/user/"+strconv.FormatUint(uint64(uid), 10))
	}
	return env
}
