package managertest

import (
	"fmt"
	"path/filepath"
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
