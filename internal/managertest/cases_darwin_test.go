package managertest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var cases = map[string]testCase{
	"launch-daemon": func(t *testing.T, h *harness) {
		h.launchd(t, "system", rootCommand, h.probe, "-pidfile", h.path(t, "pid"))
	},
	"launch-daemon-wrapper-script": func(t *testing.T, h *harness) {
		h.launchd(t, "system", rootCommand, h.wrapper(t))
	},
	"launch-agent": func(t *testing.T, h *harness) {
		h.launchd(t, userDomain(), thisUser, h.probe, "-pidfile", h.path(t, "pid"))
	},
	// #280: the script a job starts is the job's, not a shell someone typed in.
	"launch-agent-wrapper-script": func(t *testing.T, h *harness) {
		h.launchd(t, userDomain(), thisUser, "/bin/sh", h.wrapper(t))
	},
}

// userDomain is where launchd keeps this user's jobs: the login session's, or
// the user's own without one.
func userDomain() string {
	gui := fmt.Sprintf("gui/%d", os.Getuid())
	if exec.Command("launchctl", "print", gui).Run() == nil {
		return gui
	}
	return fmt.Sprintf("user/%d", os.Getuid())
}

// launchd loads a job that runs program into domain, and checks what witr says
// of the probe it starts. The job's file stays in the test's folder, so launchd
// forgets the job at the next boot.
func (h *harness) launchd(t *testing.T, domain string, as func(...string) *exec.Cmd, program ...string) {
	t.Helper()
	if domain == "system" {
		h.need(t, canRoot(), "root (sudo without a password)")
	}
	h.need(t, domain != "user/0", "a login session: launchd takes no jobs into root's own domain without one")
	label := "org.witr.test." + h.suffix + "." + filepath.Base(t.Name())
	plist := h.write(t, label+".plist", 0o644, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>`+label+`</string>
<key>ProgramArguments</key><array><string>`+strings.Join(program, "</string><string>")+`</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
</dict></plist>
`)
	if domain == "system" {
		// launchd takes a system job only from a file of root's.
		h.root(t, "chown", "root:wheel", plist)
	}
	// launchd follows symlinks: root's home, /var/root, is in /private/var.
	file, err := filepath.EvalSymlinks(plist)
	if err != nil {
		t.Fatal(err)
	}
	command(t, as("launchctl", "bootstrap", domain, plist))
	// 36 is a job still on its way out.
	cleanUp(t, as, "/bin/sh", "-c", "launchctl bootout "+domain+"/"+label+"; case $? in 0|36) ;; *) exit 1 ;; esac")
	h.check(t, pidIn(t, h.path(t, "pid"), 30*time.Second), want{
		source: model.SourceLaunchd, name: label, unitFile: file,
		details: map[string]string{"triggers": "RunAtLoad", "keepalive": "true"},
	})
}
