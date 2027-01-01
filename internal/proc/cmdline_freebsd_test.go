package proc

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The command line read from the kernel is the one that ps prints, for every
// process there is and for a few with unusual arguments.
func TestGetCmdlineAsPS(t *testing.T) {
	long := "witr-" + strings.Repeat("a", 20)
	for _, args := range [][]string{
		{"sleep", "60"}, {"/bin/sleep", "60"}, {"witr-title: idle", "60"}, {"", "60"}, {"sleep", "60", "", ""},
		{" sleep", "60"}, {"sleep\\", "60"}, {"sleep\nx", "60"}, {"sl\u00e9ep", "60"}, {"sleep\tx", "60"}, {long, "60"},
	} {
		c := exec.Command("/bin/sleep")
		c.Args = args
		if args[0] == long {
			c = exec.Command("/bin/cp", "/bin/sleep", t.TempDir()+"/"+long)
			if err := c.Run(); err != nil {
				t.Fatal(err)
			}
			c = exec.Command(c.Args[2], "60")
		}
		if len(args) > 2 {
			c = exec.Command("/bin/sh", "-c", "read x", "", "") // empty arguments
			if _, err := c.StdinPipe(); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
		if got, want := GetCmdline(c.Process.Pid), psCmdline(c.Process.Pid); got != want || got == "(unknown)" {
			t.Errorf("%q: %q, and by ps %q", args, got, want)
		}
	}
	// ps stops at 2048 bytes of arguments, and witr gives them all.
	whole := exec.Command("/bin/sh", "-c", "read x", strings.Repeat("a", 3000))
	if _, err := whole.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := whole.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = whole.Process.Kill(); _ = whole.Wait() })
	if got, want := GetCmdline(whole.Process.Pid), strings.Join(whole.Args, " "); got != want {
		t.Errorf("a long one: %d bytes, want %d", len(got), len(want))
	}
	start := func(cmdline string) string { return cmdline[:min(len(cmdline), 2000)] }
	table, err := kernelTable()
	if err != nil {
		t.Fatal(err)
	}
	stop := time.Now().Add(5 * time.Second)
	for _, p := range table {
		if time.Now().After(stop) {
			break
		}
		got, want := GetCmdline(p.pid), psCmdline(p.pid)
		if start(got) != start(want) && GetCmdline(p.pid) == got && psCmdline(p.pid) == want { // not one that changed or exited between
			t.Errorf("%d: %q, and by ps %q", p.pid, got, want)
		}
	}
	if got := GetCmdline(os.Getpid()); !strings.Contains(got, "proc.test") {
		t.Errorf("its own: %q", got)
	}
}
