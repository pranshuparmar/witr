//go:build unix

package source

import (
	"context"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The tmux and supervisord sockets and the pm2 home come from a process's
// environment or title, so none is looked at where witr may not look.
func TestPathsOfProcessesNotLookedAt(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "witr") // a socket's path must be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock, pids := filepath.Join(dir, "sock"), filepath.Join(dir, "pids")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := os.Mkdir(pids, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pids, "web-3.pid"), []byte("6132"), 0o644); err != nil {
		t.Fatal(err)
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}

	var asked []string
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	mayLook = func(path string) bool { asked = append(asked, path); return false }
	if tmuxClient(context.Background(), sock, "ls") != nil || tmuxOpenFolder(sock) != "" || ownedBy(sock, me.Username) || pm2AppID(dir, 6132) != "" {
		t.Error("a path witr may not look at was used")
	}
	if want := []string{sock, sock, sock, pids}; !slices.Equal(asked, want) {
		t.Errorf("asked about %q, want %q", asked, want)
	}
}

// A root process called sshd that runs a program on another user's disk isn't
// the system's, and its program isn't looked at.
func TestProgramModeOthersDisk(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := model.Process{PID: os.Getpid(), User: "root", Command: "sshd", Exe: exe}
	if !isSystemSSHD(p) {
		t.Fatal("a root process whose program isn't setuid: want the system's")
	}
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	mayLook = func(path string) bool { return path != exe }
	if mode, err := programMode(p); err == nil || isSystemSSHD(p) {
		t.Errorf("programMode = %v, %v; want no look at it, and not the system's", mode, err)
	}
}
