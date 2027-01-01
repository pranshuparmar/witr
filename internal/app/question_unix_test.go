//go:build !windows

package app

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A runtime that isn't running is asked once for a command, and again for the
// next question of witr mcp: it may have been started since.
func TestQuestionBounds(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root runs no docker from a temporary folder")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho x >> " + log + "\necho 'Cannot connect to the Docker daemon' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	calls := func() int { b, _ := os.ReadFile(log); return strings.Count(string(b), "x") }
	want := 0
	t.Cleanup(func() { newQuestion(context.Background())() })
	for _, args := range [][]string{{"--container", "witr-no-such"}, {"all", "--container", "witr-no-such"}} {
		newQuestion(t.Context())()
		oldArgs := os.Args
		os.Args = append([]string{"witr"}, args...)
		cmd := Root()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args)
		_ = cmd.Execute()
		cmd.SetArgs(nil)
		os.Args = oldArgs
		if want++; calls() != want {
			t.Fatalf("witr %s: docker ran %d times, want one", strings.Join(args, " "), calls()-want+1)
		}
	}
	for range 2 {
		ask(t, "explain", `{"container":"witr-no-such"}`)
		if want++; calls() != want {
			t.Fatalf("witr mcp: docker ran %d times for a question, want one", calls()-want+1)
		}
	}
}
