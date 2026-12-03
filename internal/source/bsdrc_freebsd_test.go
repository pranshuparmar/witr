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
