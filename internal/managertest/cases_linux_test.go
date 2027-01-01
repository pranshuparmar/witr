package managertest

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var cases = map[string]testCase{
	"systemd-service": func(t *testing.T, h *harness) {
		u := h.unit(t, false, "[Service]\nExecStart=%s", h.probeLine(t))
		h.check(t, u.start(t), want{source: model.SourceSystemd, name: u.service, unitFile: u.file})
	},
	// #280: the script a service starts is the service's, not a shell someone
	// typed in, and so is what the script runs. Linux names a script run by
	// its path after the script; only one given to sh shows as a shell.
	"systemd-wrapper-script": func(t *testing.T, h *harness) {
		u := h.unit(t, false, "[Service]\nExecStart=/bin/sh %s", h.wrapper(t))
		h.check(t, u.start(t), want{source: model.SourceSystemd, name: u.service, unitFile: u.file})
	},
	"systemd-forking-service": func(t *testing.T, h *harness) {
		u := h.unit(t, false, "[Service]\nType=forking\nPIDFile=%s\nExecStart=%s -daemonize", h.path(t, "pid"), h.probeLine(t))
		h.check(t, u.start(t), want{source: model.SourceSystemd, name: u.service, unitFile: u.file})
	},
	"systemd-timer": func(t *testing.T, h *harness) {
		u := h.unit(t, false, "[Service]\nExecStart=%s", h.probeLine(t))
		u.add(t, "timer", "[Timer]\nOnActiveSec=1s\nOnCalendar=*-*-* 06:00:00\nAccuracySec=100ms\n")
		u.ctl(t, "start", u.name+".timer")
		h.check(t, pidIn(t, h.path(t, "pid"), 30*time.Second), want{
			source: model.SourceSystemd, name: u.service, unitFile: u.file,
			details: map[string]string{"schedule": "OnActiveSec=1s; OnCalendar=*-*-* 06:00:00"},
		})
	},
	"systemd-restarts": func(t *testing.T, h *harness) {
		u := h.unit(t, false, "[Unit]\nStartLimitIntervalSec=0\n[Service]\nRestart=always\nRestartSec=100ms\nExecStart=%s -fail-until %s",
			h.probeLine(t), h.path(t, "tries"))
		h.check(t, u.start(t), want{
			source: model.SourceSystemd, name: u.service, unitFile: u.file,
			warning: "restarted 7 times", exit: 1,
		})
	},
	"systemd-user-service": func(t *testing.T, h *harness) {
		u := h.unit(t, true, "[Service]\nExecStart=/bin/sh %s", h.wrapper(t))
		h.check(t, u.start(t), want{source: model.SourceSystemd, name: u.service, unitFile: u.file})
	},
	// #296 and #299: a service that isn't running is named beside a program
	// that only has its name as an argument, and suggested for a misspelt one.
	"systemd-failed-service":      func(t *testing.T, h *harness) { failedService(t, h, false) },
	"systemd-user-failed-service": func(t *testing.T, h *harness) { failedService(t, h, true) },
	"cron": func(t *testing.T, h *harness) {
		cronJob(t, h, want{source: model.SourceCron, name: "cron", details: map[string]string{"service": "cron.service"}})
	},
	"docker": func(t *testing.T, h *harness) {
		h.need(t, exec.Command("docker", "info").Run() == nil, "Docker, running and open to this user")
		c := h.container(t, "docker", thisUser)
		h.checkContainer(t, c, "docker")
	},
	"podman-rootless": func(t *testing.T, h *harness) {
		h.need(t, !isRoot() && exec.Command("podman", "info").Run() == nil, "Podman, as an ordinary user")
		c := h.container(t, "podman", thisUser)
		h.checkContainer(t, c, "podman")
	},
	"podman-root": func(t *testing.T, h *harness) {
		h.need(t, canRoot() && hasProgram("podman"), "Podman and root")
		c := h.container(t, "podman", rootCommand)
		h.check(t, c.pid, want{source: model.SourceContainer, name: "podman"})
	},
	// #282: a container's file isn't the machine's file at the same path.
	"file-in-container": func(t *testing.T, h *harness) {
		h.need(t, exec.Command("docker", "info").Run() == nil, "Docker, running and open to this user")
		file := h.write(t, "held", 0o644, "")
		h.container(t, "docker", thisUser, "-hold", file)
		h.checkTarget(t, want{exit: 2}, 0, "--file", file)

		cmd := exec.Command(h.probe, "-hold", file, "-pidfile", h.path(t, "pid"))
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		})
		pidIn(t, h.path(t, "pid"), 10*time.Second)
		for _, who := range h.askers() {
			if r, _, out := h.ask(t, who, "--file", file); r.Process.PID != cmd.Process.Pid {
				t.Errorf("%switr --file: found pid %d, want %d, which holds the file here\n%s", who.name, r.Process.PID, cmd.Process.Pid, out)
			}
		}
	},
}

