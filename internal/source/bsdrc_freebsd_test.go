//go:build freebsd

package source

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func withRcDirs(t *testing.T, scripts ...string) string {
	t.Helper()
	dir := t.TempDir()
	old := rcDirs
	rcDirs = []string{dir}
	t.Cleanup(func() { rcDirs = old })
	for _, s := range scripts {
		if err := os.WriteFile(filepath.Join(dir, s), []byte("#!/bin/sh\n# description: test service\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A process adopted by init is an rc.d service only when a script of its
// name exists (B3 in the FreeBSD regression).
func TestBsdRcNeedsAScript(t *testing.T) {
	withRcDirs(t, "local_unbound")
	orphan := []model.Process{{PID: 1, Command: "init"}, {PID: 500, PPID: 1, Command: "witre2e-tcp"}}
	if src := detectBsdRc(orphan); src != nil {
		t.Errorf("detectBsdRc = %+v for a process with no rc.d script, want nil", src)
	}
	if src := detect(orphan); src.Type != model.SourceInit {
		t.Errorf("detect = %+v, want init", src)
	}
	svc := []model.Process{{PID: 1, Command: "init"}, {PID: 501, PPID: 1, Command: "local-unbound"}}
	src := detectBsdRc(svc)
	if src == nil || src.Name != "local_unbound" || src.UnitFile == "" || src.Description != "test service" {
		t.Errorf("detectBsdRc = %+v, want rc.d local_unbound with its script", src)
	}
}

func TestResolveRcScriptRejectsPaths(t *testing.T) {
	withRcDirs(t, "ok")
	for _, n := range []string{"", "../ok", "a/b"} {
		if p := resolveRcScript(n); p != "" {
			t.Errorf("resolveRcScript(%q) = %q, want \"\"", n, p)
		}
	}
}

// nginx started by hand (parent init) isn't the nginx
// service when the service's pidfile says it isn't running or names
// another PID.
func TestBsdRcHandStartedServer(t *testing.T) {
	withRcDirs(t, "nginx")
	old := rcPidfileDisowns
	t.Cleanup(func() { rcPidfileDisowns = old })
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 900, PPID: 1, Command: "nginx"}}
	rcPidfileDisowns = func(string, int) bool { return true }
	if src := detectBsdRc(chain); src != nil {
		t.Errorf("detectBsdRc = %+v, want none: the pidfile disowns it", src)
	}
	rcPidfileDisowns = func(string, int) bool { return false }
	if src := detectBsdRc(chain); src == nil || src.Name != "nginx" {
		t.Errorf("detectBsdRc = %+v, want nginx", src)
	}
}

// A service credited by name covers what it started, as one found by its
// pidfile does: nginx's workers aren't init's when their master is nginx's.
func TestBsdRcByNameCoversChildren(t *testing.T) {
	withRcDirs(t, "nginx", "worker")
	old := rcPidfileDisowns
	t.Cleanup(func() { rcPidfileDisowns = old })
	disowned := false
	rcPidfileDisowns = func(_ string, pid int) bool {
		if pid != 900 {
			t.Errorf("asked about pid %d, want the master's, 900", pid)
		}
		return disowned
	}
	master := model.Process{PID: 900, PPID: 1, Command: "nginx"}
	chain := []model.Process{{PID: 1, Command: "init"}, master, {PID: 901, PPID: 900, Command: "nginx"}}
	if src := detect(chain); src.Type != model.SourceBsdRc || src.Name != "nginx" || src.UnitFile == "" {
		t.Errorf("worker: %+v, want nginx (bsdrc) as its master", src)
	}
	// In a jail, which hides init, the chain starts at the master.
	if src := detect(chain[1:]); src.Type != model.SourceBsdRc || src.Name != "nginx" {
		t.Errorf("worker in a jail: %+v, want nginx (bsdrc)", src)
	}
	disowned = true
	if src := detect(chain); src.Type != model.SourceInit {
		t.Errorf("worker of a disowned master: %+v, want init", src)
	}
	// Only the process init holds can be the service's: a child of
	// something else doesn't become one by its name.
	disowned = false
	other := []model.Process{{PID: 1, Command: "init"}, {PID: 900, PPID: 1, Command: "launcher"}, {PID: 901, PPID: 900, Command: "worker"}}
	if src := detect(other); src.Type != model.SourceInit {
		t.Errorf("a child named as a script: %+v, want init", src)
	}
	// A shell in between is what started the target.
	shell := []model.Process{{PID: 1, Command: "init"}, master, {PID: 901, PPID: 900, Command: "sh"}, {PID: 902, PPID: 901, Command: "logger"}}
	if src := detectBsdRc(shell); src != nil {
		t.Errorf("below a shell: %+v, want none", src)
	}
}

// postfix's process is called master, and without root its pidfile can't be
// read: the program its script alone starts names the service, for the
// master and what it started. A program that runs anything names none.
func TestBsdRcByProgram(t *testing.T) {
	withRcDirs(t, "postfix", "app")
	oldDisowns, oldOf := rcPidfileDisowns, rcServiceOf
	t.Cleanup(func() { rcPidfileDisowns, rcServiceOf = oldDisowns, oldOf })
	disowned := false
	rcPidfileDisowns = func(name string, _ int) bool { return disowned }
	rcServiceOf = func(exe string) string {
		return map[string]string{"/usr/local/libexec/postfix/master": "postfix", "/usr/sbin/daemon": "app", "/usr/local/bin/java": "app", "/usr/local/bin/nu": "app"}[exe]
	}
	master := model.Process{PID: 900, PPID: 1, Command: "master", Exe: "/usr/local/libexec/postfix/master"}
	for _, chain := range [][]model.Process{
		{{PID: 1, Command: "init"}, master},
		{master}, // in a jail, which hides init
		{{PID: 1, Command: "init"}, master, {PID: 901, PPID: 900, Command: "qmgr"}},
	} {
		if src := detect(chain); src.Type != model.SourceBsdRc || src.Name != "postfix" || src.UnitFile == "" {
			t.Errorf("%s: %+v, want postfix (bsdrc)", chain[len(chain)-1].Command, src)
		}
	}
	disowned = true
	if src := detect([]model.Process{{PID: 1, Command: "init"}, master}); src.Type != model.SourceInit {
		t.Errorf("disowned by the pidfile: %+v, want init", src)
	}
	if src := detect([]model.Process{master}); src.Type != model.SourceUnknown {
		t.Errorf("disowned by the pidfile, in a jail: %+v, want unknown", src)
	}
	disowned = false
	for _, p := range []model.Process{
		{PID: 900, PPID: 1, Command: "daemon", Exe: "/usr/sbin/daemon"},
		{PID: 900, PPID: 1, Command: "java", Exe: "/usr/local/bin/java"},
		{PID: 900, PPID: 1, Command: "nu", Exe: "/usr/local/bin/nu"}, // a shell its package doesn't add to /etc/shells
	} {
		if src := detectBsdRc([]model.Process{{PID: 1, Command: "init"}, p}); src != nil {
			t.Errorf("%s: %+v, want none", p.Command, src)
		}
	}
}
