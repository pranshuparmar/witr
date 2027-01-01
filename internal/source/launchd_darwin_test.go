//go:build darwin

package source

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Tests make up their PIDs, which must not be this machine's launchd's.
func init() { coalitionJob = func(int) *launchd.LaunchdInfo { return nil } }

// coalitions puts each process in the coalition of the job jobs has under its
// PID.
func coalitions(t *testing.T, jobs map[int]*launchd.LaunchdInfo) {
	t.Helper()
	orig := coalitionJob
	coalitionJob = func(pid int) *launchd.LaunchdInfo { return jobs[pid] }
	t.Cleanup(func() { coalitionJob = orig })
}

// A process whose starter exited is still in the coalition of the job that
// started it all, which says where it came from.
func TestDetectLaunchdCoalition(t *testing.T) {
	const pid = 1 << 30 // above every PID, so launchctl knows none of these
	coalitions(t, map[int]*launchd.LaunchdInfo{
		pid: {Label: "com.example.backup", Domain: "gui/501", JobType: "LaunchAgent", KeepAlive: "true", StandardOutPath: "/var/log/backup.log"},
	})
	launchdProc := model.Process{PID: 1, Command: "launchd"}
	orphan := model.Process{PID: pid, PPID: 1, Command: "rsync", ParentExited: true}

	for name, chain := range map[string][]model.Process{
		"the orphan itself":  {launchdProc, orphan},
		"what it started":    {launchdProc, orphan, {PID: pid + 1, PPID: pid, Command: "ssh"}},
		"what that started ": {launchdProc, orphan, {PID: pid + 1, PPID: pid, Command: "a"}, {PID: pid + 2, PPID: pid + 1, Command: "b"}},
	} {
		src := Detect(chain)
		want := "What started it has exited; "
		if len(chain) > 2 {
			want = "What started rsync (pid 1073741824) has exited; "
		}
		if src.Type != model.SourceLaunchd || src.Name != "com.example.backup" || !strings.HasPrefix(src.Description, want) {
			t.Errorf("%s: source is %+v", name, src)
		}
		// Neither the log files nor the setting is the orphan's own.
		if !strings.Contains(src.Logs, "its job's") || !strings.Contains(src.Details["keepalive"], "for its job's own process") {
			t.Errorf("%s: logs %q, keepalive %q; want both the job's", name, src.Logs, src.Details["keepalive"])
		}
		if w := Warnings(chain, 0); len(w) != 0 {
			t.Errorf("%s: warnings %q for a source that's known", name, w)
		}
	}

	// launchd dropped the job, as it does an app's when it quits.
	orphan.PID = pid + 5
	if src := Detect([]model.Process{launchdProc, orphan}); src.Type != model.SourceUnknown {
		t.Errorf("an orphan of no job: source is %+v, want unknown", src)
	}
	// With its starter still there, nothing is asked of the coalition.
	orphan = model.Process{PID: pid, PPID: 1, Command: "rsync"}
	if src := Detect([]model.Process{launchdProc, orphan}); src.Name != "launchd" {
		t.Errorf("launchd's child: source is %+v, want launchd", src)
	}
}

func TestJobSourceFor(t *testing.T) {
	self := os.Getpid()
	src := jobSource(&launchd.LaunchdInfo{Label: "com.apple.WebKit.GPU", Domain: "pid/" + strconv.Itoa(self), JobType: "XPCService"}, "gpu", 0)
	if name, want := src.Details["for"], fmt.Sprintf(" (pid %d)", self); !strings.HasSuffix(name, want) || name == want {
		t.Errorf("For = %q, want this process's name and PID", name)
	}
	if src.Details["type"] != "XPC service" {
		t.Errorf("Type = %q, want XPC service", src.Details["type"])
	}
	if src := jobSource(&launchd.LaunchdInfo{Label: "x", Domain: "gui/501", JobType: "LaunchAgent"}, "x", 0); src.Details["for"] != "" {
		t.Errorf("a Launch Agent runs for %q, want nobody", src.Details["for"])
	}
}
