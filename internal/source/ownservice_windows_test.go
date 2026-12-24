//go:build windows

package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The script a service starts its program through is the service's; a shell on
// someone's desktop, or in a remote session, is theirs.
func TestServiceWrapperWindows(t *testing.T) {
	chain := func(service string, noTerminal bool, commands ...string) []model.Process {
		ps := []model.Process{{PID: 900, Command: "services.exe", NoTerminal: true}}
		for i, c := range commands {
			ps = append(ps, model.Process{PID: 1000 + i, PPID: ps[i].PID, Command: c, NoTerminal: noTerminal})
		}
		ps[1].Service = service
		return ps
	}
	for name, tc := range map[string]struct {
		ancestry []model.Process
		want     model.SourceType
		wantName string
	}{
		"cmd script":           {chain("backup", true, "backup.exe", "cmd.exe", "robocopy.exe"), model.SourceWindowsService, "backup"},
		"powershell under cmd": {chain("backup", true, "backup.exe", "cmd.exe", "powershell.exe", "robocopy.exe"), model.SourceWindowsService, "backup"},
		"node workers":         {chain("web", true, "winsw.exe", "node.exe", "node.exe"), model.SourceWindowsService, "web"},
		"scheduled task":       {chain("Schedule", true, "svchost.exe", "cmd.exe", "robocopy.exe"), model.SourceWindowsService, "Schedule"},
		"on a desktop":         {chain("web", false, "web.exe", "cmd.exe", "ping.exe"), model.SourceShell, "cmd.exe"},
		"remote shell":         {chain("BrokerInfrastructure, DcomLaunch", true, "svchost.exe", "winrshost.exe", "cmd.exe", "ping.exe"), model.SourceShell, "cmd.exe"},
		"ssh session":          {chain("sshd", true, "sshd.exe", "sshd.exe", "cmd.exe", "ping.exe"), model.SourceSSH, ""},
	} {
		got := detect(tc.ancestry)
		if got.Type != tc.want || tc.wantName != "" && got.Name != tc.wantName {
			t.Errorf("%s: source = %s %q, want %s %q", name, got.Type, got.Name, tc.want, tc.wantName)
		}
	}
}
