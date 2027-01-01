package proc

import (
	"errors"
	"path/filepath"
	"syscall"

	"github.com/pranshuparmar/witr/pkg/model"
)

// CallerAncestry is ResolveAncestry with only what tells a program from
// another: names, command lines and start times. A name lookup needs no more of
// witr's own ancestors, and asks several times.
func CallerAncestry(pid int) ([]model.Process, error) {
	return resolveAncestry(pid, readCaller, processGone)
}

func readCaller(pid int) (model.Process, error) {
	listed, err := getInfoFromSnapshot(pid)
	if err != nil || pid <= 0 || processExited(pid) {
		return model.Process{}, errors.New(NoSuchProcess(pid))
	}
	p := model.Process{PID: pid, PPID: listed.PPID, Exe: listed.Exe, StartedAt: listed.Started, Cmdline: CommandLine(pid)}
	if h, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)); err == nil {
		if exe := getProcessImageName(h); exe != "" {
			p.Exe = exe
		}
		_ = syscall.CloseHandle(h)
	}
	p.Command = filepath.Base(p.Exe)
	return p, nil
}
