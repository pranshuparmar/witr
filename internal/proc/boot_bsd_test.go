//go:build darwin || freebsd

package proc

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestBootTime(t *testing.T) {
	out, err := exec.Command("sysctl", "-n", "kern.boottime").Output()
	if err != nil {
		t.Skip(err)
	}
	if got := bootTime(); !strings.Contains(string(out), "sec = "+strconv.FormatInt(got.Unix(), 10)+",") {
		t.Errorf("bootTime = %v, sysctl has %s", got, out)
	}
}

// Without an answer it isn't the current time, since when nothing has ended.
func TestBootTimeUnknown(t *testing.T) {
	old := kernBoottime
	t.Cleanup(func() { kernBoottime = old })
	for _, answer := range []func() (*unix.Timeval, error){
		func() (*unix.Timeval, error) { return nil, errors.New("no such sysctl") },
		func() (*unix.Timeval, error) { return &unix.Timeval{}, nil },
	} {
		kernBoottime = answer
		if got := bootTime(); !got.Equal(time.Time{}) {
			t.Errorf("bootTime without an answer = %v", got)
		}
	}
}
