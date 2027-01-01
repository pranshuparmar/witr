package proc

import (
	"os/exec"
	"strings"
	"testing"
)

// ps cuts its lines at COLUMNS, which some shells export.
func TestCmdlineIsWholeWithColumns(t *testing.T) {
	t.Setenv("COLUMNS", "40")
	long := strings.Repeat("long-", 40) + "end"
	c := exec.Command("/bin/sh", "-c", "read wait", long)
	if _, err := c.StdinPipe(); err != nil { // open until the test is over
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	if got := GetCmdline(c.Process.Pid); !strings.HasSuffix(got, long) {
		t.Errorf("GetCmdline = %q", got)
	}
}
