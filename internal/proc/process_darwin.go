//go:build darwin

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

func ReadProcess(pid int) (model.Process, error) {
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	line, err := processRow(pid)
	if err != nil {
		return model.Process{}, err
	}
	return readProcessRow(pid, line)
}

// readProcessRow is ReadProcess with pid's psProcessFormat row.
func readProcessRow(pid int, line string) (model.Process, error) {
	p, err := readBriefRow(pid, line)
	if err != nil {
		return p, err
	}
	p.LoginUser = loginUser(pid, p.User)
	p.Container = detectContainerFromCmdline(p.Exe, p.Cmdline)
	if p.Command == "docker-proxy" && p.Container == "" {
		p.Container = resolveDockerProxyContainer(p.Cmdline)
	}
	p.Service = detectLaunchdService(pid)
	p.GitRepo, p.GitBranch, p.GitCommit = detectGitInfo(p.WorkingDir)
	p.Sockets = socketsForPID(pid)
	p.Session = SessionID(pid)
	p.NoTerminal = noTerminal(pid)
	p.SecurityLabel = codeSigningLabel(pid)
	return p, nil
}

// ReadBrief is ReadProcess without what takes other programs or a search to
// find out: the service, container, login, Git repository and sockets.
func ReadBrief(pid int) (model.Process, error) {
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	line, err := processRow(pid)
	if err != nil {
		return model.Process{}, err
	}
	return readBriefRow(pid, line)
}

// readBriefRow is ReadBrief with pid's psProcessFormat row.
func readBriefRow(pid int, line string) (model.Process, error) {
	// Format: pid(0) ppid(1) uid(2) lstart(3-7) state(8) pcpu(9) rss(10) time(11) args(12+)
	// ucomm is excluded because it can contain spaces (e.g. "Microsoft Teams"),
	// which breaks strings.Fields parsing. The display name is derived from args instead.
	fields := strings.Fields(line)
	if len(fields) < 12 {
		return model.Process{}, fmt.Errorf("unexpected ps output format for pid %d", pid)
	}

	ppid, _ := strconv.Atoi(fields[1])
	uid, _ := strconv.Atoi(fields[2])

	lstartStr := strings.Join(fields[3:8], " ")
	startedAt := parseLstart(lstartStr)

	state := fields[8]

	cpuPct, _ := strconv.ParseFloat(fields[9], 64)
	rssKB, _ := strconv.ParseFloat(fields[10], 64)
	cpuSeconds := cpuTimeSeconds(fields[11])

	cmdline := ""
	if len(fields) > 12 {
		cmdline = strings.Join(fields[12:], " ")
	}

	args, env, envErr := procArgs(pid)
	if c := argvCommandLine(args); c != "" {
		cmdline = c
	}
	// Only root can read another user's process; for witr's own user, or as
	// root, a process the kernel gives no environment for (a zombie, a
	// protected system process) has none to show.
	envUnreadable := (envErr != nil || len(env) == 0) && uid != os.Geteuid() && os.Geteuid() != 0
	// The kernel names the working directory and the executable as they are,
	// where lsof escapes what it can't print ("\xe2\x80\xae" for U+202E).
	cwd, cwdID, cwdKnown := workingDirFile(pid)
	if cwd == "" {
		cwd = "unknown"
	}
	binPath := executablePath(pid, make([]byte, procPIDPathInfoMaxSize))
	exeDeleted := false
	if binPath == "" {
		var id fileKey
		binPath, id = mappedExecutable(pid)
		exeDeleted = binPath != "" && fileGone(binPath, id, true)
	} else if id, ok := executableFile(pid, binPath); ok {
		exeDeleted = fileGone(binPath, id, true)
	}
	var envHidden string
	if envHiddenFor(envErr, env, envUnreadable, binPath) {
		envHidden = envHiddenReason
	}
	cwd = markDeletedDir(cwd, cwdID, cwdKnown)

	health := "healthy"
	var forked string

	// ps adds modifiers to the state letter ("T+" in the foreground, "TN" at
	// lowered priority), so only the letter says whether it is stopped.
	switch {
	case strings.HasPrefix(state, "Z"):
		health = "zombie"
	case strings.HasPrefix(state, "T"):
		health = "stopped"
	}

	// Flag high CPU (>2h total), as on Linux.
	if health == "healthy" && cpuSeconds > 60*60*2 {
		health = "high-cpu"
	}
	rssMB := rssKB / 1024
	if health == "healthy" && rssMB > 1024 {
		health = "high-mem"
	}

	memBytes := uint64(rssKB * 1024)
	memPercent := 0.0
	if total := totalMemoryBytes(); total > 0 {
		memPercent = float64(memBytes) / float64(total) * 100.0
	}

	name := displayName(pid, binPath, cmdline)
	if cmdline == "" || cmdline == defunctName {
		cmdline = name
	}

	if ppid != 1 && name != "launchd" {
		forked = "forked"
	} else {
		forked = "not-forked"
	}

	return model.Process{
		PID:           pid,
		PPID:          ppid,
		Command:       name,
		Cmdline:       cmdline,
		StartedAt:     startedAt,
		User:          readUserByUID(uid),
		CPUPercent:    cpuPct,
		MemoryRSS:     memBytes,
		MemoryPercent: memPercent,
		WorkingDir:    cwd,
		Health:        health,
		Forked:        forked,
		Env:           env,
		EnvUnreadable: envUnreadable,
		EnvHidden:     envHidden,
		Exe:           binPath,
		ExeDeleted:    exeDeleted,
	}, nil
}

