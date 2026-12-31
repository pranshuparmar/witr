//go:build linux

package proc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// startWithOutput starts sleep with its stdout and stderr on the given files
// and stops it when the test ends.
func startWithOutput(t *testing.T, stdout, stderr *os.File, env ...string) int {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	cmd.Stdout, cmd.Stderr, cmd.Env = stdout, stderr, env
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	return cmd.Process.Pid
}

// openPTY opens a new pseudo-terminal's program side, or returns nil where
// there are none.
func openPTY(t *testing.T) *os.File {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil
	}
	t.Cleanup(func() { _ = master.Close() })
	fd := int(master.Fd())
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil || unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0) != nil {
		return nil
	}
	tty, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil
	}
	t.Cleanup(func() { _ = tty.Close() })
	return tty
}

func TestReadStreams(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devNull.Close() }()

	pid := startWithOutput(t, log, devNull)
	s := readStreams(pid, nil)
	if s.Stdout.Kind != StreamFile || s.Stdout.Path != logPath || s.Stdout.Via != "" || s.Stdout.Deleted {
		t.Errorf("stdout = %+v, want the file %s", s.Stdout, logPath)
	}
	if s.Stderr.Kind != StreamOther {
		t.Errorf("stderr = %+v, want /dev/null as other", s.Stderr)
	}

	// The same file on both is one ID.
	pid = startWithOutput(t, log, log)
	if s := readStreams(pid, nil); s.Stdout.ID == "" || s.Stdout.ID != s.Stderr.ID {
		t.Errorf("one file on both: IDs %q and %q", s.Stdout.ID, s.Stderr.ID)
	}

	// A file open only for reading isn't output.
	ro, err := os.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	pid = startWithOutput(t, ro, ro)
	if s := readStreams(pid, nil); s.Stdout.Kind == StreamFile {
		t.Errorf("read-only file read as output: %+v", s.Stdout)
	}

	// A pipe, and the journal stream systemd names in JOURNAL_STREAM.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close(); _ = w.Close() }()
	pid = startWithOutput(t, w, w)
	s = readStreams(pid, nil)
	if s.Stdout.Kind != StreamPipe {
		t.Errorf("pipe = %+v", s.Stdout)
	}
	pid = startWithOutput(t, w, log, "JOURNAL_STREAM="+s.Stdout.ID)
	if s := readStreams(pid, []string{"JOURNAL_STREAM=" + s.Stdout.ID}); s.Stdout.Kind != StreamJournal || s.Stderr.Kind != StreamFile {
		t.Errorf("journal stream: %+v", s)
	}

	// A terminal, as docker run -t gives.
	if tty := openPTY(t); tty != nil {
		pid = startWithOutput(t, tty, log)
		if s := readStreams(pid, nil); s.Stdout.Kind != StreamTerminal || s.Stdout.ID == "" {
			t.Errorf("terminal = %+v", s.Stdout)
		}
	}

	// A deleted (rotated) log is read through the descriptor.
	gonePath := filepath.Join(dir, "gone.log")
	gone, err := os.Create(gonePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gone.Close() }()
	pid = startWithOutput(t, gone, gone)
	if err := os.Remove(gonePath); err != nil {
		t.Fatal(err)
	}
	s = readStreams(pid, nil)
	if want := fmt.Sprintf("/proc/%d/fd/1", pid); !s.Stdout.Deleted || s.Stdout.Path != gonePath || s.Stdout.Via != want {
		t.Errorf("deleted = %+v, want %s through %s", s.Stdout, gonePath, want)
	}

	// A log rotated by renaming it is named by its new name.
	movedPath := filepath.Join(dir, "moved.log")
	moved, err := os.Create(movedPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = moved.Close() }()
	pid = startWithOutput(t, moved, moved)
	if err := os.Rename(movedPath, movedPath+".1"); err != nil {
		t.Fatal(err)
	}
	if s := readStreams(pid, nil); s.Stdout.Path != movedPath+".1" || s.Stdout.Via != "" {
		t.Errorf("renamed = %+v, want its new name", s.Stdout)
	}

	// A closed stdout goes nowhere; it isn't an unreadable one.
	closed := exec.Command("sh", "-c", "exec >&- 2>"+logPath+"; exec sleep 30")
	if err := closed.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closed.Process.Kill(); _ = closed.Wait() })
	for i := 0; i < 50; i++ {
		if s := readStreams(closed.Process.Pid, nil); s.Stderr.Kind == StreamFile {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s := readStreams(closed.Process.Pid, nil); s.Stdout.Kind != StreamOther || s.Stderr.Path != logPath {
		t.Errorf("closed stdout: %+v", s)
	}

	// An exited process has no streams to read.
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if s := readStreams(cmd.Process.Pid, nil); s.Stdout.Kind != StreamUnknown || s.Stderr.Kind != StreamUnknown {
		t.Errorf("exited process: %+v", s)
	}
}

// A path that names another file here, as in a service's private /tmp, is
// read through the descriptor.
func TestReadStreamsOtherMounts(t *testing.T) {
	if _, err := exec.LookPath("unshare"); err != nil {
		t.Skip("no unshare")
	}
	dir := t.TempDir()
	cmd := exec.Command("unshare", "-rm", "sh", "-c", `mount -t tmpfs none "$0" && exec sleep 30 >"$0/app.log"`, dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	path := filepath.Join(dir, "app.log")
	var s Streams
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if s = readStreams(cmd.Process.Pid, nil); s.Stdout.Path == path {
			break
		}
	}
	if s.Stdout.Path != path {
		t.Skipf("no private mount (unprivileged user namespaces off?): %+v", s.Stdout)
	}
	if want := fmt.Sprintf("/proc/%d/fd/1", cmd.Process.Pid); s.Stdout.Kind != StreamFile || s.Stdout.Via != want || s.Stdout.Deleted {
		t.Errorf("stdout = %+v, want %s through %s", s.Stdout, path, want)
	}
}

// A file whose name ends in " (deleted)" is there: only the kernel's own mark
// on a file no longer at its path means deleted.
func TestReadStreamNamedDeleted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out (deleted)")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if s := readStream(os.Getpid(), int(f.Fd()), ""); s.Kind != StreamFile || s.Path != path || s.Deleted || s.Via != "" {
		t.Errorf("open file: %+v, want %s", s, path)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if s := readStream(os.Getpid(), int(f.Fd()), ""); s.Path != path || !s.Deleted || s.Via == "" {
		t.Errorf("deleted file: %+v, want %s, deleted", s, path)
	}
}

