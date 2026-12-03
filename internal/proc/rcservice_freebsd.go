//go:build freebsd

package proc

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// rcScriptDirs are where the base system and ports keep rc.d scripts.
var rcScriptDirs = []string{"/etc/rc.d", "/usr/local/etc/rc.d"}

// rcScripts is what the rc.d scripts say about their services: each
// readable pidfile they declare, with the script's name, and every
// script's name.
type rcScripts struct {
	byPidfile map[string]string
	names     map[string]bool
}

// loadRcScripts reads the rc.d scripts once per run.
var loadRcScripts = sync.OnceValue(func() rcScripts {
	s := rcScripts{byPidfile: map[string]string{}, names: map[string]bool{}}
	for _, dir := range rcScriptDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.Type().IsRegular() {
				continue
			}
			s.names[e.Name()] = true
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil || len(data) > 1<<20 {
				continue
			}
			if p := scriptPidfile(string(data)); p != "" {
				if _, taken := s.byPidfile[p]; !taken {
					s.byPidfile[p] = e.Name()
				}
			}
		}
	}
	return s
})

var (
	rcAssign  = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=("([^"]*)"|'([^']*)'|(\S*))\s*(#.*)?$`)
	rcDefault = regexp.MustCompile(`^:\s+"?\$\{([A-Za-z_][A-Za-z0-9_]*):?=([^}]*)\}"?\s*$`)
)

// scriptPidfile returns the pidfile an rc.d script declares at its top level
// (pidfile=…), with the script's own variables and defaults filled in, or ""
// when it declares none or it depends on more than the script says (an
// interface name, a value from rc.conf with no default).
func scriptPidfile(script string) string {
	vars := map[string]string{}
	raw := ""
	for line := range strings.Lines(script) {
		line = strings.TrimRight(line, "\r\n")
		if m := rcDefault.FindStringSubmatch(line); m != nil {
			if _, set := vars[m[1]]; !set {
				vars[m[1]] = strings.Trim(m[2], `"'`)
			}
			continue
		}
		m := rcAssign.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		val := m[3] + m[4] + m[5]
		if m[1] == "pidfile" {
			if raw == "" {
				raw = val
			}
			continue
		}
		if _, set := vars[m[1]]; !set {
			vars[m[1]] = val
		}
	}
	if raw == "" {
		return ""
	}
	p, ok := expandRc(raw, vars, 0)
	if !ok || !filepath.IsAbs(p) {
		return ""
	}
	return filepath.Clean(p)
}

// expandRc fills in ${v}, $v, ${v:-default} and ${v:=default} (defaults may
// hold references themselves) from vars. ok is false for anything it can't
// fill in.
func expandRc(s string, vars map[string]string, depth int) (string, bool) {
	if depth > 4 {
		return "", false
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '$' {
			b.WriteByte(s[i])
			i++
			continue
		}
		var name, def string
		hasDef := false
		if i+1 < len(s) && s[i+1] == '{' {
			end, open := -1, 0
			for j := i + 1; j < len(s) && end < 0; j++ {
				switch s[j] {
				case '{':
					open++
				case '}':
					if open--; open == 0 {
						end = j
					}
				}
			}
			if end < 0 {
				return "", false
			}
			inner := s[i+2 : end]
			n := identLen(inner)
			name = inner[:n]
			switch op := inner[n:]; {
			case op == "":
			case strings.HasPrefix(op, ":-"), strings.HasPrefix(op, ":="):
				def, hasDef = op[2:], true
			case strings.HasPrefix(op, "-"), strings.HasPrefix(op, "="):
				def, hasDef = op[1:], true
			default:
				return "", false
			}
			i = end + 1
		} else {
			n := identLen(s[i+1:])
			name = s[i+1 : i+1+n]
			i += 1 + n
		}
		if name == "" {
			return "", false
		}
		v, set := vars[name]
		if !set || v == "" {
			if !hasDef {
				return "", false
			}
			v = strings.Trim(def, `"'`)
		}
		v, ok := expandRc(v, vars, depth+1)
		if !ok {
			return "", false
		}
		b.WriteString(v)
	}
	out := b.String()
	return out, !strings.ContainsAny(out, "`")
}

// identLen is how long the shell variable name at the start of s is.
func identLen(s string) int {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return i
		}
	}
	return len(s)
}

// rcServiceCache maps PIDs to the rc.d services whose pidfiles name them,
// rebuilt when older than rcServiceTTL (within a batch run it's kept).
var (
	rcServiceMu   sync.Mutex
	rcServiceByID map[int]string
	rcServiceAt   time.Time
)

const rcServiceTTL = 2 * time.Second

// detectRcService returns the rc.d service whose pidfile names pid: a pidfile
// its script declares (in /var/run or a folder below it), or else
// /var/run/<script>.pid. A pidfile no script owns (stale, a daemon's own,
// a user's) names no service.
func detectRcService(pid int) string {
	rcServiceMu.Lock()
	defer rcServiceMu.Unlock()
	if rcServiceByID == nil || !batch.Fresh(time.Since(rcServiceAt), rcServiceTTL) {
		rcServiceByID = readRcServicePIDs(loadRcScripts())
		rcServiceAt = time.Now()
	}
	return rcServiceByID[pid]
}

func readRcServicePIDs(s rcScripts) map[int]string {
	byPID := map[int]string{}
	pidfiles := make([]string, 0, len(s.byPidfile))
	for p := range s.byPidfile {
		pidfiles = append(pidfiles, p)
	}
	slices.Sort(pidfiles)
	for _, p := range pidfiles {
		if pid := readPidfile(p); pid > 0 && byPID[pid] == "" {
			byPID[pid] = s.byPidfile[p]
		}
	}
	entries, _ := os.ReadDir("/var/run")
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".pid")
		if !ok || !s.names[name] {
			continue
		}
		if pid := readPidfile("/var/run/" + e.Name()); pid > 0 && byPID[pid] == "" {
			byPID[pid] = name
		}
	}
	return byPID
}

// readPidfile reads the PID on a pidfile's first line; 0 when it can't.
func readPidfile(path string) int {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return 0
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	line, _, _ := strings.Cut(string(data), "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || pid <= 0 {
		return 0
	}
	return pid
}
