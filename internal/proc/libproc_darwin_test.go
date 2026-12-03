//go:build darwin

package proc

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestReadDarwinIO(t *testing.T) {
	pid := os.Getpid()
	stats, err := readDarwinIO(pid)
	if err != nil {
		t.Fatalf("readDarwinIO(%d) error: %v", pid, err)
	}
	if stats.ReadBytes == 0 && stats.WriteBytes == 0 {
		t.Log("disk I/O counters are zero; process likely idle")
	}
}

// Release builds have no cgo, so these must come from the direct proc_info
// call: before, they were always zero there.
func TestReadDarwinTaskInfo(t *testing.T) {
	mem, threads, err := readDarwinTaskInfo(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if mem.RSS == 0 || mem.VMS < mem.RSS || mem.RSSMB <= 0 {
		t.Errorf("implausible memory: %+v", mem)
	}
	if threads < 1 {
		t.Errorf("threads = %d, want at least 1", threads)
	}
}

func TestReadDarwinTaskInfoUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read launchd")
	}
	mem, threads, err := readDarwinTaskInfo(1)
	if err != nil || mem.RSS != 0 || threads != 0 {
		t.Errorf("launchd as a user: %+v, %d, %v; want blank and no error", mem, threads, err)
	}
}

// A process with more descriptors than the first buffer holds is counted in
// full: the old code stopped at 256.
func TestReadDarwinFDsCountsAll(t *testing.T) {
	before, _, err := readDarwinFDs(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	var fds []int
	for range 300 {
		fd, err := syscall.Dup(0)
		if err != nil {
			t.Skipf("dup: %v", err)
		}
		fds = append(fds, fd)
	}
	defer func() {
		for _, fd := range fds {
			_ = syscall.Close(fd)
		}
	}()
	after, descs, err := readDarwinFDs(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if after < before+300 {
		t.Errorf("descriptor count %d after opening 300 more than %d", after, before)
	}
	if len(descs) != 10 {
		t.Errorf("descriptions = %d, want the first 10", len(descs))
	}
}

func TestDescribeSocket(t *testing.T) {
	cases := []struct {
		family int
		addr   syscall.Sockaddr
		want   string
	}{
		{syscall.AF_INET, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}, "127.0.0.1:%d -> 0.0.0.0:0"},
		{syscall.AF_INET6, &syscall.SockaddrInet6{Addr: [16]byte{15: 1}}, "[::1]:%d -> [::]:0"},
	}
	for _, c := range cases {
		fd, err := syscall.Socket(c.family, syscall.SOCK_STREAM, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = syscall.Close(fd) }()
		if err := syscall.Bind(fd, c.addr); err != nil {
			t.Skipf("bind: %v", err)
		}
		if err := syscall.Listen(fd, 1); err != nil {
			t.Fatal(err)
		}
		sa, err := syscall.Getsockname(fd)
		if err != nil {
			t.Fatal(err)
		}
		port := 0
		switch a := sa.(type) {
		case *syscall.SockaddrInet4:
			port = a.Port
		case *syscall.SockaddrInet6:
			port = a.Port
		}
		buf := make([]byte, sizeofSocketFDInfo)
		if err := pidFDInfo(os.Getpid(), fd, procPIDFDSocketInfo, buf); err != nil {
			t.Fatal(err)
		}
		if got, want := describeSocket(buf), fmt.Sprintf(c.want, port); got != want {
			t.Errorf("describeSocket = %q, want %q", got, want)
		}
	}

	// Other families fall back to the plain "(socket)" label.
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.Close(fds[0]); _ = syscall.Close(fds[1]) }()
	buf := make([]byte, sizeofSocketFDInfo)
	if err := pidFDInfo(os.Getpid(), fds[0], procPIDFDSocketInfo, buf); err != nil {
		t.Fatal(err)
	}
	if got := describeSocket(buf); got != "" {
		t.Errorf("unix socket described as %q, want the fallback", got)
	}
}

func TestReadVnodeInfoPath(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "witr-vnode")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := readVnodeInfo(os.Getpid(), int(f.Fd()), make([]byte, sizeofVnodeFDInfoWithPath))
	if err != nil {
		t.Fatal(err)
	}
	if v.vtype != vnodeTypeRegular || !strings.HasSuffix(v.path, f.Name()[strings.LastIndex(f.Name(), "/"):]) {
		t.Errorf("vnode info %+v for %s", v, f.Name())
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	if v.ino != st.Ino || v.dev != uint64(uint32(st.Dev)) {
		t.Errorf("dev/ino %d/%d, want %d/%d", v.dev, v.ino, uint32(st.Dev), st.Ino)
	}
	if v.openFlags&(openFlagRead|openFlagWrite) != openFlagRead|openFlagWrite {
		t.Errorf("open flags %#x, want read and write", v.openFlags)
	}
}
