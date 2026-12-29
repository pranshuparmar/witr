//go:build unix

package sysbin

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// entry is one file in a fake filesystem.
type entry struct {
	mode     fs.FileMode
	uid, gid uint32
	link     string
}

type fakeInfo struct {
	name string
	e    entry
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return 0 }
func (f fakeInfo) Mode() fs.FileMode  { return f.e.mode }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return f.e.mode.IsDir() }
func (f fakeInfo) Sys() any           { return &syscall.Stat_t{Uid: f.e.uid, Gid: f.e.gid} }

func dir(uid, gid uint32, perm fs.FileMode) entry {
	return entry{mode: fs.ModeDir | perm, uid: uid, gid: gid}
}
func file(uid, gid uint32, perm fs.FileMode) entry { return entry{mode: perm, uid: uid, gid: gid} }
func link(to string) entry                         { return entry{mode: fs.ModeSymlink | 0o777, link: to} }

// useFS points the package's file lookups at a fake filesystem, running as
// uid, for the length of the test.
func useFS(t *testing.T, files map[string]entry, uid int) {
	t.Helper()
	oldEuid, oldLstat, oldStat, oldReadlink := geteuid, lstat, stat, readlink
	t.Cleanup(func() { geteuid, lstat, stat, readlink = oldEuid, oldLstat, oldStat, oldReadlink })
	geteuid = func() int { return uid }
	lstat = func(p string) (fs.FileInfo, error) {
		e, ok := files[filepath.Clean(p)]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return fakeInfo{filepath.Base(p), e}, nil
	}
	readlink = func(p string) (string, error) {
		e, ok := files[filepath.Clean(p)]
		if !ok || e.link == "" {
			return "", fs.ErrInvalid
		}
		return e.link, nil
	}
	stat = func(p string) (fs.FileInfo, error) {
		for i := 0; i < maxLinks; i++ {
			fi, err := lstat(p)
			if err != nil {
				return nil, err
			}
			if fi.Mode()&fs.ModeSymlink == 0 {
				return fi, nil
			}
			to, _ := readlink(p)
			if !filepath.IsAbs(to) {
				to = filepath.Join(filepath.Dir(p), to)
			}
			p = to
		}
		return nil, fs.ErrInvalid
	}
}

// machine is a small filesystem with the shapes that matter.
func machine() map[string]entry {
	return map[string]entry{
		"/":                               dir(0, 0, 0o755),
		"/usr":                            dir(0, 0, 0o755),
		"/usr/bin":                        dir(0, 0, 0o755),
		"/usr/bin/docker":                 file(0, 0, 0o755),
		"/usr/bin/ps":                     file(0, 0, 0o755),
		"/usr/bin/busybox":                file(0, 0, 0o755),
		"/usr/bin/top":                    link("busybox"),
		"/usr/bin/groupw":                 file(0, 0, 0o775),
		"/usr/bin/staffw":                 file(0, 50, 0o775),
		"/bin":                            link("usr/bin"),
		"/usr/local":                      dir(0, 0, 0o755),
		"/usr/local/bin":                  dir(0, 0, 0o755),
		"/usr/local/bin/docker":           link("/Applications/Docker.app/docker"),
		"/usr/local/bin/wheeldock":        link("/Wheel/docker"),
		"/usr/local/bin/loop":             link("/usr/local/bin/loop"),
		"/Applications":                   dir(0, 80, 0o775),
		"/Applications/Docker.app":        dir(501, 80, 0o755),
		"/Applications/Docker.app/docker": file(501, 80, 0o755),
		"/Wheel":                          dir(0, 0, 0o775),
		"/Wheel/docker":                   file(0, 0, 0o755),
		"/opt":                            dir(0, 0, 0o755),
		"/opt/homebrew":                   dir(501, 80, 0o755),
		"/opt/homebrew/bin":               dir(501, 80, 0o755),
		"/opt/homebrew/bin/docker":        file(501, 80, 0o755),
		"/opt/homebrew/bin/ps":            file(501, 80, 0o755),
		"/opt/homebrew/bin/tmux":          file(501, 80, 0o755),
		"/home":                           dir(0, 0, 0o755),
		"/home/u":                         dir(1000, 1000, 0o750),
		"/home/u/bin":                     dir(1000, 1000, 0o755),
		"/home/u/bin/ps":                  link("/usr/bin/ps"),
		"/tmp":                            dir(0, 0, 0o1777),
		"/tmp/ps":                         file(0, 0, 0o755),
		"/usr/share":                      dir(0, 0, 0o755),
		"/usr/share/notexec":              file(0, 0, 0o644),
	}
}

