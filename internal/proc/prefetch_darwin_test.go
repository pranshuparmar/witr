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

// Each process gets what a per-process lsof call gives it: the working
// directory and the first executable mapping, or "unknown" with none.
func TestParseLsofCwdTxt(t *testing.T) {
	out := "p1\nfcwd\nn/\nftxt\nn/sbin/launchd\nftxt\nn/usr/lib/dyld\n" +
		"p1099\nfcwd\nn/Users/me/My Projects\nftxt\nn/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)\n" +
		"p2000\n"
	want := map[int]cwdBinary{
		1:    {"/", "/sbin/launchd"},
		1099: {"/Users/me/My Projects", "/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)"},
		2000: {"unknown", ""},
	}
	if got := parseLsofCwdTxt(out); !reflect.DeepEqual(got, want) {
		t.Errorf("parseLsofCwdTxt = %+v, want %+v", got, want)
	}
}

func TestLsofRowsByPID(t *testing.T) {
	out := "COMMAND     PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME\n" +
		"launchd       1 root  cwd    DIR   1,17      640    2 /\n" +
		"Google\\x20   900 me    txt    REG   1,17   123456  999 /Applications/Google Chrome.app\n" +
		"launchd       1 root    3u   REG   1,17        0  100 /private/var/run/x.lock\n"
	got := lsofRowsByPID(out)
	if len(got) != 2 || len(got[1]) != 2 || len(got[900]) != 1 {
		t.Errorf("rows = %v", got)
	}
}

func TestLsofFieldsByPID(t *testing.T) {
	out := "p1\nf3\nn/private/var/run/a.lock\np900\nf4\nn/tmp/b\n"
	want := map[int]string{1: "p1\nf3\nn/private/var/run/a.lock\n", 900: "p900\nf4\nn/tmp/b\n"}
	if got := lsofFieldsByPID(out); !reflect.DeepEqual(got, want) {
		t.Errorf("lsofFieldsByPID = %v, want %v", got, want)
	}
}
