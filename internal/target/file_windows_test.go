//go:build windows

package target

import (
	"testing"
	"unsafe"
)

// rmUniqueProcess / rmProcessInfo must match the Win32 structs byte-for-byte or
// RmGetList misreads the kernel-filled buffer. RM_PROCESS_INFO = 12 (unique
// process) + 512 (app name) + 128 (service name) + 16 (four 32-bit fields) = 668.
func TestRmProcessInfoSize(t *testing.T) {
	if got := unsafe.Sizeof(rmUniqueProcess{}); got != 12 {
		t.Errorf("sizeof(rmUniqueProcess) = %d, want 12", got)
	}
	if got := unsafe.Sizeof(rmProcessInfo{}); got != 668 {
		t.Errorf("sizeof(rmProcessInfo) = %d, want 668", got)
	}
}

// Restart Manager gets a path as Win32 spells it: without the \\?\ prefix,
// and for a UNC path with its leading \\, not as the relative UNC\srv\share.
func TestRmPathDropsExtendedPrefix(t *testing.T) {
	for in, want := range map[string]string{
		`\\?\C:\dir\f.txt`:        `C:\dir\f.txt`,
		`\\?\UNC\srv\share\f.txt`: `\\srv\share\f.txt`,
		`\\srv\share\f.txt`:       `\\srv\share\f.txt`,
	} {
		if got, err := rmPath(in); err != nil || got != want {
			t.Errorf("rmPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}
