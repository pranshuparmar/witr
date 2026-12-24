//go:build windows

package proc

import (
	"os"
	"testing"
)

func TestReadExtendedInfoSelf(t *testing.T) {
	mem, stats, _, fdCount, _, threadCount, err := ReadExtendedInfo(os.Getpid())
	if err != nil || mem == nil || stats == nil {
		t.Fatalf("ReadExtendedInfo(self) = %+v, %+v, %v", mem, stats, err)
	}
	if stats.ReadOps == nil || stats.WriteOps == nil {
		t.Errorf("IO = %+v, want the operations Windows counts", stats)
	}
	if mem.Shared != nil || mem.Text != nil || mem.Data != nil {
		t.Errorf("Memory = %+v, want no fields only Linux gives", mem)
	}
	if mem.RSS == 0 {
		t.Errorf("RSS = 0, want > 0")
	}
	if mem.RSSMB <= 0 {
		t.Errorf("RSSMB = %v, want > 0", mem.RSSMB)
	}
	if mem.VMS == 0 {
		t.Errorf("VMS = 0, want > 0")
	}
	if threadCount < 1 {
		t.Errorf("threadCount = %d, want >= 1", threadCount)
	}
	if fdCount < 1 {
		t.Errorf("fdCount = %d, want >= 1", fdCount)
	}
}

func TestReadExtendedInfoNonexistentPID(t *testing.T) {
	if _, _, _, _, _, _, err := ReadExtendedInfo(0); err == nil {
		t.Errorf("ReadExtendedInfo(0) returned no error; want OpenProcess failure")
	}
}