// displayName is what pid is called, in this order:
//  1. filepath.Base(exe) — the executable's path, so spaces in .app bundle
//     paths are preserved.
//  2. `ps -p <pid> -o comm=` on its own line — also preserves spaces.
//  3. extractExecutableName(cmdline) — last resort. The command line joins
//     argv with single spaces and does not quote paths, so this can truncate
//     names when the executable path contains spaces (issue #201).
func displayName(pid int, exe, cmdline string) string {
	name := binaryBasename(exe)
	if name == "" {
		name = binaryBasename(processComm(pid))
	}
	if name == "" {
		name = extractExecutableName(cmdline)
	}
	return undefunct(pid, name)
}

// argvCommandLine joins a process's argv from the kernel (KERN_PROCARGS2)
// into its command line, as Linux's /proc/<pid>/cmdline reads. ps prints the
// same argv vis-encoded ("\012" for a newline, a lossy "\040-." for U+202E),
// and its columns are re-split on spaces, so ps's form is only the fallback
// for a process witr can't read (another user's, without root). A process
// that rewrote its title may leave empty arguments at the end; they're cut.
func argvCommandLine(args []string) string {
	return strings.TrimRight(strings.Join(args, " "), " ")
}

// totalMemoryBytes returns total physical RAM in bytes, as the kernel says, or
// 0 if it can't be read.
func totalMemoryBytes() uint64 {
	total, _ := unix.SysctlUint64("hw.memsize")
	return total
}

// envHiddenReason says why macOS shows no environment for its own programs.
const envHiddenReason = "macOS keeps the environment of its own programs private"

// envHiddenFor reports whether macOS kept a process's environment from witr:
// the kernel returns no environment at all for its own programs, those on
// the sealed system volume, to other processes, even the same user's (ps -E
// shows none either). An empty environment from any other program is a real
// one, and another user's process without root is EnvUnreadable instead.
func envHiddenFor(envErr error, env []string, unreadable bool, binPath string) bool {
	return envErr == nil && len(env) == 0 && !unreadable && systemBinary(binPath)
}

// systemBinary reports whether path is one of macOS's own programs: on the
// sealed, read-only system volume (/System, /bin, /sbin, /usr outside
// /usr/local) or in /Library/Apple.
func systemBinary(path string) bool {
	if strings.HasPrefix(path, "/usr/local/") {
		return false
	}
	for _, dir := range []string{"/System/", "/bin/", "/sbin/", "/usr/", "/Library/Apple/"} {
		if strings.HasPrefix(path, dir) {
			return true
		}
	}
	return false
}

