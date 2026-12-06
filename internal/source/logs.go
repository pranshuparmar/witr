package source

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/pkg/model"
)

// windowsServiceLogs is where Windows records a service's starts, stops and
// crashes.
const windowsServiceLogs = "Event Viewer → Windows Logs → System (Service Control Manager)"

// bsdRcLogs is where syslog writes on FreeBSD by default, including what rc.d
// services log; a service with a log file of its own may say so in its rc.conf.
const bsdRcLogs = "/var/log/messages"

// bsdCronLogs is where FreeBSD's default syslog.conf sends cron's messages
// (cron.*), including the line cron logs for each job it runs, which
// /var/log/messages never gets.
const bsdCronLogs = "/var/log/cron"

// journalLogs is the journalctl command for a unit's logs. A unit run by a
// user's own service manager is in that user's journal.
func journalLogs(unit string, userUnit bool) string {
	switch {
	case unit == "" || unit == "init.scope":
		return ""
	case userUnit:
		return "journalctl --user -u " + shellWord(unit)
	}
	return "journalctl -u " + shellWord(unit)
}

// supervisorLogs is the command for a supervisor's logs, where one command
// covers its programs without knowing which one this is.
func supervisorLogs(label string) string {
	if label == "pm2" {
		return "pm2 logs"
	}
	return ""
}

// pm2Home matches the home pm2's daemon names in its title:
// "PM2 v5.4.3: God Daemon (/home/deploy/.pm2)".
var pm2Home = regexp.MustCompile(`God Daemon \((.+)\)$`)

// pm2Logs is pm2's logs command for the app under daemon (below is the chain
// from the app down to the target). It sets PM2_HOME when the daemon keeps
// its files elsewhere than the ~/.pm2 of whoever runs witr (a home of its own,
// or another user's), as plain "pm2 logs" would read that one, and names the
// app: by the name pm2 puts in its environment (with pm_id), or else by the
// id in its pid file. Without either it covers every app. The daemon's home
// is in its title on Unix; on Windows, which keeps no title in the command
// line, it's the PM2_HOME the daemon was started with, if any.
func pm2Logs(daemon model.Process, below []model.Process) string {
	cmd := "pm2 logs"
	home := ""
	if m := pm2Home.FindStringSubmatch(daemon.Cmdline); m != nil {
		home = m[1]
	} else {
		home = envValue(daemon.Env, "PM2_HOME")
	}
	if home != "" && filepath.Clean(home) != filepath.Clean(ownPM2Home()) {
		cmd = withEnv("PM2_HOME", home, cmd)
	}
	for _, p := range below {
		var name string
		var managed bool
		for _, e := range p.Env {
			switch k, v, _ := strings.Cut(e, "="); k {
			case "name":
				name = v
			case "pm_id":
				managed = true
			}
		}
		if managed && name != "" {
			return cmd + " " + commandWord(name)
		}
	}
	if home != "" && len(below) > 0 {
		if id := pm2AppID(home, below[0].PID); id != "" {
			return cmd + " " + id
		}
	}
	return cmd
}

// ownPM2Home is the home a plain "pm2 logs" reads: ~/.pm2 of the user
// running witr, who would run the command. A variable for tests.
var ownPM2Home = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".pm2")
}

// pm2AppID finds an app's id in pm2's pid files, <home>/pids/<name>-<id>.pid,
// each holding its app's PID. The name in a file's name is mangled ("web app"
// becomes web-app), the id isn't. An app's environment, where pm2 puts its
// name, is often unreadable: on macOS, the title pm2 gives the app overwrites
// it.
func pm2AppID(home string, pid int) string {
	dir := filepath.Join(home, "pids")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		stem, ok := strings.CutSuffix(e.Name(), ".pid")
		i := strings.LastIndex(stem, "-")
		if !ok || i < 0 {
			continue
		}
		if _, err := strconv.Atoi(stem[i+1:]); err != nil {
			continue
		}
		// The home comes from a process title, which anyone can set: read
		// only a small regular file, which can't block or run on.
		if b, err := safefile.Read(filepath.Join(dir, e.Name()), 64); err == nil && strings.TrimSpace(string(b)) == strconv.Itoa(pid) {
			return stem[i+1:]
		}
	}
	return ""
}

