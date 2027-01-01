package pipeline

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/user"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/hint"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// AllConfig configures AnalyzeAll.
type AllConfig struct {
	Verbose bool
	Tree    bool
	// Env sends a process whose environment can't be read to the errors
	// instead of the results, for --env.
	Env bool
	// Logins is whether the results name the SSH login each process comes
	// from.
	Logins bool
	// Only, when set, limits the run to these PIDs: what the name, PID, port
	// and file filters found.
	Only map[int]bool
	// Rank orders the processes of Only, the lowest first and by PID among
	// equals: those a name fits closest come first.
	Rank map[int]int
	// JobPorts are the target ports whose socket launchd (PID 1) holds for a
	// job: each is explained by its job, as witr --port explains it.
	JobPorts []int
	// Containers adds the processes running in these containers to Only.
	Containers []ContainerTarget
	Filter     snapshot.Filter
	// OnStart, when set, receives the snapshot's header (when and where it was
	// taken) once the processes are listed, before any result.
	OnStart func(model.Snapshot)
	// OnResult, when set, receives each matching result in that order as
	// soon as it is known, so output can stream.
	OnResult func(model.Result)
	// Discard leaves the results out of the snapshot, for a caller that has
	// all it needs from OnResult; a long run then holds none of them.
	Discard bool
}

// ContainerTarget is a container a target filter found: by name with
// --container, or as the container publishing a --port.
type ContainerTarget struct {
	Match  *model.ContainerMatch
	Target model.Target
}

// The live lookups AnalyzeAll makes, as variables so tests needn't read the
// system.
var (
	listAll            = procpkg.ListAll
	startedAt          = processStart
	ownPID             = os.Getpid
	analyze            = AnalyzePID
	containerProcesses = procpkg.ContainerProcesses
	gone               = procpkg.Gone
	elevated           = procpkg.Elevated
	sessionOf          = procpkg.SessionID
	prefetch           = func(pids []int, verbose bool) {
		procpkg.Prefetch(pids, verbose)
		source.PrefetchUnits(pids)
	}
	lookupUser = func(name string) error { _, err := sysbin.LookupUser(name); return err }
	// orphansKeepParentPID is whether an orphan keeps its exited parent's
	// PID, as on Windows. Elsewhere it is re-parented, so a listed
	// descendant of witr is always witr's own.
	orphansKeepParentPID = runtime.GOOS == "windows"
)

