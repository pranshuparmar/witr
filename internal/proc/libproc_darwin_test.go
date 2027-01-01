//go:build darwin

package proc

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
)

func TestReadDarwinIO(t *testing.T) {
	pid := os.Getpid()
	stats, err := readDarwinIO(pid)
	if err != nil {
		t.Fatalf("readDarwinIO(%d) error: %v", pid, err)
	}
	if stats == nil || stats.ReadOps != nil || stats.WriteOps != nil {
		t.Fatalf("stats = %+v, want the bytes, and no operations, which macOS doesn't count", stats)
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
	if err != nil || mem != nil || threads != 0 {
		t.Errorf("launchd as a user: %+v, %d, %v; want nothing and no error", mem, threads, err)
	}
	if stats, err := readDarwinIO(1); err != nil || stats != nil {
		t.Errorf("launchd's I/O as a user: %+v, %v; want nothing and no error", stats, err)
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
	// All of them, as on Linux: the report shows ten and says how many more
	// there are.
	if len(descs) != after {
		t.Errorf("descriptions = %d, want all %d", len(descs), after)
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

func TestExecutablePath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, procPIDPathInfoMaxSize)
	if got := executablePath(os.Getpid(), buf); filepath.Base(got) != filepath.Base(exe) {
		t.Errorf("executablePath(self) = %q, want %s", got, exe)
	}
	if got := executablePath(1, buf); got != "/sbin/launchd" {
		t.Errorf("executablePath(1) = %q, want /sbin/launchd (readable by anyone)", got)
	}
	if got := executablePath(-1, buf); got != "" {
		t.Errorf("executablePath(-1) = %q, want empty", got)
	}
}

// The process list names a process after the file it runs, not its argv[0],
// which ps reports as comm and a process can rewrite (F8: PM2's daemon was
// listed as ".pm2)").
func TestListProcessesNamesExecutable(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "30")
	cmd.Args[0] = "PM2 v7: God Daemon (/tmp/witr-test/.pm2)"
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	procs, err := ListProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if p.PID == cmd.Process.Pid {
			if p.Command != "sleep" {
				t.Errorf("listed as %q, want sleep", p.Command)
			}
			return
		}
	}
	t.Errorf("pid %d not listed", cmd.Process.Pid)
}

func TestArgvCommandLine(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"/bin/sleep", "30"}, "/bin/sleep 30"},
		{[]string{"title (rewritten)", "", ""}, "title (rewritten)"},
		{[]string{"/Applications/My App.app/Contents/MacOS/My App", "-psn"}, "/Applications/My App.app/Contents/MacOS/My App -psn"},
	} {
		if got := argvCommandLine(c.args); got != c.want {
			t.Errorf("argvCommandLine(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}

// The command line is the kernel's argv as is: ps would print a newline as
// "\012" and U+202E as "\040-.", so a name read two ways would differ (OUT-14).
func TestCommandLineFromKernelArgv(t *testing.T) {
	argv0 := "witr-test-a\u202eb\nc"
	cmd := exec.Command("/bin/sleep", "30")
	cmd.Args[0] = argv0
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	want := argv0 + " 30"

	p, err := ReadProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if p.Cmdline != want || p.Exe != "/bin/sleep" || p.Command != "sleep" {
		t.Errorf("ReadProcess: Cmdline %q, Exe %q, Command %q; want %q, /bin/sleep, sleep", p.Cmdline, p.Exe, p.Command, want)
	}

	procs, err := ListProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, lp := range procs {
		if lp.PID == cmd.Process.Pid {
			if lp.Cmdline != want {
				t.Errorf("ListProcesses: Cmdline %q, want %q", lp.Cmdline, want)
			}
			return
		}
	}
	t.Errorf("pid %d not listed", cmd.Process.Pid)
}

// Children in --tree come from the snapshot: named after the executable,
// like the ancestry, not after a rewritten argv[0].
func TestListProcessSnapshotNamesExecutable(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "30")
	cmd.Args[0] = "witr-test-title\u202eexe"
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	procs, err := ListProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if p.PID == cmd.Process.Pid {
			if p.Command != "sleep" {
				t.Errorf("snapshot names it %q, want sleep", p.Command)
			}
			return
		}
	}
	t.Errorf("pid %d not in the snapshot", cmd.Process.Pid)
}

// The mode is that of the file the process runs, whatever became of its path: a
// session of an sshd that an update has replaced is still one.
func TestExeMode(t *testing.T) {
	for _, tt := range []struct {
		name   string
		mode   fs.FileMode
		change func(bin string) error
	}{
		{"as it was", 0o755, func(string) error { return nil }},
		{"setuid", 0o755 | fs.ModeSetuid, func(string) error { return nil }},
		{"replaced", 0o711, func(bin string) error {
			copyExecutable(t, os.Args[0], bin+".new")
			return os.Rename(bin+".new", bin)
		}},
		{"deleted", 0o711 | fs.ModeSetuid, os.Remove},
		{"its folder gone", 0o711, func(bin string) error { return os.RemoveAll(filepath.Dir(bin)) }},
	} {
		bin := filepath.Join(t.TempDir(), "v1", "prog")
		if err := os.Mkdir(filepath.Dir(bin), 0o755); err != nil {
			t.Fatal(err)
		}
		copyExecutable(t, os.Args[0], bin)
		if err := os.Chmod(bin, tt.mode); err != nil {
			t.Fatal(err)
		}
		pid, end := startCopy(t, bin)
		if err := tt.change(bin); err != nil {
			t.Errorf("%s: %v", tt.name, err)
		}
		if mode, err := ExeMode(pid); err != nil || mode != tt.mode {
			t.Errorf("%s: ExeMode = %v, %v; want %v", tt.name, mode, err, tt.mode)
		}
		end()
		if _, err := ExeMode(pid); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: ExeMode once it exited: %v", tt.name, err)
		}
	}
	if os.Geteuid() != 0 {
		if _, err := ExeMode(1); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("launchd's, without root: %v", err)
		}
	} else if mode, err := ExeMode(1); err != nil || mode&0o111 == 0 {
		t.Errorf("launchd's, as root: %v, %v", mode, err)
	}
}

