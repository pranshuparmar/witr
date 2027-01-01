package proc

import (
	"net"
	"os"
	"os/exec"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

// A name lookup's command lines are the report's own.
func TestCommandLineIsTheReports(t *testing.T) {
	list, err := ListProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	compared := 0
	for _, p := range list {
		if p.PID == 0 {
			continue
		}
		full, err := GetProcessDetailedInfo(p.PID)
		if line := CommandLine(p.PID); err == nil && line != full.CommandLine && !Gone(p.PID) {
			t.Errorf("%s, pid %d: %q, the report has %q", p.Command, p.PID, line, full.CommandLine)
		}
		compared++
	}
	if compared < 20 {
		t.Errorf("only %d processes compared", compared)
	}
	// One that only just started has its whole command line from the start.
	for range 20 {
		c := exec.Command("cmd", "/c", "ping -n 3 127.0.0.1 >nul & rem witr")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		line := CommandLine(c.Process.Pid)
		full, _ := GetProcessDetailedInfo(c.Process.Pid)
		_ = c.Process.Kill()
		_ = c.Wait()
		if line != full.CommandLine {
			t.Errorf("just started: %q, want %q", line, full.CommandLine)
		}
	}
}

// What a name lookup reads of witr's ancestors is what a report has on them.
func TestCallerAncestry(t *testing.T) {
	list, err := ListProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	pids := []int{os.Getpid()}
	for i := 0; i < len(list); i += len(list)/12 + 1 {
		pids = append(pids, list[i].PID)
	}
	for _, pid := range pids {
		want, err := ResolveAncestry(pid)
		got, gotErr := CallerAncestry(pid)
		if Gone(pid) {
			continue
		}
		if (err == nil) != (gotErr == nil) || len(got) != len(want) {
			t.Errorf("pid %d: %d processes, %v; want %d, %v", pid, len(got), gotErr, len(want), err)
			continue
		}
		for i := range want {
			g, w := got[i], want[i]
			if g.PID != w.PID || g.PPID != w.PPID || g.Command != w.Command || g.Cmdline != w.Cmdline || g.ParentExited != w.ParentExited || !g.StartedAt.Equal(w.StartedAt) {
				t.Errorf("above %d: %+v, want pid %d, parent %d, %s, %q, orphaned %v, started %v", pid, g, w.PID, w.PPID, w.Command, w.Cmdline, w.ParentExited, w.StartedAt)
			}
		}
	}
}

// An account is looked up once for all its processes, one without a name too,
// and again after a while and for the next question of witr mcp.
func TestAccountNameAskedOnce(t *testing.T) {
	old := lookUpAccount
	t.Cleanup(func() { lookUpAccount = old; batch.Expire() })
	batch.Expire()
	asked := map[string]int{}
	lookUpAccount = func(sid *windows.SID) string {
		asked[sid.String()]++
		if sid.String() == "S-1-5-18" {
			return `NT AUTHORITY\SYSTEM`
		}
		return ""
	}
	system, unknown := "S-1-5-18", "S-1-5-21-1-2-3-4"
	for range 3 {
		for id, want := range map[string]string{system: `NT AUTHORITY\SYSTEM`, unknown: ""} {
			sid, err := windows.StringToSid(id)
			if err != nil {
				t.Fatal(err)
			}
			if got := accountName(sid); got != want {
				t.Errorf("%s: %q, want %q", id, got, want)
			}
		}
	}
	if asked[system] != 1 || asked[unknown] != 1 {
		t.Errorf("asked %v, want once each", asked)
	}
	batch.Expire()
	if sid, _ := windows.StringToSid(system); accountName(sid) != `NT AUTHORITY\SYSTEM` || asked[system] != 2 {
		t.Errorf("the next question asked %d times in all, want 2", asked[system])
	}
}

// Every process of one answer has its sockets from one list, and the next
// answer has a new one.
func TestSocketsListedOnce(t *testing.T) {
	end := batch.Begin()
	GetSocketsForPID(os.Getpid())
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	listed := func() bool {
		for _, s := range GetSocketsForPID(os.Getpid()) {
			if s.Port == port {
				return true
			}
		}
		return false
	}
	if listed() {
		t.Error("a run listed the sockets twice")
	}
	end()
	batch.Expire()
	if !listed() {
		t.Error("the next answer doesn't have the new socket")
	}
}
