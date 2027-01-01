//go:build linux

package proc

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetResourceContext returns the resource usage context of p, a process that
// ReadProcess read.
func GetResourceContext(p model.Process) *model.ResourceContext {
	ctx := &model.ResourceContext{CPUUsage: math.Round(p.CPUPercent*10) / 10} // as ps shows it
	ctx.EnergyImpact = energyImpactLabel(ctx.CPUUsage)
	if held := checkPreventsSleep(p.PID); held != 0 {
		ctx.PreventsSleep, ctx.SleepHeld = true, held.String()
	}
	ctx.ThermalState = getThermalState()
	ctx.AppNapped = getAppNapped(p.PID)
	return ctx
}

// thermalZone is the sensor the Thermal line reads; a variable for tests.
var thermalZone = "/sys/class/thermal/thermal_zone0"

// getThermalState reports the first thermal zone's temperature with the
// sensor's name, "thermal_zone0 (acpitz): 48 °C". It's one sensor, not
// necessarily the CPU's, and the kernel sets no limit witr could judge it
// by, so it isn't rated.
func getThermalState() string {
	data, err := os.ReadFile(filepath.Join(thermalZone, "temp"))
	if err != nil {
		return ""
	}
	milli, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return ""
	}
	zone := filepath.Base(thermalZone)
	if kind, err := os.ReadFile(filepath.Join(thermalZone, "type")); err == nil && strings.TrimSpace(string(kind)) != "" {
		zone += " (" + strings.TrimSpace(string(kind)) + ")"
	}
	return fmt.Sprintf("%s: %d °C", zone, milli/1000)
}

// checkPreventsSleep says what sleep pid holds off.
func checkPreventsSleep(pid int) sleepHold {
	return preventsSleep(pid, inhibitorMemo.Get(struct{}{}, listInhibitors), parentOf)
}

// preventsSleep says what sleep pid holds off: the sleep or idle inhibitors
// it holds, or systemd-inhibit holds for it, as the command it runs (the lock
// is the parent's, for the command's lifetime).
func preventsSleep(pid int, inhibitors []inhibitor, parent func(int) (int, string)) sleepHold {
	held := sleepInhibitors(inhibitors, pid)
	if ppid, comm := parent(pid); ppid > 0 && comm == "systemd-inhibit" {
		held |= sleepInhibitors(inhibitors, ppid)
	}
	return held
}

// sleepInhibitors says what sleep pid's inhibitors hold off. Only a lock in
// block mode prevents anything: a delay lock only gives the process a moment
// before sleep, and a shutdown lock is about shutting down.
func sleepInhibitors(inhibitors []inhibitor, pid int) sleepHold {
	var held sleepHold
	for _, in := range inhibitors {
		if int(in.PID) != pid || (in.Mode != "block" && in.Mode != "block-weak") {
			continue
		}
		for what := range strings.SplitSeq(in.What, ":") {
			switch what {
			case "sleep":
				held |= holdSystem
			case "idle":
				held |= holdIdle
			}
		}
	}
	return held
}

// parentOf returns pid's parent and the parent's name, or 0 when unreadable.
func parentOf(pid int) (int, string) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, ""
	}
	s := string(data)
	end := strings.LastIndex(s, ")")
	if end < 0 {
		return 0, ""
	}
	fields := strings.Fields(s[end+1:])
	if len(fields) < 2 {
		return 0, ""
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil || ppid <= 0 {
		return 0, ""
	}
	comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", ppid))
	if err != nil {
		return ppid, ""
	}
	return ppid, strings.TrimSpace(string(comm))
}

type inhibitor struct {
	What, Who, Why, Mode string
	UID, PID             uint32
}

// inhibitorMemo lists the inhibitors once per batch run: the list covers the
// whole machine.
var inhibitorMemo batch.Memo[struct{}, []inhibitor]

func listInhibitors() []inhibitor {
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(batch.Context(), 2*time.Second)
	defer cancel()

	// org.freedesktop.login1.Manager.ListInhibitors returns a(ssssuu):
	// (what, who, why, mode, uid, pid). Reading it over D-Bus avoids forking
	// `systemd-inhibit --list` on every resource lookup. SystemBus() returns a
	// shared connection, so we don't close it here.
	var inhibitors []inhibitor
	obj := conn.Object("org.freedesktop.login1", dbus.ObjectPath("/org/freedesktop/login1"))
	if err := obj.CallWithContext(ctx, "org.freedesktop.login1.Manager.ListInhibitors", 0).Store(&inhibitors); err != nil {
		return nil
	}
	return inhibitors
}

// detect if process is in a stopped/suspended state
func getAppNapped(pid int) bool {
	statFile := fmt.Sprintf("/proc/%d/stat", pid)
	data, err := os.ReadFile(statFile)
	if err != nil {
		return false
	}

	dataStr := string(data)
	lastParenIndex := strings.LastIndex(dataStr, ")")
	if lastParenIndex == -1 || lastParenIndex+2 >= len(dataStr) {
		return false
	}

	rest := dataStr[lastParenIndex+2:]
	fields := strings.Fields(rest)
	if len(fields) < 1 {
		return false
	}

	state := fields[0]
	return state == "T" || state == "t"
}

// energyImpactLabel maps a CPU-usage percentage to a coarse energy-impact band.
func energyImpactLabel(cpu float64) string {
	switch {
	case cpu > 50:
		return "Very High"
	case cpu > 25:
		return "High"
	case cpu > 10:
		return "Medium"
	case cpu > 2:
		return "Low"
	case cpu > 0:
		return "Very Low"
	default:
		return ""
	}
}