// The mode of a running file is told from the process, also when the file is
// gone, and setuid shows.
func TestExeMode(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(sleep)
	if err != nil {
		t.Skip(err)
	}
	for _, want := range []fs.FileMode{0o755, 0o711, 0o755 | fs.ModeSetuid} {
		prog := filepath.Join(t.TempDir(), "sleep")
		if err := os.WriteFile(prog, data, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(prog, want); err != nil {
			// A Nix build may not make a file setuid, not even its own.
			if want&fs.ModeSetuid != 0 && errors.Is(err, fs.ErrPermission) {
				t.Logf("not checked, a setuid file can't be made here: %v", err)
				continue
			}
			t.Fatal(err)
		}
		cmd := exec.Command(prog, "30")
		if err := cmd.Start(); err != nil {
			t.Skipf("can't run a copy of sleep here: %v", err)
		}
		if got, err := ExeMode(cmd.Process.Pid); err != nil || got != want {
			t.Errorf("ExeMode = %v, %v; want %v", got, err, want)
		}
		if err := os.Remove(prog); err != nil {
			t.Fatal(err)
		}
		if got, err := ExeMode(cmd.Process.Pid); err != nil || got != want {
			t.Errorf("the file is gone: ExeMode = %v, %v; want %v", got, err, want)
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if _, err := ExeMode(cmd.Process.Pid); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the process has ended: %v, want that it doesn't exist", err)
		}
	}
}

// Without statx (Linux before 4.11, some sandboxes) a file is known by a plain
// look, but not one on another user's disk, where a look could hang.
func TestStreamsWithoutStatx(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app.log")
	log, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = r.Close(), w.Close() }()
	pid := startWithOutput(t, log, w)
	want, wantMode := readStreams(pid, nil), fs.FileMode(0)
	if wantMode, err = ExeMode(pid); err != nil {
		t.Fatal(err)
	}

	old := statx
	t.Cleanup(func() { statx = old })
	for _, refused := range []error{unix.ENOSYS, unix.EPERM} {
		statx = func(int, string, int, int, *unix.Statx_t) error { return refused }
		if got := readStreams(pid, nil); got != want || got.Stdout.Path != path || got.Stderr.Kind != StreamPipe {
			t.Errorf("%v: got %+v, want %+v", refused, got, want)
		}
		if mode, err := ExeMode(pid); err != nil || mode != wantMode {
			t.Errorf("%v: mode %v, %v; want %v", refused, mode, err, wantMode)
		}
	}
	othersDisk(t, dir)
	if got := readStreams(pid, nil).Stdout; got != (Stream{}) {
		t.Errorf("witr looked at a file on another user's disk: %+v", got)
	}
}
