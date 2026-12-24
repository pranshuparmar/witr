//go:build linux

package proc

import (
	"os"
	"path/filepath"
	"testing"
)

// Only block locks on sleep or idle hold anything off: a delay lock (network
// and power services take one to tidy up before sleep) and a shutdown lock
// don't keep the machine awake.
func TestPreventsSleep(t *testing.T) {
	inhibitors := []inhibitor{
		{What: "sleep", Who: "systemd-inhibit", Mode: "block", PID: 100},
		{What: "handle-lid-switch", Who: "lidd", Mode: "block", PID: 300},
		{What: "sleep", Who: "NetworkManager", Mode: "delay", PID: 500},
		{What: "shutdown", Who: "unattended-upgrades", Mode: "block", PID: 600},
		{What: "shutdown:sleep", Who: "ModemManager", Mode: "delay", PID: 700},
		{What: "idle", Who: "gnome-session", Mode: "block", PID: 800},
		{What: "idle:sleep", Who: "player", Mode: "block-weak", PID: 900},
	}
	parents := map[int][2]any{
		101: {100, "systemd-inhibit"}, // the command systemd-inhibit runs
		102: {100, "bash"},            // a parent with another name
		301: {300, "systemd-inhibit"}, // its lock isn't about sleep
		400: {1, "systemd"},
		801: {800, "systemd-inhibit"},
	}
	parent := func(pid int) (int, string) {
		p, ok := parents[pid]
		if !ok {
			return 0, ""
		}
		return p[0].(int), p[1].(string)
	}
	for pid, want := range map[int]string{
		100: "system sleep", 101: "system sleep", 102: "", 300: "", 301: "", 400: "", 999: "",
		500: "", 600: "", 700: "", 800: "idle sleep", 801: "idle sleep", 900: "system sleep",
	} {
		if got := preventsSleep(pid, inhibitors, parent).String(); got != want {
			t.Errorf("preventsSleep(%d) = %q, want %q", pid, got, want)
		}
	}
}

func TestParentOf(t *testing.T) {
	ppid, comm := parentOf(os.Getpid())
	if ppid != os.Getppid() || comm == "" {
		t.Errorf("parentOf(self) = %d, %q; want %d and a name", ppid, comm, os.Getppid())
	}
	if ppid, _ := parentOf(-1); ppid != 0 {
		t.Errorf("parentOf(-1) = %d, want 0", ppid)
	}
}

// The Thermal line is the zone's reading and sensor, never a rating.
func TestThermalState(t *testing.T) {
	dir := t.TempDir()
	zone := filepath.Join(dir, "thermal_zone0")
	if err := os.Mkdir(zone, 0o755); err != nil {
		t.Fatal(err)
	}
	old := thermalZone
	thermalZone = zone
	t.Cleanup(func() { thermalZone = old })
	if got := getThermalState(); got != "" {
		t.Errorf("no sensor: got %q", got)
	}
	if err := os.WriteFile(filepath.Join(zone, "temp"), []byte("75500\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := getThermalState(); got != "thermal_zone0: 75 °C" {
		t.Errorf("without a type: got %q", got)
	}
	if err := os.WriteFile(filepath.Join(zone, "type"), []byte("acpitz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := getThermalState(); got != "thermal_zone0 (acpitz): 75 °C" {
		t.Errorf("got %q", got)
	}
}
