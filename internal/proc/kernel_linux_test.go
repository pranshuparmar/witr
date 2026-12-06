//go:build linux

package proc

import (
	"os"
	"testing"
)

func TestKernelThreadStat(t *testing.T) {
	cases := map[string]bool{
		"2 (kthreadd) S 0 0 0 0 -1 2129984 0 0":             true,  // flags 0x208040: PF_KTHREAD set
		"812 (sshd) S 1 812 812 0 -1 4194560 1234 0":        false, // flags 0x400100
		"99 (name with ) paren) S 1 99 99 0 -1 2097152 0 0": true,
		"7 (short) S 1": false,
		"garbage":       false,
		"5 (x) S 1 5 5 0 -1 notanumber 0 0 0 0 0 0 0 0 0 0 0 0 0": false,
	}
	for stat, want := range cases {
		if got := kernelThreadStat(stat); got != want {
			t.Errorf("kernelThreadStat(%q) = %v, want %v", stat, got, want)
		}
	}
}

func TestListAllLeavesOutTheKernel(t *testing.T) {
	list, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	self := false
	for i, p := range list {
		if p.PID <= 0 || kernelProcess(p) {
			t.Errorf("listed the kernel's own process %+v", p)
		}
		if i > 0 && list[i-1].PID >= p.PID {
			t.Errorf("not in PID order at %d", i)
		}
		self = self || p.PID == os.Getpid()
	}
	if !self {
		t.Error("the test process itself should be listed")
	}
}
