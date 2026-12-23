package target

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// npx.cmd quotes the paths it's given, here one with a space in it.
func TestGroupMatchesNpxQuoted(t *testing.T) {
	list := []model.Process{
		{PID: 10, PPID: 1, Command: "node.exe"},
		{PID: 11, PPID: 10, Command: "cmd.exe"},
		{PID: 12, PPID: 11, Command: "node.exe"},
	}
	cmdlines := map[int]string{
		10: `"C:\Program Files\nodejs\\node.exe"  "C:\Program Files\nodejs\node_modules\npm\bin\npx-cli.js" vite`,
		11: `C:\WINDOWS\system32\cmd.exe /d /s /c vite`,
		12: `node  "C:\app\node_modules\.bin\\..\vite\bin\vite.js"`,
	}
	if got := groupsText(GroupMatches([]int{10, 11, 12}, "vite", list, func(pid int) string { return cmdlines[pid] })); got != "12" {
		t.Errorf("got %s, want 12", got)
	}
}
