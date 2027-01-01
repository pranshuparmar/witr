package proc

import (
	"bufio"
	"io"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// TestHelperReaper is what TestLeftWorkersLive runs: a small init, a server it
// starts, which stays in its session, and the server's workers.
func TestHelperReaper(t *testing.T) {
	role := os.Getenv("WITR_TEST_REAPER")
	if role == "" {
		t.Skip("run by TestLeftWorkersLive")
	}
	start := func(role string, files ...*os.File) *exec.Cmd {
		c := exec.Command(os.Getenv("WITR_TEST_BINARY"), "-test.run=^TestHelperReaper$")
		c.Env = append(os.Environ(), "WITR_TEST_REAPER="+role)
		c.Stdout, c.ExtraFiles = os.Stdout, files
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	startWorkers := func(network, address string) {
		l, err := net.Listen(network, address)
		if err != nil {
			t.Fatal(err)
		}
		f, err := l.(interface{ File() (*os.File, error) }).File()
		if err != nil {
			t.Fatal(err)
		}
		line := "workers"
		for range 3 {
			line += " " + strconv.Itoa(start("worker", f).Process.Pid)
		}
		_, _ = os.Stdout.WriteString(line + "\n")
	}
	switch role {
	case "init":
		if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
			_, _ = os.Stdout.WriteString("can't adopt orphans: " + err.Error() + "\n")
			return
		}
		_ = start(os.Getenv("WITR_TEST_SERVER")).Wait()
		_, _ = os.Stdout.WriteString("exited\n")
	case "tcp":
		startWorkers("tcp", "127.0.0.1:0")
	case "unix":
		startWorkers("unix", os.Getenv("WITR_TEST_SOCKET"))
	case "init-with-socket":
		startWorkers("tcp", "127.0.0.1:0")
		_, _ = os.Stdout.WriteString("exited\n")
	}
	time.Sleep(time.Minute)
}

// Workers whose server was killed are orphans also when a container's small
// init adopted them, in whose session the server ran: nothing but the socket
// they share tells them from programs the init started. An init that holds the
// socket itself started them.
func TestLeftWorkersLive(t *testing.T) {
	// A socket table another test has just read lacks these servers' sockets.
	ttl := socketCacheTTL
	socketCacheTTL = 0
	t.Cleanup(func() { socketCacheTTL = ttl })
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, init, server string
		exited             bool
		left               int
	}{
		{"TCP", "init", "tcp", true, 2},
		{"Unix", "init", "unix", true, 2},
		{"the init's own socket", "init-with-socket", "", false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tini := filepath.Join(t.TempDir(), "tini")
			if err := os.Symlink(exe, tini); err != nil {
				t.Fatal(err)
			}
			c := exec.Command(tini, "-test.run=^TestHelperReaper$")
			c.Env = append(os.Environ(), "WITR_TEST_REAPER="+tt.init, "WITR_TEST_SERVER="+tt.server, "WITR_TEST_BINARY="+exe,
				"WITR_TEST_SOCKET="+filepath.Join(t.TempDir(), "s"))
			out, err := c.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := c.Start(); err != nil {
				t.Fatal(err)
			}
			var workers []int
			t.Cleanup(func() {
				for _, pid := range append(workers, c.Process.Pid) {
					_ = syscall.Kill(pid, syscall.SIGKILL)
				}
				_, _ = io.Copy(io.Discard, out)
				_ = c.Wait()
			})
			lines := bufio.NewScanner(out)
			for lines.Scan() && lines.Text() != "exited" {
				if strings.HasPrefix(lines.Text(), "can't adopt orphans") {
					t.Skip(lines.Text()) // QEMU's user emulation has no PR_SET_CHILD_SUBREAPER
				}
				pids, ok := strings.CutPrefix(lines.Text(), "workers ")
				if !ok {
					t.Fatalf("the server printed %q", lines.Text())
				}
				for _, s := range strings.Fields(pids) {
					pid, err := strconv.Atoi(s)
					if err != nil {
						t.Fatal(err)
					}
					workers = append(workers, pid)
				}
				if tt.server != "" {
					server, err := ReadProcess(workers[0])
					if err != nil {
						t.Fatal(err)
					}
					_ = syscall.Kill(server.PPID, syscall.SIGKILL)
				}
			}
			if len(workers) != 3 {
				t.Fatalf("workers %v, want three", workers)
			}
			for _, pid := range workers {
				chain, err := ResolveAncestry(pid)
				if err != nil || len(chain) < 2 {
					t.Fatalf("ancestry of %d: %v, %v", pid, chain, err)
				}
				if parent := chain[len(chain)-2]; parent.PID != c.Process.Pid {
					t.Fatalf("worker %d is below %s (pid %d), want the init, %d", pid, parent.Command, parent.PID, c.Process.Pid)
				}
				if p := chain[len(chain)-1]; p.ParentExited != tt.exited || p.LeftWorkers != tt.left {
					t.Errorf("worker %d: ParentExited %v, LeftWorkers %d, want %v, %d", pid, p.ParentExited, p.LeftWorkers, tt.exited, tt.left)
				}
			}
		})
	}
}

