//go:build unix

package source

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// witr connects only to a socket that is one and is its user's own.
func TestTmuxClientChecksTheSocket(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("checks the unprivileged rules")
	}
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
	ctx := context.Background()
	if tmuxClient(ctx, sock, "-S", sock, "ls") == nil {
		t.Error("tmuxClient refused the user's own socket")
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if tmuxClient(ctx, file, "-S", file, "ls") != nil {
		t.Error("tmuxClient connects to a path that isn't a socket")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(sock, link); err != nil {
		t.Fatal(err)
	}
	if tmuxClient(ctx, link, "-S", link, "ls") != nil {
		t.Error("tmuxClient follows a symlink to a socket")
	}
	if tmuxClient(ctx, filepath.Join(dir, "missing"), "ls") != nil {
		t.Error("tmuxClient connects to a socket that isn't there")
	}
}
