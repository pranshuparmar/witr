//go:build darwin

package proc

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGetCwdAndBinaryPath(t *testing.T) {
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "fakebin")
	cwdPath := filepath.Join(tmpDir, "fakecwd")
	if err := os.WriteFile(binPath, []byte("ok"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.Mkdir(cwdPath, 0o755); err != nil {
		t.Fatalf("mkdir cwd: %v", err)
	}

	// Create a fake lsof command that emits both cwd and txt entries.
	fakeBinDir := filepath.Join(tmpDir, "bin")
	if err := os.Mkdir(fakeBinDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	lsofScript := filepath.Join(fakeBinDir, "lsof")
	script := fmt.Sprintf("#!/bin/sh\nprintf 'p123\\nfcwd\\nn%s\\nftxt\\nn%s\\n'", cwdPath, binPath)
	if err := os.WriteFile(lsofScript, []byte(script), 0o755); err != nil {
		t.Fatalf("write lsof script: %v", err)
	}

	useFakeTool(t, "lsof", lsofScript)

	cwd, bin := getCwdAndBinaryPath(123)
	if cwd != cwdPath {
		t.Fatalf("getCwdAndBinaryPath() cwd = %q, want %q", cwd, cwdPath)
	}
	if bin != binPath {
		t.Fatalf("getCwdAndBinaryPath() binPath = %q, want %q", bin, binPath)
	}

	// Binary exists — not deleted
	_, err := os.Stat(bin)
	if os.IsNotExist(err) {
		t.Fatalf("expected binary to exist")
	}

	// Delete binary, verify stat detects it
	if err := os.Remove(binPath); err != nil {
		t.Fatalf("rm: %v", err)
	}
	_, err = os.Stat(bin)
	if !os.IsNotExist(err) {
		t.Fatalf("expected binary to be detected as deleted")
	}
}

func TestUnescapeLsof(t *testing.T) {
	for printed, want := range map[string]string{
		"/usr/sbin/cron":             "/usr/sbin/cron",
		`/tmp/a\tb`:                  "/tmp/a\tb",
		`/tmp/line\nbreak`:           "/tmp/line\nbreak",
		"/tmp/esc^[[31m":             "/tmp/esc\x1b[31m",
		`/tmp/caf\xc3\xa9`:           "/tmp/café",
		"/tmp/del^?":                 "/tmp/del\x7f",
		`/tmp/not\qan escape^`:       `/tmp/not\qan escape^`,
		"/Applications/A^B Tool.app": "/Applications/A\x02 Tool.app",
	} {
		if got := unescapeLsof(printed); got != want {
			t.Errorf("unescapeLsof(%q) = %q, want %q", printed, got, want)
		}
	}
}

// An executable is reported deleted only when lsof printed its path as is
// and nothing is there: a path lsof escaped isn't the file's real name.
func TestExecutableDeleted(t *testing.T) {
	dir := t.TempDir()
	tabbed := filepath.Join(dir, "with\ttab")
	if err := os.WriteFile(tabbed, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		printed string
		want    bool
	}{
		{"", false},
		{tabbed, false},
		{filepath.Join(dir, `with\ttab`), false},
		{filepath.Join(dir, `gone\ttoo`), false},
		{filepath.Join(dir, "gone"), true},
	}
	for _, tc := range cases {
		if got := executableDeleted(tc.printed); got != tc.want {
			t.Errorf("executableDeleted(%q) = %v, want %v", tc.printed, got, tc.want)
		}
	}
}