// A PID 1 that may have opened the workers' socket and closed it didn't when
// another program than its own forked them: a run of a program has a stack
// address of its own, which what it forks keeps.
func TestForkedBelow(t *testing.T) {
	defer func(f func(int) string) { stackStart = f }(stackStart)
	for _, tt := range []struct {
		name   string
		stacks map[int]string
		want   bool
	}{
		{"nginx's workers below gunicorn", map[int]string{1: "100", 11: "200", 12: "200"}, true},
		{"PID 1's own workers", map[int]string{1: "100", 11: "100", 12: "100"}, false},
		{"programs run one by one", map[int]string{1: "100", 11: "200", 12: "300"}, false},
		{"PID 1 can't be read", map[int]string{11: "200", 12: "200"}, false},
		{"none can be read", nil, false},
	} {
		stackStart = func(pid int) string { return tt.stacks[pid] }
		if got := forkedBelow(model.Process{PID: 11}, model.Process{PID: 1}, []int{12}); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestStackStart(t *testing.T) {
	c := exec.Command("sleep", "60")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	stat, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		t.Fatal(err)
	}
	own := stackStart(os.Getpid())
	if own == "" || !strings.Contains(string(stat), " "+own+" ") {
		t.Errorf("own stack %q isn't in %s", own, stat)
	}
	child := stackStart(c.Process.Pid)
	for end := time.Now().Add(5 * time.Second); child == "" && time.Now().Before(end); child = stackStart(c.Process.Pid) {
		time.Sleep(time.Millisecond) // the kernel is still loading the program
	}
	if child == "" || child == own {
		t.Errorf("a program just run has the stack address %q, its parent %q", child, own)
	}
}

func TestUnixListeners(t *testing.T) {
	const table = `Num       RefCount Protocol Flags    Type St Inode Path
0000000000000000: 00000002 00000000 00010000 0001 01 23510 /run/php/php-fpm.sock
0000000000000000: 00000002 00000000 00010000 0001 01 23511 @abstract name
0000000000000000: 00000003 00000000 00000000 0001 03 23512 /run/php/php-fpm.sock
0000000000000000: 00000003 00000000 00000000 0001 03 23513
`
	if got := slices.Sorted(maps.Keys(unixListeners(table))); !slices.Equal(got, []string{"23510", "23511"}) {
		t.Errorf("unixListeners = %v, want the two that accept connections", got)
	}
}

// A program without a socket shares none with the others of its name, so
// nobody is asked for theirs: a hundred shells each ask about the other 99.
func TestListenerHoldersWithoutSocket(t *testing.T) {
	c := exec.Command("sleep", "60")
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	gone := 1 << 22 // above the highest PID, so its sockets can't be read
	if holders, unknown := listenerHolders(model.Process{PID: c.Process.Pid}, []int{gone}); holders != nil || unknown != nil {
		t.Errorf("holders %v, unknown %v; want none asked", holders, unknown)
	}
}
