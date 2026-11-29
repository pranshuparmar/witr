package source

import "fmt"

// windowsServiceLogs is where Windows records a service's starts, stops and
// crashes.
const windowsServiceLogs = "Event Viewer → Windows Logs → System (Service Control Manager)"

// bsdRcLogs is where syslog writes on FreeBSD by default, including what rc.d
// services log; a service with a log file of its own may say so in its rc.conf.
const bsdRcLogs = "/var/log/messages"

// journalLogs is the journalctl command for a unit's logs. A unit run by a
// user's own service manager is in that user's journal.
func journalLogs(unit string, userUnit bool) string {
	switch {
	case unit == "" || unit == "init.scope":
		return ""
	case userUnit:
		return "journalctl --user -u " + unit
	}
	return "journalctl -u " + unit
}

// supervisorLogs is the command for a supervisor's logs, where one command
// covers its programs without knowing which one this is.
func supervisorLogs(label string) string {
	if label == "pm2" {
		return "pm2 logs"
	}
	return ""
}

// launchdLogs names the files a job's output goes to. Without them, launchd
// discards the output, and what the job logs is in the unified log.
func launchdLogs(stdout, stderr, process string) string {
	switch {
	case stdout != "" && stdout == stderr:
		return stdout
	case stdout != "" && stderr != "":
		return stdout + " (stdout), " + stderr + " (stderr)"
	case stdout != "":
		return stdout + " (stdout)"
	case stderr != "":
		return stderr + " (stderr)"
	case process != "":
		return fmt.Sprintf("log show --last 1h --predicate 'process == %q'", process)
	}
	return ""
}