func TestTrusted(t *testing.T) {
	useFS(t, machine(), 0)
	cases := []struct {
		path string
		want bool
	}{
		{"/usr/bin/docker", true},
		{"/usr/bin/top", true},     // a relative link to a root-only file
		{"/bin/ps", true},          // through a symlinked folder (merged /usr)
		{"/usr/bin/groupw", true},  // group-writable by root's own group
		{"/usr/bin/staffw", false}, // group-writable by another group
		{"/opt/homebrew/bin/docker", false},
		{"/usr/local/bin/docker", false},   // links into a folder the admin group can write
		{"/usr/local/bin/wheeldock", true}, // links into one only root's group can write
		{"/home/u/bin/ps", false},          // the link itself sits in a user's folder
		{"/tmp/ps", false},                 // a world-writable folder, sticky or not
		{"/usr/local/bin/loop", false},     // a symlink loop
		{"/usr/bin", false},                // a folder, not a program
		{"/usr/bin/missing", false},
		{"usr/bin/docker", false}, // relative
	}
	for _, c := range cases {
		if got := Trusted(c.path); got != c.want {
			t.Errorf("Trusted(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

// TestTrustedNixStore: NixOS's /nix/store is root:nixbld 1775, so its group
// (the build users) can add entries but not change root's. Root's entries in
// it are trusted; anything a build user made there isn't.
func TestTrustedNixStore(t *testing.T) {
	const nixbld = 30000
	files := machine()
	for p, e := range map[string]entry{
		"/nix":                               dir(0, 0, 0o755),
		"/nix/store":                         dir(0, nixbld, fs.ModeSticky|0o775),
		"/nix/store/abc-procps":              dir(0, 0, 0o555),
		"/nix/store/abc-procps/bin":          dir(0, 0, 0o555),
		"/nix/store/abc-procps/bin/ps":       file(0, 0, 0o555),
		"/nix/store/evil":                    dir(30001, nixbld, 0o755),
		"/nix/store/evil/ps":                 file(0, 0, 0o555),
		"/nix/store/evil-link":               {mode: fs.ModeSymlink | 0o777, uid: 30001, gid: nixbld, link: "abc-procps"},
		"/nix/store/root-link":               link("abc-procps"),
		"/nix/store/plain-ps":                file(30001, nixbld, 0o555),
		"/run":                               dir(0, 0, 0o755),
		"/run/current-system":                link("/nix/store/abc-procps"),
		"/run/via-root-link":                 link("/nix/store/root-link"),
		"/run/via-evil-link":                 link("/nix/store/evil-link"),
		"/run/store":                         link("/nix/store"),
		"/run/relative":                      link("../nix/store/abc-procps"),
		"/shared":                            dir(0, 100, 0o775),
		"/shared/ps":                         file(0, 0, 0o555),
		"/sticky-world":                      dir(0, 0, fs.ModeSticky|0o777),
		"/sticky-world/ps":                   file(0, 0, 0o555),
		"/nix/store/abc-procps/bin/groupw":   file(0, nixbld, 0o775),
		"/nix/store/abc-procps/bin/ownedbyu": file(30001, 0, 0o555),
	} {
		files[p] = e
	}
	useFS(t, files, 0)
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/run/current-system/bin/ps", true}, // a root symlink into the store
		{"/run/relative/bin/ps", true},
		{"/run/via-root-link/bin/ps", true}, // through root's own symlink in the store
		// Any user can have the Nix daemon add a root-owned store path, so
		// one the path itself names isn't root's choice.
		{"/nix/store/abc-procps/bin/ps", false},
		{"/nix/store/root-link/bin/ps", false},
		{"/run/store/abc-procps/bin/ps", false}, // root's link names only the store
		{"/run/via-evil-link/bin/ps", false},    // a symlink a build user made
		{"/nix/store/evil/ps", false},           // a folder a build user made
		{"/nix/store/plain-ps", false},          // a file a build user made
		{"/run/current-system/bin/groupw", false},
		{"/run/current-system/bin/ownedbyu", false},
		{"/shared/ps", false},       // group-writable without the sticky bit
		{"/sticky-world/ps", false}, // anyone can write to it, sticky or not
	} {
		if got := Trusted(c.path); got != c.want {
			t.Errorf("Trusted(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestFind(t *testing.T) {
	useFS(t, machine(), 0)
	t.Setenv("PATH", "relative/bin:/home/u/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin")
	cases := []struct {
		name        string
		wantPath    string
		wantTrusted bool
	}{
		{"ps", "/usr/bin/ps", true},               // past the user's and Homebrew's copies
		{"docker", "/usr/bin/docker", true},       // past Homebrew's and Docker Desktop's link
		{"tmux", "/opt/homebrew/bin/tmux", false}, // only an untrusted copy
		{"missing", "", false},
		{"/usr/bin/docker", "/usr/bin/docker", true}, // a path is checked as given
		{"/opt/homebrew/bin/docker", "/opt/homebrew/bin/docker", false},
		{"/usr/share/notexec", "", false},
	}
	for _, c := range cases {
		path, trusted := Find(c.name)
		if path != c.wantPath || trusted != c.wantTrusted {
			t.Errorf("Find(%q) = %q, %v; want %q, %v", c.name, path, trusted, c.wantPath, c.wantTrusted)
		}
	}
}

func TestFindUnprivileged(t *testing.T) {
	useFS(t, machine(), 1000)
	t.Setenv("PATH", "/opt/homebrew/bin:/usr/bin")
	if path, trusted := Find("docker"); path != "docker" || !trusted {
		t.Errorf(`Find("docker") as a user = %q, %v; want "docker", true (PATH decides as before)`, path, trusted)
	}
	if got := Path("tmux"); got != "tmux" {
		t.Errorf(`Path("tmux") as a user = %q, want "tmux"`, got)
	}
	// Tool leaves the command to exec, which looks tmux up on the real PATH:
	// not finding it on the machine running the test is fine.
	cmd := Tool(context.Background(), "tmux", "ls")
	if (cmd.Err != nil && !errors.Is(cmd.Err, exec.ErrNotFound)) || cmd.SysProcAttr != nil || cmd.Args[0] != "tmux" {
		t.Errorf("Tool as a user changed the command: Args %q, Err %v, SysProcAttr %v", cmd.Args, cmd.Err, cmd.SysProcAttr)
	}
}

// useSudo sets the variables sudo sets, naming a user the stubbed lookup
// knows, or (set false) clears them.
func useSudo(t *testing.T, set bool) {
	t.Helper()
	old := lookupUser
	t.Cleanup(func() { lookupUser = old })
	lookupUser = func(name string) (*user.User, error) {
		if name != "someone" {
			return nil, errors.New("unknown user")
		}
		return &user.User{Username: "someone", HomeDir: "/home/someone"}, nil
	}
	for k, v := range map[string]string{"SUDO_UID": "1000", "SUDO_GID": "1000", "SUDO_USER": "someone"} {
		if !set {
			v = ""
		}
		t.Setenv(k, v)
	}
}

func TestToolAsRoot(t *testing.T) {
	useFS(t, machine(), 0)
	t.Setenv("PATH", "/opt/homebrew/bin:/usr/bin")
	ctx := context.Background()

	t.Run("trusted runs as root", func(t *testing.T) {
		useSudo(t, true)
		cmd := Tool(ctx, "docker", "ps")
		if cmd.Path != "/usr/bin/docker" || cmd.SysProcAttr != nil || cmd.Err != nil {
			t.Errorf("Tool(docker) = %q, SysProcAttr %v, Err %v; want /usr/bin/docker as root", cmd.Path, cmd.SysProcAttr, cmd.Err)
		}
		if !Available("docker") {
			t.Error("Available(docker) = false, want true")
		}
	})

	t.Run("untrusted runs as the sudo user", func(t *testing.T) {
		useSudo(t, true)
		cmd := Tool(ctx, "tmux", "ls")
		if cmd.Path != "/opt/homebrew/bin/tmux" || cmd.Err != nil {
			t.Fatalf("Tool(tmux) = %q, Err %v; want Homebrew's tmux", cmd.Path, cmd.Err)
		}
		if cmd.SysProcAttr == nil || cmd.SysProcAttr.Credential == nil || cmd.SysProcAttr.Credential.Uid != 1000 {
			t.Errorf("Tool(tmux) under sudo doesn't run as uid 1000: %+v", cmd.SysProcAttr)
		}
		if !Available("tmux") {
			t.Error("Available(tmux) under sudo = false, want true")
		}
	})

	t.Run("untrusted without sudo doesn't run", func(t *testing.T) {
		useSudo(t, false)
		cmd := Tool(ctx, "tmux", "ls")
		if !errors.Is(cmd.Err, ErrUntrusted) {
			t.Fatalf("Tool(tmux) as root without sudo: Err %v, want ErrUntrusted", cmd.Err)
		}
		if _, err := cmd.Output(); !errors.Is(err, ErrUntrusted) {
			t.Errorf("running it gave %v, want ErrUntrusted", err)
		}
		if Available("tmux") {
			t.Error("Available(tmux) as root without sudo = true, want false")
		}
	})

	t.Run("system tools come only from root's folders", func(t *testing.T) {
		useSudo(t, true)
		if cmd := Command("ps", "-p", "1"); cmd.Path != "/usr/bin/ps" {
			t.Errorf("Command(ps).Path = %q, want /usr/bin/ps", cmd.Path)
		}
		t.Setenv("PATH", "/opt/homebrew/bin")
		cmd := CommandContext(ctx, "ps", "-p", "1")
		if !errors.Is(cmd.Err, ErrUntrusted) {
			t.Errorf("CommandContext(ps) with only Homebrew's copy: Err %v, want ErrUntrusted", cmd.Err)
		}
		if cmd := Command("missing"); errors.Is(cmd.Err, ErrUntrusted) || !errors.Is(cmd.Err, exec.ErrNotFound) {
			t.Errorf("a program that isn't installed gives %v, want exec's own not-found error", cmd.Err)
		}
	})

	// A program Find doesn't find isn't handed to exec by name: exec would
	// search PATH again, checking nothing, and run as root a file that turned
	// executable in between.
	t.Run("not found isn't looked up again", func(t *testing.T) {
		useSudo(t, true)
		cmd := Tool(ctx, "missing", "ls")
		if !errors.Is(cmd.Err, exec.ErrNotFound) {
			t.Fatalf("Tool(missing) as root: Err %v, want exec.ErrNotFound", cmd.Err)
		}
		if _, err := cmd.Output(); !errors.Is(err, exec.ErrNotFound) {
			t.Errorf("running it gave %v, want exec.ErrNotFound", err)
		}
	})
}

// TestTrustedLive checks the real filesystem: a program in a temporary folder
// is never trusted, whoever runs the test.
func TestTrustedLive(t *testing.T) {
	dir := t.TempDir()
	// Whatever folder holds the temporary ones (root's own, as root), a
	// folder anyone may write to is never trusted.
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "tool")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if Trusted(p) {
		t.Errorf("Trusted(%q) = true for a file in a temporary folder", p)
	}
}

func TestRunAsEnvRuntimeDir(t *testing.T) {
	base := []string{"PATH=/usr/bin", "HOME=/var/root", "XDG_RUNTIME_DIR=/run/user/0"}
	has := func(env []string, want string) bool {
		for _, kv := range env {
			if kv == want {
				return true
			}
		}
		return false
	}
	runtimeDirs := func(env []string) (n int) {
		for _, kv := range env {
			if len(kv) >= 16 && kv[:16] == "XDG_RUNTIME_DIR=" {
				n++
			}
		}
		return n
	}

	linux := runAsEnv(base, "linux", 1000, "pat", "/home/pat")
	if !has(linux, "XDG_RUNTIME_DIR=/run/user/1000") || !has(linux, "HOME=/home/pat") || !has(linux, "USER=pat") || !has(linux, "LOGNAME=pat") {
		t.Errorf("linux env = %q, want the user's HOME, USER, LOGNAME and /run/user/1000", linux)
	}

	// macOS has no /run/user, and Podman fails outright when the variable
	// names a folder that doesn't exist: leave it out, inherited value too.
	darwin := runAsEnv(base, "darwin", 501, "pat", "/Users/pat")
	if n := runtimeDirs(darwin); n != 0 {
		t.Errorf("darwin env has %d XDG_RUNTIME_DIR entries, want none: %q", n, darwin)
	}
	if !has(darwin, "HOME=/Users/pat") || !has(darwin, "PATH=/usr/bin") {
		t.Errorf("darwin env = %q, want the user's HOME and the inherited PATH", darwin)
	}
}

// Nothing of root's environment but where programs are and how to show text
// reaches a process the user owns, who can read its environment.
func TestRunAsEnvLeavesOutRootsVariables(t *testing.T) {
	base := []string{"PATH=/usr/bin", "HOME=/root", "USER=root", "LANG=C.UTF-8", "LC_ALL=C", "TERM=xterm", "TZ=UTC",
		"AWS_SECRET_ACCESS_KEY=s3cr3t", "GITHUB_TOKEN=t0k3n", "SSH_AUTH_SOCK=/tmp/agent", "LD_PRELOAD=/x.so", "PATHX=1"}
	got := runAsEnv(base, "linux", 1000, "pat", "/home/pat")
	want := []string{"PATH=/usr/bin", "LANG=C.UTF-8", "LC_ALL=C", "TERM=xterm", "TZ=UTC",
		"HOME=/home/pat", "USER=pat", "LOGNAME=pat", "XDG_RUNTIME_DIR=/run/user/1000"}
	if !slices.Equal(got, want) {
		t.Errorf("runAsEnv = %q, want %q", got, want)
	}
}

// A program run as a user is in a session of its own, away from root's
// terminal, which the user could otherwise reach through it.
func TestRunAsOwnSession(t *testing.T) {
	cmd := exec.Command("true")
	RunAs(cmd, 1000, 1000, "pat", "/home/pat")
	if !cmd.SysProcAttr.Setsid {
		t.Error("RunAs leaves the program in root's session")
	}
}

// macOS takes at most 16 groups (kern.ngroups) and refuses more (EINVAL), so
// a user in 17 would have every program witr runs as them fail to start.
func TestGroupsOfCapsAtTheKernelsLimit(t *testing.T) {
	defer func(f func(string) ([]string, error)) { userGroups = f }(userGroups)
	var ids []string
	for g := 1; g <= 20; g++ {
		ids = append(ids, strconv.Itoa(g))
	}
	userGroups = func(string) ([]string, error) { return ids, nil }
	darwin := groupsOf("pat", 20, "darwin")
	if len(darwin) != 16 || darwin[0] != 20 {
		t.Errorf("darwin groups = %v, want 16 starting with the primary group 20", darwin)
	}
	if linux := groupsOf("pat", 20, "linux"); len(linux) != 20 {
		t.Errorf("linux groups = %v, want all 20", linux)
	}
}

// Podman fails in a folder its user can't enter, such as root's own.
func TestRunAsLeavesRootsFolder(t *testing.T) {
	cmd := exec.Command("true")
	RunAs(cmd, 1000, 1000, "pat", "/home/pat")
	if cmd.Dir != "/" {
		t.Errorf("RunAs starts the program in %q, want /", cmd.Dir)
	}
}

// A program run as a user gets the user's groups, as sudo -u gives them, not
// none: a docker socket is often reached through its group.
func TestRunAsKeepsGroups(t *testing.T) {
	defer func(f func(string) ([]string, error)) { userGroups = f }(userGroups)
	for _, tt := range []struct {
		ids  []string
		err  error
		want []uint32
	}{
		{[]string{"1000", "27", "998"}, nil, []uint32{1000, 27, 998}},
		{[]string{"27", "1000", "x"}, nil, []uint32{1000, 27}},
		{nil, errors.New("no such user"), []uint32{1000}},
	} {
		userGroups = func(string) ([]string, error) { return tt.ids, tt.err }
		cmd := exec.Command("true")
		RunAs(cmd, 1000, 1000, "pat", "/home/pat")
		if got := cmd.SysProcAttr.Credential.Groups; !slices.Equal(got, tt.want) {
			t.Errorf("groups %v (%v): got %v, want %v", tt.ids, tt.err, got, tt.want)
		}
	}
}

// A program that isn't there isn't searched for again at once, but is found
// when PATH changes.
func TestAvailableRemembersMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if Available("witre2e-late") {
		t.Fatal("found before it's there")
	}
	if err := os.WriteFile(filepath.Join(dir, "witre2e-late"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if Available("witre2e-late") {
		t.Error("searched for again within a moment")
	}
	missingMu.Lock()
	clear(missing)
	missingMu.Unlock()
	if os.Geteuid() != 0 && !Available("witre2e-late") {
		t.Error("not found later")
	}
}
