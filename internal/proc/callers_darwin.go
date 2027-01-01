package proc

import (
	"errors"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// CallerAncestry is ResolveAncestry with only what tells a program from another
// and where the walk goes on above an orphan: names, command lines, sessions and
// start times. They come from the kernel; ps is asked only for the command lines
// that are kept from this user, such as login's. Whether launchd started the
// topmost one or adopted it isn't said: nothing but launchd is above either, and
// it takes launchctl to tell.
func CallerAncestry(pid int) ([]model.Process, error) {
	r := callersMemo.Get(pid, func() callersRead {
		chain, err := walkAncestry(pid, readCaller, processGone, fromOtherSession)
		nameCallers(chain)
		return callersRead{chain, err}
	})
	return r.chain, r.err
}

type callersRead struct {
	chain []model.Process
	err   error
}

var callersMemo batch.Memo[int, callersRead]

func readCaller(pid int) (model.Process, error) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || pid <= 0 || int(k.Proc.P_pid) != pid {
		return model.Process{}, errors.New(NoSuchProcess(pid))
	}
	exe := executablePath(pid, make([]byte, procPIDPathInfoMaxSize))
	if exe == "" {
		exe, _ = mappedExecutable(pid)
	}
	args, _, _ := procArgs(pid)
	cmdline := argvCommandLine(args)
	if pid == 1 && cmdline == "" {
		cmdline = exe // which ps says too
	}
	return model.Process{
		PID:       pid,
		PPID:      int(k.Eproc.Ppid),
		Exe:       exe,
		Cmdline:   cmdline,
		StartedAt: time.Unix(k.Proc.P_starttime.Sec, 0), // as ps gives it
		Session:   SessionID(pid),
	}, nil
}

// nameCallers adds what readCaller's processes are called, as ReadProcess says
// it, and the command lines that only ps can read.
func nameCallers(chain []model.Process) {
	var private []int
	for _, p := range chain {
		if p.Cmdline == "" {
			private = append(private, p.PID)
		}
	}
	var lines map[int]string
	if len(private) > 0 {
		out, _ := toolCommand("ps", "-p", pidList(private), "-o", "pid=,args=").Output()
		lines = psRows(string(out), false)
	}
	for i := range chain {
		p := &chain[i]
		if p.Cmdline == "" {
			p.Cmdline = lines[p.PID]
		}
		p.Command = displayName(p.PID, p.Exe, p.Cmdline)
		if p.Cmdline == "" || p.Cmdline == defunctName {
			p.Cmdline = p.Command
		}
	}
}
