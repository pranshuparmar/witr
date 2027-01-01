//go:build darwin || freebsd

package proc

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// imageName returns the executable name of pid, or "".
func imageName(pid int) string {
	cmd := sysbin.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	name := strings.TrimSpace(string(out))
	return name[strings.LastIndex(name, "/")+1:]
}

// buildEnvForPS is the environment witr runs ps and lsof in: the C locale and
// UTC, so dates and numbers parse the same whatever the user's settings, but
// UTF-8 characters. In the C locale both tools escape every byte outside
// ASCII (ps prints "é" as "M-CM-)"), which mangles names and paths and makes
// an executable's path look missing. And without COLUMNS, at which FreeBSD's ps
// cuts its lines.
func buildEnvForPS() []string {
	var env []string
	for _, e := range os.Environ() {
		switch name, _, _ := strings.Cut(e, "="); {
		case strings.HasPrefix(name, "LC_"), name == "LANG", name == "TZ", name == "COLUMNS":
		default:
			env = append(env, e)
		}
	}
	return append(env, "LANG=C", "LC_CTYPE="+utf8Locale, "TZ=UTC")
}

// utf8Locale is a UTF-8 locale every macOS and FreeBSD install has.
const utf8Locale = "en_US.UTF-8"

// cpuTimeSeconds reads ps's cumulative CPU time, "[dd-][hh:]mm:ss[.ss]"
// (minutes may run past 59), as seconds; 0 when it can't be read.
func cpuTimeSeconds(s string) float64 {
	days := 0.0
	if d, rest, ok := strings.Cut(s, "-"); ok {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0
		}
		days, s = float64(n), rest
	}
	total := 0.0
	for _, part := range strings.Split(s, ":") {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil || v < 0 {
			return 0
		}
		total = total*60 + v
	}
	return days*86400 + total
}

// parseLstart reads the start time ps prints ("Thu Jan 2 10:26:00 2025", its
// blanks joined), which is in UTC, as buildEnvForPS has it. It is given in
// local time, as every other time witr shows.
func parseLstart(s string) time.Time {
	t, err := time.Parse("Mon Jan 2 15:04:05 2006", s)
	if err != nil {
		return time.Time{}
	}
	return t.Local()
}

// toolCommand is exec.Command for ps or lsof, in buildEnvForPS's environment.
func toolCommand(name string, args ...string) *exec.Cmd {
	cmd := sysbin.Command(name, args...)
	cmd.Env = buildEnvForPS()
	return cmd
}

// PSEnv is buildEnvForPS for the commands target resolution runs.
func PSEnv() []string { return buildEnvForPS() }

// commMapFromKernel, where set (FreeBSD), reads every process's name from the
// kernel, so names with blanks, newlines or bytes that aren't UTF-8 survive.
var commMapFromKernel func() (map[int]string, error)

// readPIDCommMap returns a pid->comm map produced by a single `ps -ax -o pid= -o comm=`
// invocation. On macOS comm holds the full executable path (spaces included);
// on FreeBSD it holds the short command name. Either way the value is the
// authoritative source for the display name and is parsed by splitting on the
// first whitespace only, so values containing spaces survive intact.
func readPIDCommMap() map[int]string {
	if commMapFromKernel != nil {
		if m, err := commMapFromKernel(); err == nil {
			return m
		}
	}
	cmd := sysbin.Command("ps", append([]string{"-ax"}, psColumns("pid=,comm=")...)...)
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	m := make(map[int]string)
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" {
			continue
		}
		idx := strings.IndexAny(trimmed, " \t")
		if idx < 0 {
			continue
		}
		pid, err := strconv.Atoi(trimmed[:idx])
		if err != nil {
			continue
		}
		comm := strings.TrimSpace(trimmed[idx+1:])
		if comm != "" {
			m[pid] = comm
		}
	}
	return m
}
