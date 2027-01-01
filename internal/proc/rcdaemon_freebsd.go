//go:build freebsd

package proc

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// Many rc.d scripts have daemon(8) start their service, and daemon writes
// pidfiles only their owner can read. To anyone else such a service's
// processes come from nowhere, so the pidfile's process is found by what
// everyone can see: whose file it is, which daemon runs as that user, and
// whether what it started is what the script has it start. Where the script
// shows that the program writes the file, the process is the one that was
// told that file.

// rcWord is a word of the command an rc.d script gives daemon(8).
type rcWord struct {
	text string // "" when it depends on more than the script says
	sure bool   // spelled out in the script, so rc.conf can't change it
}

// daemonArgs is what an rc.d script has daemon(8) do.
type daemonArgs struct {
	supervisor string   // the pidfile daemon writes its own PID to (-P)
	child      string   // the one it writes its child's PID to (-p)
	user       string   // who runs the command (-u), "" when it's daemon's own user
	title      string   // what daemon calls itself (-t), "" for the program's name
	complete   bool     // the script alone says all of daemon's options
	command    []rcWord // what it runs, nil when the script alone doesn't say
}

// notDaemons reports whether the script shows that daemon(8) isn't what
// writes the pidfile at path, but the program it runs. Many scripts call
// daemon in a function of theirs, which says nothing here.
func (a daemonArgs) notDaemons(path string) bool {
	return a.complete && a.command != nil && a.supervisor != path && a.child != path
}

// hiddenPidfile is a service's pidfile that witr's user can't read.
type hiddenPidfile struct {
	path  string
	key   fileKey // zero when the file is in a closed folder
	owner uint32  // the file's, or the closed folder's
	svc   rcService
}

// hidden returns the pidfile at path when it exists and only the right to
// read it is missing. In a folder that's closed to witr's user (MySQL's
// data) nothing shows whether the file is there, nor daemon(8)'s lock on it:
// that one counts when the service's program writes it, as its arguments say
// then which file.
func hidden(path string, svc rcService) (hiddenPidfile, bool) {
	if _, err := pidfileOwner(path); !errors.Is(err, fs.ErrPermission) {
		return hiddenPidfile{}, false
	}
	var st unix.Stat_t
	err := unix.Lstat(path, &st)
	if err == nil && st.Mode&unix.S_IFMT == unix.S_IFREG {
		return hiddenPidfile{path: path, key: fileKey{st.Dev, st.Ino}, owner: st.Uid, svc: svc}, true
	}
	if err != unix.EACCES || !svc.daemon.notDaemons(path) {
		return hiddenPidfile{}, false
	}
	for dir := path; err == unix.EACCES; {
		dir = filepath.Dir(dir)
		err = unix.Stat(dir, &st)
	}
	return hiddenPidfile{path: path, owner: st.Uid, svc: svc}, err == nil
}