func failedService(t *testing.T, h *harness, user bool) {
	u := h.unit(t, user, "[Service]\nExecStart=/bin/false")
	misspelt := strings.Replace(u.name, "failed", "faield", 1)
	suggested := func(when string) {
		for _, who := range h.askers() {
			r, code, out := h.ask(t, who, misspelt)
			if code != 2 || len(r.Suggestions) != 1 || r.Suggestions[0].Args[0] != u.name {
				t.Errorf("%switr %s, for one that %s: exit code %d, want 2 and %s suggested\n%s", who.name, misspelt, when, code, u.name, out)
			}
		}
	}
	suggested("was never started")
	_ = u.command("systemctl", "start", u.service).Run() // it fails, and says so or not
	for i := 0; i < 50 && u.command("systemctl", "is-failed", "-q", u.service).Run() != nil; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	suggested("failed")

	file := filepath.Join(t.TempDir(), u.name)
	cmd := exec.Command(h.probe, "-pidfile", file)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	pidIn(t, file, 10*time.Second)
	for _, who := range h.askers() {
		r, _, out := h.ask(t, who, u.name)
		if r.Process.PID != cmd.Process.Pid || len(r.NotRunning) != 1 || r.NotRunning[0].Name != u.service || r.NotRunning[0].State != model.EndFailed {
			t.Errorf("%switr %s: want pid %d explained, and %s named as failed\n%s", who.name, u.name, cmd.Process.Pid, u.service, out)
		}
	}
}

// unit is a systemd unit of the test's own, in the folder systemd forgets at
// the next boot.
type unit struct {
	h             *harness
	user          bool // the user's own manager's
	name, service string
	folder, file  string
}

// unit writes a service unit for the system's manager, or the user's.
func (h *harness) unit(t *testing.T, user bool, format string, args ...any) *unit {
	t.Helper()
	u := &unit{h: h, user: user, name: "witr-" + h.suffix + "-" + filepath.Base(t.Name()), folder: "/run/systemd/system"}
	if user {
		runtimeDir := fmt.Sprintf("/run/user/%d", os.Getuid())
		_, err := os.Stat(runtimeDir + "/systemd/private")
		h.need(t, !isRoot() && err == nil, "a systemd user manager")
		u.folder = runtimeDir + "/systemd/user"
		if err := os.MkdirAll(u.folder, 0o755); err != nil {
			t.Fatal(err)
		}
	} else {
		_, err := os.Stat("/run/systemd/system")
		h.need(t, err == nil, "systemd")
		h.need(t, canRoot(), "root (sudo without a password)")
	}
	u.service = u.name + ".service"
	t.Cleanup(func() { u.checkGone(t) }) // after all that add cleans up
	u.file = u.add(t, "service", fmt.Sprintf(format, args...)+"\n")
	return u
}

// add installs one of the unit's files, and removes it when the test ends.
func (u *unit) add(t *testing.T, kind, text string) string {
	t.Helper()
	from := u.h.write(t, kind, 0o644, text)
	file := filepath.Join(u.folder, u.name+"."+kind)
	command(t, u.command("install", "-m", "644", from, file))
	cleanUp(t, u.command, "systemctl", "daemon-reload")
	cleanUp(t, u.command, "rm", "-f", file)
	// systemd keeps a unit whose program ended with an error, as a shell that
	// is told to stop does. For one that ended well this fails: it's gone.
	t.Cleanup(func() { _ = u.command("systemctl", "reset-failed", u.name+"."+kind).Run() })
	cleanUp(t, u.command, "systemctl", "stop", u.name+"."+kind)
	u.ctl(t, "daemon-reload")
	return file
}

