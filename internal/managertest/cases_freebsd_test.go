package managertest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var cases = map[string]testCase{
	"rc-service": func(t *testing.T, h *harness) {
		h.rcService(t, h.probe, "-daemonize -pidfile ${pidfile}")
	},
	// daemon(8) starts the program and keeps the pidfile, through a script
	// (#280) as MySQL's does.
	"rc-service-wrapper-script": func(t *testing.T, h *harness) {
		h.rcService(t, "/usr/sbin/daemon", "-f -P ${pidfile} "+h.wrapper(t))
	},
	"cron": func(t *testing.T, h *harness) {
		cronJob(t, h, want{source: model.SourceCron, name: "cron", details: map[string]string{"service": "cron"}})
	},
	"jail": func(t *testing.T, h *harness) {
		h.need(t, canRoot(), "root")
		name := "witr" + h.suffix
		h.root(t, "jail", "-c", "name="+name, "path=/", "persist", "exec.start="+h.probe+" -daemonize -pidfile "+h.path(t, "pid"))
		cleanUp(t, rootCommand, "jail", "-r", name)
		pid := pidIn(t, h.path(t, "pid"), 30*time.Second)
		w := want{source: model.SourceContainer, name: "jail"}
		h.check(t, pid, w)
		h.checkTarget(t, w, pid, "--container", name)
	},
}

// rcService installs an rc.d script that runs command with args, starts it as
// service(8) does, and checks what witr says of the probe.
func (h *harness) rcService(t *testing.T, program, args string) {
	t.Helper()
	h.need(t, canRoot(), "root")
	name := "witr_" + h.suffix + "_" + strings.ReplaceAll(filepath.Base(t.Name()), "-", "_")
	pidFile := "/var/run/" + name + ".pid"
	script := h.write(t, name, 0o755, fmt.Sprintf(`#!/bin/sh

# PROVIDE: %[1]s
# KEYWORD: shutdown

. /etc/rc.subr

name=%[1]s
rcvar=%[1]s_enable
pidfile=%[2]s
command=%[3]s
command_args="%[4]s"

load_rc_config $name
run_rc_command "$1"
`, name, pidFile, program, args))
	file := "/usr/local/etc/rc.d/" + name
	h.root(t, "mkdir", "-p", "/usr/local/etc/rc.d")
	h.root(t, "install", "-m", "755", script, file)
	cleanUp(t, rootCommand, "rm", "-f", file, pidFile)
	h.root(t, "service", name, "onestart")
	cleanUp(t, rootCommand, "service", name, "onestop")

	path := pidFile
	if program != h.probe {
		path = h.path(t, "pid") // the pidfile names daemon, not the probe
	}
	pid := pidIn(t, path, 30*time.Second)
	h.check(t, pid, want{source: model.SourceBsdRc, name: name, unitFile: file})
}
