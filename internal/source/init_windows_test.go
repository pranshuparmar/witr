//go:build windows

package source

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Windows starts its session processes through launchers that exit by design,
// so a chain that begins at one is init's, without the no-supervisor warning
// or exit 6; a chain cut anywhere else is a real cut, as on Linux.
func TestDetectWindowsSessionRoot(t *testing.T) {
	for _, tc := range []struct {
		chain []model.Process
		name  string
		says  string
	}{
		{[]model.Process{{PID: 900, Command: "winlogon.exe"}, {PID: 1500, PPID: 900, Command: "dwm.exe"}}, "winlogon.exe", "smss.exe"},
		{[]model.Process{{PID: 700, Command: "csrss.exe"}}, "csrss.exe", "smss.exe"},
		{[]model.Process{{PID: 812, Command: "wininit.exe"}, {PID: 1100, PPID: 812, Command: "LsaIso.exe"}}, "wininit.exe", "smss.exe"},
		{[]model.Process{{PID: 6000, PPID: 5900, Command: "Explorer.EXE"}}, "Explorer.EXE", "userinit.exe"},
	} {
		src := Detect(tc.chain)
		if src.Type != model.SourceInit || src.Name != tc.name || !strings.Contains(src.Description, tc.says) {
			t.Errorf("Detect(%s) = %+v, want init %s naming %s", tc.chain[len(tc.chain)-1].Command, src, tc.name, tc.says)
		}
		if Untraced(src.Type) {
			t.Errorf("%s: a session process's chain is traced", tc.name)
		}
		for _, w := range Warnings(tc.chain, 0, src.Type) {
			if strings.Contains(w, "supervisor") || strings.Contains(w, "can't be traced") {
				t.Errorf("%s: unexpected warning %q", tc.name, w)
			}
		}
	}

	// A program that only takes a session process's name isn't one.
	impostor := []model.Process{{PID: 7100, PPID: 7090, Command: "csrss.exe", Exe: `C:\Users\me\AppData\Local\Temp\csrss.exe`, ParentExited: true}}
	if src := Detect(impostor); src.Type == model.SourceInit {
		t.Errorf("Detect(csrss.exe from Temp) = %+v, want no init source", src)
	}

	cut := []model.Process{{PID: 7000, PPID: 6990, Command: "msedge.exe", ParentExited: true}}
	src := Detect(cut)
	if src.Type != model.SourceUnknown || !Untraced(src.Type) {
		t.Fatalf("Detect(cut chain) = %+v, want an untraced unknown source", src)
	}
	if w := Warnings(cut, 0, src.Type); !strings.Contains(strings.Join(w, "\n"), "Original parent process has exited") {
		t.Errorf("cut chain warnings = %q, want the orphan warning", w)
	}
}