// AnalyzeAll explains every running process at one moment, except witr itself,
// what it started, and the kernel's own processes: the same analysis AnalyzePID gives one
// process, with lookups shared across the run. Processes that exit before
// their turn are left out; ones that can't be read are listed in Errors.
// targeted are the processes the target filters (Only, Containers) found that
// were still there, before the other filters; without target filters it is
// every process.
func AnalyzeAll(cfg AllConfig) (snap model.Snapshot, targeted map[int]bool, err error) {
	end := batch.Begin()
	defer end()

	list, err := listAll()
	if err != nil {
		return model.Snapshot{}, nil, fmt.Errorf("can't list processes: %w", err)
	}
	snap = model.Snapshot{CapturedAt: time.Now(), BootedAt: procpkg.BootTime()}
	snap.Hostname, _ = os.Hostname()

	parents := map[int]int{}
	for _, p := range list {
		parents[p.PID] = p.PPID
	}
	// witr and what it started (its console host on Windows) exist only
	// because of this run.
	ours := ownProcesses(list, parents)
	var pids []int
	for _, p := range list {
		if !ours[p.PID] {
			pids = append(pids, p.PID)
		}
	}
	allowed := cfg.Only
	inside := make([][]int, len(cfg.Containers)) // each container's processes
	if len(cfg.Containers) > 0 || len(cfg.JobPorts) > 0 {
		allowed = maps.Clone(cfg.Only)
		if allowed == nil {
			allowed = map[int]bool{}
		}
		for i, c := range cfg.Containers {
			in := containerProcesses(c.Match, pids)
			inside[i] = in
			if len(in) == 0 {
				snap.Errors = append(snap.Errors, hiddenContainer(c))
			}
			for _, pid := range in {
				allowed[pid] = true
			}
		}
	}
	// The targets each process is analysed for: itself, and for launchd the
	// ports it holds for jobs, alone when nothing else asked for launchd.
	targetsOf := func(pid int) []model.Target {
		self := model.Target{Type: model.TargetPID, Value: strconv.Itoa(pid)}
		if pid != 1 || len(cfg.JobPorts) == 0 {
			return []model.Target{self}
		}
		var out []model.Target
		if allowed[1] {
			out = append(out, self)
		}
		for _, port := range cfg.JobPorts {
			out = append(out, model.Target{Type: model.TargetPort, Value: strconv.Itoa(port)})
		}
		return out
	}

	snap.Total = len(pids)
	if cfg.OnStart != nil {
		cfg.OnStart(snap)
	}
	targeted = map[int]bool{}
	var todo []model.Process
	for _, p := range list {
		if ours[p.PID] {
			continue
		}
		if allowed != nil && !allowed[p.PID] && (p.PID != 1 || len(cfg.JobPorts) == 0) {
			continue
		}
		targeted[p.PID] = true
		if len(cfg.Filter.Parents) > 0 && !descends(parents, p.PID, cfg.Filter.Parents) {
			continue
		}
		todo = append(todo, p)
	}
	slices.SortStableFunc(todo, func(a, b model.Process) int { return cmp.Compare(cfg.Rank[a.PID], cfg.Rank[b.PID]) })
	todoPIDs := make([]int, len(todo))
	for i, p := range todo {
		todoPIDs[i] = p.PID
	}
	prefetch(todoPIDs, cfg.Verbose)
	if cfg.Logins {
		source.PrefetchLogins(withParents(list, parents, todoPIDs), startedAt)
	}

	unknownOwners := 0
	var owners []string // the users the analysed processes run as
	type entry struct {
		model.Process
		target model.Target
	}
	var entries []entry
	for _, p := range todo {
		for _, t := range targetsOf(p.PID) {
			entries = append(entries, entry{p, t})
		}
	}
	for _, p := range entries {
		if batch.Context().Err() != nil {
			break // nobody waits for the answer any more
		}
		res, err := analyze(AnalyzeConfig{
			PID:     p.PID,
			Verbose: cfg.Verbose,
			Tree:    cfg.Tree,
			Target:  p.target,

			SkipLogin: true,
		})
		if err != nil {
			if gone(p.PID) {
				delete(targeted, p.PID)
				continue
			}
			snap.Errors = append(snap.Errors, model.SnapshotError{PID: p.PID, Command: p.Command, Error: err.Error()})
			continue
		}
		if len(cfg.Filter.Users) > 0 && (res.Process.User == "" || res.Process.User == snapshot.UnknownUser) {
			unknownOwners++
		}
		owners = append(owners, res.Process.User)
		if !cfg.Filter.Match(res) {
			continue
		}
		if cfg.Env && (res.Process.EnvUnreadable || res.Process.EnvHidden != "") {
			if gone(p.PID) {
				delete(targeted, p.PID)
				continue
			}
			reason := "insufficient permissions"
			if !res.Process.EnvUnreadable {
				reason = res.Process.EnvHidden
			}
			snap.Errors = append(snap.Errors, model.SnapshotError{
				PID:     p.PID,
				Command: res.Process.Command,
				Error:   "can't read its environment (" + reason + ")",
			})
			continue
		}
		if cfg.Logins {
			res.Login = source.Login(res.Ancestry, source.LoginLogFast)
		}
		if !cfg.Discard {
			snap.Results = append(snap.Results, res)
		}
		if cfg.OnResult != nil {
			cfg.OnResult(res)
		}
	}
	for i, c := range cfg.Containers {
		if len(inside[i]) > 0 && !AnyOf(inside[i], targeted) {
			snap.Errors = append(snap.Errors, model.SnapshotError{Target: &c.Target, Error: Ended(len(inside[i]))})
		}
	}
	snap.Notes = append(snap.Notes, unmatchableNotes(cfg.Filter, list, owners)...)
	if err := socketsUnread(0); err != nil {
		snap.Notes = append(snap.Notes, fmt.Sprintf("the processes' sockets couldn't all be read (%v), so --listening may miss some", err))
	}
	if unknownOwners > 0 {
		snap.Notes = append(snap.Notes, unknownOwnersNote(unknownOwners))
	}
	return snap, targeted, nil
}

