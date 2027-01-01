package proc

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// The kernel's records give the sockets lsof shows, of every kind, in the same
// words, and a socket that a child inherited is the same one in both.
func TestHeldSockets(t *testing.T) {
	keep := func(c interface{ Close() error }, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
	}
	listen := func(network, addr string) *net.TCPListener {
		l, err := net.Listen(network, addr)
		keep(l, err)
		return l.(*net.TCPListener)
	}
	four, both, six := listen("tcp4", "127.0.0.1:0"), listen("tcp", ":0"), listen("tcp6", "[::1]:0")
	keep(net.ListenTCP("tcp6", &net.TCPAddr{IP: net.ParseIP("fe80::1"), Zone: "lo0"}))
	keep(net.ListenPacket("udp4", "127.0.0.1:0"))
	keep(net.ListenPacket("udp", ":0"))
	keep(net.Dial("udp6", "[::1]:9"))
	port := func(l *net.TCPListener) string { return strconv.Itoa(l.Addr().(*net.TCPAddr).Port) }
	for _, dial := range []struct {
		to            *net.TCPListener
		network, addr string
	}{{four, "tcp4", "127.0.0.1:"}, {both, "tcp4", "127.0.0.1:"}, {six, "tcp6", "[::1]:"}} {
		for _, reset := range []bool{false, true} {
			client, err := net.Dial(dial.network, dial.addr+port(dial.to))
			keep(client, err)
			server, err := dial.to.Accept()
			keep(server, err)
			if reset { // which leaves the client's end without its flags
				_ = server.(*net.TCPConn).SetLinger(0)
				_ = server.Close()
				_ = client.SetReadDeadline(time.Now().Add(10 * time.Second))
				_, _ = client.Read(make([]byte, 1))
			}
		}
	}
	for _, s := range [][3]int{{syscall.AF_INET, syscall.SOCK_STREAM, 0}, {syscall.AF_INET, syscall.SOCK_DGRAM, syscall.IPPROTO_ICMP}, {syscall.AF_UNIX, syscall.SOCK_STREAM, 0}} {
		fd, err := syscall.Socket(s[0], s[1], s[2]) // one without a port yet, and two that are neither TCP nor UDP
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = syscall.Close(fd) })
	}

	child := exec.Command("/bin/sh", "-c", "read wait")
	stdin, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	inherited, err := four.File()
	if err != nil {
		t.Fatal(err)
	}
	child.ExtraFiles = []*os.File{inherited}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	_ = inherited.Close()
	t.Cleanup(func() { _ = stdin.Close(); _ = child.Wait() })

	pids := []int{os.Getpid(), child.Process.Pid}
	slices.Sort(pids)
	fromKernel, ok := kernelSockets(pids)
	if !ok || len(fromKernel) < 17 {
		t.Fatalf("the kernel gave %d sockets, %v", len(fromKernel), ok)
	}
	withoutKernelSockets(t)
	fromLsof, err := HeldSockets(pids...)
	if err != nil {
		t.Fatal(err)
	}
	// Each way has its own IDs; they group the same sockets.
	plain := func(socks []HeldSocket) []string {
		first := map[string]int{}
		var out []string
		for i, s := range socks {
			if _, seen := first[s.ID]; !seen {
				first[s.ID] = i
			}
			out = append(out, fmt.Sprintf("%+v socket %d", s.OpenPort, first[s.ID]))
		}
		return out
	}
	kernel, lsof := plain(fromKernel), plain(fromLsof)
	if !slices.Equal(kernel, lsof) {
		t.Errorf("the kernel's sockets\n%q\nlsof's\n%q", kernel, lsof)
	}
	shared := groupListeners(fromKernel)
	if !slices.ContainsFunc(fromKernel, func(s HeldSocket) bool {
		return s.PID == child.Process.Pid && slices.Equal(shared[s.ID], pids)
	}) {
		t.Errorf("the child's inherited listener isn't this process's: %v", shared)
	}
	// Those of every process have these too.
	all, err := HeldSockets()
	if err != nil || !slices.ContainsFunc(all, func(s HeldSocket) bool { return s.PID == os.Getpid() }) {
		t.Errorf("none of this process's sockets among %d of every process: %v", len(all), err)
	}
}
