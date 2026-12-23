//go:build !windows

package target

import (
	"bufio"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// TestHelperForkServer is the server TestOrphanedWorkersLive runs: a master
// that opens a port and starts workers holding it, and those workers.
func TestHelperForkServer(t *testing.T) {
	switch os.Getenv("WITR_TEST_FORK_SERVER") {
	case "master":
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		f, err := l.(*net.TCPListener).File()
		if err != nil {
			t.Fatal(err)
		}
		line := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
		for range 3 {
			w := exec.Command(os.Args[0], "-test.run=^TestHelperForkServer$")
			w.Env = append(os.Environ(), "WITR_TEST_FORK_SERVER=worker")
			w.ExtraFiles = []*os.File{f}
			if err := w.Start(); err != nil {
				t.Fatal(err)
			}
			line += " " + strconv.Itoa(w.Process.Pid)
		}
		_, _ = os.Stdout.WriteString(line + "\n")
		time.Sleep(time.Minute)
	case "worker":
		time.Sleep(time.Minute)
	}
}

// A server whose master was killed is one answer on its port, not a list of
// the workers it left; with the master running, the answer is the master.
func TestOrphanedWorkersLive(t *testing.T) {
	master := exec.Command(os.Args[0], "-test.run=^TestHelperForkServer$")
	master.Env = append(os.Environ(), "WITR_TEST_FORK_SERVER=master")
	out, err := master.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := master.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	var workers []int
	t.Cleanup(func() {
		_ = master.Process.Kill()
		for _, pid := range workers {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	fields := strings.Fields(line)
	if err != nil || len(fields) != 4 {
		t.Fatalf("the server printed %q, %v", line, err)
	}
	for _, s := range fields[1:] {
		pid, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		workers = append(workers, pid)
	}
	slices.Sort(workers)
	port := model.Target{Type: model.TargetPort, Value: fields[0]}

	pids, err := Resolve(port, false)
	if err != nil || !slices.Equal(pids, []int{master.Process.Pid}) {
		t.Errorf("with the master running: %v, %v, want the master, %d", pids, err, master.Process.Pid)
	}

	_ = master.Process.Kill()
	_ = master.Wait()
	pids, err = Resolve(port, false)
	if err != nil || !slices.Equal(pids, workers) {
		t.Fatalf("with the master killed: %v, %v, want its workers, %v", pids, err, workers)
	}
	groups := Group(port, pids)
	if len(groups) != 1 || !groups[0].SharesSocket || groups[0].Process.PID != workers[0] || len(groups[0].Under) != 2 {
		t.Errorf("with the master killed: %s (%+v), want one answer, %d with the other two", groupsText(groups), groups, workers[0])
	}
}
