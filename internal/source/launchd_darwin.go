//go:build darwin

package source

import (
	"fmt"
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

	// Build the source with details
	source := &model.Source{
		Type:        model.SourceLaunchd,
		Name:        launchd.CleanLabel(info.Label),
		Description: info.Comment,
		Logs:        launchdLogs(info.StandardOutPath, info.StandardErrorPath, target.Command),
		Details:     make(map[string]string),
	}
	if source.Name != info.Label {
		source.Details["label"] = info.Label
	}
	if via.PID != 0 {
		source.Details["job process"] = fmt.Sprintf("%s (pid %d)", via.Command, via.PID)
	}

	// Add domain description (Launch Agent vs Launch Daemon)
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

	// Add KeepAlive status
	switch {
	case info.KeepAliveConditional:
		source.Details["keepalive"] = "While its KeepAlive conditions hold"
	case info.KeepAlive:
		source.Details["keepalive"] = "Yes (restarts if killed)"
	}

	return source
}