// inUse returns the files that a service may run by now, without those left
// over from a daemon(8) that was killed, or that ran as a user who may not
// remove files from /var/run. daemon keeps a flock lock on its pidfile as
// long as it runs (pidfile_open(3)), and kern.lockf shows that to everyone. A
// program that writes its own pidfile need not.
func inUse(files []hiddenPidfile) []hiddenPidfile {
	if len(files) == 0 {
		return nil
	}
	buf, err := readLockTable()
	if err != nil {
		return files // FreeBSD before 13.2
	}
	locked := map[fileKey]bool{}
	for _, l := range parseLockf(buf) {
		if l.flock {
			locked[l.key] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(files), func(f hiddenPidfile) bool {
		return !locked[f.key] && !f.svc.daemon.notDaemons(f.path) && locksListed(f.path)
	})
}

// locksListed reports whether kern.lockf lists every lock on the file at
// path, under the file's own device: not on a file system that this jail
// can't see, on one that shows another's files, whose locks are listed as
// that one's, or on a network's. A variable for tests.
var locksListed = func(path string) bool {
	var fs unix.Statfs_t
	if unix.Statfs(path, &fs) != nil || !isLocal(&fs) {
		return false
	}
	switch unix.ByteSliceToString(fs.Fstypename[:]) {
	case "nullfs", "unionfs":
		return false
	}
	return unix.ByteSliceToString(fs.Mntonname[:]) != "[restricted]" // the kernel's word for it (prison_enforce_statfs)
}

// processTable and processExe are kernelTable and kernelExe; variables for
// tests.
var (
	processTable = kernelTable
	processExe   = func(pid int) string { exe, _ := kernelExe(pid); return exe }
)

// daemonServices returns the processes that the pidfiles in files name, as
// far as daemon(8) or the program it ran (writers) wrote them, with their
// services. A file left over from an earlier run (inUse), one that fits two
// processes, whose arguments don't tell them apart either, or a process that
// fits two services, names none.
func daemonServices(files []hiddenPidfile) map[int]string {
	files = inUse(files)
	if len(files) == 0 {
		return nil
	}
	table, err := processTable()
	if err != nil {
		return nil
	}
	children := map[int][]int{}
	for _, p := range table {
		children[p.ppid] = append(children[p.ppid], p.pid)
	}
	claims := map[int][]string{}
	for _, f := range files {
		var found, told []int // told: with the arguments the script gives too
		for _, d := range table {
			if d.comm != "daemon" || d.ppid != 1 || d.uid != f.owner || len(children[d.pid]) != 1 {
				continue
			}
			child := children[d.pid][0]
			pid := f.svc.pidUnder(d.pid, child, f.path)
			if pid == 0 {
				continue
			}
			if f.svc.started(d.pid, child, f.path) {
				told = append(told, pid)
			} else if f.svc.daemon.notDaemons(f.path) {
				continue // no lock says that the file isn't left over
			}
			found = append(found, pid)
		}
		if f.svc.daemon.notDaemons(f.path) {
			for _, pid := range f.writers(table) {
				if !slices.Contains(told, pid) {
					found, told = append(found, pid), append(told, pid)
				}
			}
		}
		if len(found) > 1 {
			found = told
		}
		if len(found) == 1 && !slices.Contains(claims[found[0]], f.svc.name) {
			claims[found[0]] = append(claims[found[0]], f.svc.name)
		}
	}
	services := map[int]string{}
	for pid, names := range claims {
		if len(names) == 1 {
			services[pid] = names[0]
		}
	}
	return services
}

// writers returns the processes that write f themselves, by what everyone can
// see: they run the service's program, as the user whose file or folder it is
// or as root, and were told its path. daemon(8) may be gone by then, or have
// become a script that runs the program, as MySQL's does (mysqld_safe).
func (f hiddenPidfile) writers(table []tableEntry) []int {
	parent := map[int]int{}
	for _, p := range table {
		if p.uid != f.owner && p.uid != 0 {
			continue
		}
		if _, argv := processNames(p.pid); toldPath(argv, f.path) && runsService(p.pid, f.svc) {
			parent[p.pid] = p.ppid
		}
	}
	// What the program forked has its arguments too.
	var first []int
	for pid, ppid := range parent {
		if _, forked := parent[ppid]; !forked {
			first = append(first, pid)
		}
	}
	return first
}

// toldPath reports whether an argument is path, or an option's value that is:
// --pid-file=/var/run/app.pid.
func toldPath(argv []string, path string) bool {
	return slices.ContainsFunc(argv, func(arg string) bool {
		option, ok := strings.CutSuffix(arg, path)
		return ok && !strings.Contains(option, "/")
	})
}

// pidUnder returns the process svc's pidfile names when daemon, a daemon(8),
// and child, the process it started, are svc's: child, or for a script that
// names no other program, the one its option says (daemon -P or -p). 0 when
// they aren't.
func (svc rcService) pidUnder(daemon, child int, pidfile string) int {
	if filepath.Base(svc.program) == "daemon" {
		pid := 0
		switch pidfile {
		case svc.daemon.supervisor:
			pid = daemon
		case svc.daemon.child:
			pid = child
		}
		if pid != 0 && runsService(pid, svc) && svc.started(daemon, child, pidfile) {
			return pid
		}
		return 0
	}
	if runsService(child, svc) && (svc.interp != "" || !RunsAnything(svc.program) || svc.started(daemon, child, pidfile)) {
		return child
	}
	return 0
}

// started reports whether daemon was told to run what svc's script says, and
// child is that: daemon's title or the child has the script's program, and
// the child the arguments the script spells out, and those that name its
// pidfile. Of an interpreter, which many services share, the child must run
// something the script names.
func (svc rcService) started(daemon, child int, pidfile string) bool {
	if len(svc.daemon.command) == 0 {
		return false
	}
	program, args := svc.daemon.command[0].text, slices.Clone(svc.daemon.command[1:])
	for i := range args {
		args[i].sure = args[i].sure || strings.HasSuffix(args[i].text, pidfile)
	}
	told := svc.daemon.told(daemon, program, child)
	_, argv := processNames(child)
	// A script follows its interpreter, and maybe that one's option.
	given := slices.Contains(argv[:min(len(argv), 3)], program) || processExe(child) == program
	if !told && !given {
		return false
	}
	if RunsAnything(program) {
		return hasSureWords(argv, args) && slices.ContainsFunc(args, func(w rcWord) bool {
			return w.text != "" && w.text[0] != '-' && slices.Contains(argv, w.text)
		})
	}
	return !given || hasSureWords(argv, args)
}

// told reports whether daemon, a daemon(8), says in its title that it started
// program as child: by program's name, or by the title the script gives it.
func (a daemonArgs) told(daemon int, program string, child int) bool {
	_, title := processNames(daemon)
	if len(title) == 0 {
		return false
	}
	name, ok := strings.CutSuffix(title[0], "["+strconv.Itoa(child)+"]")
	return ok && (name == "daemon: "+program || a.title != "" && name == "daemon: "+a.title)
}

// processParent is ParentPID; a variable for tests.
var processParent = ParentPID

// daemonStarted reports whether pid is what a daemon(8) started as the program
// that svc's script names. A script that ends in exec has become another
// program by then, and one that runs under an interpreter which its rc.d script
// doesn't mention has that one's name. An interpreter's own arguments have to
// tell which of its programs it runs (started).
func (svc rcService) daemonStarted(pid int) bool {
	program := svc.program
	if len(svc.daemon.command) > 0 {
		program = svc.daemon.command[0].text
	}
	if !svc.viaDaemon || program == "" {
		return false
	}
	parent := processParent(pid)
	if comm, _ := processNames(parent); comm != "daemon" {
		return false
	}
	if RunsAnything(program) {
		return svc.started(parent, pid, svc.pidfile)
	}
	return svc.daemon.told(parent, program, pid) || svc.started(parent, pid, svc.pidfile)
}

func hasSureWords(argv []string, words []rcWord) bool {
	return !slices.ContainsFunc(words, func(w rcWord) bool { return w.sure && !slices.Contains(argv, w.text) })
}

// daemonValue are the options of daemon(8) that take a value.
var daemonValue = map[string]bool{
	"C": true, "l": true, "m": true, "M": true, "o": true, "P": true, "p": true, "R": true, "s": true, "T": true, "t": true, "u": true,
	"restart-count": true, "syslog-facility": true, "output-mask": true, "output-file-mode": true, "output-file": true,
	"supervisor-pidfile": true, "child-pidfile": true, "restart-delay": true, "syslog-priority": true, "syslog-tag": true,
	"title": true, "user": true,
}

// daemonFlags are the options of daemon(8) that take none.
var daemonFlags = map[string]bool{
	"c": true, "f": true, "H": true, "r": true, "S": true, "x": true,
	"change-dir": true, "close-fds": true, "sighup": true, "restart": true, "syslog": true, "execute-only": true,
}

// daemonCommand reads the arguments an rc.d script gives daemon(8). The
// command is what daemon runs past env(1), unknown when the arguments aren't
// daemon's: a script can put those in rc_flags, before the program and its
// own.
func daemonCommand(args string, vars map[string]string) daemonArgs {
	words := rcWords(args, vars)
	read := daemonArgs{complete: true}
	i := 0
	for ; i < len(words); i++ {
		w := words[i].text
		if w == "" {
			read.complete = false // options from rc.conf, or none
			continue
		}
		if w == "--" {
			i++
			break
		}
		if w[0] != '-' {
			break
		}
		option, value, attached := strings.Cut(strings.TrimPrefix(w, "--"), "=")
		if w[1:] != "" && w[1] != '-' {
			// Letters run together: the first that takes a value takes the rest.
			n := strings.IndexFunc(w[1:], func(r rune) bool { return !daemonFlags[string(r)] })
			if n < 0 {
				continue
			}
			option, value = w[1+n:2+n], w[2+n:]
			attached = value != ""
		}
		if daemonFlags[option] {
			continue
		}
		if !daemonValue[option] {
			read.complete = false
			return read
		}
		if !attached {
			if i++; i >= len(words) {
				break
			}
			value = words[i].text
		}
		var pidfile *string
		switch option {
		case "u", "user":
			read.user = value
			read.complete = read.complete && value != ""
			continue
		case "t", "title":
			read.title = value
			continue
		case "P", "supervisor-pidfile":
			pidfile = &read.supervisor
		case "p", "child-pidfile":
			pidfile = &read.child
		default:
			continue
		}
		if value == "" {
			read.complete = false
			continue
		}
		*pidfile = filepath.Clean(value)
	}
	if i < len(words) && filepath.Base(words[i].text) == "env" {
		for i++; i < len(words); i++ {
			if w := words[i].text; w != "" && w != "-" && w != "-i" && (w[0] == '/' || !strings.Contains(w, "=")) {
				break
			}
		}
	}
	if i >= len(words) || !filepath.IsAbs(words[i].text) {
		return read
	}
	read.command = words[i:]
	return read
}

// rcWords splits a script's command_args into words as the shell does, up to
// the first redirection or operator, with the script's variables filled in.
func rcWords(s string, vars map[string]string) []rcWord {
	var words []rcWord
	for _, raw := range shellWords(s) {
		text, ok := expandRc(raw, vars, 0)
		sure := !strings.Contains(raw, "$")
		switch {
		case !ok:
			words = append(words, rcWord{})
		case sure || strings.ContainsAny(raw, `"'`):
			words = append(words, rcWord{strings.NewReplacer(`"`, "", `'`, "").Replace(text), sure})
		default:
			for _, f := range strings.Fields(text) {
				words = append(words, rcWord{text: f})
			}
		}
	}
	return words
}

// shellWords splits s at the blanks outside quotes and ${}, quotes left in,
// and stops at a redirection or an operator.
func shellWords(s string) []string {
	var words []string
	start, braces, quote := -1, 0, byte(0)
	for i := 0; i <= len(s); i++ {
		if i == len(s) || quote == 0 && braces == 0 && strings.IndexByte(" \t\n<>|&;", s[i]) >= 0 {
			end := i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '\n'
			if start >= 0 && !(end && strings.Trim(s[start:i], "0123456789") == "") {
				words = append(words, s[start:i])
			}
			if end {
				break
			}
			start = -1
			continue
		}
		if start < 0 {
			start = i
		}
		switch c := s[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{' && i > 0 && s[i-1] == '$':
			braces++
		case c == '}' && braces > 0:
			braces--
		}
	}
	return words
}