// AnyOf reports whether one of pids is among those AnalyzeAll targeted.
func AnyOf(pids []int, targeted map[int]bool) bool {
	return slices.ContainsFunc(pids, func(pid int) bool { return targeted[pid] })
}

// Ended says that the n processes a target filter found ended before they could
// be read.
func Ended(n int) string {
	if n == 1 {
		return "the process that matched has ended since"
	}
	return fmt.Sprintf("the %d processes that matched have ended since", n)
}

// unmatchableNotes names the filter values that can match nothing, which
// would otherwise leave only "0 of N match": a --user that no process runs
// as and that names no user on this system (a typo, say), and a --parent
// that isn't running. A uid is taken as given. The process list carries no
// owners on most systems, so the analysed processes' owners count too: the
// lookup doesn't know every account a process runs as (Windows' Font Driver
// Host\UMFD-0, NT SERVICE\TrustedInstaller), and only its answer that no
// account has the name counts. When the system's name services couldn't be
// asked (a NIS or LDAP server that doesn't answer), the note says that
// instead: the user's processes then show by uid, which the name can't match.
func unmatchableNotes(f snapshot.Filter, list []model.Process, owners []string) []string {
	var notes []string
	for _, u := range f.Users {
		if _, err := strconv.ParseInt(u, 10, 64); err == nil {
			continue
		}
		runsAs := func(owner string) bool { return snapshot.UserIs(u, owner) }
		if slices.ContainsFunc(list, func(p model.Process) bool { return runsAs(p.User) }) || slices.ContainsFunc(owners, runsAs) {
			continue
		}
		var unasked *sysbin.NameServicesError
		switch err := lookupUser(u); {
		case noSuchUser(err):
			note := fmt.Sprintf("--user %q: no such user on this system", u)
			if meant := hint.Value(u, slices.Concat(owners, usersOf(list)), target.Misspelt); meant != "" {
				note += fmt.Sprintf("; did you mean %q?", meant)
			}
			notes = append(notes, note)
		case errors.As(err, &unasked):
			notes = append(notes, fmt.Sprintf("--user %q: can't ask the system's name services (%v), so processes shown by its uid don't match", u, unasked.Err))
		}
	}
	for _, pid := range f.Parents {
		if gone(pid) {
			notes = append(notes, fmt.Sprintf("--parent %d: no such process is running", pid))
		}
	}
	return notes
}

func usersOf(list []model.Process) []string {
	users := make([]string, len(list))
	for i, p := range list {
		users[i] = p.User
	}
	return users
}

// noSuchUser reports whether a user lookup failed because no account has the
// name. Other failures say nothing about the user: Windows can't look up some
// accounts processes run as at all (Window Manager\DWM-1: "The RPC server is
// unavailable"). Windows answers a name no account has with
// ERROR_NONE_MAPPED rather than user.UnknownUserError.
func noSuchUser(err error) bool {
	var unknown user.UnknownUserError
	return errors.As(err, &unknown) || runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1332))
}

// unknownOwnersNote says that --user can't match n processes. Running witr
// with full access is suggested only when it doesn't have it already: then
// nothing would read them.
func unknownOwnersNote(n int) string {
	note := fmt.Sprintf("the owners of %d processes couldn't be read, so --user can't match them", n)
	include := " to include them"
	if n == 1 {
		note = "the owner of 1 process couldn't be read, so --user can't match it"
		include = " to include it"
	}
	if !elevated() {
		note += "; " + elevateHint() + include
	}
	return note
}

// elevateHint says how to run witr with full access on this OS.
func elevateHint() string {
	if runtime.GOOS == "windows" {
		return "run witr as administrator"
	}
	return "run witr with sudo"
}

// hostOS is the system witr runs on, which says why a container's processes
// can't be listed. A variable for tests.
var hostOS = runtime.GOOS

