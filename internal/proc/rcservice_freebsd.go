//go:build freebsd

package proc

import (
	"cmp"
	"errors"
	"io/fs"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/safefile"
)

// rcScriptDirs are where the base system and ports keep rc.d scripts.
var rcScriptDirs = []string{"/etc/rc.d", "/usr/local/etc/rc.d"}

// rcService is what an rc.d script says about its service.
type rcService struct {
	name    string // the script's, which is the service's
	rcName  string // what the script calls itself (name=), which names its jail
	program string // what its process runs: procname, else command ("" when the script doesn't say)
	interp  string // command_interpreter, when the program is a script
	path    string // the script's file
	pidfile string
	rcvar   string // the rc.conf setting that enables it, "" for one that always runs
	user    string // the script's <name>_user, as whom rc.subr starts it

	daemon    daemonArgs // of a script whose command is daemon(8)
	viaDaemon bool       // daemon(8) runs the program, wherever the script calls it
}

// rcScripts is what the rc.d scripts say about their services: each
// readable pidfile they declare, and every script by name.
type rcScripts struct {
	byPidfile map[string]rcService
	byName    map[string]rcService
}

// rcScriptsRead is what the rc.d scripts said when last read: the TUI and
// witr mcp stay up while services are installed.
var rcScriptsRead batch.Cached[rcScripts]

const rcScriptsTTL = 10 * time.Second

// loadRcScripts returns what the rc.d scripts say. A variable for tests.
var loadRcScripts = func() rcScripts { return rcScriptsRead.Get(rcScriptsTTL, readRcScripts) }

func readRcScripts() rcScripts {
	var scripts []rcService
	for _, dir := range rcScriptDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.Type().IsRegular() {
				scripts = append(scripts, rcService{name: e.Name(), path: filepath.Join(dir, e.Name())})
			}
		}
	}
	s := rcScripts{byPidfile: map[string]rcService{}, byName: map[string]rcService{}}
	for _, svc := range scripts {
		svc.read()
		if _, seen := s.byName[svc.name]; !seen {
			s.byName[svc.name] = svc
		}
		if _, taken := s.byPidfile[svc.pidfile]; svc.pidfile != "" && !taken {
			s.byPidfile[svc.pidfile] = svc
		}
	}
	return s
}

// read fills svc with what its script says.
func (svc *rcService) read() {
	data, err := os.ReadFile(svc.path)
	if err != nil || len(data) > 1<<20 {
		return
	}
	script := string(data)
	vars := readScript(script)
	svc.pidfile, svc.program, svc.interp = vars.service()
	svc.rcName, svc.rcvar = scriptName(script), scriptVar(script, svc.name)
	svc.daemon = vars.daemon(svc.pidfile)
	svc.user = vars.user()
	svc.viaDaemon = callsDaemon(script)
}

// HasRcScript reports whether service(8) may have a script called name to run:
// one of the usual folders holds it, or rc.conf has others.
func HasRcScript(name string) bool {
	for _, dir := range rcScriptDirs {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	for _, file := range rcConfFiles {
		if data, err := os.ReadFile(file); err == nil && (strings.Contains(string(data), "local_startup") || strings.Contains(string(data), "rc_conf_files")) {
			return true
		}
	}
	return false
}

// rcConfFiles are the system's settings beside the defaults. A variable for
// tests.
var rcConfFiles = []string{"/etc/defaults/vendor.conf", "/etc/rc.conf", "/etc/rc.conf.local"}

var (
	rcAssign  = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=("((?:[^"\\]|\\.)*)"|'([^']*)'|(\S*))\s*(#.*)?$`)
	rcDefault = regexp.MustCompile(`^:\s+"?\$\{([A-Za-z_][A-Za-z0-9_]*):?=([^}]*)\}"?\s*$`)
	// rcStarts is an assignment to what rc.subr runs, wherever it is on a line.
	rcStarts = regexp.MustCompile(`(^|[^A-Za-z0-9_])(command|command_args|start_cmd|rc_flags|[A-Za-z0-9_]+_flags)=`)
	rcFunc   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\s*\(\)`)
	// A function closed on the line that opens it: start() { run; }
	rcFuncEnd = regexp.MustCompile(`[;&]\s*\}\s*(#.*)?$`)
)

