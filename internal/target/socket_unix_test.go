//go:build !windows

package target

import (
	"bufio"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// shortTempDir is a temporary folder whose sockets' names fit in a
// sockaddr_un (104 bytes on macOS and FreeBSD, 108 on Linux).
func shortTempDir(t *testing.T) string {
	dir := t.TempDir()
	if len(dir) <= 60 {
		return dir
	}
	dir, err := os.MkdirTemp("/tmp", "witr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// TestSocketHelperProcess, run by startSocketHelper, binds rel.sock by a
// relative name from the folder it's given and connects to abs.sock there as
// a client, then waits for its stdin to close.
func TestSocketHelperProcess(t *testing.T) {
	dir := os.Getenv("WITR_SOCKET_HELPER")
	if dir == "" {
		t.Skip("helper process only")
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("unix", "rel.sock")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := net.Dial("unix", filepath.Join(dir, "abs.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if _, err := os.Stdout.WriteString("ready\n"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, os.Stdin); close(done) }()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
	}
}

func startSocketHelper(t *testing.T, dir string) int {
	cmd := exec.Command(os.Args[0], "-test.run=^TestSocketHelperProcess$")
	cmd.Env = append(os.Environ(), "WITR_SOCKET_HELPER="+dir)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close(); _ = cmd.Wait() })
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || line != "ready\n" {
		_ = cmd.Process.Kill()
		t.Fatalf("socket helper: %q, %v", line, err)
	}
	return cmd.Process.Pid
}

// R5: a Unix socket's holders are the processes whose sockets are bound to
// it (a server, with the connections it accepted), found whether it was
// bound by an absolute name or a relative one, and by any spelling of its
// path. A client is not a holder.
func TestResolveFileUnixSocket(t *testing.T) {
	dir := shortTempDir(t)
	l, err := net.Listen("unix", filepath.Join(dir, "abs.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	child := startSocketHelper(t, dir)
	self := os.Getpid()

	real, err := filepath.EvalSymlinks(dir) // macOS: /tmp is /private/tmp
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range slices.Compact([]string{dir, real}) {
		for _, c := range []struct {
			name string
			want int
		}{{"abs.sock", self}, {"rel.sock", child}} {
			got, err := ResolveFile(filepath.Join(d, c.name))
			if err != nil || !slices.Equal(got, []int{c.want}) {
				t.Errorf("ResolveFile(%s) = %v, %v; want [%d]", filepath.Join(d, c.name), got, err, c.want)
			}
		}
	}
}
