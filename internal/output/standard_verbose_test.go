package output

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// richVerboseResult populates every optional field so a verbose render lights
// up all of its sections (resource/memory/IO/files/FDs/socket/threads/children).
func richVerboseResult() model.Result {
	proc := model.Process{
		PID:       1234,
		PPID:      1,
		Command:   "nginx",
		Cmdline:   "/usr/sbin/nginx -g daemon off;",
		User:      "nginx",
		StartedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		Health:    "healthy",
		Forked:    "not-forked",
		Memory: &model.MemoryInfo{
			VMS: 200 * 1024 * 1024, RSS: 50 * 1024 * 1024,
			VMSMB: 200, RSSMB: 50, Shared: new(uint64(10 * 1024 * 1024)),
		},
		IO:          &model.IOStats{ReadBytes: 5 * 1024 * 1024, WriteBytes: 2 * 1024 * 1024, ReadOps: new(uint64(100)), WriteOps: new(uint64(50))},
		FDCount:     3,
		FDLimit:     1024,
		FileDescs:   []string{"0 -> /dev/null", "1 -> /var/log/nginx.log", "2 -> /etc/nginx.conf"},
		ThreadCount: 4,
	}
	return model.Result{
		Target:          model.Target{Type: model.TargetName, Value: "nginx"},
		Process:         proc,
		Ancestry:        []model.Process{{PID: 1, Command: "systemd"}, proc},
		Source:          model.Source{Type: model.SourceSystemd, Name: "nginx.service"},
		Warnings:        []string{"Process is running as root"},
		ResourceContext: &model.ResourceContext{CPUUsage: 85.0, MemoryUsage: 40 * 1024 * 1024, PreventsSleep: true, SleepHeld: "idle sleep", ThermalState: "Heavy"},
		FileContext:     &model.FileContext{OpenFiles: 90, FileLimit: 100, LockedFiles: []string{"/var/run/a.lock", "/var/run/b.lock"}},
		SocketInfo:      &model.SocketInfo{State: "TIME_WAIT", Explanation: "waiting for delayed packets", Workaround: "use SO_REUSEADDR"},
		Children:        []model.Process{{PID: 2000, Command: "worker"}},
	}
}

func TestRenderStandardColoredVerbose(t *testing.T) {
	var buf bytes.Buffer
	RenderStandard(&buf, richVerboseResult(), true, true)
	out := buf.String()

	for _, want := range []string{
		"CPU", "Energy", "Thermal", "Memory", "Virtual", "Resident", "Shared",
		"I/O Statistics", "Open Files", "Locks", fdLabel(), "/var/log/nginx.log",
		"Socket", "waiting for delayed packets", "Threads", "Children", "worker",
		"Warnings", "running as root",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("colored+verbose output missing %q\n---\n%s", want, out)
		}
	}
}

func TestRenderStandardPlainVerbose(t *testing.T) {
	var buf bytes.Buffer
	RenderStandard(&buf, richVerboseResult(), false, true)
	out := buf.String()

	for _, want := range []string{
		"CPU (avg)   :", "Energy      : Preventing idle sleep\n", "Memory:", "I/O Statistics", "Open Files  :",
		fdLabel() + ":", "Socket      :", "Threads: 4", "Children of nginx",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("plain+verbose output missing %q\n---\n%s", want, out)
		}
	}
}

func TestRenderStandardVerboseAltBranches(t *testing.T) {
	r := richVerboseResult()
	proc := r.Ancestry[len(r.Ancestry)-1]
	proc.FDLimit = 0 // unlimited descriptor limit
	proc.FileDescs = make([]string, 15)
	for i := range proc.FileDescs {
		proc.FileDescs[i] = fmt.Sprintf("%d -> /tmp/f%d", i, i)
	}
	r.Ancestry[len(r.Ancestry)-1] = proc
	r.Process = proc
	r.ResourceContext.CPUUsage = 10.0 // below the high-CPU threshold (green branch)
	r.FileContext.FileLimit = 0       // "of unlimited" open-files branch

	var buf bytes.Buffer
	RenderStandard(&buf, r, true, true)
	out := buf.String()

	for _, want := range []string{"unlimited", "Showing first", "and 5 more"} {
		if !strings.Contains(out, want) {
			t.Errorf("alt-branch verbose output missing %q\n---\n%s", want, out)
		}
	}
}