// scriptName is the name an rc.d script gives itself (name=), which can
// differ from its file's: mysql-server's is mysql. "" when it has none, or one
// the shell works out (${0##*/}).
func scriptName(script string) string {
	name, computed := nameSetting(script)
	if computed {
		return ""
	}
	return name
}

// nameSetting is what the script sets its name to, and whether that is for the
// shell to work out.
func nameSetting(script string) (name string, computed bool) {
	for line := range strings.Lines(script) {
		if !strings.HasPrefix(line, "name=") {
			continue
		}
		if m := assignment(strings.TrimRight(line, "\r\n")); m != nil {
			name = m[3] + m[4] + m[5]
			return name, strings.ContainsAny(name, "$`")
		}
	}
	return "", false
}

// callsDaemon reports whether a script calls daemon(8) anywhere, in a function
// of its own too.
func callsDaemon(script string) bool {
	return strings.Contains(script, "/usr/sbin/daemon") && daemonCall.MatchString(script)
}

var daemonCall = regexp.MustCompile(`(?m)^[^#\n]*/usr/sbin/daemon\b`)

var rcvarName = regexp.MustCompile(`(?m)^\s*rcvar=["']?((?:\$\{?name\}?|[A-Za-z0-9_])*)["']?\s*(?:#.*)?$`)

// scriptVar is the rc.conf setting that enables the script's service: rcvar,
// by default its name with _enable; "" for a script that needs none. A script
// that works its name out takes it from its file's, as OpenVPN's does, to run
// once more under another one.
func scriptVar(script, file string) string {
	name, computed := nameSetting(script)
	if computed {
		name = file
	}
	name = strings.NewReplacer("-", "_", ".", "_").Replace(name)
	var m []string
	if i := strings.Index(script, "rcvar="); i >= 0 {
		m = rcvarName.FindStringSubmatch(script[strings.LastIndex(script[:i], "\n")+1:])
	}
	if m == nil {
		if name == "" {
			return ""
		}
		return name + "_enable"
	}
	return strings.NewReplacer("${name}", name, "$name", name).Replace(m[1])
}

// RcScript is a service of the rc.d scripts.
type RcScript struct {
	Name    string // the script's
	RcName  string // what the script calls itself
	Path    string
	Program string // "" when the script doesn't say, as one without a daemon
	// Args are the arguments of a Program that daemon(8) runs, as far as the
	// script says them, and User is who runs the Program, "" when the script
	// doesn't say.
	Args    []string
	User    string
	Pidfile string
	Var     string // the rc.conf setting that enables it
	Daemon  bool   // daemon(8) runs the program
}

// RcScripts lists the services of the rc.d scripts, by name.
func RcScripts() []RcScript {
	byName := loadRcScripts().byName
	out := make([]RcScript, 0, len(byName))
	for _, n := range slices.Sorted(maps.Keys(byName)) {
		s := byName[n]
		script := RcScript{Name: s.name, RcName: s.rcName, Path: s.path, Program: s.program, Pidfile: s.pidfile, Var: s.rcvar, Daemon: s.viaDaemon}
		if d := s.daemon; len(d.command) > 0 {
			if filepath.Base(s.program) == "daemon" {
				script.Program = d.command[0].text
			}
			for _, w := range d.command[1:] {
				if w.text != "" {
					script.Args = append(script.Args, w.text)
				}
			}
			if script.User = d.user; d.user == "" && d.complete && s.user != unknownUser {
				script.User = cmp.Or(s.user, "root")
			}
		} else if s.user != unknownUser && s.user != "root" { // root's may change its user
			script.User = s.user
		}
		out = append(out, script)
	}
	return out
}

// jailName is the service jail rc.subr runs svc in: svcj-${name}.
func (svc rcService) jailName() string {
	if svc.rcName != "" {
		return "svcj-" + svc.rcName
	}
	return "svcj-" + svc.name
}

// ServiceJail is the name of the jail the rc.d service runs in when
// <name>_svcj is set.
func ServiceJail(service string) string {
	if svc, ok := loadRcScripts().byName[service]; ok {
		return svc.jailName()
	}
	return "svcj-" + service
}