// markDeletedDir marks a working directory deleted after the process went
// there, as Linux's kernel does ("/path (deleted)"): the kernel still names
// its last path. id is the folder's device and inode, when known (see
// fileGone).
func markDeletedDir(cwd string, id fileKey, known bool) string {
	if cwd == "" || cwd == "unknown" || !fileGone(cwd, id, known) {
		return cwd
	}
	return cwd + " (deleted)"
}

// fileGone reports whether the file a process holds by path is no longer
// there: nothing is at path, or, when its device and inode are known,
// another file is, as after a folder is removed and made again or a new
// file is renamed over the old. A path that can't be checked counts as
// still there. Inode 0 names no file, so it is unknown: when the kernel's own
// stat of a mapped file fails, PROC_PIDREGIONPATHINFO still succeeds and gives
// the path, with the device and inode zeroed (xnu's proc_pidregionpathinfo).
func fileGone(path string, id fileKey, known bool) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return os.IsNotExist(err)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return known && id.ino != 0 && ok && (fileKey{uint64(uint32(st.Dev)), st.Ino}) != id
}

// processRow returns pid's psProcessFormat row: from the run's table, or from
// its own ps call.
func processRow(pid int) (string, error) {
	if t := prefetched(); t != nil {
		if row, ok := t.ps[pid]; ok {
			return row, nil
		}
		if processGone(pid) { // most that the table misses: parents that exited
			return "", fmt.Errorf("process %d does not exist", pid)
		}
	}
	out, err := psRowsCommand("-p", strconv.Itoa(pid)).Output()
	line := strings.TrimSpace(string(out))
	if (err != nil || line == "") && processGone(pid) {
		// as the ancestry walk says it, not as "not found: exit status 1"
		return "", fmt.Errorf("process %d does not exist", pid)
	}
	if err != nil {
		return "", fmt.Errorf("process %d not found: %w", pid, err)
	}
	if line == "" {
		return "", fmt.Errorf("process %d not found", pid)
	}
	return line, nil
}

// defunctName is what ps prints as a zombie's comm and args.
const defunctName = "<defunct>"

// DefunctName is defunctName, for the name lookup.
const DefunctName = defunctName

// Undefunct is undefunct, for the name lookup, which reads ps itself.
func Undefunct(pid int, name string) string {
	return undefunct(pid, name)
}

// undefunct is name, unless ps named the process "<defunct>" (a zombie): then
// the command name the kernel still keeps for it, as Linux's stat gives a
// zombie's.
func undefunct(pid int, name string) string {
	if name != defunctName {
		return name
	}
	if c := kernelComm(pid); c != "" {
		return c
	}
	return name
}

// kernelComm returns the command name the kernel keeps for pid (p_comm, cut to
// 16 bytes), or "". A variable for tests.
var kernelComm = func(pid int) string {
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(kp.Proc.P_pid) != pid {
		return ""
	}
	return cString(kp.Proc.P_comm[:])
}

// processComm returns ps's comm for pid (its executable path), or "".
func processComm(pid int) string {
	if t := prefetched(); t != nil {
		if comm, ok := t.comm[pid]; ok {
			return comm
		}
	}
	out, err := toolCommand("ps", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// detectLaunchdService returns the label of the launchd job pid runs as, as
// the launchd source names it: from launchctl blame when it names a job
// ("gui/501/com.x.app"), else from launchctl's job lists, since blame mostly
// gives why launchd started a process ("speculative", "ipc (mach)"), which
// is no service name. "" for a process that is no job of its own.
func detectLaunchdService(pid int) string {
	label, _, err := launchd.GetServiceLabel(pid)
	if err != nil {
		return ""
	}
	return launchd.CleanLabel(label)
}
