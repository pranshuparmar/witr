//go:build darwin

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

func ReadProcess(pid int) (model.Process, error) {
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	// Format: pid(0) ppid(1) uid(2) lstart(3-7) state(8) pcpu(9) rss(10) time(11) args(12+)
	// ucomm is excluded because it can contain spaces (e.g. "Microsoft Teams"),
	// which breaks strings.Fields parsing. The display name is derived from args instead.
	line, err := processRow(pid)
	if err != nil {
		return model.Process{}, err
	}

	fields := strings.Fields(line)
	if len(fields) < 12 {
		return model.Process{}, fmt.Errorf("unexpected ps output format for pid %d", pid)
	}

	ppid, _ := strconv.Atoi(fields[1])
	uid, _ := strconv.Atoi(fields[2])

	lstartStr := strings.Join(fields[3:8], " ")
	startedAt, _ := time.Parse("Mon Jan 2 15:04:05 2006", lstartStr)
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}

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
	// The kernel names the working directory and the executable as they are;
	// lsof escapes what it can't print ("\xe2\x80\xae" for U+202E), so it's
	// only the fallback for a deleted executable, which proc_pidpath no
	// longer names.
	cwd, cwdID, cwdKnown := workingDirFile(pid)
	if cwd == "" {
		cwd = "unknown"
	}
	binPath := executablePath(pid, make([]byte, procPIDPathInfoMaxSize))
	exeDeleted := false
	if binPath == "" {
		lsofBin := lsofExecutable(pid)
		binPath = unescapeLsof(lsofBin)
		exeDeleted = executableDeleted(lsofBin)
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

	// Display name resolution order:
	//   1. filepath.Base(binPath) — the executable's path (proc_pidpath, else
	//      lsof's txt line), so spaces in .app bundle paths are preserved.
	//   2. `ps -p <pid> -o comm=` on its own line — also preserves spaces.
	//   3. extractExecutableName(cmdline) — last resort. The command line joins
	//      argv with single spaces and does not quote paths, so this can
	//      truncate names when the executable path contains spaces (issue #201).
	displayName := binaryBasename(binPath)
	if displayName == "" {
		displayName = binaryBasename(processComm(pid))
	}
	if displayName == "" {
		displayName = extractExecutableName(cmdline)
	}
	displayName = undefunct(pid, displayName)
	if cmdline == "" || cmdline == defunctName {
		cmdline = displayName
	}

	if ppid != 1 && displayName != "launchd" {
		forked = "forked"
	} else {
		forked = "not-forked"
	}

	user := readUserByUID(uid)
	container := detectContainerFromCmdline(binPath, cmdline)

	if displayName == "docker-proxy" && container == "" {
		container = resolveDockerProxyContainer(cmdline)
	}

	service := detectLaunchdService(pid)
	gitRepo, gitBranch, gitCommit := detectGitInfo(cwd)
	procSockets := socketsForPID(pid)

	return model.Process{
		PID:           pid,
		PPID:          ppid,
		Command:       displayName,
		Cmdline:       cmdline,
		StartedAt:     startedAt,
		User:          user,
		CPUPercent:    cpuPct,
		MemoryRSS:     memBytes,
		MemoryPercent: memPercent,
		WorkingDir:    cwd,
		GitRepo:       gitRepo,
		GitBranch:     gitBranch,
		GitCommit:     gitCommit,
		Container:     container,
		Service:       service,
		Sockets:       procSockets,
		Health:        health,
		Forked:        forked,
		Session:       sessionID(pid),
		Env:           env,
		EnvUnreadable: envUnreadable,
		EnvHidden:     envHidden,
		Exe:           binPath,
		ExeDeleted:    exeDeleted,
		SecurityLabel: codeSigningLabel(pid),
	}, nil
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

var (
	totalMemOnce  sync.Once
	totalMemBytes uint64
)

// totalMemoryBytes returns total physical RAM in bytes via sysctl hw.memsize,
// or 0 if it can't be read. The value is constant for the machine, so it is
// resolved once rather than spawning sysctl on every ancestry hop.
func totalMemoryBytes() uint64 {
	totalMemOnce.Do(func() {
		out, err := sysbin.Command("sysctl", "-n", "hw.memsize").Output()
		if err != nil {
			return
		}
		totalMemBytes, _ = strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	})
	return totalMemBytes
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

// executableDeleted reports whether the executable lsof names for a process
// no longer exists. A path lsof had to escape ("\t", "^[", "\xNN" for
// characters it can't print) isn't the file's real name, so only a path
// printed as is can be reported deleted: a false "deleted binary" warning
// reads like an attack.
func executableDeleted(printed string) bool {
	return printed != "" && unescapeLsof(printed) == printed && !pathExists(printed)
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || !os.IsNotExist(err)
}

// unescapeLsof undoes lsof's escapes for unprintable characters in a name:
// \b \f \n \r \t, \xNN, and ^X for other control characters (^? for DEL).
func unescapeLsof(s string) string {
	if !strings.ContainsAny(s, "\\^") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && strings.IndexByte("bfnrt", s[i+1]) >= 0:
			b.WriteByte("\b\f\n\r\t"[strings.IndexByte("bfnrt", s[i+1])])
			i++
		case c == '\\' && i+3 < len(s) && s[i+1] == 'x' && isHex(s[i+2]) && isHex(s[i+3]):
			v, _ := strconv.ParseUint(s[i+2:i+4], 16, 8)
			b.WriteByte(byte(v))
			i += 3
		case c == '^' && i+1 < len(s) && s[i+1] >= '@' && s[i+1] <= '_':
			b.WriteByte(s[i+1] - '@')
			i++
		case c == '^' && i+1 < len(s) && s[i+1] == '?':
			b.WriteByte(0x7f)
			i++
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// processRow returns pid's psProcessFormat row: from the run's table, or from
// its own ps call.
func processRow(pid int) (string, error) {
	if t := prefetched(); t != nil {
		if row, ok := t.ps[pid]; ok {
			return row, nil
		}
	}
	cmd := sysbin.Command("ps", "-p", strconv.Itoa(pid), "-o", psProcessFormat)
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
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

// lsofExecutable returns the executable lsof names for a process, its first
// txt mapping, as lsof prints it, or "".
func lsofExecutable(pid int) string {
	if t := prefetched(); t != nil && t.bins != nil && t.asked[pid] {
		return t.bins[pid]
	}
	// lsof may exit non-zero when it can't read a descriptor, but still print
	// the rest: salvage stdout when there is some.
	out, err := toolCommand("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "txt", "-F", "n").Output()
	if err != nil && len(out) == 0 {
		return ""
	}
	return parseLsofTxt(string(out))[pid]
}

// detectLaunchdService returns the label of the launchd job pid runs as, when
// launchctl blame names one ("system/com.apple.logd", "gui/501/com.x.app").
// Otherwise blame gives why launchd started it ("speculative", "ipc (mach)"),
// which is no service name.
func detectLaunchdService(pid int) string {
	out, err := launchd.Blame(pid)
	if err != nil {
		return ""
	}
	blame := strings.TrimSpace(string(out))
	if !strings.Contains(blame, "/") || strings.ContainsAny(blame, " ()") {
		return ""
	}
	return blame[strings.LastIndex(blame, "/")+1:]
}
