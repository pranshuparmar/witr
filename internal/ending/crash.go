package ending

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// crash is a crash report of macOS's, an .ips file: a line of JSON that says
// what kind of report it is, then the report, JSON too.
type crash struct {
	pid         int
	name, path  string
	parent      string
	parentPID   int
	job         string // the launchd job the process counted as
	started, at time.Time
	signal      string
	by          string // the process that sent the signal
	byPID       int
	detail      string   // the memory access that failed, or the system's reason
	words       []string // what the program, or the loader, said about it
	file        string
}

// ipsCrash is the bug_type of a crash report, and ipsMemory of one about
// processes killed for memory.
const (
	ipsCrash  = "309"
	ipsMemory = "298"
)

// ipsTime is how a report writes its times.
const ipsTime = "2006-01-02 15:04:05.999999999 -0700"

func splitIPS(data []byte) (kind string, body []byte) {
	head, body, ok := bytes.Cut(data, []byte("\n"))
	var h struct {
		Type string `json:"bug_type"`
	}
	if !ok || json.Unmarshal(head, &h) != nil {
		return "", nil
	}
	return h.Type, body
}

// parseCrash reads a crash report. One that the program survived (macOS
// writes those about a fault it only simulated) is none.
func parseCrash(data []byte) (crash, bool) {
	kind, body := splitIPS(data)
	if kind != ipsCrash {
		return crash{}, false
	}
	var r struct {
		PID           int
		ProcName      string
		ProcPath      string
		ParentProc    string
		ParentPid     int
		CoalitionName string
		ProcLaunch    string
		CaptureTime   string
		IsSimulated   any
		Exception     struct{ Type, Signal, Subtype string }
		Termination   struct {
			Namespace, Indicator, ByProc string
			ByPid                        int
			Reasons, Details             []string
		}
		ASI map[string][]string
	}
	if json.Unmarshal(body, &r) != nil || r.PID == 0 {
		return crash{}, false
	}
	switch v := r.IsSimulated.(type) {
	case bool:
		if v {
			return crash{}, false
		}
	case float64:
		if v != 0 {
			return crash{}, false
		}
	}
	c := crash{pid: r.PID, name: r.ProcName, path: r.ProcPath, parent: programName(r.ParentProc), parentPID: r.ParentPid,
		job: r.CoalitionName}
	var note string
	c.signal, note, _ = strings.Cut(r.Exception.Signal, " (") // "SIGKILL (Code Signature Invalid)"
	c.started, _ = time.Parse(ipsTime, r.ProcLaunch)
	c.at, _ = time.Parse(ipsTime, r.CaptureTime)
	if r.Termination.ByProc != "exc handler" {
		c.by, c.byPID = programName(r.Termination.ByProc), r.Termination.ByPid
	}
	switch {
	case strings.HasPrefix(r.Exception.Subtype, "KERN_"):
		c.detail = memoryFault(r.Exception.Subtype)
	case r.Termination.Namespace != "" && r.Termination.Namespace != "SIGNAL":
		c.detail = strings.ToLower(r.Termination.Namespace)
		if r.Termination.Indicator != "" {
			c.detail += ": " + r.Termination.Indicator
		}
	default:
		c.detail = strings.ToLower(strings.TrimSuffix(note, ")"))
	}
	c.words = append(c.words, r.Termination.Reasons...)
	libs := make([]string, 0, len(r.ASI))
	for lib := range r.ASI {
		libs = append(libs, lib)
	}
	slices.Sort(libs)
	for _, lib := range libs {
		for _, line := range r.ASI[lib] {
			for l := range strings.Lines(line) {
				if l = strings.TrimSpace(l); l != "" && l != "abort() called" && !slices.Contains(c.words, l) {
					c.words = append(c.words, l)
				}
			}
		}
	}
	return c, true
}

// programName is a program's name in a crash report, which has a placeholder
// for one that was gone by the time the report was written.
func programName(name string) string {
	if name == "Exited process" {
		return "a process that has exited"
	}
	return name
}

// memoryFault puts "KERN_INVALID_ADDRESS at 0x0000000000000008" into words.
func memoryFault(subtype string) string {
	what, at, ok := strings.Cut(subtype, " at ")
	if !ok || !strings.HasPrefix(at, "0x") {
		return subtype
	}
	at, _, _ = strings.Cut(at, " ")
	digits := strings.TrimLeft(at[2:], "0")
	switch {
	case digits == "":
		return "it used a null pointer"
	case what == "KERN_INVALID_ADDRESS":
		return "it used memory that isn't there, at 0x" + digits
	case what == "KERN_PROTECTION_FAILURE":
		return "it used memory it may not, at 0x" + digits
	}
	return subtype
}

// memoryKill is a process macOS killed to get memory back.
type memoryKill struct {
	pid  int
	name string
	why  string
	at   time.Time
	file string
}

// parseMemoryKills reads the processes a memory report says were killed.
// Those that were idle and asked to be ended rather than kept aren't.
func parseMemoryKills(data []byte) []memoryKill {
	kind, body := splitIPS(data)
	if kind != ipsMemory {
		return nil
	}
	var r struct {
		Date      string
		Processes []struct {
			PID    int
			Name   string
			Reason string
		}
	}
	if json.Unmarshal(body, &r) != nil {
		return nil
	}
	at, _ := time.Parse(ipsTime, r.Date)
	var out []memoryKill
	for _, p := range r.Processes {
		if p.Reason == "" || strings.Contains(p.Reason, "idle") {
			continue
		}
		why := "macOS's memory management chose it (" + p.Reason + ")"
		switch {
		case p.Reason == "per-process-limit" || p.Reason == "highwater":
			why = "it went over its memory limit"
		case strings.HasPrefix(p.Reason, "vm-") || strings.HasPrefix(p.Reason, "low-swap") || strings.HasSuffix(p.Reason, "thrashing"):
			why = "the system was short of memory"
		}
		out = append(out, memoryKill{pid: p.PID, name: p.Name, why: why, at: at})
	}
	return out
}
