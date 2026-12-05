//go:build unix

package source

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// requireRootOwnedTmp skips a test that makes its folders in /tmp when /tmp,
// or a folder above it, isn't root's. In a Nix build sandbox / and /tmp belong
// to uid 65534 (root outside the sandbox), so witr rightly calls every folder
// below them changeable by others, and the test can't make one it trusts.
func requireRootOwnedTmp(t *testing.T) {
	t.Helper()
	tmp, err := filepath.EvalSymlinks("/tmp")
	if err != nil {
		t.Skipf("no /tmp: %v", err)
	}
	for d := tmp; ; d = filepath.Dir(d) {
		fi, err := os.Stat(d)
		if err != nil {
			t.Skipf("can't read %s: %v", d, err)
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Uid != 0 {
			t.Skipf("%s belongs to uid %d, not root (a build sandbox?), so witr trusts no folder below it", d, st.Uid)
		}
		if d == "/" {
			return
		}
	}
}

// witr connects only to a socket that is one and is its user's own, by the
// path the socket has once links are resolved.
func TestTmuxClientChecksTheSocket(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("checks the unprivileged rules")
	}
	requireRootOwnedTmp(t)
	dir, err := os.MkdirTemp("/tmp", "witre2e-tmux")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "default")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	real, err := filepath.EvalSymlinks(sock)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	connectsTo := func(socket string) string {
		cmd := tmuxClient(ctx, socket, "ls")
		if cmd == nil {
			return ""
		}
		if i := slices.Index(cmd.Args, "-S"); i >= 0 && i+1 < len(cmd.Args) {
			return cmd.Args[i+1]
		}
		return "?"
	}
	if got := connectsTo(sock); got != real {
		t.Errorf("tmuxClient(own socket) connects to %q, want %q", got, real)
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := connectsTo(file); got != "" {
		t.Errorf("tmuxClient connects to %q, a path that isn't a socket", got)
	}
	// A link is resolved once, and tmux gets the socket's own path, which a
	// later change of the link can't redirect.
	link := filepath.Join(dir, "link")
	if err := os.Symlink(sock, link); err != nil {
		t.Fatal(err)
	}
	if got := connectsTo(link); got != real {
		t.Errorf("tmuxClient(link) connects to %q, want the socket's path %q", got, real)
	}
	if got := connectsTo(filepath.Join(dir, "missing")); got != "" {
		t.Errorf("tmuxClient connects to %q, a socket that isn't there", got)
	}
	// A folder on the path that others may change: its entries can be
	// swapped between the check and tmux's connect.
	open := filepath.Join(dir, "open")
	if err := os.Mkdir(open, 0o700); err != nil {
		t.Fatal(err)
	}
	l2, err := net.Listen("unix", filepath.Join(open, "s"))
	if err != nil {
		t.Fatal(err)
	}
	defer l2.Close()
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	if got := connectsTo(filepath.Join(open, "s")); got != "" {
		t.Errorf("tmuxClient connects to %q, in a folder anyone can change", got)
	}
}

func TestHeldBy(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the folders are root's")
	}
	requireRootOwnedTmp(t)
	me := os.Geteuid()
	base, err := os.MkdirTemp("/tmp", "witre2e-held")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	base, err = filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name string, mode os.FileMode) string {
		p := filepath.Join(base, name)
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	open, sticky, mine := mk("open", 0o777), mk("sticky", 0o777|os.ModeSticky), mk("mine", 0o700)
	inSticky := filepath.Join(sticky, "mine")
	if err := os.Mkdir(inSticky, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path  string
		owner int
		want  bool
	}{
		{filepath.Join(mine, "s"), me, true},
		{filepath.Join(inSticky, "s"), me, true},
		{filepath.Join(open, "s"), me, false},
		{filepath.Join(mine, "s"), me + 1, false}, // the folder isn't the owner's
		{mine + "/../mine/s", me, false},
		{"mine/s", me, false},
	}
	for _, tt := range tests {
		if got := heldBy(tt.path, tt.owner); got != tt.want {
			t.Errorf("heldBy(%q, %d) = %v, want %v", tt.path, tt.owner, got, tt.want)
		}
	}
	// A link on the path is not a folder: it may be pointed elsewhere.
	link := filepath.Join(base, "link")
	if err := os.Symlink(mine, link); err != nil {
		t.Fatal(err)
	}
	if heldBy(filepath.Join(link, "s"), me) {
		t.Error("heldBy accepts a path through a link")
	}
}

// A socket in a folder anyone can write to, without the sticky bit, could be
// swapped between witr's check and tmux's connect, so witr doesn't ask that
// server: the description shows the session id from TMUX and names the folder.
func TestTmuxSocketInOpenFolder(t *testing.T) {
	requireRootOwnedTmp(t)
	base, err := os.MkdirTemp("/tmp", "witre2e-open")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	if base, err = filepath.EvalSymlinks(base); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(base, 0o777); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(base, "s")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	if dir := tmuxOpenFolder(sock); dir != base {
		t.Errorf("tmuxOpenFolder(%q) = %q, want %q", sock, dir, base)
	}
	if dir, held := openFolder(sock, os.Geteuid()); held || dir != base {
		t.Errorf("openFolder(%q) = %q, %v, want %q, false", sock, dir, held, base)
	}
	src := &model.Source{Type: model.SourceShell, Name: "bash"}
	enrichMultiplexer(src, []model.Process{
		{PID: 1, Command: "init"},
		{PID: 10, Command: "tmux"},
		{PID: 11, Command: "sh", Env: []string{"TMUX=" + sock + ",10,5"}},
	})
	if want := "tmux session $5, name not read: other users can change " + base; src.Description != want {
		t.Errorf("Description = %q, want %q", src.Description, want)
	}
	// The usual socket, in a folder only its owner can change, isn't refused.
	if err := os.Chmod(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if dir := tmuxOpenFolder(sock); dir != "" {
		t.Errorf("tmuxOpenFolder in a private folder = %q, want none", dir)
	}
}
