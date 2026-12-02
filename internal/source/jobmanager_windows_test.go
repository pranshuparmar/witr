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
