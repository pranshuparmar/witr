//go:build freebsd

package proc

import (
	"encoding/binary"
	"os"
	"testing"
)

func TestInCapabilityMode(t *testing.T) {
	record := make([]byte, kiProcSize)
	if inCapabilityMode(record) {
		t.Error("a record without the flag is in capability mode")
	}
	binary.NativeEndian.PutUint32(record[kiCrFlagsOff:], kiCrfCapabilityMode|0x80000000)
	if !inCapabilityMode(record) {
		t.Error("KI_CRF_CAPABILITY_MODE not seen")
	}
	if inCapabilityMode(nil) || inCapabilityMode(record[:100]) {
		t.Error("a short record is in capability mode")
	}
}

func TestMACLabel(t *testing.T) {
	for in, want := range map[string]string{
		"biba/high(low-high)\n": "biba/high(low-high)",
		"-\n":                   "",
		"":                      "",
	} {
		if got := macLabel(in); got != want {
			t.Errorf("macLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

// The test runs outside capability mode, and its record reads.
func TestSecurityLabelSelf(t *testing.T) {
	if kernelRecord(os.Getpid()) == nil {
		t.Fatal("no kinfo_proc record for the test itself")
	}
	if got := securityLabel(os.Getpid()); got != "" && !credentialsLabeled() {
		t.Errorf("securityLabel(self) = %q, want none", got)
	}
}
