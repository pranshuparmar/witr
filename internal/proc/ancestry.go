package proc

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

func ResolveAncestry(pid int) ([]model.Process, error) {
	chain, err := resolveAncestry(pid, chainReader(pid), processGone)
	markLeftWorkers(chain)
	return chain, err
}

type readResult struct {
	p   model.Process
	err error
}

// readMemo shares process reads across a batch run, where every process
// would otherwise read its ancestors again.
var readMemo batch.Memo[int, readResult]

func readProcessShared(pid int) (model.Process, error) {
	r := readMemo.Get(pid, func() readResult {
		p, err := ReadProcess(pid)
		return readResult{p, err}
	})
	return r.p, r.err
}

// chainReader is what a walk up from pid reads each process with. macOS has one
// that reads them ahead.
var chainReader = func(pid int) func(int) (model.Process, error) { return readProcessShared }

// resolveAncestry walks from pid up through its parents. gone reports whether
// a PID that couldn't be read no longer exists at all. Where the process that
// started one of them has exited, the walk goes on from that one's session
// leader if it still runs (see sessionLeader), and else ends above whatever
// adopted it.
func resolveAncestry(pid int, readProcess func(int) (model.Process, error), gone func(int) bool) ([]model.Process, error) {
	return walkAncestry(pid, readProcess, gone, adopted)
}

// walkAncestry is resolveAncestry with its way to tell an orphan from a child of
// the process above it.
func walkAncestry(pid int, readProcess func(int) (model.Process, error), gone func(int) bool, adopted func(child, parent model.Process) bool) ([]model.Process, error) {
	var chain []model.Process
	var readErr error
	seen := make(map[int]bool)

	current := pid

	for current > 0 {
		if seen[current] {
			break // loop protection
		}
		seen[current] = true

		p, err := readProcess(current)
		// traced takes the walk past whatever adopted child, or holds its
		// parent's PID now, to its session's leader.
		traced := func(child *model.Process) bool {
			leader, ok := sessionLeader(*child, readProcess)
			if !ok || leader.PID == current || seen[leader.PID] {
				return false
			}
			delete(seen, current) // it may still come, above the leader
			seen[leader.PID] = true
			child.SessionLeader = leader.PID
			p = leader
			return true
		}
		if err != nil {
			if len(chain) == 0 {
				readErr = err
				break
			}
			// The walk ends here unless a session leader takes it on, but
			// only a parent that no longer exists means the one that started
			// the child has exited. One that exists but can't be read (hidden
			// /proc, another jail) does not. PID 1 never exits, and hidden or
			// not it adopts orphans.
			child := &chain[len(chain)-1]
			if !gone(current) && (current != 1 || !adoptedByHiddenInit(*child)) {
				break
			}
			markParentExited(child)
			if !traced(child) {
				break
			}
		} else if len(chain) > 0 {
			child := &chain[len(chain)-1]
			// A real parent must have started no later than its child. If the
			// process currently occupying the PPID is newer, the original
			// parent exited and its PID was recycled while (or before) we
			// walked the chain. Stop here instead of stitching an unrelated
			// process onto the ancestry. Some platforms can leave start times
			// unavailable, so only enforce the invariant when both are known.
			if ReusedParent(*child, p) {
				markParentExited(child)
				if !traced(child) {
					break
				}
			} else if adopted(*child, p) {
				markParentExited(child)
				traced(child)
			}
		}

		chain = append(chain, p)

		if p.PPID == 0 || p.PID == 1 {
			break
		}
		current = p.PPID
	}

	if len(chain) == 0 {
		if pid > 0 && !gone(pid) {
			return nil, &unreadableError{pid: pid, cause: readErr}
		}
		return nil, errors.New(NoSuchProcess(pid))
	}

	// Reverse the chain to get root
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}

	markConmonContainers(chain)
	return chain, nil
}

// sessionLeader finds the leader of the session child is in, for a child whose
// parent has exited. A process is only ever in another's session by having
// been forked there, by the leader or by one it started, so a leader that
// still runs started child too, through others that have exited. Its PID is
// the session's ID, which the kernel gives to no other process while the
// session has any; what holds it must still lead that session and be no newer
// than child.
//
// FreeBSD's rc.d scripts start a service in the session of whoever runs them,
// so one that its pidfile names is left to rc.d. A launchd job is no orphan.
func sessionLeader(child model.Process, readProcess func(int) (model.Process, error)) (model.Process, bool) {
	if !child.ParentExited || child.Session <= 0 || child.Session == child.PID ||
		runtime.GOOS != "linux" && child.Service != "" {
		return model.Process{}, false
	}
	leader, err := readProcess(child.Session)
	if err != nil || leader.PID != child.Session || leader.Session != leader.PID || startedAfter(leader, child) {
		return model.Process{}, false
	}
	return leader, true
}

// ReusedParent reports whether parent, the process now holding child's parent
// PID, can't be the one that started child: it started after child, so the
// original parent exited and its PID was reused (Windows keeps a child's
// parent PID after the parent exits), or child is a Windows session process
// whose parent can't be checked. ResolveAncestry ends a chain there.
func ReusedParent(child, parent model.Process) bool {
	return startedAfter(parent, child) && !windowsKernel(parent) || unverifiedSessionParent(child, parent)
}

