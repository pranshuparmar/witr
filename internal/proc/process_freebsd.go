//go:build freebsd

package proc

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

func ReadProcess(pid int) (model.Process, error) {
	// Reject PID 0 (and negatives): on FreeBSD `ps -p 0` returns the kernel
	// swapper, which is not a real userland target. Matches the other platforms.
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	pidStr := strconv.Itoa(pid)

	// Format: pid(0) ppid(1) uid(2) jid(3) state(4) pcpu(5) rss(6) time(7) lstart(8-12) args(13+)
	// comm is excluded because it can contain spaces, which breaks strings.Fields parsing.
	// The display name is derived from args instead.
	cmd := sysbin.Command("ps", "-p", pidStr,
		"-o", "pid=", "-o", "ppid=", "-o", "uid=", "-o", "jid=",
		"-o", "state=", "-o", "pcpu=", "-o", "rss=", "-o", "time=",
		"-o", "lstart=", "-o", "args=")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	line := strings.TrimSpace(string(out))
	if (err != nil || line == "") && processGone(pid) {
		// as the ancestry walk says it, not as "not found: exit status 1"
		return model.Process{}, errors.New(NoSuchProcess(pid))
	}
	if err != nil {
		return model.Process{}, fmt.Errorf("process %d not found: %w", pid, err)
	}
	if line == "" {
		return model.Process{}, fmt.Errorf("process %d not found", pid)
	}

	fields := strings.Fields(line)
	if len(fields) < 13 {
		return model.Process{}, fmt.Errorf("unexpected ps output format for pid %d: got %d fields in %q", pid, len(fields), line)
	}

	ppid, _ := strconv.Atoi(fields[1])
	uid, _ := strconv.Atoi(fields[2])
	jid := fields[3]
	state := fields[4]
	cpuPct, _ := strconv.ParseFloat(fields[5], 64)
	rssKB, _ := strconv.ParseFloat(fields[6], 64)
	cpuSeconds := cpuTimeSeconds(fields[7])

	lstartStr := strings.Join(fields[8:13], " ")
	startedAt := parseLstart(lstartStr)

	rawCmdline := ""
	if len(fields) > 13 {
		rawCmdline = strings.Join(fields[13:], " ")
	}
	// The kernel's copy is whole; ps -ww stops at 2048 bytes. Kernel
	// processes have none, and keep ps's "[name]".
	if argv, err := kernelArgs(pid); err == nil {
		rawCmdline = strings.Join(argv, " ")
	}
	cmdline := rawCmdline

	cwd, binPath, exeErr := getCwdAndBinaryPath(pid)
	env, envErr := getEnvironment(pid)

	health := "healthy"
	var forked string

	// FreeBSD states can be multi-character like "Is", "Ss", "R", "Z", "T"
	if len(state) > 0 {
		switch state[0] {
		case 'Z':
			health = "zombie"
		case 'T':
			health = "stopped"
		}
	}

	// A zombie has no address space left, so no environment to hide: the
	// kernel answers ESRCH, which isn't a permission problem.
	if health == "zombie" {
		env, envErr = nil, nil
	}

	// Flag high CPU (>2h total), as on Linux; not for a kernel process,
	// whose CPU time is the kernel's own (idle's is time nothing ran).
	kernel := kernelProcess(model.Process{PID: pid, PPID: ppid})
	if health == "healthy" && !kernel && cpuSeconds > 60*60*2 {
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
	//   1. filepath.Base(binPath) — binPath comes from kern.proc.pathname,
	//      whole, with any spaces in the path.
	//   2. the kernel's name for it (ki_comm), byte for byte.
	//   3. `ps -p <pid> -o comm=` on its own line — also preserves spaces.
	//   4. extractExecutableName(rawCmdline) — last resort. `ps -o args=`
	//      joins argv with single spaces and does not quote paths, so this
	//      can truncate names when the executable path contains spaces
	//      (issue #201).
	displayName := binaryBasename(binPath)
	if displayName == "" {
		displayName = kernelName(pid)
	}
	if displayName == "" {
		if commOut, commErr := toolCommand("ps", "-p", pidStr, "-o", "comm=").Output(); commErr == nil {
			displayName = binaryBasename(string(commOut))
		}
	}
	if displayName == "" {
		displayName = extractExecutableName(rawCmdline)
	}
	if cmdline == "" {
		cmdline = displayName
	}

	if ppid != 1 && displayName != "init" {
		forked = "forked"
	} else {
		forked = "not-forked"
	}

	user := readUserByUID(uid)
	container := detectContainerFreeBSD(jid, binPath, cmdline)

	if displayName == "docker-proxy" && container == "" {
		container = resolveDockerProxyContainer(cmdline)
	}

	service := detectRcService(pid)
	gitRepo, gitBranch, gitCommit := detectGitInfo(cwd)
	procSockets := socketsForPID(pid)

	exeDeleted := errors.Is(exeErr, unix.ENOENT)
	if binPath != "" {
		_, statErr := os.Stat(binPath)
		exeDeleted = os.IsNotExist(statErr)
	}

	var jailID, jailRuntime string
	if jid != "" && jid != "0" {
		jailID, jailRuntime = jid, "jail"
	}

	return model.Process{
		PID:              pid,
		PPID:             ppid,
		Command:          displayName,
		Cmdline:          cmdline,
		StartedAt:        startedAt,
		User:             user,
		LoginUser:        loginUser(pid, user),
		CPUPercent:       cpuPct,
		MemoryRSS:        memBytes,
		MemoryPercent:    memPercent,
		WorkingDir:       cwd,
		GitRepo:          gitRepo,
		GitBranch:        gitBranch,
		GitCommit:        gitCommit,
		Container:        container,
		ContainerID:      jailID,
		ContainerRuntime: jailRuntime,
		Service:          service,
		Sockets:          procSockets,
		Health:           health,
		Forked:           forked,
		Session:          SessionID(pid),
		NoTerminal:       noTerminal(kernelRecord(pid)),
		Kernel:           kernel,
		Env:              env,
		EnvUnreadable:    envErr != nil,
		Exe:              binPath,
		ExeDeleted:       exeDeleted,
		SecurityLabel:    securityLabel(pid),
	}, nil
}

var (
	totalMemOnce  sync.Once
	totalMemBytes uint64
)

// totalMemoryBytes returns total physical RAM in bytes via sysctl hw.physmem,
// or 0 if it can't be read. The value is constant for the machine, so it is
// resolved once rather than spawning sysctl on every ancestry hop.
func totalMemoryBytes() uint64 {
	totalMemOnce.Do(func() {
		out, err := sysbin.Command("sysctl", "-n", "hw.physmem").Output()
		if err != nil {
			return
		}
		totalMemBytes, _ = strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	})
	return totalMemBytes
}

// getCwdAndBinaryPath returns the working directory and executable path for
// a process, from the kernel (kern.proc.cwd, kern.proc.pathname). procstat -f
// reads the same tables, but its text can't be split safely (a blank in the
// command or the path shifts the columns) and is Latin-1 outside a UTF-8
// locale.
func getCwdAndBinaryPath(pid int) (cwd, binPath string, exeErr error) {
	cwd = kernelCwd(pid)
	if cwd == "" {
		cwd = "unknown"
	}
	binPath, exeErr = kernelExe(pid)
	return cwd, binPath, exeErr
}

func parseLstart(lstartStr string) time.Time {
	if lstartStr == "" {
		return time.Time{}
	}
	// FreeBSD lstart format with LC_ALL=C: "Thu Jan  2 10:26:00 2025"
	// strings.Fields collapses double spaces, so try the standard format.
	formats := []string{
		"Mon Jan 2 15:04:05 2006",
		"Mon Jan  2 15:04:05 2006",
		"Mon Jan 02 15:04:05 2006",
	}
	for _, format := range formats {
		if t, err := time.Parse(format, lstartStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// getEnvironment reads a process's environment from the kernel
// (kern.proc.env), as NUL-separated strings: values keep their spaces, and
// arguments never read as variables. Only root, or the process's owner, may
// read it.
//
// The kernel answers ENOMEM, not an empty table, for a process whose
// environment is empty (env -i): the permission check comes first, so ENOMEM
// means the environment was readable and held nothing.
func getEnvironment(pid int) ([]string, error) {
	buf, err := unix.SysctlRaw("kern.proc.env", pid)
	if errors.Is(err, unix.ENOMEM) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseProcEnv(buf), nil
}

// parseProcEnv splits kern.proc.env's NUL-separated "KEY=value" strings.
func parseProcEnv(buf []byte) []string {
	var env []string
	for _, s := range strings.Split(string(buf), "\x00") {
		if strings.Contains(s, "=") {
			env = append(env, s)
		}
	}
	return env
}

// detectContainerFreeBSD checks for jail membership first, then falls back
// to cmdline-based container detection shared with other platforms.
func detectContainerFreeBSD(jid, exe, cmdline string) string {
	if jid != "" && jid != "0" {
		if name := resolveJailName(jid); name != "" {
			return "jail: " + name
		}
		return "jail (" + jid + ")"
	}
	return detectContainerFromCmdline(exe, cmdline)
}

func resolveJailName(jid string) string {
	out, err := sysbin.Command("jls", "-j", jid, "name").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
