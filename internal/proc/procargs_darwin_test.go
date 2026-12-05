//go:build darwin

package proc

import (
	"bufio"
	"encoding/binary"
	"flag"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func procargs2(argv, env, apple []string) []byte {
	buf := binary.NativeEndian.AppendUint32(nil, uint32(len(argv)))
	buf = append(buf, "/private/tmp/witre2e-envp\x00\x00\x00\x00"...)
	for _, part := range [][]string{argv, env} {
		for _, s := range part {
			buf = append(append(buf, s...), 0)
		}
	}
	buf = append(buf, 0)
	for _, s := range apple {
		buf = append(append(buf, s...), 0)
	}
	return buf
}

// Each string stays whole: a value with spaces isn't cut, an argument that
// looks like NAME=value isn't a variable, and the loader's strings after the
// environment aren't either.
func TestParseProcArgs2(t *testing.T) {
	argv := []string{"./witre2e-envp", "sleep", "1800", "ARGLIKE=fromargv", "arg with SPACE=inside", "DYLD_INSERT_LIBRARIES=/not/really.dylib"}
	env := []string{"PATH=/usr/bin:/bin", "WITRE2E_SP=hello world FAKEVAR=injected", "WITRE2E_NOTE=see DYLD_INSERT_LIBRARIES=/fake.dylib docs"}
	apple := []string{"executable_path=/private/tmp/witre2e-envp", "ptr_munge="}

	gotArgs, gotEnv, err := parseProcArgs2(procargs2(argv, env, apple))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(gotArgs, argv) {
		t.Errorf("args = %q, want %q", gotArgs, argv)
	}
	if !slices.Equal(gotEnv, env) {
		t.Errorf("env = %q, want %q", gotEnv, env)
	}

	if _, _, err := parseProcArgs2([]byte{1, 0}); err == nil {
		t.Error("a short buffer should be an error")
	}
	if a, e, err := parseProcArgs2(procargs2([]string{"only"}, nil, nil)); err != nil || !slices.Equal(a, []string{"only"}) || len(e) != 0 {
		t.Errorf("no environment: %q %q %v", a, e, err)
	}
}

// witr's own process can always be read.
func TestProcArgsSelf(t *testing.T) {
	args, env, err := procArgs(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if len(args) == 0 || len(env) == 0 || !slices.Contains(env, "PATH="+os.Getenv("PATH")) {
		t.Errorf("procArgs(self) = %d args, %d variables; PATH missing", len(args), len(env))
	}
}

// afterEnv is what macOS 27 puts after a process's environment when another
// process reads it: the blanked stack_guard and malloc_entropy strings, then
// the apple strings, secret values blanked too.
var afterEnv = strings.Repeat("\x00", 107) + "ptr_munge=" + strings.Repeat("\x00", 19) +
	"main_stack=" + strings.Repeat("\x00", 43) +
	"executable_file=0x1a01000010,0x1ce3ae\x00dyld_file=0x1a01000010,0xfffffff000b33ce\x00" +
	"th_port=" + strings.Repeat("\x00", 6) + "security_config=0x0\x00\x00"

// rawProcargs2 builds a KERN_PROCARGS2 buffer from what follows the
// executable path.
func rawProcargs2(argc int, strs ...string) []byte {
	buf := binary.NativeEndian.AppendUint32(nil, uint32(argc))
	buf = append(buf, "/private/tmp/witre2e-envp\x00\x00\x00"...)
	for _, s := range strs {
		buf = append(buf, s...)
	}
	return buf
}

// A process that sets its title the way libuv does (node's process.title)
// leaves NULs where its arguments were, more than it had arguments: its
// environment is still read. One with no environment has none, though apple
// strings follow its arguments, and Apple's programs, for which the kernel
// stops after the arguments, keep reading as having none.
func TestParseProcArgs2Retitled(t *testing.T) {
	env := []string{"PATH=/usr/bin:/bin", "WITRE2E_MARK=1", "DYLD_FALLBACK_LIBRARY_PATH=/nonexistent"}
	envStrs := strings.Join(env, "\x00") + "\x00"
	cases := []struct {
		name    string
		buf     []byte
		args    []string
		env     []string
		cmdline string
	}{
		{"retitled", rawProcargs2(3, "witre2e-title"+strings.Repeat("\x00", 174), envStrs, afterEnv),
			[]string{"witre2e-title", "", ""}, env, "witre2e-title"},
		{"retitled, one argument", rawProcargs2(1, "witre2e-t"+strings.Repeat("\x00", 9), envStrs, afterEnv),
			[]string{"witre2e-t"}, env, "witre2e-t"},
		{"retitled, no environment", rawProcargs2(5, "witre2e-t"+strings.Repeat("\x00", 122), afterEnv[107:]),
			[]string{"witre2e-t", "", "", "", ""}, nil, "witre2e-t"},
		{"title over argv[0] alone", rawProcargs2(3, "mydaemon: worker"+strings.Repeat("\x00", 6), "--config\x00/etc/x.conf\x00--level=2\x00", envStrs, afterEnv),
			[]string{"mydaemon: worker", "", ""}, env, "mydaemon: worker"},
		{"no environment", rawProcargs2(3, "./witre2e-envp\x00a\x00\x00", afterEnv),
			[]string{"./witre2e-envp", "a", ""}, nil, "./witre2e-envp a"},
		{"apple strings right after the environment", rawProcargs2(1, "./witre2e-envp\x00", envStrs, "stack_guard=0x1\x00malloc_entropy=0x2,0x3\x00ptr_munge=0x4\x00"),
			[]string{"./witre2e-envp"}, env, "./witre2e-envp"},
		{"Apple's program", rawProcargs2(2, "/bin/sleep\x00600\x00"),
			[]string{"/bin/sleep", "600"}, nil, "/bin/sleep 600"},
	}
	for _, tc := range cases {
		args, gotEnv, err := parseProcArgs2(tc.buf)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if !slices.Equal(args, tc.args) || !slices.Equal(gotEnv, tc.env) {
			t.Errorf("%s: args %q, env %q; want %q, %q", tc.name, args, gotEnv, tc.args, tc.env)
		}
		if c := argvCommandLine(args); c != tc.cmdline {
			t.Errorf("%s: command line %q, want %q", tc.name, c, tc.cmdline)
		}
	}
}

// TestProcArgsHelperProcess isn't a test: TestProcArgsLive runs the test
// binary again, with what to do after "--", for its arguments and
// environment to be read.
func TestProcArgsHelperProcess(t *testing.T) {
	a := flag.Args()
	if len(a) != 2 || a[0] != "witre2e-procargs" {
		t.Skip("helper process only")
	}
	if a[1] == "retitle" && !retitle("witre2e-title") {
		os.Exit(2)
	}
	if _, err := os.Stdout.WriteString("ready\n"); err != nil {
		os.Exit(1)
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

// retitle sets the process's title as libuv's uv_set_process_title does:
// over the arguments, the rest of their space filled with NULs. Go's
// os.Args are the kernel's argument strings, not copies.
func retitle(title string) bool {
	start := uintptr(unsafe.Pointer(unsafe.StringData(os.Args[0])))
	end := start
	for _, s := range os.Args {
		if uintptr(unsafe.Pointer(unsafe.StringData(s))) != end && end != start {
			return false // not laid out one after another
		}
		end = uintptr(unsafe.Pointer(unsafe.StringData(s))) + uintptr(len(s)) + 1
	}
	area := unsafe.Slice(unsafe.StringData(os.Args[0]), end-1-start)
	if len(title) >= len(area) {
		return false
	}
	clear(area[copy(area, title):])
	return true
}

// Read live from processes: one retitled as node does, and ones with no
// environment, which the kernel follows with the apple strings.
func TestProcArgsLive(t *testing.T) {
	cases := []struct {
		name, mode string
		env        []string
	}{
		{"retitled", "retitle", []string{"WITRE2E_MARK=1", "WITRE2E_SP=a b"}},
		{"no environment", "plain", []string{}},
		{"retitled, no environment", "retitle", []string{}},
	}
	for _, tc := range cases {
		cmd := exec.Command(os.Args[0], "-test.run=^TestProcArgsHelperProcess$", "--", "witre2e-procargs", tc.mode)
		cmd.Env = tc.env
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
		line, _ := bufio.NewReader(stdout).ReadString('\n')
		args, env, err := procArgs(cmd.Process.Pid)
		_ = stdin.Close()
		_ = cmd.Wait()
		if line != "ready\n" {
			t.Fatalf("%s: helper didn't start: %q", tc.name, line)
		}
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		wantArgs := cmd.Args
		if tc.mode == "retitle" {
			wantArgs = []string{"witre2e-title", "", "", "", ""}
		}
		if !slices.Equal(args, wantArgs) || !slices.Equal(env, tc.env) {
			t.Errorf("%s: args %q, env %q; want %q, %q", tc.name, args, env, wantArgs, tc.env)
		}
	}
}
