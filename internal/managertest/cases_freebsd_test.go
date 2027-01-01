package managertest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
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
	// Two of the ways the ports' scripts have daemon(8) run a program. Only
	// root may read the pidfiles it writes.
	"rc-service-daemon": func(t *testing.T, h *harness) {
		h.rcService(t, "/usr/sbin/daemon", "-f -r -P ${pidfile} "+h.probeLine(t))
	},
	"rc-service-daemon-child": func(t *testing.T, h *harness) {
		h.rcService(t, "/usr/sbin/daemon", "-f -t ${name} -p ${pidfile} /usr/bin/env PROBE=1 ${procname} -pidfile "+h.path(t, "pid"), "procname="+h.probe)
	},
	// The program writes the pidfile itself, for root alone, and daemon(8)
	// none: nothing locks it.
	"rc-service-daemon-own-pidfile": func(t *testing.T, h *harness) {
		h.need(t, isRoot(), "to run as root, who alone can read the pidfile")
		h.rcService(t, "/usr/sbin/daemon", "-f -r "+h.probe+" -pidfile ${pidfile}", "procname="+h.probe, "umask 077")
	},
	// daemon(8) becomes a script that runs the program, which writes its
	// pidfile in a folder closed to others, as MySQL's server does.
	"rc-service-closed-folder": func(t *testing.T, h *harness) {
		h.need(t, isRoot(), "to run as root, who alone can read the pidfile")
		dir := "/var/db/witr_" + h.suffix
		h.root(t, "install", "-d", "-m", "750", dir)
		cleanUp(t, rootCommand, "rmdir", dir)
		run := h.write(t, "run.sh", 0o755, "#!/bin/sh\ntrap 'kill $!' TERM\n"+h.probe+" \"$@\" &\nwait $!\n")
		h.rcServiceIn(t, dir, "/usr/sbin/daemon", "-c -f "+run+" -pidfile ${pidfile}", "procname="+h.probe)
	},
	// A daemon(8) that was killed leaves its pidfile, which says nothing of a
	// copy of the program that someone starts later.
	"rc-service-daemon-left-over": func(t *testing.T, h *harness) {
		h.need(t, canRoot(), "root")
		name, _, pidFile := h.rcScript(t, "/var/run", "/usr/sbin/daemon", "-f -p ${pidfile} ${procname} -pidfile "+h.path(t, "pid"), "procname="+h.probe)
		h.root(t, "service", name, "onestart")
		cleanUp(t, rootCommand, "sh", "-c", "service "+name+" onestop || ! service "+name+" onestatus") // killed below
		pid := pidIn(t, h.path(t, "pid"), 30*time.Second)
		daemon := strings.TrimSpace(h.root(t, "ps", "-o", "ppid=", "-p", strconv.Itoa(pid)))
		h.root(t, "kill", "-9", daemon, strconv.Itoa(pid))
		h.root(t, "test", "-f", pidFile)

		h.root(t, "daemon", "-f", "-p", h.path(t, "daemon"), h.probe, "-pidfile", h.path(t, "copy"))
		pid = pidIn(t, h.path(t, "copy"), 30*time.Second)
		cleanUp(t, rootCommand, "kill", strconv.Itoa(pid))
		h.checkRc(t, want{source: model.SourceInit, name: "init"}, pid)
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
// service(8) does, and checks what witr says of the probe. more are further
// lines of the script.
func (h *harness) rcService(t *testing.T, program, args string, more ...string) {
	t.Helper()
	h.rcServiceIn(t, "/var/run", program, args, more...)
}

// rcServiceIn is rcService with the pidfile in dir.
func (h *harness) rcServiceIn(t *testing.T, dir, program, args string, more ...string) {
	t.Helper()
	h.need(t, canRoot(), "root")
	name, file, pidFile := h.rcScript(t, dir, program, args, more...)
	h.root(t, "service", name, "onestart")
	path, stop := h.path(t, "pid"), []string{"service", name, "onestop"}
	if strings.Contains(args, "-pidfile ${pidfile}") {
		path = pidFile
		if filepath.Base(program) == "daemon" {
			// onestop ends the probe alone, which daemon -r starts again.
			probe := "$(pgrep -f '^" + h.probe + " .*" + pidFile + "')"
			stop = []string{"sh", "-c", "d=$(ps -o ppid= -p " + probe + ") && [ $d -gt 1 ] && kill $d && pwait -t 10 $d"}
		}
	}
	cleanUp(t, rootCommand, stop...)
	h.checkRc(t, want{source: model.SourceBsdRc, name: name, unitFile: file}, pidIn(t, path, 30*time.Second))
}

// checkRc checks what witr says of pid, to root and to a user who may not
// read what root's services write.
func (h *harness) checkRc(t *testing.T, w want, pid int) {
	t.Helper()
	h.check(t, pid, w)
	if isRoot() {
		h.checkAs(t, []asker{h.nobody(t)}, w, pid, "--pid", strconv.Itoa(pid))
	}
}

// rcScript installs an rc.d script named after the case, its pidfile in dir.
func (h *harness) rcScript(t *testing.T, dir, program, args string, more ...string) (name, file, pidFile string) {
	t.Helper()
	name = "witr_" + h.suffix + "_" + strings.ReplaceAll(filepath.Base(t.Name()), "-", "_")
	pidFile = filepath.Join(dir, name+".pid")
	script := h.write(t, name, 0o755, fmt.Sprintf(`#!/bin/sh

# PROVIDE: %[1]s
# KEYWORD: shutdown

. /etc/rc.subr

name=%[1]s
rcvar=%[1]s_enable
pidfile=%[2]s
command=%[3]s
%[5]s
command_args="%[4]s"

load_rc_config $name
run_rc_command "$1"
`, name, pidFile, program, args, strings.Join(more, "\n")))
	file = "/usr/local/etc/rc.d/" + name
	h.root(t, "mkdir", "-p", "/usr/local/etc/rc.d")
	h.root(t, "install", "-m", "755", script, file)
	cleanUp(t, rootCommand, "rm", "-f", file, pidFile)
	return name, file, pidFile
}

// nobody asks as the user nobody, with a copy of witr where that user can
// reach it: root's home may be closed to others.
func (h *harness) nobody(t *testing.T) asker {
	t.Helper()
	dir, err := os.MkdirTemp("", "witr-nobody-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Errorf("clean up %s: %v", dir, err)
		}
	})
	witr := filepath.Join(dir, "witr")
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h.root(t, "install", "-m", "755", h.witr, witr)
	return asker{"nobody: ", func(args ...string) *exec.Cmd {
		cmd := exec.Command(witr, args[1:]...)
		cmd.Dir = "/"
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
		return cmd
	}}
}
