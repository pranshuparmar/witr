//go:build darwin

package source

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/internal/launchd"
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
