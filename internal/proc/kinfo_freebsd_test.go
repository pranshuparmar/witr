//go:build freebsd

package proc

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func kinfoProc(pid int, comm string) []byte {
	rec := make([]byte, kiProcSize)
	binary.NativeEndian.PutUint32(rec, kiProcSize)
	binary.NativeEndian.PutUint32(rec[kiPIDOff:], uint32(pid))
	copy(rec[kiCommOff:kiCommOff+kiCommLen-1], comm)
	return rec
}

func TestParseKinfoProcNames(t *testing.T) {
	buf := append(kinfoProc(10, "witre2e two"), kinfoProc(11, "bad\xff\xfe\ttab\n")...)
	names, err := parseKinfoProcNames(buf)
	if err != nil || names[10] != "witre2e two" || names[11] != "bad\xff\xfe\ttab\n" {
		t.Errorf("parseKinfoProcNames = %v, %v", names, err)
	}
	short := kinfoProc(12, "x")
	binary.NativeEndian.PutUint32(short, 768)
	if _, err := parseKinfoProcNames(short); err == nil {
		t.Error("a kinfo_proc of another size was read")
	}
}

func kinfoFile(fd int, path string) []byte {
	size := (kfPathOff + len(path) + 1 + 7) &^ 7
	rec := make([]byte, size)
	binary.NativeEndian.PutUint32(rec, uint32(size))
	binary.NativeEndian.PutUint32(rec[kfFDOff:], uint32(int32(fd)))
	copy(rec[kfPathOff:], path)
	return rec
}

// kernCwdRecord is kern.proc.cwd's record: path "" where the name cache has
// no name for the directory, attrs whether the kernel could read its
// attributes, nlink its link count.
func kernCwdRecord(path string, attrs bool, nlink uint64) []byte {
	rec := kinfoFile(kfFDTypeCWD, path)
	if attrs {
		binary.NativeEndian.PutUint16(rec[kfStatusOff:], kfAttrValid)
	}
	binary.NativeEndian.PutUint64(rec[kfFileNlinkOff:], nlink)
	return rec
}

func TestCwdFromRecord(t *testing.T) {
	for _, tc := range []struct {
		name string
		rec  []byte
		want string
	}{
		{"named", kernCwdRecord("/home/witre2e", true, 2), "/home/witre2e"},
		{"removed after the process went there", kernCwdRecord("", true, 0), "(deleted)"},
		{"not in the name cache", kernCwdRecord("", true, 2), ""},
		{"attributes unreadable", kernCwdRecord("", false, 0), ""},
		{"not the working directory", kinfoFile(3, "/home/witre2e"), ""},
		{"truncated", kernCwdRecord("", true, 0)[:kfPathOff], ""},
	} {
		if got := cwdFromRecord(tc.rec); got != tc.want {
			t.Errorf("%s: cwdFromRecord = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestKernelCwdDeleted runs a child in a directory and removes it: the
// kernel then has no name for it, and witr says it was deleted.
func TestKernelCwdDeleted(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "60")
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	if got := kernelCwd(cmd.Process.Pid); got != dir {
		t.Errorf("before removal: kernelCwd = %q, want %q", got, dir)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if got := kernelCwd(cmd.Process.Pid); got != "(deleted)" {
		t.Errorf("after removal: kernelCwd = %q, want %q", got, "(deleted)")
	}
}

func TestCountDescriptors(t *testing.T) {
	var buf []byte
	for _, fd := range []int{kfFDTypeText, kfFDTypeCWD, -2, -3, 0, 1, 2, 7} {
		buf = append(buf, kinfoFile(fd, "/some/path")...)
	}
	if n := countDescriptors(buf); n != 4 {
		t.Errorf("countDescriptors = %d, want 4 (text, cwd, root and jail aren't descriptors)", n)
	}
}

func TestKernelReadersLive(t *testing.T) {
	pid := os.Getpid()
	exe, _ := os.Executable()
	if got, err := kernelExe(pid); got != exe || err != nil {
		t.Errorf("kernelExe = %q, %v; want %q", got, err, exe)
	}
	wd, _ := os.Getwd()
	if got := kernelCwd(pid); got != wd {
		t.Errorf("kernelCwd = %q, want %q", got, wd)
	}
	if args, err := kernelArgs(pid); err != nil || strings.Join(args, " ") != strings.Join(os.Args, " ") {
		t.Errorf("kernelArgs = %q, %v; want %q", args, err, os.Args)
	}
	var rl unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NOFILE, &rl); err != nil {
		t.Fatal(err)
	}
	if got, ok := kernelFDLimit(pid); !ok || (rl.Cur != rlimInfinity && got != uint64(rl.Cur)) {
		t.Errorf("kernelFDLimit = %d, %v; want %d", got, ok, rl.Cur)
	}
	if n, ok := kernelFDCount(pid); !ok || n < 3 {
		t.Errorf("kernelFDCount = %d, %v; want at least stdin, stdout and stderr", n, ok)
	}
	names, err := kernelNames()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Base(exe); !strings.HasPrefix(want, names[pid]) || names[pid] == "" {
		t.Errorf("kernelNames()[self] = %q, want a prefix of %q", names[pid], want)
	}
	if kernelName(pid) != names[pid] {
		t.Errorf("kernelName = %q, kernelNames = %q", kernelName(pid), names[pid])
	}
}

// B9 and B11 in the FreeBSD regression: an empty environment is empty, not
// unreadable, and a long command line is whole.
func TestEmptyEnvAndLongArgs(t *testing.T) {
	long := strings.Repeat("a", 5000)
	// sh keeps the long argument while it waits for sleep; env -i leaves
	// its environment empty.
	cmd := exec.Command("/usr/bin/env", "-i", "/bin/sh", "-c", "/bin/sleep 30; :", "witre2e", long)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	var args []string
	for range 50 {
		if a, err := kernelArgs(cmd.Process.Pid); err == nil && len(a) == 5 && a[0] == "/bin/sh" {
			args = a
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(args) != 5 || args[4] != long {
		t.Fatalf("kernelArgs = %d args, want sh's 5 with the 5000-byte one whole", len(args))
	}
	env, err := getEnvironment(cmd.Process.Pid)
	if err != nil || len(env) != 0 {
		t.Errorf("getEnvironment(env -i) = %q, %v; want empty and no error", env, err)
	}
	p, err := ReadProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if p.EnvUnreadable || len(p.Cmdline) < 5000 {
		t.Errorf("ReadProcess: EnvUnreadable %v, Cmdline %d bytes; want readable and whole", p.EnvUnreadable, len(p.Cmdline))
	}
}

// ki_jid is 0 for witr's own process, outside a jail or in one, as ps shows
// it; a PID no process has can't be read.
func TestKernelJID(t *testing.T) {
	if jid, ok := kernelJID(os.Getpid()); !ok || jid != 0 {
		t.Errorf("kernelJID(own PID) = %d, %v; want 0, true", jid, ok)
	}
	if jid, ok := kernelJID(2147483646); ok {
		t.Errorf("kernelJID(no such PID) = %d, true", jid)
	}
}
