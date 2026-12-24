//go:build darwin

package proc

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetResourceContext returns resource usage context for a process
func GetResourceContext(pid int) *model.ResourceContext {
	ctx := &model.ResourceContext{}

	if held := checkPreventsSleep(pid); held != 0 {
		ctx.PreventsSleep, ctx.SleepHeld = true, held.String()
	}

	// Get thermal state
	ctx.ThermalState = getThermalState()

	// MemoryUsage, shown as Private memory, stays unset: ps gives only the
	// resident size, already the Resident line.
	cpu, _, err := getCPUAndMemoryUsage(pid)
	if err == nil {
		ctx.CPUUsage = cpu
	}

	// Only return if we have meaningful data
	if ctx.PreventsSleep || ctx.ThermalState != "" || err == nil {
		return ctx
	}

	return nil
}

// checkPreventsSleep says what sleep pid holds off: the sleep assertions it
// holds, or that are held on its behalf (pmset -g assertions).
func checkPreventsSleep(pid int) sleepHold {
	out, err := sharedOutput("pmset", "-g", "assertions")
	if err != nil {
		return 0
	}
	return sleepPreventers(string(out))[pid]
}

var (
	// An assertion in "Listed by owning process":
	// `   pid 85279(caffeinate): [0x0001784a0001961b] 00:00:01 PreventUserIdleSystemSleep named: "…"`.
	assertionOwner = regexp.MustCompile(`^\s+pid (\d+)\(.*\): \[0x[0-9A-Fa-f]+\]\s+\S+\s+(\w+)`)
	// The lines under it that name the process it's held for. caffeinate
	// holds its assertion for the command it runs
	// ("asserting on behalf of '/bin/sleep' (pid 85277)") or the process it
	// waits for ("asserting on behalf of Process ID 85294"); other daemons
	// record the requester ("Created for PID: 58299.").
	assertionFor = []*regexp.Regexp{
		regexp.MustCompile(`on behalf of .*\(pid (\d+)\)`),
		regexp.MustCompile(`on behalf of Process ID (\d+)`),
		regexp.MustCompile(`Created for PID: (\d+)`),
	}
)

// sleepAssertions are the assertion types that hold off sleep, and what each
// holds off. The idle ones leave the Mac free to sleep for a closed lid, the
// Apple menu or a low battery; PreventSystemSleep holds only on AC power
// (IOPMLib.h, caffeinate(8)). NoIdleSleepAssertion and
// NoDisplaySleepAssertion are the older names apps (Electron among them)
// still use.
var sleepAssertions = []struct {
	kind string
	held sleepHold
}{
	{"PreventSystemSleep", holdSystemOnAC},
	{"PreventUserIdleSystemSleep", holdIdle},
	{"PreventUserIdleDisplaySleep", holdDisplay},
	{"NoIdleSleepAssertion", holdIdle},
	{"NoDisplaySleepAssertion", holdDisplay},
	{"InternalPreventSleep", holdIdle},
	{"InternalPreventDisplaySleep", holdDisplay},
}

// sleepAssertion says what an assertion type holds off, 0 for nothing.
func sleepAssertion(kind string) sleepHold {
	for _, s := range sleepAssertions {
		if strings.HasPrefix(kind, s.kind) {
			return s.held
		}
	}
	return 0
}

// sleepPreventers reads `pmset -g assertions` for the processes that keep the
// Mac awake, and what each holds off: each owner of a sleep assertion, and
// each process one is held for. Only the "Listed by owning process" section counts, and a held-for
// line only for the assertion it's under. Matching a PID anywhere in the text
// would also match the counts above it ("PreventUserIdleDisplaySleep    1")
// and the times ("02:37:51").
func sleepPreventers(out string) map[int]sleepHold {
	pids := map[int]sleepHold{}
	listed, current := false, sleepHold(0)
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "Listed by owning process:"):
			listed = true
			continue
		case !listed:
			continue
		case line != "" && line[0] != ' ' && line[0] != '\t':
			return pids // the next section ("Kernel Assertions: …")
		}
		if m := assertionOwner.FindStringSubmatch(line); m != nil {
			current = sleepAssertion(m[2])
			if current != 0 {
				pid, _ := strconv.Atoi(m[1])
				pids[pid] |= current
			}
			continue
		}
		if current == 0 || !strings.HasPrefix(line, "\t") {
			continue
		}
		for _, re := range assertionFor {
			if m := re.FindStringSubmatch(line); m != nil {
				pid, _ := strconv.Atoi(m[1])
				pids[pid] |= current
			}
		}
	}
	return pids
}

// getThermalState returns the current thermal pressure state
func getThermalState() string {
	// pmset -g therm shows thermal conditions
	out, err := sharedOutput("pmset", "-g", "therm")
	if err != nil {
		return ""
	}

	output := string(out)

	// Parse thermal state from output
	// Look for "CPU_Speed_Limit" or thermal pressure indicators
	if strings.Contains(output, "CPU_Speed_Limit") {
		// Extract the speed limit percentage
		for line := range strings.Lines(output) {
			if strings.Contains(line, "CPU_Speed_Limit") {
				// Format: CPU_Speed_Limit = 100
				parts := strings.Split(line, "=")
				if len(parts) >= 2 {
					limitStr := strings.TrimSpace(parts[1])
					limit, err := strconv.Atoi(limitStr)
					if err == nil && limit < 100 {
						if limit < 50 {
							return "Heavy throttling"
						} else if limit < 80 {
							return "Moderate throttling"
						} else {
							return "Light throttling"
						}
					}
				}
			}
		}
	}

	// Check for thermal pressure level
	if strings.Contains(output, "Thermal_Level") {
		for line := range strings.Lines(output) {
			if strings.Contains(line, "Thermal_Level") {
				parts := strings.Split(line, "=")
				if len(parts) >= 2 {
					level := strings.TrimSpace(parts[1])
					switch level {
					case "0":
						return "" // Normal, don't show
					case "1":
						return "Moderate thermal pressure"
					case "2":
						return "Heavy thermal pressure"
					default:
						return "Thermal pressure level " + level
					}
				}
			}
		}
	}

	return ""
}

func getCPUAndMemoryUsage(pid int) (float64, uint64, error) {
	var fields []string
	if batch.Active() {
		row, err := psRow(pid, "%cpu=,rss=")
		if err != nil {
			return 0, 0, err
		}
		fields = row
	} else {
		cmd := sysbin.Command("ps", "-p", strconv.Itoa(pid), "-o", "%cpu=,rss=")
		cmd.Env = buildEnvForPS()
		out, err := cmd.Output()
		if err != nil {
			return 0, 0, err
		}
		fields = strings.Fields(string(out))
	}
	if len(fields) < 2 {
		return 0, 0, fmt.Errorf("could not read CPU and memory usage")
	}

	// Parse CPU usage
	cpuUsage, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, 0, err
	}

	// Parse RSS (Resident Set Size) memory usage in kilobytes
	rssKilobytes, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0, 0, err
	}

	// Convert kilobytes to bytes
	memoryUsageBytes := rssKilobytes * 1024

	return cpuUsage, memoryUsageBytes, nil
}
