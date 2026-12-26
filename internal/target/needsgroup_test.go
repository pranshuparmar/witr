package target

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// TestConmonStandIn is the process TestNeedsGroup looks at: this test
// program under conmon's name, waiting until its input is closed.
func TestConmonStandIn(t *testing.T) {
	if os.Getenv("WITR_TEST_CONMON") == "" {
		t.Skip("only runs for TestNeedsGroup")
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// A container's conmon found alone still has to give way to the container's
// program; any other single match is the answer without listing processes.
func TestNeedsGroup(t *testing.T) {
	name, port := model.Target{Type: model.TargetName, Value: "web"}, model.Target{Type: model.TargetPort, Value: "80"}
	self := os.Getpid()
	if NeedsGroup(name, []int{self}) || NeedsGroup(name, nil) {
		t.Error("a single match that isn't a conmon needs no grouping")
	}
	if !NeedsGroup(name, []int{self, 1}) || !NeedsGroup(port, []int{self, 1}) {
		t.Error("several matches need grouping")
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	conmon := exec.Command(exe)
	conmon.Args = []string{"/usr/bin/conmon", "-test.run=^TestConmonStandIn$"}
	conmon.Env = append(os.Environ(), "WITR_TEST_CONMON=1")
	stdin, err := conmon.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := conmon.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close(); _ = conmon.Wait() }()
	// For its first moments a new process has this one's command line on
	// Linux, and then none.
	for end := time.Now().Add(5 * time.Second); !strings.HasPrefix(procpkg.GetCmdline(conmon.Process.Pid), conmon.Args[0]) && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
	if !NeedsGroup(name, []int{conmon.Process.Pid}) {
		t.Error("a conmon found alone needs grouping")
	}
	if NeedsGroup(port, []int{conmon.Process.Pid}) {
		t.Error("a port's only owner needs no grouping")
	}
}
