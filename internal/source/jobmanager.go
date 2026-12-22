package source

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// cronDaemons are the names cron daemons run under: cron (Debian, macOS,
// FreeBSD), crond (cronie, busybox) and anacron, which runs the jobs a
// machine missed while it was off.
var cronDaemons = map[string]bool{"cron": true, "crond": true, "anacron": true}

// jobSupervisors are the process managers that start programs and keep them
// running, by the name their daemon runs under, with the name witr reports.
// Init systems are left out, and so are app servers (gunicorn, uwsgi) that
// only manage their own workers: what started those says more.
var jobSupervisors = map[string]string{
	"pm2":          "pm2",
	"supervisord":  "supervisord",
	"circusd":      "circus",
	"runsv":        "runit",
	"s6-supervise": "s6",
	"monit":        "monit",
	"god":          "god",
	"nssm":         "nssm",
}

// interpreter matches the runtimes a process manager may run under, so the
// script it runs names it (python3 /usr/bin/supervisord).
var interpreter = regexp.MustCompile(`^(python[0-9.]*|node|nodejs|ruby|perl)$`)

// managerScripts name a process manager by the script its daemon runs, for
// where its command line doesn't name it: pm2 retitles its daemon on Unix,
// but on Windows the command line stays node.exe …\pm2\lib\Daemon.js.
var managerScripts = map[string]string{"/pm2/lib/daemon.js": "pm2"}

// detectJobManager finds the cron daemon or process manager that started the
// target: the nearest one above it, past whatever ran in between (the shell a
// cron job runs in, a script's interpreter, an app's own parent process). It
// stops where a login session starts (sshd, tmux, screen, a console login, a
// display manager), as a manager above that only started the session: on
// runit and s6 systems, gettys and display managers are services too. What runs the manager itself (its systemd
// unit, launchd job, ...) is kept as context.
func detectJobManager(ancestry []model.Process) *model.Source {
	for i := len(ancestry) - 2; i >= 0; i-- {
		p := ancestry[i]
		if isSSHDaemon(p.Command) || multiplexer(filepath.Base(p.Command)) != "" || startsSession(p) {
			return nil
		}
		if name := cronName(p); name != "" {
			// cron runs each job from a child of its own; the daemon is the
			// outermost of them.
			for i > 0 && cronName(ancestry[i-1]) != "" {
				i--
			}
			return jobManagerSource(model.SourceCron, name, "Started by", ancestry[:i+1], "")
		}
		for _, name := range managerNames(p) {
			if label, ok := jobSupervisors[name]; ok {
				logs, stderrLogs := supervisorLogs(label), ""
				switch label {
				case "pm2":
					logs = pm2Logs(p, ancestry[i+1:])
				case "supervisord":
					if logs = supervisordLogs(ancestry[i+1:]); logs != "" {
						stderrLogs = logs + " stderr"
					}
				}
				// Started, not kept running: whether the manager restarts
				// the program is its own setting, which witr doesn't read.
				src := jobManagerSource(model.SourceSupervisor, label, "Started by", ancestry[:i+1], logs)
				src.StderrLogs = stderrLogs
				return src
			}
		}
	}
	return nil
}

// sessionStarters are the programs a login session starts from, besides sshd
// and the multiplexers: console logins (login, the gettys), display managers
// and their session workers, and other remote shells' servers.
var sessionStarters = map[string]bool{
	"login": true, "getty": true, "agetty": true, "mingetty": true, "fgetty": true, "mgetty": true,
	"gdm": true, "gdm3": true, "gdm-session-worker": true, "sddm": true, "sddm-helper": true,
	"lightdm": true, "greetd": true, "xdm": true, "lxdm": true, "slim": true, "ly": true,
	"dropbear": true, "mosh-server": true,
}

// startsSession reports whether p is where a login session starts.
func startsSession(p model.Process) bool {
	return sessionStarters[strings.ToLower(filepath.Base(p.Command))]
}

// cronName is the name of the cron daemon p runs, or "".
func cronName(p model.Process) string {
	for _, name := range managerNames(p) {
		if cronDaemons[name] {
			return name
		}
	}
	return ""
}