// scriptVars is what an rc.d script assigns at its top level, not expanded.
type scriptVars struct {
	vars map[string]string
	raw  map[string]string // its pidfile
	// branch holds what if/else branches outside functions assign, for the
	// pidfile only: MariaDB's script sets its pidfile's folder in one.
	branch map[string][]string
	// varies: what rc.subr starts isn't all in the variables above.
	varies bool
	// users are the <name>_user settings of which vars hasn't got all: one the
	// shell works out, one of a branch or a function, a second one.
	users map[string]bool
}

// userSetting matches a script's setting of a <name>_user.
var userSetting = regexp.MustCompile(`(?:^|[\s;{])(?:\$\{)?([A-Za-z_][A-Za-z0-9_]*_user):?=`)

// service returns what an rc.d script declares at its top level, with
// its own variables and defaults filled in: its pidfile (an absolute path),
// the program its process runs (procname, else command) and the interpreter
// that runs that program, if it's a script. Each is "" when the script
// declares none or it depends on more than the script says (an interface
// name, a value from rc.conf with no default).
func (s scriptVars) service() (pidfile, program, interp string) {
	vars := s.vars
	expand := func(v string) string {
		if v == "" {
			return ""
		}
		out, ok := expandRc(v, vars, 0)
		if !ok {
			return ""
		}
		return out
	}
	pvars := maps.Clone(vars)
	if p := branchValues(s.raw, pvars, s.branch); p != "" {
		if p, ok := expandRc(p, pvars, 0); ok && filepath.IsAbs(p) {
			pidfile = filepath.Clean(p)
		}
	}
	program = expand(vars["procname"])
	if program == "" {
		program = expand(vars["command"])
	}
	return pidfile, program, expand(vars["command_interpreter"])
}

// unknownUser is user's answer for a script that has a user of its own, but
// not one that it spells out.
const unknownUser = "?"

// user returns the user a script starts its service as, by its <name>_user
// setting: rc.subr then runs the command, daemon(8) too, through su. "" for a
// script without one.
func (s scriptVars) user() string {
	name, _ := expandRc(s.vars["name"], s.vars, 0)
	v, ok := s.vars[name+"_user"]
	if s.users[name+"_user"] {
		return unknownUser
	}
	if !ok || v == "" {
		return ""
	}
	if user, ok := expandRc(v, s.vars, 0); ok && user != "" {
		return user
	}
	return unknownUser
}

// daemon returns what an rc.d script whose command is daemon(8) has it do;
// pidfile is the script's own (service).
func (s scriptVars) daemon(pidfile string) daemonArgs {
	if command, ok := expandRc(s.vars["command"], s.vars, 0); !ok || filepath.Base(command) != "daemon" {
		return daemonArgs{}
	}
	vars := maps.Clone(s.vars)
	vars["pidfile"] = pidfile
	args := daemonCommand(vars["command_args"], vars)
	// rc.subr puts <name>_flags before command_args.
	if name, _ := expandRc(vars["name"], vars, 0); s.varies || vars[name+"_flags"] != "" {
		args.complete = false
	}
	return args
}

// startsWhat is rcStarts on a line that isn't a comment. It looks for the
// words first, since the pattern takes far longer and scripts have thousands
// of lines.
func startsWhat(line string) []string {
	if !strings.Contains(line, "command") && !strings.Contains(line, "start_cmd=") && !strings.Contains(line, "_flags=") ||
		strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
		return nil
	}
	return rcStarts.FindStringSubmatch(line)
}

// setsUser is userSetting on a line that isn't a comment, which it looks for the
// word first in, as startsWhat does.
func setsUser(line string) []string {
	if !strings.Contains(line, "_user") || strings.HasPrefix(strings.TrimSpace(line), "#") {
		return nil
	}
	return userSetting.FindStringSubmatch(line)
}

// assignment is rcAssign, and defaultValue rcDefault, on a line that can be one.
func assignment(line string) []string {
	if !strings.Contains(line, "=") {
		return nil
	}
	return rcAssign.FindStringSubmatch(line)
}

