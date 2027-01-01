//go:build darwin

package proc

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestPsRows(t *testing.T) {
	out := "    1     0     0 Mon Nov 30 10:59:31 2026 Ss    0.0  12345 /sbin/launchd\n" +
		"  547     1    65 Mon Nov 30 10:59:40 2026 Ss    0.1   8192 /usr/sbin/mDNSResponder -launchd\n" +
		"garbage\n"
	whole := psRows(out, true)
	if whole[547] != "547     1    65 Mon Nov 30 10:59:40 2026 Ss    0.1   8192 /usr/sbin/mDNSResponder -launchd" || len(whole) != 2 {
		t.Errorf("whole rows = %v", whole)
	}
	comm := psRows("  1 /sbin/launchd\n 1099 /Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)\n", false)
	if comm[1099] != "/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)" {
		t.Errorf("text after the pid = %q", comm[1099])
	}
}

// ps is started once for a process and all those above it, and each reads as it
// does alone.
func TestChainAhead(t *testing.T) {
	dir := t.TempDir()
	log, ps := filepath.Join(dir, "log"), filepath.Join(dir, "ps")
	if err := os.WriteFile(ps, []byte("#!/bin/sh\necho \"$*\" >>'"+log+"'\nexec /bin/ps \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	useFakeTool(t, "ps", ps)
	chain, err := ResolveAncestry(os.Getpid())
	if err != nil || len(chain) < 2 {
		t.Fatalf("%d processes, %v", len(chain), err)
	}
	asked, _ := os.ReadFile(log)
	if n := strings.Count(string(asked), psProcessFormat); n != 1 {
		t.Errorf("ps was asked %d times for %d processes:\n%s", n, len(chain), asked)
	}
	alone, err := resolveAncestry(os.Getpid(), ReadProcess, processGone)
	if err != nil || len(alone) != len(chain) {
		t.Fatalf("one by one: %d processes, %v; want %d", len(alone), err, len(chain))
	}
	for i := range chain {
		for _, p := range []*model.Process{&chain[i], &alone[i]} {
			p.CPUPercent, p.MemoryRSS, p.MemoryPercent, p.Health, p.Sockets = 0, 0, 0, "", nil // these change
		}
		if !reflect.DeepEqual(chain[i], alone[i]) {
			t.Errorf("read ahead\n%+v\nalone\n%+v", chain[i], alone[i])
		}
	}
	// One that ps didn't list then, such as a session's leader, is read alone.
	if p, err := chainAhead(os.Getppid())(os.Getpid()); err != nil || p.PID != os.Getpid() {
		t.Errorf("a process outside the chain: %d, %v", p.PID, err)
	}
}
