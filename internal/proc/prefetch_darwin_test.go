//go:build darwin

package proc

import "testing"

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
