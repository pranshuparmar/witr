//go:build darwin || freebsd

package proc

import (
	"os"
	"os/exec"
	"testing"
)

// A process's stdout and stderr share an ID only when they are one pipe, as
// supervisord's redirect_stderr makes them.
func TestReadStreamsPipes(t *testing.T) {
	for _, shared := range []bool{false, true} {
		_, out, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		_, errw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		if shared {
			errw = out
		}
		c := exec.Command("sleep", "30")
		c.Stdout, c.Stderr = out, errw
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		s := ReadStreams(c.Process.Pid, nil)
		_ = c.Process.Kill()
		_ = c.Wait()
		if s.Stdout.Kind != StreamPipe || s.Stderr.Kind != StreamPipe || s.Stdout.ID == "" || (s.Stdout.ID == s.Stderr.ID) != shared {
			t.Errorf("one pipe %v: %+v", shared, s)
		}
	}
}