// startCopy runs bin, a copy of the test binary, until end is called.
func startCopy(t *testing.T, bin string) (pid int, end func()) {
	t.Helper()
	cmd := exec.Command(bin, "-test.run=^TestCopyHelper$")
	cmd.Env = append(os.Environ(), "WITR_COPY_HELPER=1")
	cmd.Dir = "/"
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
	end = func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}
	if line, _ := bufio.NewReader(stdout).ReadString('\n'); line != "ready\n" {
		end()
		t.Fatalf("%s didn't start: %q", bin, line)
	}
	return cmd.Process.Pid, end
}

func TestCopyHelper(*testing.T) {
	if os.Getenv("WITR_COPY_HELPER") == "" {
		return
	}
	fmt.Println("ready")
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// A program whose file was deleted keeps its name, whatever is in it, and is
// marked, alone as in a run over many processes.
func TestReadProcessDeletedExecutable(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var pids []int
	want := map[int]string{}
	for i, name := range []string{"plain", "made again", "folder gone", "tab\tbed", "esc\x1b[31m", `back\bslash`, `hex\x41`, "caret^A", "日本 é"} {
		dir := filepath.Join(base, strconv.Itoa(i))
		bin := filepath.Join(dir, name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		copyExecutable(t, os.Args[0], bin)
		pid, end := startCopy(t, bin)
		t.Cleanup(end)
		if p, err := ReadProcess(pid); err != nil || p.Exe != bin || p.ExeDeleted {
			t.Errorf("%q, still there: Exe = %q, ExeDeleted = %v, %v", name, p.Exe, p.ExeDeleted, err)
		}
		remove := os.Remove
		if name == "folder gone" {
			remove = func(string) error { return os.RemoveAll(dir) }
		}
		if err := remove(bin); err != nil {
			t.Fatal(err)
		}
		if name == "made again" {
			copyExecutable(t, os.Args[0], bin)
		}
		pids, want[pid] = append(pids, pid), bin
	}
	check := func(how string) {
		for _, pid := range pids {
			if p, err := ReadProcess(pid); err != nil || p.Exe != want[pid] || !p.ExeDeleted || p.Command != filepath.Base(want[pid]) {
				t.Errorf("%s: %q: Exe = %q, ExeDeleted = %v, Command = %q, %v", how, want[pid], p.Exe, p.ExeDeleted, p.Command, err)
			}
		}
	}
	check("alone")
	defer batch.Begin()()
	Prefetch(pids, false)
	check("in a run")
}

// Once the disk that a program is on was ejected by force, the kernel has no
// name for it. The first one it has is dyld's, which isn't the program.
func TestReadProcessOnEjectedDisk(t *testing.T) {
	dir := t.TempDir()
	image, disk := filepath.Join(dir, "disk.dmg"), filepath.Join(dir, "disk")
	if err := os.Mkdir(disk, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"create", "-quiet", "-size", "40m", "-fs", "HFS+", "-volname", "witr-test", image},
		{"attach", "-quiet", "-nobrowse", "-noautoopen", "-mountpoint", disk, image},
	} {
		if out, err := exec.Command("/usr/bin/hdiutil", args...).CombinedOutput(); err != nil {
			t.Skipf("no disk image here: %v: %s", err, out)
		}
	}
	eject := func() error { return exec.Command("/usr/bin/hdiutil", "detach", "-quiet", "-force", disk).Run() }
	t.Cleanup(func() { _ = eject() })
	bin := filepath.Join(disk, "prog")
	copyExecutable(t, os.Args[0], bin)
	pid, end := startCopy(t, bin)
	_ = syscall.Kill(pid, syscall.SIGSTOP) // or it would look for its own code there, over and over
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL); end() })
	if err := eject(); err != nil {
		t.Skip("the disk can't be ejected: ", err)
	}
	if p, err := ReadProcess(pid); err != nil || p.Exe != "" || p.ExeDeleted || p.Command != "prog" {
		t.Errorf("Exe = %q, ExeDeleted = %v, Command = %q, %v; want prog, of no known path", p.Exe, p.ExeDeleted, p.Command, err)
	}
}
