package source

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/pkg/model"
)

// windowsServiceLogs is where Windows records what happens to a service:
// crashes and changes to its settings (installs, start types). Its starts and
// stops, and what the program itself prints, aren't there.
const windowsServiceLogs = "Event Viewer → Windows Logs → System (Service Control Manager: crashes and setting changes only)"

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
	if !mayLook(dir) {
		return ""
	}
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

// supervisordLogs is supervisorctl's command for the program's stdout, and
// the one for its stderr (below is the chain from the program, which daemon
// started, down to the target), from what supervisord puts in the program's
// environment: its name and group, and the URL of the supervisord to ask. A
// stream supervisord says it keeps no log of has none, as supervisorctl would
// only answer "no log file". Both are "" when no environment says, as for
// another user's program without root.
func supervisordLogs(daemon model.Process, below []model.Process) (stdout, stderr string) {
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
		cmd := "supervisorctl"
		if url != "" {
			cmd += " -s " + shellWord(url)
		}
		name = supervisordName(group, name)
		cmd += " tail " + shellWord(name)
		stdout, stderr = cmd, cmd+" stderr"
		if kept, ok := keptLogs(daemon, url, name); ok {
			if !kept.stdout {
				stdout = ""
			}
			if !kept.stderr {
				stderr = ""
			}
		}
		return stdout, stderr
	}
	return "", ""
}

// supervisordName is what supervisorctl calls a program: group:name for one
// of several processes, or in a group.
func supervisordName(group, name string) string {
	if group != "" && group != name {
		return group + ":" + name
	}
	return name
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
// discards the output, and what the job logs is in the unified log: the
// running process's own messages by its PID, since a name is shared by every
// program of its kind (every Python script logs as "Python"), else, for a
// job with no process, its program's. The log tool is named by its path: in
// zsh, macOS's default shell, "log" is a builtin. A name is a string in the
// predicate, which is one word for the shell, so any name pastes as it is.
// whose goes before each stream's name: "its job's " for a process the job's
// own started, whose streams they needn't be.
func launchdLogs(stdout, stderr, whose, process string, pid int) string {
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
		return stdout + " (" + whose + "stdout, stderr)"
	case stdout != "" && stderr != "":
		return stdout + " (" + whose + "stdout), " + stderr + " (" + whose + "stderr)"
	case stdout != "":
		return stdout + " (" + whose + "stdout)"
	case stderr != "":
		return stderr + " (" + whose + "stderr)"
	case pid > 0:
		return "/usr/bin/log show --last 1h --predicate " + shellWord("processIdentifier == "+strconv.Itoa(pid))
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

// OutputLogs is the Logs line for src once it's known where the process's
// stdout and stderr go: the files they write to, each labelled with its
// stream (a file on stdout may be data, not a log), and the manager's line
// for a stream that goes where the manager keeps it (systemd's journal,
// supervisord's pipes). With no file the manager's line stays as it was:
// output sent to /dev/null or a terminal doesn't mean the program keeps no
// logs, as daemons log through syslog. Where that line names files the
// process no longer writes to (a launchd job's), it's src.OtherLogs instead.
// For a container, kept is its main process's streams, which the runtime
// keeps as the container's logs.
func OutputLogs(src model.Source, s, kept proc.Streams) string {
	// pm2 takes an app's output itself (pipes in fork mode, its own messages
	// in cluster mode, whose workers keep the daemon's pm2.log descriptors
	// unused): its line is the app's logs whatever the descriptors say.
	if src.Type == model.SourceSupervisor && src.Name == "pm2" {
		return src.Logs
	}
	type part struct {
		key, where, note string
		file             bool
		streams          []string
	}
	var parts []part
	labelled := false
	for _, st := range []struct {
		name string
		s    proc.Stream
	}{{"stdout", s.Stdout}, {"stderr", s.Stderr}} {
		where, note, file := streamPlace(src, s, kept, st.name, st.s)
		if where == "" {
			continue
		}
		key := where
		if st.s.Kind == proc.StreamFile {
			key = "file " + st.s.ID
		}
		labelled = labelled || file
		if i := slices.IndexFunc(parts, func(p part) bool { return p.key == key }); i >= 0 {
			parts[i].streams = append(parts[i].streams, st.name)
			continue
		}
		parts = append(parts, part{key: key, where: where, note: note, file: file, streams: []string{st.name}})
	}
	switch {
	case len(parts) == 0 && src.OtherLogs != "" && s.Stdout.Kind != proc.StreamUnknown && s.Stderr.Kind != proc.StreamUnknown:
		return src.OtherLogs
	case len(parts) == 0:
		return src.Logs
	case len(parts) == 1 && !labelled:
		return parts[0].where
	}
	lines := make([]string, len(parts))
	for i, p := range parts {
		label := strings.Join(p.streams, ", ")
		if p.note != "" {
			label += "; " + p.note
		}
		lines[i] = p.where + " (" + label + ")"
	}
	return strings.Join(lines, ", ")
}

// streamPlace is where one of the process's streams (named stream) can be
// read: a file, with a note when its path doesn't reach it here, or the
// manager's line. file is set for a file, which is always labelled. "" for a
// stream that goes nowhere to read later: a terminal, /dev/null, a pipe to
// something other than the manager.
func streamPlace(src model.Source, s, kept proc.Streams, stream string, st proc.Stream) (where, note string, file bool) {
	switch st.Kind {
	case proc.StreamFile:
		switch {
		case st.Deleted && st.Via == "" && st.Path == "":
			return "a deleted file", "", true
		case st.Deleted && st.Via == "":
			// No path reaches a deleted file here (macOS and FreeBSD have
			// no /proc/PID/fd): its old name, said to be gone.
			return st.Path, "deleted", true
		case st.Deleted:
			return st.Via, st.Path + ", deleted", true
		case st.Via != "":
			return st.Via, "its own " + st.Path, true
		}
		return st.Path, "", true
	case proc.StreamJournal:
		if src.Type == model.SourceSystemd {
			return src.Logs, "", false
		}
	case proc.StreamPipe, proc.StreamTerminal:
		if src.Type == model.SourceContainer && keptBy(kept, st) {
			return src.Logs, "", false
		}
		if src.Type == model.SourceSupervisor && st.Kind == proc.StreamPipe {
			if stream == "stderr" && s.Stdout.ID != s.Stderr.ID {
				return src.StderrLogs, "", false
			}
			return src.Logs, "", false
		}
	case proc.StreamUnknown:
		if src.Type == model.SourceSystemd {
			setting, key := src.StdoutTo, "StandardOutput="
			if stream == "stderr" && src.StderrTo != "inherit" {
				setting, key = src.StderrTo, "StandardError="
			}
			if fileOutput[setting] {
				return "the file set by " + key, "", true
			}
		}
		return src.Logs, "", false
	}
	return "", "", false
}

// keptBy reports whether st is one of the container's own streams, kept. A
// pipe or terminal of its own (app | tee, docker exec) isn't, and the
// runtime's logs don't have it. Streams that can't be read count as the
// container's, as the process's own do.
func keptBy(kept proc.Streams, st proc.Stream) bool {
	if kept.Stdout.Kind == proc.StreamUnknown && kept.Stderr.Kind == proc.StreamUnknown {
		return true
	}
	return st.ID != "" && (st.ID == kept.Stdout.ID || st.ID == kept.Stderr.ID)
}

// fileOutput are systemd's StandardOutput and StandardError values for a
// file; it doesn't say which.
var fileOutput = map[string]bool{"file": true, "append": true, "truncate": true}