func defaultValue(line string) []string {
	if !strings.HasPrefix(line, ":") {
		return nil
	}
	return rcDefault.FindStringSubmatch(line)
}

// readScript reads an rc.d script's assignments. Most lines are none of what it
// looks for, which a plain search tells in a fraction of a pattern's time.
func readScript(script string) scriptVars {
	vars, raw, branch := map[string]string{}, map[string]string{}, map[string][]string{}
	inFunc, varies, users := false, false, map[string]bool{}
	for line := range scriptLines(script) {
		line = fillHostname(line)
		if m := setsUser(line); m != nil {
			_, set := vars[m[1]]
			users[m[1]] = users[m[1]] || set || assignment(line) == nil && defaultValue(line) == nil
		}
		if s := startsWhat(line); s != nil {
			// A second assignment, one in a function or a branch, or a start
			// of the script's own.
			_, set := vars[s[2]]
			plain := assignment(line) != nil || defaultValue(line) != nil
			varies = varies || set || !plain || s[2] == "start_cmd" || s[2] == "rc_flags"
		}
		switch {
		case strings.Contains(line, "()") && rcFunc.MatchString(line):
			inFunc = !rcFuncEnd.MatchString(line)
		case line == "}":
			inFunc = false
		}
		if m := defaultValue(line); m != nil {
			if _, set := vars[m[1]]; !set {
				vars[m[1]] = strings.Trim(m[2], `"'`)
			}
			continue
		}
		m := assignment(line)
		if m == nil {
			if inFunc {
				continue
			}
			if m := assignment(strings.TrimLeft(line, " \t")); m != nil {
				branch[m[1]] = append(branch[m[1]], assigned(m))
			}
			continue
		}
		val := assigned(m)
		if m[1] == "pidfile" {
			if _, set := raw[m[1]]; !set {
				raw[m[1]] = val
			}
			continue
		}
		if _, set := vars[m[1]]; !set {
			vars[m[1]] = val
		}
	}
	return scriptVars{vars, raw, branch, varies, users}
}

// scriptLines is a script's lines without their ends, one that a backslash
// continues joined with the next.
func scriptLines(script string) iter.Seq[string] {
	return func(yield func(string) bool) {
		joined := ""
		for line := range strings.Lines(script) {
			line = joined + strings.TrimRight(line, "\r\n")
			comment := strings.HasPrefix(strings.TrimLeft(line, " \t"), "#")
			if head, ok := strings.CutSuffix(line, "\\"); ok && !comment && !strings.HasSuffix(head, "\\") {
				joined = head
				continue
			}
			joined = ""
			if !yield(line) {
				return
			}
		}
		if joined != "" {
			yield(joined)
		}
	}
}

