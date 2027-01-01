package proc

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/launchd"
)

// What a name lookup reads of witr's ancestors is what a report has on them, but
// for whether launchd adopted the topmost one, with nothing but launchd above.
func TestCallerAncestry(t *testing.T) {
	old := launchdAdopted
	t.Cleanup(func() { launchdAdopted = old })
	launchdAdopted = launchd.Adopted

	// An orphan: the shell that started it has exited, and the one that leads
	// their session still runs.
	leader := exec.Command("/bin/sh", "-c", "(sleep 60 >/dev/null & echo $!); read wait")
	leader.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	stdin, err := leader.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := leader.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := leader.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close(); _ = leader.Wait() })
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	orphan, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(orphan, syscall.SIGKILL) })

	defer batch.Begin()()
	list, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	pids := []int{os.Getpid(), orphan}
	for i := 0; i < len(list); i += len(list)/40 + 1 {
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
			if i == 1 && w.PPID == 1 && w.SessionLeader == 0 {
				g.ParentExited = w.ParentExited
			}
			if g.PID != w.PID || g.PPID != w.PPID || g.Command != w.Command || g.Cmdline != w.Cmdline || g.ParentExited != w.ParentExited ||
				g.Session != w.Session || g.SessionLeader != w.SessionLeader || !g.StartedAt.Equal(w.StartedAt) {
				t.Errorf("above %d: %+v, want %+v", pid, g, w)
			}
		}
		if last := got[len(got)-1]; pid == orphan && (!last.ParentExited || last.SessionLeader != leader.Process.Pid || got[len(got)-2].PID != leader.Process.Pid) {
			t.Errorf("the orphan's ancestry doesn't go on with its session's leader %d: %+v", leader.Process.Pid, got)
		}
	}
}