// checkGone fails the test when systemd still lists one of the unit's files.
func (u *unit) checkGone(t *testing.T) {
	t.Helper()
	var left []byte
	var err error
	for range 50 { // it forgets them a moment later
		left, err = u.command("systemctl", "list-units", "--all", "--plain", "--no-legend", "--no-pager", u.name+".*").CombinedOutput()
		if err == nil && len(bytes.TrimSpace(left)) == 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Errorf("systemd still has %s: %v\n%s", u.name, err, left)
}

func (u *unit) command(args ...string) *exec.Cmd {
	if !u.user {
		return rootCommand(args...)
	}
	if args[0] == "systemctl" {
		args = append([]string{"systemctl", "--user"}, args[1:]...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("XDG_RUNTIME_DIR=/run/user/%d", os.Getuid()))
	return cmd
}

func (u *unit) ctl(t *testing.T, args ...string) {
	t.Helper()
	command(t, u.command(append([]string{"systemctl"}, args...)...))
}

// start starts the service and returns the PID its probe writes.
func (u *unit) start(t *testing.T) int {
	t.Helper()
	// The one that fails at first makes systemctl start fail too.
	_ = u.command("systemctl", "start", u.service).Run()
	return pidIn(t, u.h.path(t, "pid"), 30*time.Second)
}

// container is a running container of the test's own.
type container struct {
	name string
	pid  int
	port string // on this machine
}

// container runs the probe, with args, in a container of runtime, a
// docker-like command, through as. The image holds nothing else, so none is
// pulled.
func (h *harness) container(t *testing.T, runtime string, as func(...string) *exec.Cmd, args ...string) container {
	t.Helper()
	name := "witr-" + h.suffix + "-" + filepath.Base(t.Name())
	image := name + ":test"
	load := as(runtime, "import", "--change", `ENTRYPOINT ["/probe"]`, "-", image)
	load.Stdin = h.imageFiles(t)
	command(t, load)
	cleanUp(t, as, runtime, "rmi", "-f", image)

	run := []string{runtime, "run", "-d", "--name", name, "-p", "127.0.0.1::8080", image, "-listen", ":8080"}
	command(t, as(append(run, args...)...))
	cleanUp(t, as, runtime, "rm", "-f", name)

	c := container{name: name}
	pid, err := strconv.Atoi(command(t, as(runtime, "inspect", "-f", "{{.State.Pid}}", name)))
	if err != nil || pid == 0 {
		t.Fatalf("%s runs no process: %v\n%s", name, err, command(t, as(runtime, "logs", name)))
	}
	c.pid = pid
	_, c.port, _ = strings.Cut(command(t, as(runtime, "port", name, "8080/tcp")), ":")
	return c
}

// imageFiles is an image's only layer: the probe.
func (h *harness) imageFiles(t *testing.T) *bytes.Buffer {
	t.Helper()
	b, err := os.ReadFile(h.probe)
	var layer bytes.Buffer
	w := tar.NewWriter(&layer)
	err = errors.Join(err, w.WriteHeader(&tar.Header{Name: "probe", Mode: 0o755, Size: int64(len(b))}))
	_, werr := w.Write(b)
	if err = errors.Join(err, werr, w.Close()); err != nil {
		t.Fatal(err)
	}
	return &layer
}

// checkContainer checks the three ways to ask about a container: by its
// process, its name and the port it publishes.
func (h *harness) checkContainer(t *testing.T, c container, runtime string) {
	t.Helper()
	cmdline, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", c.pid))
	h.need(t, bytes.HasPrefix(cmdline, []byte("/probe\x00")), "containers that run in this system, not in Docker Desktop's")
	w := want{source: model.SourceContainer, name: runtime}
	h.check(t, c.pid, w)
	h.checkTarget(t, w, c.pid, "--container", c.name)
	h.checkTarget(t, w, c.pid, "--port", c.port)
}
