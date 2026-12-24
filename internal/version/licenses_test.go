package version

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// licenses.sh finds Go's license in GOROOT, or in the folder above it, where
// Homebrew keeps it, and takes no other program's for it.
func TestLicensesScriptFindsGos(t *testing.T) {
	script, err := filepath.Abs("../../packaging/licenses.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); os.IsNotExist(err) {
		t.Skip("packaging/licenses.sh isn't in this source tree (packaged builds ship only the Go sources)")
	}
	bash, err := exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs bash")
	}

	const gos, others = "Copyright 2009 The Go Authors.\n", "Copyright 2020 Somebody Else\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		ok    bool
	}{
		{"in GOROOT", map[string]string{"libexec/LICENSE": gos, "LICENSE": others}, true},
		{"above GOROOT (Homebrew)", map[string]string{"LICENSE": gos}, true},
		{"only another program's above it", map[string]string{"LICENSE": others}, false},
		{"nowhere", nil, false},
	} {
		dir := t.TempDir()
		goroot := filepath.Join(dir, "libexec")
		if err := os.Mkdir(goroot, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range tt.files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// A stand-in for go, which only has to say where it is installed.
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n[ \"$2\" = GOROOT ] && echo \"$TEST_GOROOT\" || echo go1.99\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bash, script)
		cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "TEST_GOROOT="+goroot)
		out, err := cmd.Output()
		if (err == nil) != tt.ok {
			t.Errorf("%s: %v, want success %v", tt.name, err, tt.ok)
		}
		if got := strings.Contains(string(out), "Go 1.99 (https://go.dev)") && strings.Contains(string(out), gos); got != tt.ok || strings.Contains(string(out), others) {
			t.Errorf("%s: Go's license printed: %v, want %v; another program's: %v", tt.name, got, tt.ok, strings.Contains(string(out), others))
		}
	}
}
