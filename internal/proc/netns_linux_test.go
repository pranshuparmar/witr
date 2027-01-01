//go:build linux

package proc

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// TestListenHelper isn't a test: TestOwnNetworkSockets runs it in a network
// of its own, where it listens until its input closes.
func TestListenHelper(t *testing.T) {
	if os.Getenv("WITR_TEST_LISTEN") == "" {
		t.Skip("a helper of TestOwnNetworkSockets")
	}
	l, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("port %d\n", l.Addr().(*net.TCPAddr).Port)
	_, _ = os.Stdin.Read(make([]byte, 1))
}

// listenInOwnNetwork starts a process listening on every interface of a
// network of its own, and returns its PID and port.
func listenInOwnNetwork(t *testing.T) (pid, port int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestListenHelper$")
	cmd.Env = append(os.Environ(), "WITR_TEST_LISTEN=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET}
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Skipf("can't make a network namespace here: %v", err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = cmd.Wait() })
	line, _ := bufio.NewReader(out).ReadString('\n')
	port, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "port ")))
	if err != nil {
		t.Skipf("the helper didn't listen: %q", line)
	}
	return cmd.Process.Pid, port
}

// A container's sockets aren't in /proc/net: they're read from its own
// network and marked, and stay out of this machine's ports.
func TestOwnNetworkSockets(t *testing.T) {
	pid, port := listenInOwnNetwork(t)
	p, err := ReadProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Sockets) != 1 || p.Sockets[0].Port != port || p.Sockets[0].State != "LISTEN" || !p.Sockets[0].OwnNetwork {
		t.Errorf("Sockets = %+v, want one listener on %d in its own network", p.Sockets, port)
	}
	held := func(ports []model.OpenPort) bool {
		return slices.ContainsFunc(ports, func(o model.OpenPort) bool { return o.PID == pid && o.Port == port })
	}
	if !held(ListOwnNetworkPorts()) {
		t.Errorf("ListOwnNetworkPorts lacks port %d of %d", port, pid)
	}
	if !held(OwnNetworkListeners(port)) {
		t.Errorf("OwnNetworkListeners(%d) lacks %d", port, pid)
	}
	here, err := ListOpenPorts()
	if err != nil || held(here) {
		t.Errorf("ListOpenPorts has port %d of %d, which isn't this machine's (%v)", port, pid, err)
	}
}

func TestListenerOn(t *testing.T) {
	tests := []struct {
		name   string
		socket model.Socket
		want   bool
	}{
		{"a TCP listener", model.Socket{Port: 80, Protocol: "TCP", State: "LISTEN"}, true},
		{"a listener on another port", model.Socket{Port: 81, Protocol: "TCP", State: "LISTEN"}, false},
		{"a connection from the port", model.Socket{Port: 80, Protocol: "TCP", State: "ESTABLISHED", RemotePort: 9}, false},
	}
	for _, tt := range tests {
		if got := listenerOn(80)(tt.socket); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A process in witr's network reads as before, unmarked.
func TestSameNetworkSockets(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	socketCacheMu.Lock()
	socketCache = nil
	socketCacheMu.Unlock()
	port := l.Addr().(*net.TCPAddr).Port
	i := slices.IndexFunc(processSockets(os.Getpid()), func(s model.Socket) bool { return s.Port == port })
	if i < 0 || processSockets(os.Getpid())[i].OwnNetwork {
		t.Errorf("port %d of this process: index %d, want it unmarked", port, i)
	}
}

// Only a process with a controlling terminal can be typed into.
func TestNoTerminal(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	if p, err := ReadProcess(cmd.Process.Pid); err != nil || !p.NoTerminal {
		t.Errorf("a process in a new session: NoTerminal %v, %v; want true", p.NoTerminal, err)
	}
}

// witr's own network is looked at once, not once for every process.
func TestOwnNetworkAskedOnce(t *testing.T) {
	old := networkOf
	t.Cleanup(func() { networkOf = old })
	asked := 0
	networkOf = func(pid int) uint64 {
		if pid == os.Getpid() {
			asked++
		}
		return 1
	}
	if OwnNetworkListeners(1); asked > 2 { // for itself, and as one of the processes
		t.Errorf("asked %d times", asked)
	}
	asked = 0
	end := batch.Begin()
	defer end()
	for range 3 {
		inOwnNetwork(1)
	}
	if asked != 1 {
		t.Errorf("a run asked %d times", asked)
	}
}
