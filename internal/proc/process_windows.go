//go:build windows

package proc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/windows"
)

// imageName returns the executable name of pid, or "".
func imageName(pid int) string {
	p, err := getInfoFromSnapshot(pid)
	if err != nil {
		return ""
	}
	return filepath.Base(p.Exe)
}

func ReadProcess(pid int) (model.Process, error) {
	// PID 0 is the System Idle Process on Windows (and negative PIDs are never
	// valid), so reject them rather than returning the idle pseudo-process —
	// this matches the other platforms, where /proc/0 or `ps -p 0` fails.
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	if processExited(pid) {
		return model.Process{}, fmt.Errorf("process %d does not exist (it has exited)", pid)
	}
	// A process that can't be opened still comes back from the system
	// snapshot, so failing here means it isn't running.
	info, err := GetProcessDetailedInfo(pid)
	if err != nil {
		return model.Process{}, fmt.Errorf("process %d does not exist", pid)
	}

	name := ""
	if info.Exe != "" {
		name = filepath.Base(info.Exe)
	}

	procSockets := GetSocketsForPID(pid)
	serviceName := detectWindowsServiceSource(pid)
	container := detectContainerFromCmdline(info.Exe, info.CommandLine)
	gitRepo, gitBranch, gitCommit := detectGitInfo(info.Cwd)

	// Resident memory (working set) and lifetime-average CPU%. CPU mirrors the
	// figure shown in the verbose report (ResourceContext) so every output mode
	// reports the same value.
	rss, cpu, cpuTime, _ := windowsProcMetrics(pid)
	user, integrity := readTokenInfo(pid)

	return model.Process{
		PID:            pid,
		PPID:           info.PPID,
		Command:        name,
		Cmdline:        info.CommandLine,
		Exe:            info.Exe,
		StartedAt:      info.StartedAt,
		User:           user,
		IntegrityLevel: integrity,
		CPUPercent:     cpu,
		MemoryRSS:      rss,
		MemoryPercent:  windowsMemoryPercent(rss),
		WorkingDir:     info.Cwd,
		GitRepo:        gitRepo,
		GitBranch:      gitBranch,
		GitCommit:      gitCommit,
		Sockets:        procSockets,
		Health:         windowsHealth(rss, cpuTime, suspendedPIDs()[pid], kernelsOwn(pid, info.PPID, name)),
		Forked:         "unknown",
		Env:            info.Env,
		EnvUnreadable:  !info.EnvRead && info.EnvHidden == "",
		EnvHidden:      info.EnvHidden,
		Service:        serviceName,
		NoTerminal:     inServicesSession(pid),
		Container:      container,
		ExeDeleted:     isWindowsBinaryDeleted(info.Exe),
	}, nil
}

func isWindowsBinaryDeleted(path string) bool {
	// A non-absolute path means we only recovered the bare image name from the
	// process snapshot (the case for protected/system processes we couldn't
	// open, e.g. vmmemWSL) — that's "couldn't read the real path", not a
	// confirmed-deleted binary, so don't raise the deleted-binary warning.
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	_, err := os.Stat(path)
	// os.IsNotExist would also take a file server that can't be reached for one
	// without the file.
	return errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND)
}

// inServicesSession reports whether pid runs in session 0, which Windows keeps
// for services: nobody has a desktop there to type into a console on.
func inServicesSession(pid int) bool {
	procs, err := enumerateProcesses()
	return err == nil && slices.ContainsFunc(procs, func(p processSnapshot) bool { return p.PID == pid && p.Session == 0 })
}

// detectWindowsServiceSource returns the Windows service name that owns the PID, if any.
func detectWindowsServiceSource(pid int) string {
	services, err := serviceMapForPIDs()
	if err != nil {
		return ""
	}
	return services[pid]
}