// supervisordLogs is supervisorctl's command for the program's output (below
// is the chain from the program down to the target), from what supervisord
// puts in the program's environment: its name and group, and the URL of the
// supervisord to ask. "" when no environment says, as for another user's
// program without root.
func supervisordLogs(below []model.Process) string {
	for _, p := range below {
		var name, group, url string
		for _, e := range p.Env {
			switch k, v, _ := strings.Cut(e, "="); k {
			case "SUPERVISOR_PROCESS_NAME":
				name = v
			case "SUPERVISOR_GROUP_NAME":
				group = v
			case "SUPERVISOR_SERVER_URL":
				url = v
			}
		}
		if name == "" {
			continue
		}
		// A program of several processes, or in a group, is group:name.
		if group != "" && group != name {
			name = group + ":" + name
		}
		cmd := "supervisorctl"
		if url != "" {
			cmd += " -s " + shellWord(url)
		}
		return cmd + " tail " + shellWord(name)
	}
	return ""
}

// envValue is the value of key in env, a process's environment.
func envValue(env []string, key string) string {
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// windowsShell is whether commands are written for PowerShell, the shell
// people use on Windows, rather than a POSIX shell. A variable for tests.
var windowsShell = runtime.GOOS == "windows"

// withEnv is cmd run with the variable key set to value, written for the
// shell people use here.
func withEnv(key, value, cmd string) string {
	if windowsShell {
		return "$env:" + key + "=" + powerShellWord(value, true) + "; " + cmd
	}
	return key + "=" + shellWord(value) + " " + cmd
}

// commandWord quotes s as an argument for the shell people use here.
func commandWord(s string) string {
	if windowsShell {
		return powerShellWord(s, false)
	}
	return shellWord(s)
}

// powerShellWord quotes s for PowerShell when it needs it (always, when
// always is set), in single quotes, where only a single quote is special.
// PowerShell takes the typographic single quotes (U+2018 to U+201B) as
// single quotes too, so each of them is doubled as well. A comma is quoted:
// unquoted, web,api is an array, which a script (npm's pm2.ps1 shim) passes
// on as "web api".
func powerShellWord(s string, always bool) string {
	if !always && s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/:+=-") == "" {
		return s
	}
	return "'" + powerShellQuotes.Replace(s) + "'"
}

var powerShellQuotes = strings.NewReplacer("'", "''", "\u2018", "\u2018\u2018", "\u2019", "\u2019\u2019", "\u201a", "\u201a\u201a", "\u201b", "\u201b\u201b")

// shellWord quotes s for a POSIX shell when it needs it. A word that starts
// with "=" is quoted too: zsh, the macOS shell, reads =name as the path of the
// command name.
func shellWord(s string) string {
	if s != "" && s[0] != '=' && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/@:+,=-") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// launchdLogs names the files a job's output goes to. Without them, launchd
// discards the output, and what the job logs is in the unified log. The log
// tool is named by its path: in zsh, macOS's default shell, "log" is a
// builtin. The process's name is a string in the predicate, which is one word
// for the shell, so any name pastes as it is.
func launchdLogs(stdout, stderr, process string) string {
	// Output sent to /dev/null is discarded, and the console isn't a file
	// to read: neither says where to look.
	if stdout == "/dev/null" || stdout == "/dev/console" {
		stdout = ""
	}
	if stderr == "/dev/null" || stderr == "/dev/console" {
		stderr = ""
	}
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
		return "/usr/bin/log show --last 1h --predicate " + shellWord("process == "+predicateString(process))
	}
	return ""
}

// predicateString quotes s as a string in an NSPredicate, which log's
// --predicate reads: in double quotes, with backslash escapes.
func predicateString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