// assigned is the value in an rcAssign match, what's escaped between double
// quotes as the shell reads it.
func assigned(m []string) string {
	return strings.NewReplacer(`\"`, `"`, `\$`, `$`, "\\`", "`", `\\`, `\`).Replace(m[3]) + m[4] + m[5]
}

// branchValues returns the script's pidfile setting, from its top level or
// else the one value its branches all give it, and fills vars with what the
// branches alone give a variable, when they agree, read with the variable
// itself unset (MariaDB's mysql_pidfile=${mysql_pidfile:-/var/run/mysql/mysqld.pid}).
func branchValues(raw, vars map[string]string, branch map[string][]string) string {
	agreed := func(vals []string) (string, bool) {
		for _, v := range vals[1:] {
			if v != vals[0] {
				return "", false
			}
		}
		return vals[0], true
	}
	names := slices.Sorted(maps.Keys(branch))
	for _, name := range names {
		if _, set := vars[name]; set || name == "pidfile" {
			continue
		}
		if v, ok := agreed(branch[name]); ok {
			if out, ok := expandRc(v, vars, 0); ok {
				vars[name] = out
			}
		}
	}
	if p, set := raw["pidfile"]; set {
		return p
	}
	if vals := branch["pidfile"]; len(vals) > 0 {
		if v, ok := agreed(vals); ok {
			return v
		}
	}
	return ""
}

// hostname is the host's name, for scripts that ask hostname(1); a variable
// for tests.
var hostname = os.Hostname

// fillHostname puts the host's name where a script line asks hostname(1) for
// it, as mysql-server does for its pidfile.
func fillHostname(line string) string {
	if !strings.Contains(line, "hostname") {
		return line
	}
	host, err := hostname()
	if err != nil || host == "" {
		return line
	}
	return strings.NewReplacer("`/bin/hostname`", host, "`hostname`", host,
		"$(/bin/hostname)", host, "$(hostname)", host).Replace(line)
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
	rcScriptByID  map[int]string // serviceScripts of those
	rcServiceAt   time.Time
)

const rcServiceTTL = 2 * time.Second

// detectRcService returns the rc.d service whose pidfile names pid: a pidfile
// its script declares (wherever it is: ntpd's is in /var/db/ntp), or else
// /var/run/<script>.pid, when pid runs what the script starts. A pidfile no
// script owns (a daemon's own, a user's) names no service, nor does one whose
// PID now runs something else. Of a pidfile witr's user can't read, see
// daemonServices. The script that started the pidfile's process is the
// service's too (serviceScripts).
func detectRcService(pid int) string {
	named, scripts := rcServices()
	return cmp.Or(named[pid], scripts[pid])
}

// rcServicePIDs returns the processes that the services' pidfiles name.
func rcServicePIDs() map[int]string {
	named, _ := rcServices()
	return named
}

func rcServices() (named, scripts map[int]string) {
	rcServiceMu.Lock()
	defer rcServiceMu.Unlock()
	if rcServiceByID == nil || !batch.Fresh(rcServiceAt, rcServiceTTL) {
		rcServiceByID = readRcServicePIDs(loadRcScripts())
		rcScriptByID = serviceScripts(rcServiceByID)
		rcServiceAt = time.Now()
	}
	return rcServiceByID, rcScriptByID
}

// serviceScripts returns the scripts that started the processes in named, with
// their services: what an rc.d script runs, by itself or through daemon(8),
// when the pidfile names the program that script started (mysqld_safe). What
// else the script started is the service's then as well. A script that neither
// init nor a daemon of init's holds is somebody's own, and one that started
// two services is neither's ("").
func serviceScripts(named map[int]string) map[int]string {
	scripts := map[int]string{}
	for pid, name := range named {
		script := processParent(pid)
		if comm, _ := processNames(script); script <= 1 || !RunsAnything(comm) {
			continue
		}
		if up := processParent(script); up != 1 {
			if comm, _ := processNames(up); comm != "daemon" || processParent(up) != 1 {
				continue
			}
		}
		if other, seen := scripts[script]; seen && other != name {
			name = ""
		}
		scripts[script] = name
	}
	return scripts
}

func readRcServicePIDs(s rcScripts) map[int]string {
	byPID := map[int]string{}
	pidfiles := make([]string, 0, len(s.byPidfile))
	for p := range s.byPidfile {
		pidfiles = append(pidfiles, p)
	}
	slices.Sort(pidfiles)
	var unread []hiddenPidfile
	read := func(p string, svc rcService) {
		if pid := readPidfile(p); pid > 0 && byPID[pid] == "" && runsService(pid, svc) {
			byPID[pid] = svc.name
		} else if f, ok := hidden(p, svc); ok {
			unread = append(unread, f)
		}
	}
	for _, p := range pidfiles {
		read(p, s.byPidfile[p])
	}
	entries, _ := os.ReadDir("/var/run")
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".pid")
		svc, known := s.byName[name]
		if ok && known {
			read("/var/run/"+e.Name(), svc)
		}
	}
	for pid, name := range daemonServices(unread) {
		if byPID[pid] == "" {
			byPID[pid] = name
		}
	}
	return byPID
}

// RcOwnName is what the rc.d script called name calls itself, "" when it
// doesn't say.
func RcOwnName(name string) string { return loadRcScripts().byName[name].rcName }

// RcServiceNames lists the rc.d services that detectRcService finds a process
// of.
func RcServiceNames() []string {
	return slices.Compact(slices.Sorted(maps.Values(rcServicePIDs())))
}

// RcServicePID returns the PID of the rc.d service name, from the pidfile its
// script declares or else /var/run/<name>.pid, when that PID runs what the
// script starts (see runsService); 0 otherwise, as for a name no script
// has: a stale pidfile's PID may belong to anything by now.
func RcServicePID(name string) int {
	s := loadRcScripts()
	svc, ok := s.byName[name]
	if !ok {
		return 0
	}
	pidfiles := make([]string, 0, 1)
	for p, ps := range s.byPidfile {
		if ps.name == name {
			pidfiles = append(pidfiles, p)
		}
	}
	slices.Sort(pidfiles)
	pidfiles = append(pidfiles, "/var/run/"+name+".pid")
	for _, p := range pidfiles {
		if pid := readPidfile(p); pid > 0 && runsService(pid, svc) {
			return pid
		}
	}
	for _, p := range pidfiles {
		if _, ok := hidden(p, svc); ok {
			return hiddenServicePID(name, 0)
		}
	}
	return 0
}

// hiddenServicePID returns the process of the rc.d service name, whose
// pidfile witr's user can't read (daemonServices): pid if that is one, 0 when
// none is known.
func hiddenServicePID(name string, pid int) int {
	services := rcServicePIDs()
	if services[pid] == name {
		return pid
	}
	for _, other := range slices.Sorted(maps.Keys(services)) {
		if services[other] == name {
			return other
		}
	}
	return 0
}

// RcServiceOf returns the rc.d service whose script alone starts the program
// at the path exe, or "": postfix's names /usr/local/libexec/postfix/master
// (procname), which neither its process's name nor, without root, its private
// pidfile ties to postfix. A program several scripts start says nothing, nor
// does an interpreter a script runs under.
func RcServiceOf(exe string) string {
	if !filepath.IsAbs(exe) {
		return ""
	}
	found := ""
	for name, svc := range loadRcScripts().byName {
		if svc.interp != "" || svc.program != exe {
			continue
		}
		if found != "" {
			return ""
		}
		found = name
	}
	return found
}

// RcPidfileDisowns reports whether the rc.d service name's pidfiles say pid
// isn't its process: none names pid, and one names another process that runs
// what the script starts (runsService), so the service runs as that one. A
// pidfile that is missing says nothing: a service can keep its pidfile
// elsewhere (rc.conf's <name>_pidfile, a profile, an instance such as
// moused's per device). Nor does one witr can't read, unless its process is
// known all the same (hiddenServicePID).
func RcPidfileDisowns(name string, pid int) bool {
	s := loadRcScripts()
	var paths []string
	for p, ps := range s.byPidfile {
		if ps.name == name {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		paths = []string{"/var/run/" + name + ".pid"}
	}
	svc, ok := s.byName[name]
	if !ok {
		svc = rcService{name: name}
	}
	disowned := false
	for _, p := range paths {
		owner, err := pidfileOwner(p)
		if errors.Is(err, fs.ErrPermission) {
			owner, err = hiddenServicePID(name, pid), nil
		}
		switch {
		case err != nil || owner <= 0:
		case owner == pid:
			return false
		case runsService(owner, svc):
			disowned = true
		}
	}
	return disowned
}

// processNames is a process's kernel name and arguments; a variable for
// tests.
var processNames = func(pid int) (comm string, argv []string) {
	argv, _ = kernelArgs(pid)
	return kernelName(pid), argv
}

// runsService reports whether pid runs what svc's script starts, as rc.subr's
// check_pidfile asks before it trusts a pidfile: the PID in a stale one may
// belong to anything by now, and a service's user can write any PID into its
// own. For a script, the interpreter must be running it, or have been given a
// title that names the service (retitled). An rc.d script that names no
// program is taken to start one named after itself. What daemon(8) started for
// the script stays the service whatever it runs by now (daemonStarted).
func runsService(pid int, svc rcService) bool {
	if !inServiceJail(pid, svc) {
		return false
	}
	return runsProgram(pid, svc) || svc.daemonStarted(pid)
}

func runsProgram(pid int, svc rcService) bool {
	comm, argv := processNames(pid)
	arg0 := ""
	if len(argv) > 0 {
		if f := strings.Fields(argv[0]); len(f) > 0 {
			arg0 = f[0]
		}
	}
	program := svc.program
	if program == "" {
		program = svc.name
	}
	if svc.interp == "" {
		return isProgram(arg0, comm, program)
	}
	if len(argv) == 1 {
		return isProgram("", comm, svc.interp) && retitled(argv[0], svc, program)
	}
	return isProgram(arg0, comm, svc.interp) && slices.Contains(argv, program)
}

// retitled reports whether title, all that's left of the arguments of a
// script that set its title ($0 in Perl, setproctitle), names svc: "postgrey
// --inet=10023", "amavisd (master)", or with the interpreter's name in front,
// as setproctitle(3) puts it, "ruby: puma 6.4 [app]".
func retitled(title string, svc rcService, program string) bool {
	interp := filepath.Base(svc.interp)
	title = strings.TrimSpace(strings.TrimPrefix(title, interp+":"))
	first, _, _ := strings.Cut(title, " ")
	return first != "" && slices.ContainsFunc([]string{program, svc.name, svc.rcName}, func(name string) bool {
		return name != "" && isProgram(first, "", name)
	})
}

// processJail is the JID of the jail a process runs in, 0 for witr's own
// (kernelJID), and whether it could be read; jailName names a JID's jail.
// Variables for tests.
var (
	processJail = kernelJID
	jailName    = func(jid int) string { return resolveJailName(strconv.Itoa(jid)) }
)

// inServiceJail reports whether pid runs where svc's script looks for it.
// check_pidfile counts only a process that ps shows with JID 0, in rc.subr's
// own jail, or, for a service run in a jail of its own (<name>_svcj), one in
// that jail, svcj-<name> by the script's own name. So a jailed process whose
// PID is in the host's pidfile isn't the host's service. A JID that can't be
// read rules nothing out.
func inServiceJail(pid int, svc rcService) bool {
	jid, ok := processJail(pid)
	return !ok || jid == 0 || jailName(jid) == svc.jailName()
}

// InServiceJail reports whether pid runs where the rc.d service name would:
// in witr's own jail or on the host itself, or in the service's own jail.
func InServiceJail(pid int, name string) bool {
	svc, ok := loadRcScripts().byName[name]
	if !ok {
		svc = rcService{name: name}
	}
	return inServiceJail(pid, svc)
}

// InJail reports whether pid runs in the jail jid, 0 for witr's own, or, once
// that one is no more, in any other: a jail that starts again has a new JID.
func InJail(pid, jid int) bool {
	in, ok := processJail(pid)
	return !ok || in == jid || in > 0 && jid > 0 && jailName(jid) == ""
}

// isProgram reports whether a process whose first argument is arg0 and whose
// kernel name is comm runs program: arg0 is its path or name, as given or
// retitled ("name:", "(name)", "[name]"), or, when the arguments can't be
// read, comm is its name, which the kernel cuts at 19 characters.
func isProgram(arg0, comm, program string) bool {
	base := filepath.Base(program)
	if arg0 != "" {
		a := strings.TrimSuffix(arg0, ":")
		if n := len(a); n > 2 && (a[0] == '(' && a[n-1] == ')' || a[0] == '[' && a[n-1] == ']') {
			a = a[1 : n-1]
		}
		return a == program || filepath.Base(a) == base
	}
	return comm != "" && (comm == base || len(comm) == 19 && strings.HasPrefix(base, comm))
}

// readPidfile reads the PID on a pidfile's first line; 0 when it can't.
func readPidfile(path string) int {
	pid, _ := pidfileOwner(path)
	return pid
}

// PidfileOwner is pidfileOwner.
func PidfileOwner(path string) (int, error) { return pidfileOwner(path) }

// pidfileOwner reads the PID in a pidfile: 0 for one that holds none.
func pidfileOwner(path string) (int, error) {
	// The folder may be the service user's (/var/run/redis), who could
	// swap in a FIFO or a link between a check and a plain read.
	data, err := safefile.Read(path, 4096)
	if err != nil {
		return 0, err
	}
	line, _, _ := strings.Cut(string(data), "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || pid <= 0 {
		return 0, nil
	}
	return pid, nil
}