// managerNames returns the names p may run under as a manager, lowercased: its
// executable, the first word of its command line (pm2's daemon retitles
// itself "PM2 v5.3.0: God Daemon"), and the script or module an interpreter
// runs.
func managerNames(p model.Process) []string {
	clean := func(s string) string {
		s = strings.ToLower(filepath.Base(strings.TrimSuffix(s, ":")))
		return strings.TrimSuffix(s, ".exe")
	}
	names := []string{clean(p.Command)}
	fields := procpkg.SplitCommandLine(p.Cmdline)
	if len(fields) == 0 {
		return names
	}
	names = append(names, clean(fields[0]))
	if interpreter.MatchString(clean(fields[0])) || interpreter.MatchString(names[0]) {
		for i, arg := range fields[1:] {
			if arg == "-m" && i+2 < len(fields) { // python3 -m supervisor.supervisord
				module := fields[i+2]
				return append(names, clean(module[strings.LastIndex(module, ".")+1:]))
			}
			if !strings.HasPrefix(arg, "-") {
				names = append(names, clean(arg))
				script := strings.ToLower(strings.ReplaceAll(arg, `\`, "/"))
				for suffix, name := range managerScripts {
					if strings.HasSuffix(script, suffix) {
						names = append(names, name)
					}
				}
				break
			}
		}
	}
	return names
}

// jobManagerSource is the source for a job that manager (the last process in
// chain) started, with what runs the manager itself as context.
func jobManagerSource(st model.SourceType, name, verb string, chain []model.Process, logs string) *model.Source {
	manager := chain[len(chain)-1]
	runner := detect(chain)
	src := &model.Source{
		Type:        st,
		Name:        name,
		Description: fmt.Sprintf("%s %s (pid %d)", verb, name, manager.PID),
		Logs:        logs,
		Details:     map[string]string{"pid": strconv.Itoa(manager.PID)},
	}
	if how, service := runBy(runner); how != "" {
		src.Description += ", which " + how
		if service != "" {
			src.Details["service"] = service
		}
	}
	// cron records each job it runs in its own log: the cron service's,
	// or on FreeBSD, where syslog keeps cron apart, its own file.
	if st == model.SourceCron {
		src.Logs = cronLogs(runner)
	}
	return src
}

// cronLogs is where cron, run as runner says, logs the jobs it runs.
func cronLogs(runner model.Source) string {
	if runner.Type == model.SourceBsdRc {
		return bsdCronLogs
	}
	return runner.Logs
}

// runBy says what runs a cron daemon or process manager, from its own source,
// and the service it runs as; "" when that adds nothing (init, or unknown).
func runBy(src model.Source) (how, service string) {
	switch src.Type {
	case model.SourceSystemd:
		if src.Name != "" && src.Name != "init.scope" {
			return "systemd runs as " + src.Name, src.Name
		}
	case model.SourceLaunchd:
		if src.Name != "" && src.Name != "launchd" {
			return "launchd runs as " + src.Name, src.Name
		}
	case model.SourceBsdRc:
		if src.Name != "" {
			how := "rc.d runs as " + src.Name
			// Only a pidfile (Details.service) shows that the service's own
			// process is meant; one started by hand has the same name.
			if src.Details["service"] == "" {
				how += ", going by the name"
			}
			return how, src.Name
		}
	case model.SourceWindowsService:
		if src.Name != "" {
			return "runs as the Windows service " + src.Name, src.Name
		}
	// A cron daemon or manager with no pid is the manager itself, found by
	// the generic detectors where no service manager runs it.
	case model.SourceCron, model.SourceSupervisor:
		if pid := src.Details["pid"]; pid != "" {
			return fmt.Sprintf("%s (pid %s) started", src.Name, pid), ""
		}
	case model.SourceShell:
		if src.Description != "" {
			return fmt.Sprintf("was started from %s (%s)", src.Name, src.Description), ""
		}
		return "was started from " + src.Name, ""
	case model.SourceSSH:
		return "was started over SSH", ""
	}
	return "", ""
}
