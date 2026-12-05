//go:build linux

package proc

import (
	"os"
	"testing"
)

func TestLacksPtrace(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		lacks, ok    bool
	}{
		{"podman's default set", "Name:\twitr\nCapInh:\t0000000000000000\nCapEff:\t00000000800405fb\nCapBnd:\t00000000800405fb\n", true, true},
		{"docker's default set", "CapEff:\t00000000a80425fb\n", true, true},
		{"with --cap-add SYS_PTRACE", "CapEff:\t00000000a80c25fb\n", false, true},
		{"root on a host", "CapEff:\t000001ffffffffff\n", false, true},
		{"no capabilities", "CapEff:\t0000000000000000\n", true, true},
		{"no CapEff line", "Name:\twitr\n", false, false},
		{"unreadable mask", "CapEff:\tzz\n", false, false},
	} {
		lacks, ok := lacksPtrace(tc.status)
		if lacks != tc.lacks || ok != tc.ok {
			t.Errorf("%s: lacksPtrace = %v, %v; want %v, %v", tc.name, lacks, ok, tc.lacks, tc.ok)
		}
	}
}

// Only root can lack CAP_SYS_PTRACE in a way that matters: another user
// never sees other users' files anyway.
func TestRootLacksPtraceLive(t *testing.T) {
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	lacks, ok := lacksPtrace(string(status))
	if !ok {
		t.Fatalf("no CapEff in /proc/self/status:\n%s", status)
	}
	if want := os.Geteuid() == 0 && lacks; RootLacksPtrace() != want {
		t.Errorf("RootLacksPtrace = %v, want %v (euid %d, CAP_SYS_PTRACE lacking: %v)", !want, want, os.Geteuid(), lacks)
	}
}
