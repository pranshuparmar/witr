//go:build windows

package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// On Windows pm2's daemon keeps its command line (node.exe …\pm2\lib\Daemon.js,
// often under a path with spaces), so it's known by its script.
func TestDetectJobManagerPm2Windows(t *testing.T) {
	chain := []model.Process{
		{PID: 700, Command: "explorer.exe"},
		{PID: cronPID, Command: "node.exe", Cmdline: `"C:\Program Files\nodejs\node.exe" C:\Users\me\AppData\Roaming\npm\node_modules\pm2\lib\Daemon.js`},
		{PID: jobPID, Command: "node.exe", Cmdline: `"C:\Program Files\nodejs\node.exe" C:\Users\me\AppData\Roaming\npm\node_modules\pm2\lib\ProcessContainerFork.js`, Env: []string{"name=web", "pm_id=0"}},
	}
	src := detectJobManager(chain)
	if src == nil || src.Name != "pm2" || src.Details["pid"] != "5000001" {
		t.Fatalf("detectJobManager = %+v, want pm2 (pid 5000001)", src)
	}
	if src.Logs != "pm2 logs web" {
		t.Errorf("logs = %q, want %q", src.Logs, "pm2 logs web")
	}
}

// nssm run as a Windows service is that service, and the program it keeps
// running names the service nssm runs as.
func TestDetectNssmService(t *testing.T) {
	chain := []model.Process{
		{PID: 700, Command: "services.exe"},
		{PID: cronPID, PPID: 700, Command: "nssm.exe", Cmdline: `C:\tools\nssm.exe`, Service: "app-svc"},
		{PID: jobPID, PPID: cronPID, Command: "app.exe", Cmdline: `C:\app\app.exe`},
	}
	if src := Detect(chain[:2]); src.Type != model.SourceWindowsService || src.Name != "app-svc" || src.UnitFile != `HKLM\SYSTEM\CurrentControlSet\Services\app-svc` {
		t.Errorf("nssm.exe: Detect = %+v, want the Windows service app-svc", src)
	}
	src := Detect(chain)
	want := "Kept running by nssm (pid 5000001), which runs as the Windows service app-svc"
	if src.Type != model.SourceSupervisor || src.Name != "nssm" || src.Description != want || src.Details["service"] != "app-svc" {
		t.Errorf("app.exe: Detect = %+v, want %q with service app-svc", src, want)
	}
}

// A service's program whose command line holds a supervisor's name is the
// service's, not that supervisor's.
func TestDetectServiceBeforeSupervisorFallback(t *testing.T) {
	chain := []model.Process{
		{PID: 700, Command: "services.exe"},
		{PID: 800, PPID: 700, Command: "agent.exe", Cmdline: `C:\agent\agent.exe --watch forever`, Service: "Agent"},
	}
	if src := Detect(chain); src.Type != model.SourceWindowsService || src.Name != "Agent" {
		t.Errorf("Detect = %+v, want the Windows service Agent", src)
	}
}
