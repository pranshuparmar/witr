//go:build darwin

package target

import (
	"os/exec"
	"slices"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// A zombie is found by its command's name, as every report and list names it
// (and as on Linux and FreeBSD), not by ps's "<defunct>".
func TestZombieFoundByItsName(t *testing.T) {
	cmd := exec.Command("/usr/bin/true")
	if err := cmd.Start(); err != nil {
		t.Skip("can't start /usr/bin/true:", err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	pid := cmd.Process.Pid
	for deadline := time.Now().Add(5 * time.Second); ; {
		p, err := procpkg.ReadProcess(pid)
		if err == nil && p.Health == "zombie" {
			break
		}
		if time.Now().After(deadline) {
			t.Skip("the child didn't become a zombie in time")
		}
		time.Sleep(20 * time.Millisecond)
	}
	exact, _ := ResolveName("true", true)
	sub, _ := ResolveName("true", false)
	if !slices.Contains(exact, pid) || !slices.Contains(sub, pid) {
		t.Errorf("ResolveName(\"true\") misses zombie %d (exact %v, substring %v)", pid, slices.Contains(exact, pid), slices.Contains(sub, pid))
	}
	if def, _ := ResolveName("defunct", false); slices.Contains(def, pid) {
		t.Errorf("ResolveName(\"defunct\") finds zombie %d, which every view names \"true\"", pid)
	}
}
