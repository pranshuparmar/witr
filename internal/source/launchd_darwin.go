//go:build darwin

package source

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/internal/launchd"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func detectLaunchd(ancestry []model.Process) *model.Source {
	// Check if the ancestry includes launchd (PID 1)
	hasLaunchd := false
	for _, p := range ancestry {
		if p.PID == 1 && p.Command == "launchd" {
			hasLaunchd = true
			break
		}
	}

	if !hasLaunchd {
		return nil
	}

	// Get the target process (last in ancestry)
	if len(ancestry) == 0 {
		return nil
	}
	target := ancestry[len(ancestry)-1]

	// The target's own job, or else the job of the nearest process that
	// started it: an app's helpers and a daemon's workers run as part of it.
	info, err := launchd.GetLaunchdInfo(target.PID)
	via := model.Process{}
	for i := len(ancestry) - 2; err != nil && i > 0; i-- {
		if info, err = launchd.GetLaunchdInfo(ancestry[i].PID); err == nil {
			via = ancestry[i]
		}
	}
	if err != nil {
		if src := coalitionSource(ancestry); src != nil {
			return src
		}
		// Fall back to basic launchd detection
		return &model.Source{
			Type: model.SourceLaunchd,
			Name: "launchd",
		}
	}

	source := jobSource(info, target.Command, target.PID)
	if via.PID != 0 {
		source.Details["job process"] = fmt.Sprintf("%s (pid %d)", via.Command, via.PID)
		// The output files are the job's; this process's own output may go
		// elsewhere (OutputLogs names its files when it can), which says
		// nothing about the job's.
		source.Logs = launchdLogs(info.StandardOutPath, info.StandardErrorPath, "its job's ", target.Command, target.PID)
		source.OtherLogs = ""
		// The setting is for the job's own process, not what that started.
		if k := source.Details["keepalive"]; k != "" {
			source.Details["keepalive"] = fmt.Sprintf("%s, for its job's process %s (pid %d)", k, via.Command, via.PID)
		}
	}
	return source
}

// leftByJobDescription explains a launchd source whose chain was cut where the
// process that started the target, or the one of its ancestors at cut, exited.
func leftByJobDescription(ancestry []model.Process, cut int) string {
	name := "it"
	if cut < len(ancestry)-1 {
		name = procName(ancestry[cut])
	}
	return fmt.Sprintf("What started %s has exited; macOS still counts it among this job's processes", name)
}

// coalitionJob finds the launchd job whose coalition pid is in. A variable
// for tests.
var coalitionJob = launchd.CoalitionJob

// coalitionSource is the launchd job that a process whose starter exited, or
// the one of its ancestors whose did, came from: an app, or a job that left
// it running. Its coalition says so, whether or not the job still runs, as
// the cgroup of a systemd service does. nil when launchd has dropped the job,
// as it does an app's when it quits.
func coalitionSource(ancestry []model.Process) *model.Source {
	cut := parentExitedAt(ancestry)
	if cut < 0 {
		return nil
	}
	info := coalitionJob(ancestry[cut].PID)
	if info == nil {
		return nil
	}
	target := ancestry[len(ancestry)-1]
	source := jobSource(info, target.Command, target.PID)
	source.Description = leftByJobDescription(ancestry, cut)
	// The output files and the KeepAlive setting are the job's own.
	source.Logs = launchdLogs(info.StandardOutPath, info.StandardErrorPath, "its job's ", target.Command, target.PID)
	source.OtherLogs = ""
	if k := source.Details["keepalive"]; k != "" {
		source.Details["keepalive"] = k + ", for its job's own process"
	}
	return source
}

// SocketJobSource is the source of a port that launchd holds for a
// socket-activated job, with the job's label as the target: until a
// connection starts the job, launchd alone has the socket open. nil when no
// loaded job has a socket on port.
func SocketJobSource(port int) (*model.Source, string) {
	job := launchd.FindSocketJob(port)
	if job == nil {
		return nil, ""
	}
	process, starts := "", "the job"
	if job.Program != "" {
		process, starts = filepath.Base(job.Program), job.Program
	}
	source := jobSource(job.Info, process, 0)
	trigger := fmt.Sprintf("Sockets: port %d (launchd holds it for %s)", port, starts)
	if t := source.Details["triggers"]; t != "" {
		trigger += "; " + t
	}
	source.Details["triggers"] = trigger
	return source, source.Name
}

// jobSource describes a launchd job from its plist and launchd's view of it.
// pid is the process whose log messages the Logs line finds, 0 for a job
// with none running, whose program's name, process, they carry.
func jobSource(info *launchd.LaunchdInfo, process string, pid int) *model.Source {
	source := &model.Source{
		Type:        model.SourceLaunchd,
		Name:        launchd.CleanLabel(info.Label),
		Description: info.Comment,
		Logs:        launchdLogs(info.StandardOutPath, info.StandardErrorPath, "", process, pid),
		Details:     make(map[string]string),
	}
	if pid > 0 {
		// The job's own process may have sent its output elsewhere since.
		source.OtherLogs = launchdLogs("", "", "", process, pid)
	}
	if source.Name != info.Label {
		source.Details["label"] = info.Label
	}

	// What kind of job: an app, a Launch Agent or Daemon, an XPC service
	source.Details["type"] = info.DomainDescription()

	// The process launchd runs an XPC service or an extension for
	if owner := info.Owner(); owner > 0 {
		source.Details["for"] = runsFor(owner)
	}

	// Add plist path if found
	if info.PlistPath != "" {
		source.UnitFile = info.PlistPath
		source.Details["plist"] = info.PlistPath
	}

	// Separate schedule triggers from non-schedule triggers
	var scheduleParts, triggerParts []string
	for _, t := range info.FormatTriggers() {
		if strings.HasPrefix(t, "StartInterval") || strings.HasPrefix(t, "StartCalendarInterval") {
			scheduleParts = append(scheduleParts, t)
		} else {
			triggerParts = append(triggerParts, t)
		}
	}
	if len(scheduleParts) > 0 {
		source.Details["schedule"] = strings.Join(scheduleParts, "; ")
	}
	if len(triggerParts) > 0 {
		source.Details["triggers"] = strings.Join(triggerParts, "; ")
	}

	if info.KeepAlive != "" {
		source.Details["keepalive"] = info.KeepAlive
	}

	return source
}

// runsFor names the process owner that launchd runs a job for and, when that
// one is itself run for another, each of those: "com.apple.WebKit.GPU
// (pid 1155), which runs for Safari (pid 844)".
func runsFor(owner int) string {
	names := []string{processName(owner)}
	for seen := map[int]bool{owner: true}; ; seen[owner] = true {
		owner = launchd.OwnerOf(owner)
		if owner == 0 || seen[owner] {
			return strings.Join(names, ", which runs for ")
		}
		names = append(names, processName(owner))
	}
}

// processName names the running process pid as the ancestry does: "Terminal
// (pid 842)".
func processName(pid int) string {
	if name := procpkg.ExecutableNames([]int{pid})[pid]; name != "" {
		return fmt.Sprintf("%s (pid %d)", name, pid)
	}
	return fmt.Sprintf("pid %d", pid)
}
