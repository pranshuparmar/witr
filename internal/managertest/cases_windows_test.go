package managertest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var cases = map[string]testCase{
	"service": func(t *testing.T, h *harness) {
		h.service(t, "", "restart")
	},
	// What a service starts, through a shell or not, is the service's.
	"service-wrapper-script": func(t *testing.T, h *harness) {
		script := h.write(t, "run.cmd", 0o755, fmt.Sprintf("@\"%s\" -pidfile \"%s\"\r\n", h.probe, h.path(t, "pid")))
		h.service(t, fmt.Sprintf(` -run cmd.exe /d /c "%s"`, script), "restart, for its service's process probe.exe")
	},
	"service-shared-display-name": func(t *testing.T, h *harness) { h.sharedDisplayName(t) },
}

// sharedDisplayName gives two running services one display name, as sc.exe
// config allows: it is no single process's, so witr has to ask which.
func (h *harness) sharedDisplayName(t *testing.T) {
	t.Helper()
	h.need(t, canRoot(), "an administrator")
	display := "witr " + h.suffix + " shared name"
	var pids []int
	for _, which := range []string{"one", "two"} {
		name, pidfile := "witr-"+h.suffix+"-shared-"+which, h.path(t, which)
		h.root(t, "sc.exe", "create", name, "binPath=", fmt.Sprintf(`"%s" -service %s -pidfile "%s"`, h.probe, name, pidfile))
		cleanUp(t, rootCommand, "sc.exe", "delete", name)
		h.root(t, "sc.exe", "config", name, "DisplayName=", display)
		h.root(t, "sc.exe", "start", name)
		cleanUp(t, rootCommand, "sc.exe", "stop", name)
		pids = append(pids, pidIn(t, pidfile, 60*time.Second))
	}
	slices.Sort(pids)
	for _, exact := range []string{"--exact=false", "--exact"} {
		out, err := exec.Command(h.witr, display, exact, "--json").Output()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 4 {
			t.Errorf("witr %q %s: %v, want exit code 4\n%s", display, exact, err, out)
			continue
		}
		var answer struct{ Matches []struct{ PID int } }
		if err := json.Unmarshal(out, &answer); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		var got []int
		for _, m := range answer.Matches {
			got = append(got, m.PID)
		}
		if slices.Sort(got); !slices.Equal(got, pids) {
			t.Errorf("witr %q %s lists %v, want %v", display, exact, got, pids)
		}
	}
}

// service has the Service Control Manager run the probe, with args, and checks
// what witr says of the process that writes its PID.
func (h *harness) service(t *testing.T, args, recovery string) {
	t.Helper()
	h.need(t, canRoot(), "an administrator")
	name := "witr-" + h.suffix + "-" + filepath.Base(t.Name())
	line := fmt.Sprintf(`"%s" -service %s`, h.probe, name)
	if args == "" {
		line += fmt.Sprintf(` -pidfile "%s"`, h.path(t, "pid"))
	}
	h.root(t, "sc.exe", "create", name, "binPath=", line+args)
	cleanUp(t, rootCommand, "sc.exe", "delete", name)
	h.root(t, "sc.exe", "failure", name, "reset=", "86400", "actions=", "restart/60000")
	h.root(t, "sc.exe", "start", name)
	cleanUp(t, rootCommand, "sc.exe", "stop", name)
	pid := pidIn(t, h.path(t, "pid"), 60*time.Second)
	if args != "" {
		// Stopping a service leaves what it started running.
		cleanUp(t, rootCommand, "taskkill.exe", "/f", "/pid", strconv.Itoa(pid))
	}
	h.check(t, pid, want{
		source: model.SourceWindowsService, name: name,
		unitFile: `HKLM\SYSTEM\CurrentControlSet\Services\` + name,
		details:  map[string]string{"recovery": recovery},
	})
}