// fdLabel is the descriptor heading the report uses on this platform.
func fdLabel() string {
	label, _ := fdSummary(model.Process{})
	return label
}

// macOS counts I/O bytes but not operations: no "(0 ops)" beside them.
func TestRenderStandardVerboseIOWithoutOps(t *testing.T) {
	r := richVerboseResult()
	proc := r.Ancestry[len(r.Ancestry)-1]
	proc.IO = &model.IOStats{ReadBytes: 76 * 1024, WriteBytes: 0}
	r.Ancestry[len(r.Ancestry)-1] = proc
	r.Process = proc

	for _, color := range []bool{false, true} {
		var buf bytes.Buffer
		RenderStandard(&buf, r, color, true)
		out := buf.String()
		if !strings.Contains(out, "76.0 KB") || strings.Contains(out, "ops)") {
			t.Errorf("color=%v: want the bytes without an op count\n---\n%s", color, out)
		}
	}
	var buf bytes.Buffer
	RenderStandard(&buf, richVerboseResult(), false, true)
	if !strings.Contains(buf.String(), "(100 ops)") {
		t.Errorf("op counts should still show where the system has them\n---\n%s", buf.String())
	}
}

// A lock note goes under the Locks list, or on the Locks line when witr
// shows no lock (a FreeBSD flock it couldn't tell is the process's), and is
// sanitized like a path (an escape shows as text).
func TestRenderStandardLockNote(t *testing.T) {
	const note = "1 flock lock not shown: witr couldn't tell whether this process holds it (sudo may)."
	for _, c := range []struct {
		locked []string
		want   string
	}{
		{nil, "Locks       : " + note + `\x1b[2J` + "\n"},
		{[]string{"/var/run/a.lock"}, "Locks       : /var/run/a.lock\n              " + note + `\x1b[2J` + "\n"},
	} {
		r := richVerboseResult()
		r.FileContext = &model.FileContext{LockedFiles: c.locked, LockNote: note + "\x1b[2J"}
		var buf bytes.Buffer
		RenderStandard(&buf, r, false, true)
		out := buf.String()
		if !strings.Contains(out, c.want) || strings.Contains(out, "\x1b") {
			t.Errorf("locked %q: output lacks %q or keeps the escape\n---\n%s", c.locked, c.want, out)
		}
	}
	r := richVerboseResult()
	r.FileContext = &model.FileContext{LockedFiles: []string{"/var/run/a.lock"}}
	var buf bytes.Buffer
	RenderStandard(&buf, r, false, true)
	if strings.Contains(buf.String(), "flock lock not shown") {
		t.Errorf("a note appeared without one\n---\n%s", buf.String())
	}
}

// R2: where witr can't read the process's own open-file limit (macOS), the
// report gives the count alone, not a limit it doesn't know.
func TestRenderStandardVerboseUnknownLimit(t *testing.T) {
	r := richVerboseResult()
	proc := r.Ancestry[len(r.Ancestry)-1]
	proc.FDCount, proc.FDLimit, proc.FDLimitUnknown = 3008, 0, true
	r.Ancestry[len(r.Ancestry)-1] = proc
	r.Process = proc
	r.FileContext = &model.FileContext{OpenFiles: 3008, FileLimitUnknown: true, LockedFiles: []string{"/tmp/x.lock"}}

	for _, color := range []bool{false, true} {
		var buf bytes.Buffer
		RenderStandard(&buf, r, color, true)
		out := stripANSI(buf.String())
		if !strings.Contains(out, "Open Files  : 3008\n") {
			t.Errorf("color=%v: want the open-file count alone\n---\n%s", color, out)
		}
		if label := fdLabel(); label == "File Descriptors" && !strings.Contains(out, label+": 3008\n") {
			t.Errorf("color=%v: want the descriptor count alone\n---\n%s", color, out)
		}
		for _, bad := range []string{"unlimited", "3008 of", "3008/"} {
			if strings.Contains(out, bad) {
				t.Errorf("color=%v: output claims a limit (%q)\n---\n%s", color, bad, out)
			}
		}
	}
}