// startedAfter reports whether a started after b, when both start times are
// known.
func startedAfter(a, b model.Process) bool {
	return !a.StartedAt.IsZero() && !b.StartedAt.IsZero() && a.StartedAt.After(b.StartedAt)
}

// windowsKernel reports whether p is Windows' System process, which lasts as
// long as the system, so its PID is never reused. Windows records its start a
// few seconds after that of Registry and Secure System, its first children.
func windowsKernel(p model.Process) bool {
	return runtime.GOOS == "windows" && p.PID == 4 && strings.EqualFold(p.Command, "System")
}

// adopted reports whether child was re-parented to parent (init or a
// subreaper) after the process that started it exited. A forked process
// inherits its parent's session, so a parent from another session means the
// original parent is gone, unless the child started a session of its own (a
// session leader, such as a service or a deliberately detached daemon), or
// the parent isn't one that adopts orphans: a parent that starts a child and
// then a session of its own (setsid) leaves the two in different sessions
// too.
//
// On Linux a parent's session is always known, and 0 is a real one: that of a
// PID 1 that never started its own (a small init in a VM or a container). It
// can't be the session of a child that has another. A child in session 0 is
// left alone, since PID 1 can have started it before its own session.
//
// On macOS what a launchd job starts stays in launchd's session, so launchd's
// own list of jobs tells its children from the orphans it adopted.
func adopted(child, parent model.Process) bool {
	if parent.PID == 1 && child.Service == "" && launchdAdopted(child.PID) {
		return true
	}
	return fromOtherSession(child, parent)
}

// fromOtherSession is adopted without launchd's list, as far as the sessions
// tell.
func fromOtherSession(child, parent model.Process) bool {
	known := parent.Session > 0 || runtime.GOOS == "linux"
	return child.Session > 0 && child.Session != child.PID &&
		known && parent.Session != child.Session && adopts(parent)
}

// adoptedByHiddenInit is adopted for a child of a PID 1 that witr can't read:
// a FreeBSD jail hides it, as do see_other_uids=0 and Linux's hidepid.
func adoptedByHiddenInit(child model.Process) bool {
	session, known := initSession()
	return known && adopted(child, model.Process{PID: 1, Session: session})
}

// windowsSessionProcesses are started through launchers that always exit
// (smss.exe session instances, userinit.exe), so a missing parent is normal.
var windowsSessionProcesses = map[string]bool{
	"wininit.exe":  true,
	"csrss.exe":    true,
	"winlogon.exe": true,
	"explorer.exe": true,
}

// WindowsSessionProcess reports whether p is one of the processes Windows
// starts for each session through a launcher that exits: the Session
// Manager's session instance (smss.exe) starts csrss, wininit and winlogon,
// and userinit.exe starts explorer at sign-in. When its path is known it
// must be Windows' own copy (System32, or the Windows folder for explorer),
// so a program that only takes one of the names isn't vouched for.
func WindowsSessionProcess(p model.Process) bool {
	name := strings.ToLower(p.Command)
	return windowsSessionProcesses[name] && inWindowsFolder(p.Exe, name)
}

// inWindowsFolder reports whether exe, a process's executable, is the copy of
// name Windows keeps: in System32, or for explorer.exe the Windows folder
// itself. A bare name (a process witr may not open) says nothing either way.
func inWindowsFolder(exe, name string) bool {
	i := strings.LastIndexAny(exe, `\/`)
	if i < 0 {
		return true
	}
	root := strings.TrimRight(os.Getenv("SystemRoot"), `\`)
	if root == "" {
		root = `C:\Windows`
	}
	want := root + `\System32`
	if name == "explorer.exe" {
		want = root
	}
	return strings.EqualFold(exe[:i], want)
}

// unverifiedSessionParent reports whether child is a Windows session process
// whose recorded parent can't be checked against it. Their launchers always
// exit, so when either start time is unreadable (protected processes, without
// elevation), whatever holds the parent PID now is most likely a process that
// reused it.
func unverifiedSessionParent(child, parent model.Process) bool {
	return runtime.GOOS == "windows" && WindowsSessionProcess(child) &&
		(child.StartedAt.IsZero() || parent.StartedAt.IsZero())
}

// markParentExited records that the process that started p has exited,
// except where the OS launches p that way by design.
func markParentExited(p *model.Process) {
	if runtime.GOOS == "windows" && WindowsSessionProcess(*p) {
		return
	}
	p.ParentExited = true
}

// NoSuchProcess says that pid doesn't exist, and, where the system hides
// other users' processes from witr (Linux's hidepid, FreeBSD's
// see_other_uids=0), that it may only be hidden.
func NoSuchProcess(pid int) string {
	switch setting := OthersHiddenSetting(); setting {
	case "":
		return fmt.Sprintf("process %d does not exist", pid)
	case "hidepid":
		return fmt.Sprintf("process %d does not exist, or /proc's hidepid hides it (sudo can check)", pid)
	default:
		return fmt.Sprintf("process %d does not exist, or %s=0 hides it (sudo can check)", pid, setting)
	}
}

// unreadableError is a process that exists but can't be read. Its cause stays
// out of the message: a hidden /proc (hidepid) reads as "does not exist",
// which would contradict it.
type unreadableError struct {
	pid   int
	cause error
}

func (e *unreadableError) Error() string {
	return fmt.Sprintf("process %d exists but can't be read (insufficient permissions)", e.pid)
}

func (e *unreadableError) Unwrap() error { return e.cause }
