//go:build darwin

package proc

import (
	"reflect"
	"testing"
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

// Each process gets what a per-process lsof call gives it: its first
// executable mapping, or nothing.
func TestParseLsofTxt(t *testing.T) {
	out := "p1\nftxt\nn/sbin/launchd\nftxt\nn/usr/lib/dyld\n" +
		"p1099\nftxt\nn/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)\n" +
		"p2000\n"
	want := map[int]string{
		1:    "/sbin/launchd",
		1099: "/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)",
	}
	if got := parseLsofTxt(out); !reflect.DeepEqual(got, want) {
		t.Errorf("parseLsofTxt = %+v, want %+v", got, want)
	}
}
