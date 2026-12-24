package source

import (
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

var knownSupervisors = map[string]string{
	"pm2":          "pm2",
	"supervisord":  "supervisord",
	"supervisor":   "supervisord",
	"gunicorn":     "gunicorn",
	"uwsgi":        "uwsgi",
	"s6-supervise": "s6",
	"s6":           "s6",
	"s6-svscan":    "s6",
	"runsv":        "runit",
	"runit":        "runit",
	"runit-init":   "runit",
	"openrc":       "openrc",
	"openrc-init":  "openrc",
	"monit":        "monit",
	"circusd":      "circus",
	"circus":       "circus",
	"systemd":      "systemd service",
	"systemctl":    "systemd service",
	"daemontools":  "daemontools",
	"initctl":      "upstart",
	"tini":         "tini",
	"docker-init":  "docker-init",
	"podman-init":  "podman-init",
	"smf":          "smf",
	"launchd":      "launchd",
	"god":          "god",
	"forever":      "forever",
	"nssm":         "nssm",
}

// detectSupervisor finds a supervisor or app server above the target. The
// target itself doesn't count: a gunicorn master didn't start itself, and a
// worker named like it isn't supervised once the master is gone.
func detectSupervisor(ancestry []model.Process) *model.Source {
	// Check if there's a shell in the ancestry
	hasShell := false
	for _, p := range ancestry {
		if isShell(strings.ToLower(filepath.Base(p.Command))) {
			hasShell = true
			break
		}
	}

	for _, p := range aboveTarget(ancestry) {
		base := filepath.Base(p.Command)
		// PID 1 is the init system itself, not a supervisor above the target:
		// on FreeBSD and SysV-init Linux it's named init, and every daemon
		// descends from it. detectInit answers for it.
		if base == "init" && p.PID != 1 {
			if !hasShell {
				return &model.Source{
					Type: model.SourceSupervisor,
					Name: "init",
				}
			}
		}

		if label, ok := knownSupervisors[strings.ToLower(base)]; ok {
			if label == "init" && hasShell {
				continue
			}
			return &model.Source{
				Type: model.SourceSupervisor,
				Name: label,
				Logs: supervisorLogs(label),
			}
		}
		if label := supervisorByCommand(p, hasShell); label != "" {
			return &model.Source{
				Type: model.SourceSupervisor,
				Name: label,
				Logs: supervisorLogs(label),
			}
		}
	}
	return nil
}

// aboveTarget is the part of a chain that can have started its target.
func aboveTarget(ancestry []model.Process) []model.Process {
	return ancestry[:max(len(ancestry)-1, 0)]
}

// supervisorByCommand looks p's program up in knownSupervisors by its command
// line: the first word, or an interpreter's script (python3
// /usr/bin/supervisord), as managerNames reads them. A server that retitles
// itself ("gunicorn: master [app]", after FreeBSD's "python3.12: ") ends its
// name with a colon. Other arguments don't count: a file named after a
// supervisor (tail -f /var/log/supervisor) isn't one.
func supervisorByCommand(p model.Process, hasShell bool) string {
	for _, name := range managerNames(p)[1:] {
		if label, ok := knownSupervisors[name]; ok {
			if label == "init" && hasShell {
				continue
			}
			return label
		}
	}
	return ""
}