// hiddenContainer is the error for a container whose processes this host
// can't see, such as one in Docker Desktop's VM. It points to the main
// command, which shows such a container from what its runtime reports. On
// macOS and Windows, which tie no process to a container, it says why.
func hiddenContainer(c ContainerTarget) model.SnapshotError {
	name := c.Match.Name
	if name == "" {
		name = model.ShortContainerID(c.Match.ID)
	}
	byPort := c.Target.Type == model.TargetPort
	var why string
	switch hostOS {
	case "darwin":
		why = "runs in a virtual machine, as containers do on macOS"
		if !byPort {
			why += ", so its processes aren't visible from here"
		}
	case "windows":
		why = "has no process witr can tie to it on Windows (Linux containers run in a virtual machine there)"
	}
	if byPort {
		which := "whose processes aren't visible from here"
		if why != "" {
			which = "which " + why
		}
		return model.SnapshotError{
			Target: &model.Target{Type: model.TargetPort, Value: c.Target.Value},
			Error: fmt.Sprintf("port %s is published by container %s, %s; witr --port %s shows the container",
				c.Target.Value, name, which, c.Target.Value),
		}
	}
	if why == "" {
		why = "has no process visible from here"
	}
	return model.SnapshotError{
		Target: &model.Target{Type: model.TargetContainer, Value: name},
		Error:  fmt.Sprintf("container %s %s; witr --container %s shows the container", name, why, name),
	}
}

// ownProcesses finds witr and what it started, by the listed parent PIDs.
// Elsewhere that's all it takes. Windows doesn't re-parent an orphan, so a process keeps its exited parent's
// PID, which witr or a process witr started may now reuse (explorer.exe names
// userinit.exe's, csrss.exe and wininit.exe an smss.exe instance's), and it
// and everything under it must stay in the run. So a process is witr's only
// when it and each process between it and witr started no earlier than witr.
// A start time that can't be read counts only for a process that has exited:
// witr can read what it started, but not a protected process without
// elevation.
func ownProcesses(list []model.Process, parents map[int]int) map[int]bool {
	self := ownPID()
	var selfStart time.Time
	ours := map[int]bool{self: true}
	var mine func(pid int) bool
	mine = func(pid int) bool {
		if v, ok := ours[pid]; ok {
			return v
		}
		ours[pid] = false // until known, so a loop of parent PIDs ends
		if ppid, ok := parents[pid]; !ok || ppid <= 0 || !mine(ppid) {
			return false
		}
		if !orphansKeepParentPID {
			ours[pid] = true
			return true
		}
		if selfStart.IsZero() {
			selfStart = startedAt(self)
		}
		started := startedAt(pid)
		ours[pid] = selfStart.IsZero() || !started.Before(selfStart) || started.IsZero() && gone(pid)
		return ours[pid]
	}
	for _, p := range list {
		mine(p.PID)
	}
	return ours
}

// processStart reads when pid started; zero when it can't be read.
func processStart(pid int) time.Time {
	p, err := procpkg.ReadProcess(pid)
	if err != nil {
		return time.Time{}
	}
	return p.StartedAt
}

// descends reports whether going up from pid, through the listed parents and
// through the leaders of the sessions the processes are in, which
// ResolveAncestry follows where a parent has exited, arrives at one of
// parents. The listing's parent PIDs aren't checked against reuse, so this
// only narrows the run; Filter.Match decides on the checked ancestry.
func descends(parents map[int]int, pid int, of []int) bool {
	seen := map[int]bool{}
	for next := []int{pid}; len(next) > 0; next = next[1:] {
		p := next[0]
		ppid, listed := parents[p]
		if seen[p] || !listed {
			continue
		}
		seen[p] = true
		for _, up := range []int{ppid, sessionOf(p)} {
			if up <= 0 || up == p {
				continue
			}
			if slices.Contains(of, up) {
				return true
			}
			next = append(next, up)
		}
	}
	return false
}

// withParents are the processes of list that pids are or come from.
func withParents(list []model.Process, parents map[int]int, pids []int) []model.Process {
	above := map[int]bool{}
	for _, pid := range pids {
		for !above[pid] && pid != 0 {
			above[pid] = true
			pid = parents[pid]
		}
	}
	return slices.DeleteFunc(slices.Clone(list), func(p model.Process) bool { return !above[p.PID] })
}
