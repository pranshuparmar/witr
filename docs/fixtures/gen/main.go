//go:build fixtures

// Command gen renders golden fixtures for the playground with witr's own
// code. The browser engine (docs/js/engine.js) must reproduce them byte for
// byte; scripts/check-fixtures.mjs replays each through the playground's
// shell and compares the output and the exit code.
//
// Run from the repo root:
//
//	go run -tags fixtures ./docs/fixtures/gen
//
// It reads both worlds (docs/worlds/*.json) and answers witr's lookups from
// them the way the Linux lookups would on such a machine: the process table,
// sockets, locks, files and containers, and the analysis of one process
// (pipeline.AnalyzePID). What witr makes of a lookup, and every byte it
// prints, comes from witr itself: internal/output renders each result,
// internal/source explains socket states and container warnings, and help
// texts and usage errors come from running witr (internal/app). Routing a
// target to a view mirrors app.processTarget for one target; `witr all`
// mirrors resolveAllTargets and pipeline.AnalyzeAll. _meta.json pins the
// clock so the check is deterministic.
//
// Not covered here: several targets in one command, and the text of a
// failed lookup, whose next step (app.withHint) only witr's own run prints;
// the usage cases run witr for lookups that fail the same way everywhere.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/pranshuparmar/witr/internal/app"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/snapshot"
	witrsource "github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/internal/tui"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

// ---- world schema -----------------------------------------------------------

type socket struct {
	Address, Protocol, State string
	Port                     int
	RemoteAddress            string
	RemotePort               int
	OwnNetwork               bool // in a network of the process's own, such as a container's
}
type source struct {
	Type, Name, Description, UnitFile, Logs string
	Details                                 map[string]string
}
type proc struct {
	PID, PPID                      int
	ParentExited                   bool
	Command, Cmdline, User         string
	LoginUser                      string // the user whose login it comes from
	Exe                            string // the program, where the prompt user can read it
	ExeDeleted                     bool   // replaced or removed since the process started
	Container, ContainerID         string
	StartedAgo                     int64
	WorkingDir, GitRepo, GitBranch string
	GitCommit                      string
	Forked, Health                 string
	Service                        string
	CPUPercent                     float64
	Capabilities                   []string
	Sockets                        []socket
	Env                            []string
	LockedFiles                    []string
	LockNote                       string
	ThreadCount, FDCount, FDLimit  int
	FDLimitUnknown                 bool
	Memory                         *worldMemory
	IO                             *worldIO
	Source                         *source
	Warnings, Notes                []string
	Clues                          []model.Clue
	Login                          *model.SSHLogin
}

// worldMemory and worldIO are a process's numbers; those a world leaves out,
// nil here, are ones witr couldn't read.
type worldMemory struct {
	VMS, RSS, Dirty    uint64
	Shared, Text, Data *uint64
}
type worldIO struct {
	ReadBytes, WriteBytes uint64
	ReadOps, WriteOps     *uint64
}

type world struct {
	Hostname      string              `json:"hostname"`
	PromptUser    string              `json:"promptUser"`
	ShellPid      int                 `json:"shellPid"`
	UIDs          map[string]uint32   `json:"uids"`
	MemTotalBytes uint64              `json:"memTotalBytes"`
	Processes     []proc              `json:"processes"`
	Containers    []container         `json:"containers"`
	Locks         []lock              `json:"locks"`
	OpenFiles     []lock              `json:"openFiles"`
	Endings       []worldEnding       `json:"endings"`
	FS            map[string][]string `json:"fs"`
	Files         map[string]string   `json:"files"`
}
type container struct {
	Runtime, ID, Name, Image, Command, State, Status, Health string
	Networks, Mounts, Ports                                  string
	ComposeProject, ComposeService                           string
	ComposeConfigFile, ComposeWorkingDir                     string
	CreatedAgo, StartedAgo                                   int64
	RestartCount                                             int
	RestartPolicy                                            string
	LogDriver                                                string
	PID                                                      int // main process, when visible
}
type lock struct {
	PID  int
	Path string
}

// worldEnding is what the machine has on record of something that isn't
// running, with its times in seconds before the pinned clock.
type worldEnding struct {
	model.Ending
	StartedAgo, EndedAgo *float64
	Container            *struct { // for a container, what lookups match
		Runtime, Status, Image         string
		ComposeProject, ComposeService string
		Ports                          []int
	}
}

// machine is a world as witr would find it, at the pinned time, for the
// playground's visitor (its promptUser, who isn't root), in their home.
type machine struct {
	w     world
	byPID map[int]proc
	now   time.Time
	cwd   string
	line  hint.Line // the command line being answered
}

func loadMachine(root, name string, now time.Time) *machine {
	m := &machine{byPID: map[int]proc{}, now: now}
	readJSON(filepath.Join(root, "docs/worlds", name+".json"), &m.w)
	for _, p := range m.w.Processes {
		m.byPID[p.PID] = p
	}
	m.cwd = "/home/" + m.w.PromptUser
	return m
}

// ---- lookups (internal/target and internal/proc, as on Linux) ---------------

// errNotFound is target.NotFound's kind of error: the lookup found nothing.
type errNotFound struct{ msg string }

func (e errNotFound) Error() string { return e.msg }

func notFound(format string, a ...any) error { return errNotFound{fmt.Sprintf(format, a...)} }

// resolve mirrors target.Resolve for a valid target.
func (m *machine) resolve(t model.Target, exact bool) ([]int, error) {
	val := strings.TrimSpace(t.Value)
	switch t.Type {
	case model.TargetPID:
		pid, _ := strconv.Atoi(val)
		return []int{pid}, nil
	case model.TargetPort:
		port, _ := strconv.Atoi(val)
		return m.resolvePort(port)
	case model.TargetFile:
		return m.resolveFile(t.Value)
	}
	return m.resolveName(val, exact)
}

// portHolders mirrors target.portHolders on Linux: every process with a
// listener on the port, else every one with any socket on it, by socket;
// PID 1 drops out when others hold it too.
func (m *machine) portHolders(port int) map[string][]int {
	// The sockets listening on the port, else every socket on it, each with
	// its holders (the world names a socket by its addresses and state).
	sockets := func(listenersOnly bool) map[string][]int {
		groups := map[string][]int{}
		for _, p := range m.w.Processes {
			for _, s := range p.Sockets {
				if s.OwnNetwork || s.Port != port || listenersOnly && !listening(s) {
					continue
				}
				key := fmt.Sprintf("%s|%s|%s|%s|%d", s.Protocol, s.Address, s.State, s.RemoteAddress, s.RemotePort)
				if !slices.Contains(groups[key], p.PID) {
					groups[key] = append(groups[key], p.PID)
				}
			}
		}
		return groups
	}
	groups := sockets(true)
	if len(groups) == 0 {
		groups = sockets(false)
	}
	byPID := map[int]proc{}
	for _, p := range m.w.Processes {
		byPID[p.PID] = p
	}
	// target.socketActivator and socketPassers: a manager that hands the
	// socket on drops out while another holder remains (dropPassers).
	passes := func(pid int) bool {
		p := byPID[pid]
		return p.Command == "systemd" || pid == 1 && p.Command == "init" || socketPasser(p.Cmdline)
	}
	for key, group := range groups {
		if slices.ContainsFunc(group, func(pid int) bool { return !passes(pid) }) {
			groups[key] = slices.DeleteFunc(group, passes)
		}
	}
	return groups
}

// resolvePort mirrors target.ResolvePort (socketOwners): of each socket's
// holders, the ones no other holder of it started.
func (m *machine) resolvePort(port int) ([]int, error) {
	groups := m.portHolders(port)
	if len(groups) == 0 {
		return nil, notFound("no process listening on port %d", port)
	}
	byPID := map[int]proc{}
	for _, p := range m.w.Processes {
		byPID[p.PID] = p
	}
	startedBy := func(pid int, group []int) bool {
		seen := map[int]bool{pid: true}
		for p := byPID[pid].PPID; p > 0 && !seen[p]; p = byPID[p].PPID {
			if slices.Contains(group, p) {
				return true
			}
			seen[p] = true
		}
		return false
	}
	set := map[int]bool{}
	for _, group := range groups {
		for _, pid := range group {
			if !startedBy(pid, group) {
				set[pid] = true
			}
		}
	}
	out := slices.Sorted(maps.Keys(set))
	return out, nil
}

// socketPasser mirrors target.socketPassers through commandProgram: the
// program a command line runs, or an interpreter's script or module.
func socketPasser(cmdline string) bool {
	words := strings.Fields(cmdline)
	if len(words) == 0 {
		return false
	}
	name := path.Base(words[0])
	interp := strings.ToLower(name)
	if strings.HasPrefix(interp, "python") || strings.HasPrefix(interp, "ruby") || strings.HasPrefix(interp, "perl") {
		switch script, module, ok := procpkg.ScriptArg(interp, words[1:]); {
		case ok && module:
			name = script[strings.LastIndex(script, ".")+1:]
		case ok:
			name = path.Base(script)
		}
	}
	switch name {
	case "inetd", "xinetd", "supervisord", "circusd", "einhorn":
		return true
	}
	return false
}

// listening mirrors model.Socket.Listening. The Windows-only rule for UDP
// sockets on dynamic ports is left out, as every playground machine is Linux.
func listening(s socket) bool {
	return s.State == "LISTEN" || (s.State == "OPEN" && s.RemotePort == 0)
}

// callerChain is target.callerChain for a witr run from the world's shell:
// the shell and the launchers above it are skipped, and the rest of its
// ancestry matches by name only.
func (m *machine) callerChain() (skip, nameOnly map[int]bool) {
	var chain []model.Process
	for pid, seen := m.w.ShellPid, map[int]bool{}; pid > 0 && !seen[pid]; {
		p, ok := m.byPID[pid]
		if !ok {
			break
		}
		seen[pid] = true
		chain = append([]model.Process{{PID: p.PID, Command: p.Command}}, chain...)
		pid = p.PPID
	}
	return target.SplitCallerChain(chain, -1)
}

// findName is target.FindName on this machine: its ranking, with the world's
// processes and systemd units.
func (m *machine) findName(name string) []target.Found {
	skip, nameOnly := m.callerChain()
	var candidates []target.Candidate
	for _, p := range m.w.Processes {
		candidates = append(candidates, target.Candidate{PID: p.PID, Names: []string{p.Command}, Cmdline: p.Cmdline})
	}
	return target.WithServices(name, target.FindIn(name, candidates, skip, nameOnly, m.unitMainPID), m.hintSystem().Services)
}

// unitMainPID is the main process of the systemd unit called name, or 0.
func (m *machine) unitMainPID(name string) int {
	if !strings.HasSuffix(name, ".service") {
		name += ".service"
	}
	for _, p := range m.w.Processes {
		if p.Source != nil && p.Source.Type == "systemd" && p.Source.Name == name {
			return p.PID
		}
	}
	return 0
}

// resolveName mirrors target.ResolveName on Linux: the processes a list of a
// name's matches has, the closest first, and with --exact (resolveExact) the
// whole name, a process's or else a running service's, or else a whole argument
// or any path segment of one.
func (m *machine) resolveName(name string, exact bool) ([]int, error) {
	var pids []int
	if !exact {
		for _, f := range target.Matching(m.findName(name)) {
			pids = append(pids, f.PID)
		}
	} else {
		lower := strings.ToLower(name)
		skip, nameOnly := m.callerChain()
		var byCmdline []int
		for _, p := range m.w.Processes {
			if lower == strconv.Itoa(p.PID) || skip[p.PID] {
				continue
			}
			comm := strings.ToLower(p.Command)
			if comm == lower || len(comm) > 15 && comm[:15] == lower {
				pids = append(pids, p.PID)
			} else if !nameOnly[p.PID] && exactToken(strings.ToLower(p.Cmdline), lower) {
				byCmdline = append(byCmdline, p.PID)
			}
		}
		if len(pids) == 0 {
			pids = target.CalledExactly(name, m.hintSystem().Services)
		}
		if len(pids) == 0 {
			pids = byCmdline
		}
		sort.Ints(pids)
	}
	if len(pids) == 0 {
		return nil, notFound("no running process or service named %q", name)
	}
	return pids, nil
}

// exactToken mirrors target.matchesExactToken, with Unix's split of a
// command line (strings.Fields).
func exactToken(cmdline, name string) bool {
	for _, part := range strings.Fields(cmdline) {
		if part == name {
			return true
		}
		for _, seg := range strings.Split(strings.ReplaceAll(part, "\\", "/"), "/") {
			if seg == name {
				return true
			}
		}
	}
	return false
}

// resolveFile mirrors target.ResolveFile on Linux: the path made absolute
// against the working directory, every process holding it (a lock, any open
// descriptor, as /proc/*/fd shows, or running it as its program), and why
// none does.
func (m *machine) resolveFile(p string) ([]int, error) {
	abs := p
	if !path.IsAbs(abs) {
		abs = path.Join(m.cwd, abs)
	}
	abs = path.Clean(abs)
	set := map[int]bool{}
	for _, l := range slices.Concat(m.w.Locks, m.w.OpenFiles) {
		if l.Path == abs {
			set[l.PID] = true
		}
	}
	for _, pr := range m.w.Processes {
		if pr.Exe == abs && !pr.ExeDeleted {
			set[pr.PID] = true // it runs the file
		}
		for _, lf := range pr.LockedFiles {
			if strings.TrimSpace(strings.Split(lf, "(")[0]) == abs {
				set[pr.PID] = true
			}
		}
	}
	if len(set) == 0 {
		if !m.fileExists(abs) {
			return nil, notFound("file %s does not exist", abs)
		}
		return nil, notFound("no process found holding file: %s", abs)
	}
	var out []int
	for pid := range set {
		out = append(out, pid)
	}
	sort.Ints(out)
	return out, nil
}

// fileExists says whether the world has abs: a file, a directory, or an
// entry of its parent's listing.
func (m *machine) fileExists(abs string) bool {
	if _, ok := m.w.Files[abs]; ok {
		return true
	}
	if _, ok := m.w.FS[abs]; ok {
		return true
	}
	if _, ok := m.w.FS[abs+"/"]; ok {
		return true
	}
	dir, base := path.Split(abs)
	for _, d := range []string{dir, strings.TrimSuffix(dir, "/")} {
		for _, e := range m.w.FS[d] {
			if strings.TrimSuffix(e, "/") == base {
				return true
			}
		}
	}
	return false
}

// resolveContainer mirrors proc.ResolveContainer: the containers matchContainer
// finds, or the one that query is the whole name of. When that one isn't
// running, none is.
func (m *machine) resolveContainer(query string, exact bool) []*model.ContainerMatch {
	q := strings.ToLower(query)
	var out, named []*model.ContainerMatch
	for _, c := range m.w.Containers {
		if matchContainer(c, q, exact) {
			out = append(out, m.toMatch(c))
			if strings.EqualFold(c.Name, q) {
				named = out[len(out)-1:]
			}
		}
	}
	if named != nil {
		return named
	}
	if slices.ContainsFunc(m.w.Endings, func(e worldEnding) bool { return e.Container != nil && strings.EqualFold(e.Name, q) }) {
		return nil
	}
	return out
}

// matchContainer mirrors proc.matchContainer: an ID prefix of 4 or more hex
// digits (with --exact the whole ID, or its short 12), or the name, image,
// command, Compose project or service, whole with --exact.
func matchContainer(c container, q string, exact bool) bool {
	id := strings.ToLower(c.ID)
	if len(q) >= 4 && strings.Trim(q, "0123456789abcdef") == "" {
		if exact && (id == q || (len(id) > 12 && id[:12] == q)) {
			return true
		}
		if !exact && strings.HasPrefix(id, q) {
			return true
		}
	}
	for _, f := range []string{c.Name, c.Image, c.Command, c.ComposeProject, c.ComposeService} {
		f = strings.ToLower(f)
		if f != "" && (exact && f == q || !exact && strings.Contains(f, q)) {
			return true
		}
	}
	return false
}

// containerByPort mirrors containerByPort: the container that publishes a
// port no visible process holds.
func (m *machine) containerByPort(port int) *model.ContainerMatch {
	re := regexp.MustCompile(`:(\d+)->`)
	for _, c := range m.w.Containers {
		for _, sub := range re.FindAllStringSubmatch(c.Ports, -1) {
			if sub[1] == strconv.Itoa(port) {
				return m.toMatch(c)
			}
		}
	}
	return nil
}

// containerMainPID is the container's main process when it is visible here.
func (m *machine) containerMainPID(match *model.ContainerMatch) int {
	for _, c := range m.w.Containers {
		if c.ID == match.ID {
			if _, ok := m.byPID[c.PID]; ok {
				return c.PID
			}
		}
	}
	return 0
}

// socketState mirrors proc.GetSocketStateForPort: the state
// proc.PickSocketState reports of the port's TCP sockets, explained.
func (m *machine) socketState(port int) *model.SocketInfo {
	var states []model.SocketInfo
	for _, p := range m.w.Processes {
		for _, s := range p.Sockets {
			if s.OwnNetwork || s.Port != port || !strings.HasPrefix(strings.ToUpper(s.Protocol), "TCP") {
				continue
			}
			remote := s.RemoteAddress
			if remote == "" {
				remote = "0.0.0.0"
				if strings.Contains(s.Address, ":") {
					remote = "::"
				}
			}
			states = append(states, model.SocketInfo{Port: port, State: s.State, LocalAddr: s.Address, RemoteAddr: remote})
		}
	}
	if len(states) == 0 {
		return nil
	}
	info := procpkg.PickSocketState(states)
	procpkg.ExplainSocketState(info)
	return info
}

func (m *machine) toMatch(c container) *model.ContainerMatch {
	cm := &model.ContainerMatch{
		Runtime: c.Runtime, ID: c.ID, Name: c.Name, Image: c.Image, Command: c.Command,
		State: c.State, Status: c.Status, Health: c.Health,
		Networks: c.Networks, Mounts: c.Mounts, Ports: c.Ports,
		ComposeProject: c.ComposeProject, ComposeService: c.ComposeService,
		ComposeConfigFile: c.ComposeConfigFile, ComposeWorkingDir: c.ComposeWorkingDir,
		RestartCount: c.RestartCount, RestartPolicy: c.RestartPolicy, LogDriver: c.LogDriver,
	}
	if c.StartedAgo != 0 {
		cm.StartedAt = m.now.Add(-time.Duration(c.StartedAgo) * time.Second)
	}
	if c.CreatedAgo != 0 {
		cm.CreatedAt = m.now.Add(-time.Duration(c.CreatedAgo) * time.Second)
	}
	return cm
}

// readProcess is what proc.ReadProcess reads of p on Linux, for a user who
// isn't root: only their own processes' environments can be read.
func (m *machine) readProcess(p proc) model.Process {
	mp := model.Process{
		PID: p.PID, PPID: p.PPID, ParentExited: p.ParentExited, Command: p.Command, Cmdline: p.Cmdline, Exe: p.Exe, ExeDeleted: p.ExeDeleted,
		Container: p.Container, ContainerID: p.ContainerID, Service: p.Service,
		User: p.User, LoginUser: p.LoginUser, WorkingDir: p.WorkingDir, GitRepo: p.GitRepo, GitBranch: p.GitBranch, GitCommit: p.GitCommit,
		Forked: p.Forked, Health: p.Health, CPUPercent: p.CPUPercent, Capabilities: p.Capabilities,
		Env: p.Env, EnvUnreadable: p.User != m.w.PromptUser,
	}
	// Healthy unless something is wrong; forked unless its parent is PID 1,
	// as Linux reads it, where the world doesn't say.
	if mp.Health == "" {
		mp.Health = "healthy"
	}
	if mp.Forked == "" {
		mp.Forked = "not-forked"
		if p.PPID != 1 && p.Command != "systemd" {
			mp.Forked = "forked"
		}
	}
	if p.Memory != nil {
		mp.MemoryRSS = p.Memory.RSS
		if m.w.MemTotalBytes > 0 {
			mp.MemoryPercent = float64(p.Memory.RSS) / float64(m.w.MemTotalBytes) * 100
		}
	}
	if p.StartedAgo != 0 {
		mp.StartedAt = m.now.Add(-time.Duration(p.StartedAgo) * time.Second)
	}
	for _, s := range p.Sockets {
		mp.Sockets = append(mp.Sockets, model.Socket{Address: s.Address, Port: s.Port, Protocol: s.Protocol, State: s.State, RemoteAddress: s.RemoteAddress, RemotePort: s.RemotePort, OwnNetwork: s.OwnNetwork})
	}
	return mp
}

// chain is what started pid, from the top down to itself.
func (m *machine) chain(pid int) []model.Process {
	var chain []model.Process
	seen := map[int]bool{}
	cur := m.byPID[pid]
	for {
		chain = append(chain, m.readProcess(cur))
		seen[cur.PID] = true
		parent, ok := m.byPID[cur.PPID]
		if !ok || cur.PPID == 0 || seen[parent.PID] {
			break
		}
		cur = parent
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

// analyze mirrors pipeline.AnalyzePID on Linux.
func (m *machine) analyze(pid int, verbose, tree bool, t model.Target, cont *model.ContainerMatch) model.Result {
	target := m.byPID[pid]
	chain := m.chain(pid)
	src := m.resolveSource(target)
	proc := chain[len(chain)-1]

	var match *model.ContainerMatch
	if proc.ContainerID != "" {
		for _, c := range m.w.Containers {
			if c.ID == proc.ContainerID {
				match = m.toMatch(c)
			}
		}
		if match == nil {
			match = cont
		}
	}

	// Children are read for --verbose and --tree only.
	var kids []model.Process
	var kidPIDs []int
	if verbose || tree {
		for _, p := range m.w.Processes {
			if p.PPID == pid && p.PID != pid {
				// witr lists the children without reading each of them.
				kids = append(kids, model.Process{PID: p.PID, PPID: p.PPID, Command: p.Command})
			}
		}
		sort.Slice(kids, func(i, j int) bool { return kids[i].PID < kids[j].PID })
		for _, k := range kids {
			kidPIDs = append(kidPIDs, k.PID)
		}
	}

	var resCtx *model.ResourceContext
	var fileCtx *model.FileContext
	if verbose {
		if target.Memory != nil {
			mem := target.Memory
			proc.Memory = &model.MemoryInfo{VMS: mem.VMS, RSS: mem.RSS, Shared: mem.Shared, Text: mem.Text, Data: mem.Data, Dirty: mem.Dirty,
				VMSMB: float64(mem.VMS) / (1024 * 1024), RSSMB: float64(mem.RSS) / (1024 * 1024)}
		}
		if target.IO != nil {
			proc.IO = &model.IOStats{ReadBytes: target.IO.ReadBytes, WriteBytes: target.IO.WriteBytes, ReadOps: target.IO.ReadOps, WriteOps: target.IO.WriteOps}
		}
		proc.FDCount, proc.FDLimit, proc.FDLimitUnknown = target.FDCount, uint64(target.FDLimit), target.FDLimitUnknown
		proc.Children = kidPIDs
		proc.ThreadCount = target.ThreadCount
		chain[len(chain)-1] = proc
		// On Linux the resource context is always there: the CPU averaged
		// over the process's life.
		resCtx = &model.ResourceContext{CPUUsage: target.CPUPercent, EnergyImpact: energyImpact(target.CPUPercent)}
		if len(target.LockedFiles) > 0 || target.LockNote != "" {
			fileCtx = &model.FileContext{LockedFiles: target.LockedFiles, LockNote: target.LockNote}
		}
	}

	if src.Type == model.SourceContainer {
		src.Logs = ""
		if match != nil {
			src.Logs = match.LogsCommand()
		}
	}
	restart := 0
	switch {
	case src.Type == model.SourceSystemd:
		if v, ok := src.Details["NRestarts"]; ok {
			restart, _ = strconv.Atoi(v)
		}
	case src.Type == model.SourceContainer && match != nil:
		restart = match.RestartCount
	}
	return model.Result{
		Target:          t,
		ResolvedTarget:  proc.Command,
		Process:         proc,
		RestartCount:    restart,
		Ancestry:        chain,
		Children:        kids,
		Source:          src,
		Warnings:        target.Warnings,
		Notes:           target.Notes,
		Clues:           target.Clues,
		Login:           m.login(pid),
		Container:       match,
		ResourceContext: resCtx,
		FileContext:     fileCtx,
	}
}

// login is the SSH login pid comes from: that of what sshd started.
func (m *machine) login(pid int) *model.SSHLogin {
	for p, ok := m.byPID[pid]; ok; p, ok = m.byPID[p.PPID] {
		if p.Login != nil {
			l := *p.Login
			l.ConnectedAt = m.readProcess(m.byPID[l.PID]).StartedAt
			return &l
		}
	}
	return nil
}

// wrongWarnings lists the processes whose warnings, notes, clues or login in the
// world aren't the ones witr gives such a process, and those credited to a shell
// that an SSH session runs, which witr credits to the session (source.detect).
func (m *machine) wrongWarnings() []string {
	var wrong []string
	for _, p := range m.w.Processes {
		res := m.analyze(p.PID, false, false, model.Target{}, nil)
		last := &res.Ancestry[len(res.Ancestry)-1]
		if c := res.Container; c != nil && c.Health == "" && (c.Runtime == "docker" || c.Runtime == "podman") {
			last.ContainerHealthcheck = "absent"
		}
		for _, c := range []struct {
			what      string
			has, want []string
		}{
			{"warnings", p.Warnings, witrsource.Warnings(res.Ancestry, res.RestartCount, res.Source.Type)},
			{"notes", p.Notes, witrsource.Notes(res.Ancestry, res.Source.Type)},
		} {
			if !slices.Equal(c.has, c.want) {
				js, _ := json.Marshal(c.want)
				wrong = append(wrong, fmt.Sprintf("%s %d %s: %s %s", m.w.Hostname, p.PID, p.Command, c.what, js))
			}
		}
		if want := witrsource.Clues(res.Ancestry, res.Source); !slices.Equal(p.Clues, want) {
			js, _ := json.Marshal(want)
			wrong = append(wrong, fmt.Sprintf("%s %d %s: clues %s", m.w.Hostname, p.PID, p.Command, js))
		}
		// witr looks at the file an sshd runs, which these don't have. The
		// evidence is about the connections of the machine this runs on.
		chain := slices.Clone(res.Ancestry)
		for i := range chain {
			chain[i].Exe, _ = os.Executable()
		}
		login := witrsource.Login(chain, false)
		if login != nil && res.Login != nil {
			login.Evidence = res.Login.Evidence
		}
		if (login == nil) != (res.Login == nil) || login != nil && *login != *res.Login {
			js, _ := json.Marshal(login)
			wrong = append(wrong, fmt.Sprintf("%s %d %s: login %s", m.w.Hostname, p.PID, p.Command, js))
		}
		inSSH := slices.ContainsFunc(res.Ancestry, func(a model.Process) bool { return a.Command == "sshd" }) && last.Command != "sshd"
		if inSSH && res.Source.Type == model.SourceShell {
			wrong = append(wrong, fmt.Sprintf("%s %d %s: source %s, in an SSH session", m.w.Hostname, p.PID, p.Command, res.Source.Name))
		}
	}
	return wrong
}

// energyImpact mirrors proc.energyImpactLabel on Linux.
func energyImpact(cpu float64) string {
	switch {
	case cpu > 50:
		return "Very High"
	case cpu > 25:
		return "High"
	case cpu > 10:
		return "Medium"
	case cpu > 2:
		return "Low"
	case cpu > 0:
		return "Very Low"
	}
	return ""
}

// resolveSource is the process's source, or its nearest ancestor's.
func (m *machine) resolveSource(target proc) model.Source {
	p := target
	for {
		if p.Source != nil {
			s := p.Source
			src := model.Source{Type: model.SourceType(s.Type), Name: s.Name, Description: s.Description, UnitFile: s.UnitFile, Logs: s.Logs, Details: s.Details}
			if src.Type == model.SourceShell {
				src.Label = witrsource.ShellLabel(s.Name)
			}
			return src
		}
		parent, ok := m.byPID[p.PPID]
		if !ok || p.PPID == 0 {
			break
		}
		p = parent
	}
	return model.Source{Type: model.SourceUnknown}
}

// ---- routing (app.processTarget, for one target) ---------------------------

type flags struct {
	json, short, tree, warn, verbose, env, exact bool
}

func parseModes(modes []string) flags {
	var f flags
	for _, m := range modes {
		switch m {
		case "--json":
			f.json = true
		case "--short":
			f.short = true
		case "--tree":
			f.tree = true
		case "--warnings":
			f.warn = true
		case "--verbose":
			f.verbose = true
		case "--env":
			f.env = true
		case "--exact":
			f.exact = true
		default:
			panic("unknown mode " + m)
		}
	}
	return f
}

// errTextFailure marks a failed lookup in a text case: its next step is
// app.withHint's, which only witr's own run prints (see usageCases).
var errTextFailure = errors.New("a text case can't fail")

// route explains t as `witr <t> <modes>` does: what it prints and its exit
// code.
func (m *machine) route(t model.Target, f flags, color bool) (string, int, error) {
	var b bytes.Buffer
	fail := func(msg string, code int) (string, int, error) {
		if !f.json {
			return "", 0, fmt.Errorf("%w: %s", errTextFailure, msg)
		}
		return jsonEntry(t, msg, nil, model.Result{}, hint.Failed(m.line, t, m.hintSystem())), code, nil
	}
	if t.Type == model.TargetContainer {
		matches := m.resolveContainer(t.Value, f.exact)
		switch {
		case len(matches) == 0:
			return m.notFound(t, m.noContainer(t.Value, f.exact), f, color)
		case len(matches) > 1:
			if !f.json {
				return fail("ambiguous", app.ExitInvalidInput)
			}
			return jsonEntry(t, fmt.Sprintf("multiple containers matched (%d results)", len(matches)), matches, model.Result{}, nil), app.ExitInvalidInput, nil
		}
		return m.explainContainer(t, "container "+matches[0].Name, matches[0], f, color)
	}

	if t.Type == model.TargetName && !f.exact {
		return m.routeName(t, f, color)
	}

	pids, err := m.resolve(t, f.exact)
	if err != nil {
		if t.Type == model.TargetPort {
			port, _ := strconv.Atoi(strings.TrimSpace(t.Value))
			if c := m.containerByPort(port); c != nil {
				return m.explainContainer(t, "port "+t.Value, c, f, color)
			}
		}
		return m.notFound(t, err.Error(), f, color)
	}
	pid := pids[0]
	var how model.Result
	if t.Type == model.TargetName {
		how.NotRunning = m.failed(t, f, m.exactFit(strings.TrimSpace(t.Value)))
	}
	if len(pids) > 1 || t.Type == model.TargetName && m.byPID[pid].Command == "conmon" {
		groups := m.group(t, pids)
		if len(groups) > 1 {
			return m.choices(t, groups, how, f, color), app.ExitInvalidInput, nil
		}
		how.AlsoMatched = m.under(groups[0])
		pid = groups[0].Process.PID
	}
	if _, ok := m.byPID[pid]; !ok {
		return m.notFound(t, fmt.Sprintf("process %d does not exist", pid), f, color)
	}
	if f.env {
		return m.renderEnv(t, pid, how, f, color)
	}
	res := m.analyze(pid, f.verbose, f.tree, t, nil)
	setMatched(&res, how)
	m.addSocketInfo(&res, t)
	return renderResult(&b, res, f, color)
}

// routeName mirrors app.processName.
func (m *machine) routeName(t model.Target, f flags, color bool) (string, int, error) {
	name := strings.TrimSpace(t.Value)
	near := func(pid int, fit target.Fit) model.NearMatch {
		p := m.match(pid)
		return model.NearMatch{PID: pid, Command: p.Command, Cmdline: p.Cmdline, MatchedBy: fit.String()}
	}
	found := m.findName(name)
	answers := target.Answers(found)
	if len(answers) == 0 {
		msg := fmt.Sprintf("no running process or service named %q", name)
		var mentions []model.NearMatch
		for _, f := range target.Matching(found) {
			mentions = append(mentions, near(f.PID, f.Fit))
		}
		ended, _ := m.find(t, f.exact)
		if len(ended) > 0 && !f.env && !f.tree && !f.warn || f.json || len(mentions) == 0 {
			return m.notFound(t, msg, f, color, mentions...)
		}
		inName := target.Matching(found)[0].Fit.ByName()
		var list []output.Listed
		for _, p := range mentions {
			argument := ""
			if !inName {
				argument = target.MentionIn(name, p.Cmdline)
			}
			list = append(list, output.Mention(m.chain(p.PID), name, argument))
		}
		var b strings.Builder
		if hints := hint.Failed(m.line, t, m.hintSystem()); len(hints) > 0 {
			b.WriteString(output.DidYouMean(hints, "") + "\n\n")
		}
		output.PrintMentions(output.NewPrinter(&b), list, inName, f.env, every(t, f), color)
		return msg + "\n\n" + b.String(), app.ExitNotFound, nil
	}
	best, others := target.Closest(target.GroupFound(answers, name, m.processList(), func(pid int) string { return m.byPID[pid].Cmdline }))
	how := model.Result{MatchedBy: best[0].Fit.String(), NotRunning: m.failed(t, f, best[0].Fit)}
	for _, g := range others {
		how.NearMatches = append(how.NearMatches, near(g.Process.PID, g.Fit))
	}
	if len(best) > 1 {
		return m.choices(t, best, how, f, color), app.ExitInvalidInput, nil
	}
	pid := best[0].Process.PID
	how.AlsoMatched = m.under(best[0])
	if best[0].Fit == target.Argument {
		how.MatchedArgument = target.MatchedArgument(name, m.byPID[pid].Cmdline)
		if !f.env && !f.short && !f.tree && !f.warn {
			how.Suggestions = hint.NotAName(m.line, t, m.hintSystem())
		}
	}
	if f.env {
		return m.renderEnv(t, pid, how, f, color)
	}
	res := m.analyze(pid, f.verbose, f.tree, t, nil)
	setMatched(&res, how)
	return renderResult(new(bytes.Buffer), res, f, color)
}

// setMatched is app.setMatched.
func setMatched(res *model.Result, how model.Result) {
	res.AlsoMatched, res.NearMatches = how.AlsoMatched, how.NearMatches
	res.MatchedBy, res.MatchedArgument = how.MatchedBy, how.MatchedArgument
	res.NotRunning, res.Suggestions = how.NotRunning, how.Suggestions
}

// failed mirrors app.failedByName and ending.Failed: the services that go by t,
// a name, and failed: those called exactly that, or else, without --exact, those
// that have it as a word; and containers called that, when the name is only an
// argument of the process found, as fit says.
func (m *machine) failed(t model.Target, f flags, fit target.Fit) (out []model.Ending) {
	if f.env || f.short || f.tree || f.warn || hint.SaysType(m.line, t, m.hintSystem()) {
		return nil
	}
	name := strings.TrimSpace(t.Value)
	_, err := strconv.Atoi(name)
	var word []model.Ending
	for _, e := range m.endings() {
		names := []string{e.Name, strings.TrimSuffix(e.Name, ".service")}
		if c := e.Container; c != nil {
			names = append(names, c.ComposeService)
		}
		asked := e.Container != nil && fit == target.Argument && err != nil || e.Container == nil && e.Type != model.SourceUnknown
		switch {
		case !asked || !e.State.Bad():
		case slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, name) }):
			out = append(out, e.Ending)
		case e.Container == nil && !f.exact && err != nil && slices.ContainsFunc(names, func(n string) bool { return target.NameFit(n, name) == target.NameWord }):
			word = append(word, e.Ending)
		}
	}
	if len(out) == 0 {
		return word
	}
	return out
}

// exactFit is app.exactFit.
func (m *machine) exactFit(name string) target.Fit {
	sys := m.hintSystem()
	candidates, skip := sys.Processes()
	if _, ok := target.Called(name, candidates, skip, sys.Services, target.Way{Exact: true}); ok {
		return target.IsName
	}
	return target.Argument
}

// under are the matches that belong to g's process.
func (m *machine) under(g target.Match) []model.ProcessMatch {
	var out []model.ProcessMatch
	for _, p := range g.Under {
		match := m.match(p.PID)
		match.SharesSocket = g.SharesSocket
		out = append(out, match)
	}
	return out
}

// every is the command that explains every match of t (app.allHint, for the
// targets the cases have).
func every(t model.Target, f flags) string {
	s := "witr all " + strings.TrimSpace(t.Value)
	if f.exact {
		s += " --exact"
	}
	if f.env {
		s += " --env"
	}
	return s
}

// choices is the answer to an ambiguous target (app.reportChoices).
func (m *machine) choices(t model.Target, groups []target.Match, how model.Result, f flags, color bool) string {
	if !f.json {
		var list []output.Listed
		for _, g := range groups {
			list = append(list, output.Choice(m.chain(g.Process.PID), m.under(g)))
		}
		pick := "witr --pid <pid>"
		if f.env {
			pick += " --env"
		}
		var b strings.Builder
		output.PrintChoices(output.NewPrinter(&b), t.Value, list, how.NearMatches, how.NotRunning, pick, every(t, f), color)
		return b.String()
	}
	var matches []output.Candidate
	for _, g := range groups {
		matches = append(matches, output.Candidate{ProcessMatch: m.match(g.Process.PID)})
		for _, u := range m.under(g) {
			matches = append(matches, output.Candidate{ProcessMatch: u, Under: g.Process.PID})
		}
	}
	return jsonEntry(t, fmt.Sprintf("multiple processes matched (%d results)", len(matches)), matches, how, hint.Unclear(m.line, t, m.hintSystem()))
}

// group sorts a target's matches into programs, as target.Group does on a
// real machine.
func (m *machine) group(t model.Target, pids []int) []target.Match {
	list := m.processList()
	if t.Type == model.TargetPort {
		port, _ := strconv.Atoi(strings.TrimSpace(t.Value))
		return target.GroupOwners(pids, m.portHolders(port), list)
	}
	query := ""
	if t.Type == model.TargetName {
		query = strings.TrimSpace(t.Value)
	}
	return target.GroupMatches(pids, query, list, func(pid int) string { return m.byPID[pid].Cmdline })
}

func (m *machine) processList() []model.Process {
	list := make([]model.Process, 0, len(m.byPID))
	for _, p := range m.byPID {
		list = append(list, model.Process{PID: p.PID, PPID: p.PPID, Command: p.Command})
	}
	return list
}

func (m *machine) match(pid int) model.ProcessMatch {
	p := m.byPID[pid]
	return model.ProcessMatch{PID: pid, Command: p.Command, Cmdline: p.Cmdline}
}

// explainContainer mirrors app.explainContainer.
func (m *machine) explainContainer(t model.Target, label string, match *model.ContainerMatch, f flags, color bool) (string, int, error) {
	pid := m.containerMainPID(match)
	if f.env {
		if pid == 0 {
			if !f.json {
				return "", 0, errTextFailure
			}
			return jsonEntry(t, fmt.Sprintf("container %s has no process visible from here", match.Name), nil, model.Result{}, nil), app.ExitNotFound, nil
		}
		return m.renderEnv(t, pid, model.Result{}, f, color)
	}
	var b bytes.Buffer
	if pid == 0 {
		warnings, notes := witrsource.ContainerWarnings(match), witrsource.ContainerNotes(match)
		code := app.ExitOK
		if len(warnings) > 0 {
			code = app.ExitWarnings
		}
		switch {
		case f.json:
			js, err := output.ContainerFallbackToJSON(label, match, warnings, notes, "")
			if err != nil {
				panic(err)
			}
			return js + "\n", code, nil
		case f.warn:
			output.RenderContainerFallbackWarnings(&b, match, warnings, notes, color)
		case f.tree:
			output.RenderContainerFallbackTree(&b, match, color)
		case f.short:
			output.RenderContainerFallbackShort(&b, label, match, color)
		default:
			output.RenderContainerFallback(&b, label, match, warnings, notes, color, f.verbose)
		}
		return b.String(), code, nil
	}
	res := m.analyze(pid, f.verbose, f.tree, t, match)
	res.Process.Container = output.FormatContainerLine(match)
	res.Ancestry[len(res.Ancestry)-1].Container = res.Process.Container
	if res.Container == nil {
		res.Container = match
	}
	m.addSocketInfo(&res, t)
	return renderResult(&b, res, f, color)
}

// addSocketInfo mirrors app.addSocketInfo: a port's socket state, explained.
func (m *machine) addSocketInfo(res *model.Result, t model.Target) {
	if t.Type != model.TargetPort {
		return
	}
	port, _ := strconv.Atoi(strings.TrimSpace(t.Value))
	res.SocketInfo = m.socketState(port)
}

// renderEnv mirrors app.renderEnv.
func (m *machine) renderEnv(t model.Target, pid int, how model.Result, f flags, color bool) (string, int, error) {
	p := m.readProcess(m.byPID[pid])
	if p.EnvUnreadable {
		if !f.json {
			return "", 0, errTextFailure
		}
		return jsonEntry(t, fmt.Sprintf("can't read the environment of process %d (insufficient permissions)", pid), nil, model.Result{}, nil), app.ExitPermission, nil
	}
	res := model.Result{Target: t, Process: p, Ancestry: []model.Process{p}}
	setMatched(&res, how)
	if f.json {
		js, err := output.ToEnvJSON(res)
		if err != nil {
			panic(err)
		}
		return js + "\n", app.ExitOK, nil
	}
	var b bytes.Buffer
	output.RenderEnvOnly(&b, res, color)
	return b.String(), app.ExitOK, nil
}

// renderResult mirrors app.renderResult: --warnings over --tree over
// --short, and JSON's own modes the other way round.
func renderResult(b *bytes.Buffer, res model.Result, f flags, color bool) (string, int, error) {
	switch {
	case f.json:
		var js string
		var err error
		switch {
		case f.short:
			js, err = output.ToShortJSON(res)
		case f.tree:
			js, err = output.ToTreeJSON(res)
		case f.warn:
			js, err = output.ToWarningsJSON(res)
		default:
			js, err = output.ToJSON(res)
		}
		if err != nil {
			panic(err)
		}
		b.WriteString(js + "\n")
	case f.warn:
		output.RenderWarnings(b, res, color)
	case f.tree:
		output.RenderTree(b, res, color)
	case f.short:
		output.RenderShort(b, res, color)
	default:
		output.RenderStandard(b, res, color, f.verbose)
		if len(res.Suggestions) > 0 {
			fmt.Fprintf(b, "\n%s\n", output.DidYouMean(res.Suggestions, ""))
		}
	}
	code := app.ExitOK
	switch {
	case witrsource.Untraced(res.Source.Type):
		code = app.ExitCauseUnknown
	case len(res.Warnings) > 0:
		code = app.ExitWarnings
	}
	return b.String(), code, nil
}

// jsonEntry is app.jsonMatchEntry: a failed lookup, with the candidates
// of an ambiguous one.
func jsonEntry(t model.Target, msg string, matches any, how model.Result, hints []model.Suggestion) string {
	js, err := output.ToFailureJSON(output.Failure{Target: t, Error: msg, Matches: matches, NotRunning: how.NotRunning, NearMatches: how.NearMatches, Suggestions: hints})
	if err != nil {
		panic(err)
	}
	return js + "\n"
}

// ---- fixtures --------------------------------------------------------------

// cmdCase is `witr <target> <modes>` on a world.
type cmdCase struct {
	name, world string
	t           model.Target
	modes       []string
}

func pid(v string) model.Target   { return model.Target{Type: model.TargetPID, Value: v} }
func port(v string) model.Target  { return model.Target{Type: model.TargetPort, Value: v} }
func file(v string) model.Target  { return model.Target{Type: model.TargetFile, Value: v} }
func cont(v string) model.Target  { return model.Target{Type: model.TargetContainer, Value: v} }
func named(v string) model.Target { return model.Target{Type: model.TargetName, Value: v} }

func cmdCases() []cmdCase {
	j := "--json"
	return []cmdCase{
		// webbox: every view of one process.
		{"node_standard", "webbox", named("node"), nil},
		{"node_verbose", "webbox", named("node"), []string{"--verbose"}},
		{"node_json", "webbox", named("node"), []string{j}},
		{"node_json_verbose", "webbox", named("node"), []string{j, "--verbose"}},
		{"node_json_short", "webbox", named("node"), []string{j, "--short"}},
		{"node_json_tree", "webbox", named("node"), []string{j, "--tree"}},
		{"init_json_tree", "webbox", pid("1"), []string{j, "--tree"}}, // with a child that it adopted
		{"node_json_warnings", "webbox", named("node"), []string{j, "--warnings"}},
		{"node_env", "webbox", pid("14233"), []string{"--env"}},
		{"node_env_json", "webbox", named("node"), []string{j, "--env"}},
		{"port5000_short", "webbox", port("5000"), []string{"--short"}},
		{"pid40141_tree", "webbox", pid("40141"), []string{"--tree"}},
		{"python_warnings", "webbox", pid("8123"), []string{"--warnings"}},
		{"python_json_warnings", "webbox", pid("8123"), []string{j, "--warnings"}},
		{"pm2_standard", "webbox", pid("5034"), nil},
		{"pm2_warnings", "webbox", pid("5034"), []string{"--warnings"}},
		{"rsync_standard", "webbox", pid("27310"), nil},
		// A program an editor started: the Source line says what code is.
		{"editor_child", "devbox", pid("3560"), nil},
		{"rsync_short", "webbox", pid("27310"), []string{"--short"}},
		{"rsync_tree", "webbox", pid("27310"), []string{"--tree"}},
		{"init_json", "webbox", pid("1"), []string{j}},
		// What isn't running: a service, a container, a program that crashed.
		{"ending_service", "webbox", named("certbot"), nil},
		{"ending_service_verbose", "webbox", named("certbot.service"), []string{"--verbose", "--exact"}},
		{"ending_beside", "webbox", named("worker"), nil},
		{"ending_beside_exact", "webbox", named("worker"), []string{"--exact"}},
		{"ending_beside_json", "webbox", named("worker"), []string{j}},
		{"ending_beside_short", "webbox", named("worker"), []string{"--short"}},
		{"ending_service_short", "webbox", named("certbot"), []string{"--short"}},
		{"ending_service_json", "webbox", named("certbot"), []string{j}},
		{"ending_service_json_tree", "webbox", named("certbot"), []string{j, "--tree"}},
		{"ending_container", "webbox", model.Target{Type: model.TargetContainer, Value: "worker"}, nil},
		{"ending_container_json", "webbox", model.Target{Type: model.TargetContainer, Value: "worker"}, []string{j}},
		{"ending_crash", "webbox", pid("19344"), nil},
		{"ending_crash_json", "webbox", pid("19344"), []string{j}},
		// Precedence: --warnings over --tree over --short in text, the
		// other way round in JSON.
		{"short_tree", "webbox", named("node"), []string{"--short", "--tree"}},
		{"warnings_tree_short", "webbox", pid("8123"), []string{"--warnings", "--tree", "--short"}},
		{"json_short_tree", "webbox", named("node"), []string{j, "--warnings", "--tree", "--short"}},
		// Ports: the socket state and the CPU line of --verbose.
		{"postgres_port_verbose", "webbox", port("5432"), []string{"--verbose"}},
		{"postgres_port_verbose_json", "webbox", port("5432"), []string{j, "--verbose"}},
		{"port8000_verbose", "webbox", port("8000"), []string{"--verbose"}},
		{"port5000_json", "webbox", port("5000"), []string{j}},
		// Files: relative paths, every holder, and why none does.
		{"dpkg_file", "webbox", file("/var/lib/dpkg/lock"), nil},
		{"dpkg_file_relative", "webbox", file("../../var/lib/dpkg/lock"), nil},
		{"dpkg_file_json_verbose", "webbox", file("/var/lib/dpkg//lock-frontend"), []string{j, "--verbose"}},
		{"file_missing_json", "webbox", file("nothing-here"), []string{j}},
		{"file_unheld_json", "webbox", file("/var/lib"), []string{j}},
		// Any open descriptor holds a file, not only a lock.
		{"open_file_shared_json", "webbox", file("/var/log/nginx/access.log"), []string{j}},
		{"open_file_relative", "webbox", file(".pm2/logs/expense-manager-out.log"), []string{"--short"}},
		// A running program holds its file; the user's own programs are the
		// ones witr can read without root.
		{"program_file", "webbox", file("/usr/bin/python3.12"), []string{"--short"}},
		{"program_file_shared_json", "devbox", file("/usr/share/code/code"), []string{j}},
		// The caller's own chain: its shell and the launchers right above it
		// are skipped, and the rest of its ancestry matches by name only.
		{"caller_shell_skipped_json", "webbox", named("bash"), []string{j}},
		{"caller_shell_cmdline", "devbox", named("bash"), []string{"--short"}},
		{"caller_ancestry_name_only", "webbox", named("deploy"), []string{"--short"}},
		// --exact: a path segment of an argument; containers by name, image,
		// Compose project or ID.
		{"exact_segment", "webbox", named("expense-manager"), []string{"--exact"}},
		{"exact_none_json", "webbox", named("expense"), []string{j, "--exact"}},
		// --exact: the 15 characters ps shows of a longer name.
		{"exact_cut_name", "webbox", named("systemd-journal"), []string{"--exact", "--short"}},
		{"container_exact_image", "webbox", cont("redis:7-alpine"), []string{"--exact"}},
		{"container_exact_project_json", "webbox", cont("expense-manager"), []string{j, "--exact"}},
		{"container_id_prefix", "webbox", cont("7c41"), []string{"--short"}},
		{"container_short_id_exact", "webbox", cont("3f9a1c2b7d4e"), []string{"--exact"}},
		// Containers: the main process's analysis, or the runtime's view.
		{"api_container", "webbox", cont("expense-manager-api-1"), nil},
		{"api_container_json", "webbox", cont("expense-manager-api-1"), []string{j}},
		{"api_container_pid", "webbox", pid("3141"), nil},
		{"redis_container", "webbox", cont("expense-manager-cache-1"), nil},
		{"redis_container_json", "webbox", cont("expense-manager-cache-1"), []string{j}},
		{"container_ambiguous_json", "webbox", cont("expense"), []string{j}},
		// --env: a container's port, another user's process.
		{"port6379_env_json", "webbox", port("6379"), []string{j, "--env"}},
		{"port8081_env_json", "webbox", port("8081"), []string{j, "--env"}},
		{"port8081_json", "webbox", port("8081"), []string{j}},
		{"init_env_json", "webbox", pid("1"), []string{j, "--env"}},

		// Several matches of one program: the process that started the rest.
		{"nginx_name", "webbox", named("nginx"), nil},
		{"nginx_name_tree_json", "webbox", named("nginx"), []string{j, "--tree"}},
		{"nginx_name_short_json", "webbox", named("nginx"), []string{j, "--short"}},
		{"postgres_warnings", "webbox", named("postgres"), []string{"--warnings"}},
		{"postgres_warnings_json", "webbox", named("postgres"), []string{j, "--warnings"}},
		{"open_file_shared", "webbox", file("/var/log/nginx/access.log"), nil},
		{"code_env", "devbox", named("code"), []string{"--env"}},
		// The closest match is explained, and the others named: ssh, not sshd.
		{"ssh_near", "webbox", named("ssh"), nil},
		{"ssh_login", "webbox", pid("8123"), nil},
		{"ssh_login_json", "webbox", pid("40141"), []string{j}},
		{"ssh_near_json", "webbox", named("ssh"), []string{j}},
		{"ssh_near_short_json", "webbox", named("ssh"), []string{j, "--short"}},
		// By part of a name, a script, an argument, a unit, and only mentioned.
		{"name_start", "webbox", named("postgr"), nil},
		{"name_script", "webbox", named("unattended-upgrade"), []string{"--short"}},
		{"name_argument", "webbox", named("expense-manager"), nil},
		{"name_argument_json", "webbox", named("expense-manager"), []string{j, "--warnings"}},
		{"name_unit_json", "webbox", named("apt-daily-upgrade"), []string{j, "--short"}},
		{"name_service_word", "webbox", named("postgresql"), nil},
		{"name_service_json", "webbox", named("postgresql@16"), []string{j, "--short"}},
		{"name_service_number_json", "devbox", named("1000"), []string{j}}, // not user@1000.service
		{"name_mentioned", "webbox", named("download"), nil},
		{"name_mentioned_ended", "webbox", named("expense"), nil}, // a container of that name has ended
		{"name_argument_env", "devbox", named("shop"), []string{"--env"}},
		{"name_mentioned_several", "webbox", named("back"), nil},
		{"name_mentioned_linked", "devbox", named("modules"), nil},
		{"name_mentioned_json", "devbox", named("typescript"), []string{j}},
		{"name_inside", "webbox", named("sy"), nil},
		// Separate programs.
		{"node_ambiguous", "devbox", named("node"), nil},
		{"node_ambiguous_json", "devbox", named("node"), []string{j}},
		{"systemd_ambiguous", "devbox", named("systemd"), nil},
		{"worker_ambiguous", "webbox", named("worker"), []string{"--env"}},
		// What a lookup that finds nothing may have been meant as.
		{"mistyped_json", "webbox", named("ngnix"), []string{j}},
		{"mistyped_mentioned_json", "webbox", named("ngnx"), []string{j}},
		{"mistyped_service_json", "webbox", named("postgresql@16-mian"), []string{j}},
		// A number that a process only has as an argument is a port too.
		{"port_as_argument", "webbox", named("5000"), nil},
		{"port_as_argument_json", "webbox", named("5000"), []string{j}},
		{"port_as_argument_short", "webbox", named("5000"), []string{"--short"}},
		{"port_as_name_json", "webbox", named(":5432"), []string{j, "--short"}},

		// devbox: an editor's processes, a zombie, a busy process, a dev server.
		{"code_json", "devbox", named("code"), []string{j}},
		{"code_env_json", "devbox", named("code"), []string{j, "--env"}},
		{"vite_port_verbose", "devbox", port("5173"), []string{"--verbose"}},
		{"vite_port_json", "devbox", port("5173"), []string{j, "--verbose"}},
		{"ffmpeg_verbose", "devbox", named("ffmpeg"), []string{"--verbose"}},
		{"build_tree", "devbox", pid("6100"), []string{"--tree"}},
		{"zombie_standard", "devbox", pid("6120"), nil},
		{"zombie_json", "devbox", pid("6120"), []string{j}},
		{"git_lock_relative", "devbox", file("projects/shop/.git/index.lock"), []string{"--verbose"}},
		{"ffmpeg_open_file", "devbox", file("videos/out.mp4"), nil},
		{"shop_ambiguous_json", "devbox", cont("shop"), []string{j}},
		{"shop_db_container", "devbox", cont("shop-db-1"), nil},
		// A container without a healthcheck: a note, in every view that has them.
		{"shop_web_container", "devbox", cont("shop-web-1"), nil},
		{"shop_web_warnings", "devbox", cont("shop-web-1"), []string{"--warnings"}},
		{"shop_web_json", "devbox", cont("shop-web-1"), []string{j}},
		{"shop_api_json", "devbox", cont("b2c3"), []string{j}},
		{"port5432_env_json", "devbox", port("5432"), []string{j, "--env"}},
		{"bash_env", "devbox", pid("2281"), []string{"--env"}},
	}
}

// line is the case as the playground's visitor types it.
func (c cmdCase) line() string {
	words := []string{"witr"}
	switch c.t.Type {
	case model.TargetName:
		words = append(words, quote(c.t.Value))
	default:
		words = append(words, "--"+string(c.t.Type), quote(c.t.Value))
	}
	return strings.Join(append(words, c.modes...), " ")
}

// fits is how closely each of many names fits many command lines, the worlds'
// and others, for the engine's copy of target.FitOf.
func fits(machines map[string]*machine) []byte {
	type candidate struct {
		Names   []string `json:"names"`
		Cmdline string   `json:"cmdline"`
	}
	candidates := []candidate{
		{[]string{"-zsh"}, "-zsh"},
		{[]string{"Code Helper (Renderer)"}, "/Applications/Code.app/Contents/MacOS/Code Helper --type=renderer"},
		{[]string{"CodeSigningHelper"}, ""},
		{[]string{"GPUProcess"}, "GPUProcess"},
		{[]string{"VTDecoderXPCService"}, ""},
		{[]string{"bluetoothd"}, "/usr/sbin/bluetoothd"},
		{[]string{"softwareupdated"}, ""},
		{[]string{"next-server (v14.1)"}, "next-server (v14.1)"},
		{[]string{"tmux: server"}, "tmux new -s web"},
		{[]string{"npm exec vite"}, "npm exec vite"},
		{[]string{"i3"}, "i3"},
		{[]string{"python3.12"}, "python3.12 -W ignore -m http.server 8000"},
		{[]string{"python3"}, "python3 -mhttp.server 8000"},
		{[]string{"python3"}, "python3 -Bum http.server 8000"},
		{[]string{"python3"}, "python3 - web"},
		{[]string{"bash"}, "bash -s -- web"},
		{[]string{"server"}, "server -p8080 -v"},
		{[]string{"zsh"}, "-zsh"},
		{[]string{"nginx"}, "nginx -stop"},
		{[]string{"python3"}, "python3 -c import app; app.run()"},
		{[]string{"node-22"}, "node-22 --require dotenv/config /srv/api/server.min.js --port 80"},
		{[]string{"node"}, "node -e require('api')"},
		{[]string{"perl"}, "perl -ne print app log"},
		{[]string{"ruby"}, "ruby -I lib /srv/shop/bin/rails server"},
		{[]string{"bash"}, "bash -euo pipefail /srv/deploy.sh --shop web"},
		{[]string{"sh"}, "sh -c devserver --port 3000 --api web"},
		{[]string{"zsh"}, "/bin/zsh -lc for q in checkout web; do echo $q; done"},
		{[]string{"java"}, "java -Dcatalina.home=/opt/apache-tomcat-9.0.1 -Dname=kafka -jar /opt/shop/checkout-service-1.4.jar"},
		{[]string{"conmon"}, "/usr/bin/conmon -c 2095 -u 2095 -n web-1 --exit-dir /run/api"},
		{[]string{"helper"}, "helper --type=utility --sub-type=node.mojom.NodeService --config=/etc/shop/api.yml"},
		{[]string{"curl"}, "curl https://api.example.com/web/checkout"},
		{[]string{"vim"}, `vim C:\srv\shop\notes.api.md`},
		{[]string{"uwsgi"}, "uwsgi --run /srv/manage.py runserver"},
		{[]string{"日本node"}, "/opt/日本/node"},
		{[]string{"ruby"}, "ruby -rdate /srv/shop/deploy.rb web"},
		{[]string{"perl"}, "perl -MStorable -i.bak -pe s/api/web/ notes.md"},
		{[]string{"perl"}, "perl -eprint api"},
		{[]string{"python3"}, "timeout 60 python3 -W ignore -Ic import app; run(web)"},
		{[]string{"node"}, "node --title api --eval=require('web') shop"},
		{[]string{"sudo"}, "sudo -u web bash --rcfile /etc/shop.rc -ceuo pipefail api --port 80"},
		{[]string{"fish"}, "fish --command=checkout web"},
		{[]string{"docker"}, "docker run --rm --name node -e API=80 -v /srv/shop:/web team/checkout-service:1.2"},
		{[]string{"docker"}, "docker run --name sh -c 512 web api"},
		{[]string{"docker"}, "docker exec -it web sh -c deploy --shop api"},
		{[]string{"rsync"}, "rsync -az build/node -e ssh host:/srv/web"},
		{[]string{"find"}, "find /srv -exec sh -c deploy web"},
		{[]string{"java"}, `java -cp api.jar:lib/web-core.jar:C:\srv\shop.jar;lib com.acme.Main`},
		{[]string{"java"}, "java -cp api.jar:lib/web-core.jar --image=checkout:1.2 --upstream=shop-api:8000"},
		{[]string{"pwsh"}, "pwsh -NoProfile -Command deploy web"},
		{[]string{"pwsh"}, "pwsh -NoProfile -File /srv/deploy.ps1 web"},
		{[]string{"envoy"}, "envoy --config=/etc/shop/api.yml --name=checkout-service --mode=web,api --no-build --lang=go-GO --file=notes.yml"},
		{[]string{"<defunct>"}, "<defunct>"},
	}
	for _, w := range slices.Sorted(maps.Keys(machines)) {
		for _, p := range machines[w].w.Processes {
			candidates = append(candidates, candidate{[]string{p.Command}, p.Cmdline})
		}
	}
	names := strings.Split("zsh,code,signing,gpu,decoder,bluetooth,update,next-server,tmux,server,npm,vite,i3,python,python3.12,http.server,http,app,"+
		"node,api,dotenv,server.min,rails,shop,deploy,deploy.sh,web,devserver,checkout,tomcat,kafka,conmon,type,example,notes,manage.py runserver,runserver,"+
		"日本,sh,go,d,e,-,.,/,./,/srv,ssh,sshd,postgr,gres,systemd,journal,log,master,docker,container,uploads,gunicorn,rsync,backup,tsserver,esbuild,build,build.sh,wip,"+
		"zygote,8000,8080,defunct,PM2,GOD, code ,/srv/shop,/srv/shop/,srv/deploy.sh,srv/deploy,./deploy.sh,shop/bin/rails,/shop,shop/,ervice,本,no-build,mode,go-go,yml,c,web-core,1.2,checkout:1.2,team/checkout-service:1.2", ",")
	rows := make([][]int, len(candidates))
	for i, c := range candidates {
		for _, n := range names {
			rows[i] = append(rows[i], int(target.FitOf(n, target.Candidate{Names: c.Names, Cmdline: c.Cmdline})))
		}
	}
	b, err := json.Marshal(map[string]any{"names": names, "candidates": candidates, "fits": rows})
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

func main() {
	// A usage fixture runs witr itself: this program, started again with the
	// case's arguments.
	if os.Getenv(runWitrEnv) == "1" {
		app.Main()
		return
	}

	// The playground (docs/js/ansi.js) renders a 256-color terminal, and shows
	// times in UTC.
	output.SetColorProfile(colorprofile.ANSI256)
	time.Local = time.UTC

	root := repoRoot()
	now := time.UnixMilli(time.Now().UnixMilli()).UTC()
	machines := map[string]*machine{
		"webbox": loadMachine(root, "webbox", now),
		"devbox": loadMachine(root, "devbox", now),
	}
	var wrong []string
	for _, name := range slices.Sorted(maps.Keys(machines)) {
		wrong = append(wrong, machines[name].wrongWarnings()...)
	}
	if len(wrong) > 0 {
		fmt.Fprintf(os.Stderr, "docs/worlds: these aren't what witr says:\n%s\n", strings.Join(wrong, "\n"))
		os.Exit(1)
	}
	outDir := filepath.Join(root, "docs/fixtures")
	write := func(name string, b []byte) {
		if err := os.WriteFile(filepath.Join(outDir, name), b, 0o644); err != nil {
			panic(err)
		}
	}
	var cases []map[string]any

	for _, c := range cmdCases() {
		m := machines[c.world]
		f := parseModes(c.modes)
		exts := []string{".txt", ".ansi"}
		if f.json {
			exts = []string{".json"}
		}
		exit := -1
		for _, ext := range exts {
			// As check-fixtures.mjs runs it.
			if m.line = lineOf(strings.TrimPrefix(c.line(), "witr ")); ext == ".txt" {
				m.line.Args = append(m.line.Args, "--no-color")
			}
			out, code, err := m.route(c.t, f, ext == ".ansi")
			if err != nil {
				fmt.Fprintf(os.Stderr, "fixture %s: %v\n", c.name, err)
				os.Exit(1)
			}
			if exit >= 0 && code != exit {
				panic(c.name + ": exit codes differ by colour")
			}
			exit = code
			write(c.name+ext, []byte(out))
		}
		cases = append(cases, map[string]any{"name": c.name, "kind": "cmd", "world": c.world, "line": c.line(), "exit": exit, "exts": exts})
	}

	for _, c := range allCases() {
		m := machines[c.world]
		m.line = lineOf("all " + c.args)
		snap, exit := m.buildSnapshot(c)
		exts := []string{".txt", ".ansi"}
		if c.json {
			exts = []string{".json"}
		}
		for _, ext := range exts {
			var buf bytes.Buffer
			color := ext == ".ansi"
			switch {
			case c.json:
				js, err := output.AllToJSON(snap, c.view)
				if err != nil {
					panic(err)
				}
				buf.WriteString(js + "\n")
			default:
				output.RenderAll(&buf, snap, output.AllOptions{View: c.view, Verbose: c.verbose, Color: color})
				if c.view == output.AllShort {
					// What the terminal shows: --short's errors go to stderr,
					// whose writer is never coloured.
					if len(snap.Results) == 0 {
						output.RenderAllFooter(&buf, snap, 0, output.AllOptions{View: c.view})
					} else {
						output.RenderAllErrors(&buf, snap, output.AllOptions{View: c.view})
					}
				}
			}
			write(c.name+ext, buf.Bytes())
		}
		cases = append(cases, map[string]any{"name": c.name, "kind": "all", "world": c.world, "line": "witr all " + c.args, "exit": exit, "exts": exts})
	}

	for _, c := range downCases() {
		exts := []string{".txt", ".ansi"}
		if c.json {
			exts = []string{".json"}
		}
		exit := 0
		for _, ext := range exts {
			var out string
			run := c
			if ext == ".txt" {
				run.args += " --no-color"
			}
			out, exit = machines[c.world].down(root, run, ext == ".ansi")
			write(c.name+ext, []byte(out))
		}
		cases = append(cases, map[string]any{"name": c.name, "kind": "down", "world": c.world, "line": strings.TrimSpace("witr down " + c.args), "exit": exit, "exts": exts})
	}

	// A witr all --json command line that can't be parsed still prints the
	// snapshot document, with the error in Errors (allFlagError); cobra's
	// message follows on stderr.
	for _, c := range []struct {
		name, args, flag string
		view             output.AllView
	}{
		{"all_bad_flag_json", "--bogus --json", "bogus", output.AllStandard},
		{"all_bad_flag_summary_json", "--summary --json --bogus", "bogus", output.AllSummary},
		{"all_mistyped_flag_json", "--json --listenin", "listenin", output.AllStandard},
	} {
		msg := "unknown flag: --" + c.flag
		hints := hint.BadFlag(lineOf("all "+c.args), c.flag)
		failed := model.Snapshot{CapturedAt: now, Hostname: machines["webbox"].w.Hostname, Version: playgroundVersion(root),
			Errors: []model.SnapshotError{{Error: msg, Suggestions: hints}}}
		js, err := output.AllToJSON(failed, c.view)
		if err != nil {
			panic(err)
		}
		if len(hints) > 0 {
			msg += "\n\n" + output.DidYouMean(hints, "")
		}
		write(c.name+".txt", []byte(js+"\nError: "+msg+"\n"))
		cases = append(cases, map[string]any{"name": c.name, "kind": "usage", "world": "webbox", "line": "witr all " + c.args, "exit": app.ExitInvalidInput, "exts": []string{".txt"}})
	}

	// So does a witr down --json command line that witr can't use, with the
	// error in Error (printFailedDown). Only one that can't be parsed has the
	// message on stderr too (downFlagError).
	for _, c := range []struct{ name, args, msg, flag string }{
		{"down_bad_since_json", "--since soon --json", `invalid --since "soon": use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)`, ""},
		{"down_empty_name_json", "--json nginx ''", "invalid name: must not be empty", ""},
		{"down_color_flags_json", "--json --force-color --no-color", "--force-color can't be used with --no-color", ""},
		{"down_mistyped_flag_json", "--json --shrt", "unknown flag: --shrt", "shrt"},
	} {
		failed := model.DownReport{CapturedAt: now, Hostname: machines["webbox"].w.Hostname, Version: playgroundVersion(root), Error: c.msg}
		stderr := ""
		if c.flag != "" {
			failed.Suggestions = hint.BadFlag(lineOf("down "+c.args), c.flag)
			stderr = "Error: " + c.msg + "\n\n" + output.DidYouMean(failed.Suggestions, "") + "\n"
		}
		js, err := output.DownToJSON(failed)
		if err != nil {
			panic(err)
		}
		write(c.name+".txt", []byte(js+"\n"+stderr))
		cases = append(cases, map[string]any{"name": c.name, "kind": "usage", "world": "webbox", "line": "witr down " + c.args, "exit": app.ExitInvalidInput, "exts": []string{".txt"}})
	}

	// The playground's copies of witr's help must match cobra's own.
	witr := app.Root()
	witr.InitDefaultHelpCmd()
	witr.InitDefaultVersionFlag()
	allCmd, _, _ := witr.Find([]string{"all"})
	downCmd, _, _ := witr.Find([]string{"down"})
	for name, cmd := range map[string]*cobra.Command{"help_witr": witr, "help_witr_all": allCmd, "help_witr_down": downCmd} {
		cmd.InitDefaultHelpFlag()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		if err := cmd.Help(); err != nil {
			panic(err)
		}
		write(name+".txt", buf.Bytes())
	}

	for _, c := range usageCases() {
		out, code := runWitr(c.args)
		write(c.name+".txt", out)
		cases = append(cases, map[string]any{"name": c.name, "kind": "usage", "world": "webbox", "line": shellLine(c.args), "exit": code, "exts": []string{".txt"}})
	}

	// Sizes the worlds have none of: exactly halfway between two decimals,
	// and just under the next unit.
	sizes := map[uint64]string{}
	for _, n := range []uint64{1023, 5376, 5888, 1048524, 1048525, 1048575, 1073741823, 1<<40 - 1} {
		sizes[n] = output.FormatBytes(n)
	}

	write("_fits.json", fits(machines))
	write("_hints.json", hints(machines))
	keys, err := json.MarshalIndent(tui.HelpScreens(), "", " ")
	if err != nil {
		panic(err)
	}
	write("_keys.json", append(keys, '\n'))

	meta := map[string]any{"generatedAtMs": now.UnixMilli(), "cases": cases, "sizes": sizes}
	b, _ := json.MarshalIndent(meta, "", "  ")
	write("_meta.json", append(b, '\n'))
	fmt.Printf("wrote %d fixtures to %s\n", len(cases), outDir)
}

// playgroundVersion is the witr version the playground shows, as
// internal/version/VERSION gives it.
func playgroundVersion(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "internal/version/VERSION"))
	if err != nil {
		panic(err)
	}
	return "v" + strings.TrimPrefix(strings.TrimSpace(string(b)), "v")
}

// runWitrEnv makes this program run witr itself (app.Main) instead.
const runWitrEnv = "WITR_FIXTURE_RUN_WITR"

// usageCase is a command line whose answer is the same on every machine:
// witr rejects it before looking at the machine, or it names something no
// machine has. What witr prints (stdout and stderr, as a terminal shows
// them) and its exit code must be the playground's too.
type usageCase struct {
	name string
	args []string
}

func usageCases() []usageCase {
	return []usageCase{
		{"usage_mode_without_target", []string{"--json"}},
		{"usage_modes_without_target", []string{"--short", "--tree"}},
		{"usage_interactive_mode", []string{"-i", "--json"}},
		{"usage_interactive_bad_pid", []string{"-i", "--pid", "abc"}},
		{"usage_interactive_empty_pid", []string{"-i", "--pid", ""}},
		{"usage_bad_pid", []string{"--pid", "abc"}},
		{"usage_zero_pid", []string{"--pid", "0"}},
		{"usage_fraction_pid", []string{"--pid", "1.5"}},
		{"usage_huge_pid", []string{"--pid", "99999999999999999999"}},
		{"usage_port_range", []string{"--port", "70000"}},
		{"usage_port_word", []string{"--port", "zz-none"}},
		{"usage_empty_pid", []string{"--pid", ""}},
		{"usage_blank_pid", []string{"--pid", " "}},
		{"usage_empty_file", []string{"--file", ""}},
		{"usage_blank_file", []string{"--file", "  "}},
		{"usage_empty_container", []string{"--container", ""}},
		{"usage_empty_name", []string{""}},
		{"usage_empty_pid_json", []string{"--pid", "", "--json"}},
		{"usage_empty_env", []string{"--pid", "", "--env"}},
		{"usage_several", []string{"--pid", "abc", "--port", "0", "--no-color"}},
		{"usage_color_flags", []string{"--pid", "1", "--no-color", "--force-color"}},
		{"usage_all_color_flags", []string{"all", "--force-color", "--no-color"}},
		{"usage_several_json", []string{"--pid", "abc", "--port", "0", "--json"}},
		{"usage_lone_pid_flag", []string{"-p"}},
		{"usage_lone_port_flag", []string{"--port"}},
		{"usage_bool_value", []string{"--json=maybe", "node"}},
		{"usage_short_bool_value", []string{"-s=perhaps", "node"}},
		{"usage_csv_quote", []string{"--pid", `1,"2`}},
		{"usage_csv_bare_quote", []string{"--pid", `1"2`}},
		{"usage_bad_since", []string{"all", "--since", "soon"}},
		{"usage_bad_source", []string{"all", "--source", "magic"}},
		{"usage_down_empty_name", []string{"down", "nginx", " "}},
		{"usage_down_bad_since", []string{"down", "--since", "soon"}},
		{"usage_down_color_flags", []string{"down", "--force-color", "--no-color"}},
		{"usage_down_bad_flag", []string{"down", "--tree"}},
		{"usage_down_pid", []string{"down", "--pid", "5", "--short"}},
		{"usage_down_misspelt_flag", []string{"down", "--shrt"}},
		{"usage_exact_mcp", []string{"mcp", "--exact"}},
		{"usage_exact_skill", []string{"-x", "skill", "--json"}},
		{"usage_help_topic", []string{"help", "nosuch"}},
		{"usage_help_flag", []string{"help", "--no-color"}},
		{"usage_help_help_bogus", []string{"--help", "--bogus"}},
		{"usage_help_completion", []string{"help", "completion"}},
		{"usage_completion_help", []string{"completion", "--help"}},
		{"usage_completion_bash_help", []string{"completion", "bash", "-h"}},
		{"usage_completion", []string{"completion"}},
		{"usage_completion_shell", []string{"completion", "tcsh"}},
		{"usage_help_skill", []string{"help", "skill"}},
		{"usage_skill_help", []string{"skill", "--help"}},
		{"usage_skill_argument", []string{"skill", "nginx"}},
		{"usage_skill_flag", []string{"skill", "--json"}},
		{"usage_help_mcp", []string{"help", "mcp"}},
		{"usage_mcp_help", []string{"mcp", "-h"}},
		{"usage_mcp_argument", []string{"mcp", "nginx"}},
		// Flags that witr doesn't have, and what they may have been meant as.
		{"usage_flag_unknown", []string{"--bogus"}},
		{"usage_flag_mistyped", []string{"--prot", "80", "--json"}},
		{"usage_flag_mistyped_value", []string{"all", "--usr=root", "--summry"}},
		{"usage_flag_of_all", []string{"node", "--summary"}},
		{"usage_flag_of_all_short", []string{"-u", "root", "--sinc", "1h"}},
		{"usage_flag_version_of_all", []string{"all", "--version"}},
		{"usage_flag_of_witr", []string{"all", "--interactive"}},
		{"usage_flag_near_all", []string{"al", "--listening"}},
		{"usage_flag_near_of_all", []string{"my app", "--summry"}},
		{"usage_flag_command", []string{"--all", "--tree"}},
		{"usage_flag_name", []string{"--name", "node"}},
		{"usage_flag_one_dash", []string{"-json", "--pid", "1"}},
		{"usage_source_mistyped", []string{"all", "--source", "systmd"}},
		{"usage_version", []string{"--version"}},
		{"usage_version_false", []string{"--version=false", "--pid", ""}},
		// Lookups no machine answers.
		{"usage_no_such_name", []string{"zz-witr-fixture-none"}},
		{"usage_no_such_name_json", []string{"zz-witr-fixture-none", "--json"}},
		{"usage_no_such_file", []string{"--file", "/zz-witr-fixture/none"}},
		{"usage_no_such_file_json", []string{"--file", "/zz-witr-fixture/none", "--json"}},
	}
}

// machineNotes are a failure's notes in JSON: what witr couldn't read on the
// machine that generates the fixtures, such as its journal.
var machineNotes = regexp.MustCompile(`,\n  "Notes": \[[^\]]*\]`)

// runWitr runs witr with args, without a terminal, and returns what it
// printed and its exit code.
func runWitr(args []string) ([]byte, int) {
	cmd := exec.Command(os.Args[0], args...)
	// Without the machine's programs: a container runtime that is slow to
	// answer would be in what witr prints.
	cmd.Env = append(os.Environ(), runWitrEnv+"=1", "PATH=")
	out, err := cmd.CombinedOutput()
	out = machineNotes.ReplaceAll(out, nil)
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return out, 0
	case errors.As(err, &exitErr):
		return out, exitErr.ExitCode()
	}
	panic(err)
}

// shellLine writes args as a playground command line.
func shellLine(args []string) string {
	words := []string{"witr"}
	for _, a := range args {
		words = append(words, quote(a))
	}
	return strings.Join(words, " ")
}

// quote quotes a word for the playground's shell: single quotes keep
// everything, double quotes included.
func quote(a string) string {
	if a == "" || strings.ContainsAny(a, " '\"") {
		return "'" + a + "'"
	}
	return a
}

// ---- what isn't running (internal/ending, app.explainEnding, app.runDown) ---

// endings are the world's, as witr would have them.
func (m *machine) endings() []worldEnding {
	at := func(ago *float64) time.Time {
		if ago == nil {
			return time.Time{}
		}
		return m.now.Add(-time.Duration(math.Round(*ago*1000)) * time.Millisecond)
	}
	out := slices.Clone(m.w.Endings)
	for i := range out {
		out[i].Ending.StartedAt, out[i].Ending.EndedAt = at(out[i].StartedAgo), at(out[i].EndedAgo)
	}
	return out
}

// find answers ending.Find's search of the world for one match: a name by how
// it fits, a container by any part of its names, a process by its PID. named is
// whether the ending is called exactly that. The playground's worlds have no
// two endings that one search finds.
func (m *machine) find(t model.Target, exact bool) (out []model.Ending, named bool) {
	for _, e := range m.endings() {
		names := []string{e.Name, strings.TrimSuffix(e.Name, ".service")}
		if c := e.Container; c != nil {
			names = []string{e.Name, c.ComposeService, c.ComposeProject, c.Image}
		}
		match := func(n string) bool {
			if exact || e.Container != nil {
				return strings.EqualFold(n, t.Value) || !exact && strings.Contains(strings.ToLower(n), strings.ToLower(t.Value))
			}
			fit := target.NameFit(n, t.Value)
			return fit >= target.IsName && fit <= target.NameStart
		}
		switch t.Type {
		case model.TargetPID:
			if strconv.Itoa(e.PID) != t.Value {
				continue
			}
			named = true
		case model.TargetName, model.TargetContainer:
			if t.Type == model.TargetContainer && e.Container == nil || !slices.ContainsFunc(names, match) {
				continue
			}
			named = slices.ContainsFunc(names, func(n string) bool { return target.NameFit(n, t.Value) == target.IsName })
		default:
			continue
		}
		out = append(out, e.Ending)
	}
	if len(out) > 1 {
		panic(fmt.Sprintf("%s finds several endings, which this doesn't rank", t.Value))
	}
	return out, named
}

// notFound is app.explainEnding for a lookup that found nothing running.
func (m *machine) notFound(t model.Target, msg string, f flags, color bool, near ...model.NearMatch) (string, int, error) {
	found, named := m.find(t, f.exact)
	if len(found) == 0 || f.env || f.tree || f.warn || !named && hint.SaysType(m.line, t, m.hintSystem()) {
		if !f.json {
			return "", 0, fmt.Errorf("%w: %s", errTextFailure, msg)
		}
		return jsonEntry(t, msg, nil, model.Result{NearMatches: near}, hint.Failed(m.line, t, m.hintSystem())), app.ExitNotFound, nil
	}
	r := ending.Report{Endings: found, Named: named}
	var hints []model.Suggestion
	switch {
	case f.short:
	case r.Named:
		hints = hint.Unclear(m.line, t, m.hintSystem())
	default:
		hints = hint.Failed(m.line, t, m.hintSystem())
	}
	if f.json {
		js, err := output.ToFailureJSON(output.Failure{Target: t, Error: msg, NotRunning: r.Endings, NearMatches: near, Suggestions: hints, Notes: r.Notes})
		return js + "\n", app.ExitNotFound, err
	}
	var b bytes.Buffer
	if f.short {
		output.RenderEndingShort(&b, found[0], color)
	} else {
		output.RenderEnding(&b, t, r, color, f.verbose)
		if len(hints) > 0 {
			b.WriteString("\n" + output.DidYouMean(hints, "") + "\n")
		}
	}
	return b.String(), app.ExitNotFound, nil
}

// noContainer is app.findContainer's message for no running container.
func (m *machine) noContainer(query string, exact bool) string {
	for _, e := range m.w.Endings {
		if found, _ := m.find(model.Target{Type: model.TargetContainer, Value: query}, exact); len(found) > 0 && found[0].Name == e.Name {
			return fmt.Sprintf("container %s (%s) is not running: %s", e.Name, e.Container.Runtime, e.Container.Status)
		}
	}
	return fmt.Sprintf("no container found matching %q", query)
}

// downCases are `witr down` fixtures.
type downCase struct {
	name, world, args    string
	short, json, verbose bool
	since                time.Duration
	names                []string
	exact                bool
}

func downCases() []downCase {
	return []downCase{
		{name: "down", world: "webbox"},
		{name: "down_short", world: "webbox", args: "--short", short: true},
		{name: "down_verbose", world: "webbox", args: "--verbose", verbose: true},
		{name: "down_json", world: "webbox", args: "--json", json: true},
		{name: "down_since", world: "webbox", args: "--since 3h", since: 3 * time.Hour},
		{name: "down_since_none_json", world: "webbox", args: "--since 5m --json", json: true, since: 5 * time.Minute},
		{name: "down_none", world: "devbox"},
		{name: "down_none_short", world: "webbox", args: "--short --since 5m", short: true, since: 5 * time.Minute},
		// With names.
		{name: "down_name", world: "webbox", args: "certbot", names: []string{"certbot"}},
		{name: "down_name_verbose", world: "webbox", args: "certbot --verbose", names: []string{"certbot"}, verbose: true},
		{name: "down_name_json", world: "webbox", args: "certbot --json", names: []string{"certbot"}, json: true},
		{name: "down_name_runs_too", world: "webbox", args: "expense", names: []string{"expense"}},
		{name: "down_name_runs_too_json", world: "webbox", args: "--json expense", names: []string{"expense"}, json: true},
		{name: "down_names", world: "webbox", args: "certbot worker", names: []string{"certbot", "worker"}},
		{name: "down_names_short", world: "webbox", args: "-s certbot worker", names: []string{"certbot", "worker"}, short: true},
		{name: "down_name_up", world: "webbox", args: "nginx", names: []string{"nginx"}},
		{name: "down_name_up_short", world: "webbox", args: "nginx --short", names: []string{"nginx"}, short: true},
		{name: "down_name_up_json", world: "webbox", args: "nginx --json", names: []string{"nginx"}, json: true},
		{name: "down_name_since", world: "webbox", args: "certbot --since 1h", names: []string{"certbot"}, since: time.Hour},
		{name: "down_name_exact", world: "webbox", args: "--exact certbot certbot.service nginx", names: []string{"certbot", "certbot.service", "nginx"}, exact: true},
		{name: "down_name_exact_part", world: "webbox", args: "-x expense", names: []string{"expense"}, exact: true},
		{name: "down_name_mistyped", world: "webbox", args: "certbto", names: []string{"certbto"}},
		{name: "down_name_mistyped_json", world: "webbox", args: "--json certbto", names: []string{"certbto"}, json: true},
		{name: "down_name_running_container", world: "webbox", args: "expense-manager-cache-1", names: []string{"expense-manager-cache-1"}},
		{name: "down_name_port", world: "webbox", args: "5000", names: []string{"5000"}},
		{name: "down_names_unknown", world: "webbox", args: "certbot nope postgers", names: []string{"certbot", "nope", "postgers"}},
		{name: "down_names_unknown_short", world: "webbox", args: "certbot nope --short", names: []string{"certbot", "nope"}, short: true},
		{name: "down_name_devbox", world: "devbox", args: "node", names: []string{"node"}},
	}
}

// down renders `witr down`, as app.runDown does, with its exit code.
func (m *machine) down(root string, c downCase, color bool) (string, int) {
	r := model.DownReport{CapturedAt: m.now, Hostname: m.w.Hostname, Version: playgroundVersion(root)}
	for _, p := range m.w.Processes {
		if p.PID == 1 {
			r.BootedAt = m.now.Add(-time.Duration(p.StartedAgo) * time.Second)
		}
	}
	r.Since = r.BootedAt
	if c.since > 0 {
		r.Since = m.now.Add(-c.since)
	}
	if c.names != nil {
		return m.downNamed(r, c, color)
	}
	for _, e := range m.endings() {
		if e.State.Bad() && !e.EndedAt.Before(r.Since) {
			r.Down = append(r.Down, e.Ending)
		}
	}
	slices.SortFunc(r.Down, func(a, b model.Ending) int { return b.EndedAt.Compare(a.EndedAt) })
	var b bytes.Buffer
	switch {
	case c.json:
		js, err := output.DownToJSON(r)
		if err != nil {
			panic(err)
		}
		b.WriteString(js + "\n")
	case c.short:
		for _, e := range r.Down {
			output.RenderEndingShort(&b, e, color)
		}
		if len(r.Down) == 0 { // on stderr
			output.RenderNothingDown(&b, r, false)
		}
	default:
		output.RenderDown(&b, r, color, c.verbose)
	}
	if len(r.Down) > 0 {
		return b.String(), app.ExitWarnings
	}
	return b.String(), app.ExitOK
}

// downNamed renders `witr down` with names, as app.explainDown does.
func (m *machine) downNamed(r model.DownReport, c downCase, color bool) (string, int) {
	m.line = lineOf("down " + c.args)
	m.line.Several = len(c.names) > 1
	r.Names = c.names
	if c.since == 0 {
		r.Since = time.Time{}
	}
	var whole []string // called exactly one of the names: these come first
	for _, name := range c.names {
		t := model.Target{Type: model.TargetName, Value: name}
		found, named := m.find(t, c.exact)
		for _, e := range found {
			if named {
				whole = append(whole, e.Name)
			}
			if !slices.ContainsFunc(r.Down, func(d model.Ending) bool { return d.Name == e.Name }) && (r.Since.IsZero() || !e.EndedAt.Before(r.Since)) {
				r.Down = append(r.Down, e)
			}
		}
		runs := m.runningCalled(name, c.exact)
		if len(runs) > 0 {
			r.RunningNames = append(r.RunningNames, name)
		}
		for _, p := range runs {
			if !slices.ContainsFunc(r.Running, func(x model.NearMatch) bool { return x.PID == p.PID }) {
				r.Running = append(r.Running, p)
			}
		}
		if len(found)+len(runs) == 0 {
			r.Errors = append(r.Errors, model.SnapshotError{Target: &t, Suggestions: hint.Failed(m.line, t, m.hintSystem()),
				Error: fmt.Sprintf("no running process or service named %q; nothing on record of one that isn't running either", name)})
		}
	}
	bad := 0
	slices.SortFunc(r.Down, func(a, b model.Ending) int {
		rank := func(e model.Ending) int {
			if slices.Contains(whole, e.Name) {
				return 0
			}
			return 1
		}
		return cmp.Or(rank(a)-rank(b), b.EndedAt.Compare(a.EndedAt))
	})
	for _, e := range r.Down {
		if !e.State.Bad() {
			panic("the order of what was stopped isn't mirrored here")
		}
		bad++
	}
	var b bytes.Buffer
	switch {
	case c.json:
		js, err := output.DownToJSON(r)
		if err != nil {
			panic(err)
		}
		b.WriteString(js + "\n")
	case len(c.names) == 1 && len(r.Errors) > 0:
		b.WriteString("Error: " + r.Errors[0].Error)
		if hints := r.Errors[0].Suggestions; len(hints) > 0 {
			b.WriteString("\n\n" + output.DidYouMean(hints, ""))
		}
		b.WriteString("\n")
	case c.short:
		for _, e := range r.Down {
			output.RenderEndingShort(&b, e, color)
		}
		if len(r.Down) == 0 {
			output.RenderNothingDown(&b, r, color)
		}
		output.RenderNotKnown(&b, r.Errors, color)
	default:
		output.RenderDownNamed(&b, r, color, c.verbose)
	}
	switch {
	case len(r.Errors) > 0:
		return b.String(), app.ExitNotFound
	case bad > 0:
		return b.String(), app.ExitWarnings
	}
	return b.String(), app.ExitOK
}

// runningCalled is app.runningCalled.
func (m *machine) runningCalled(name string, exact bool) (out []model.NearMatch) {
	found := slices.DeleteFunc(target.Answers(m.findName(name)), func(f target.Found) bool { return f.Fit == target.Argument || exact && f.Fit != target.IsName })
	if len(found) == 0 {
		return nil
	}
	best, _ := target.Closest(target.GroupFound(found, name, m.processList(), func(pid int) string { return m.byPID[pid].Cmdline }))
	for _, g := range best {
		p := m.match(g.Process.PID)
		out = append(out, model.NearMatch{PID: p.PID, Command: p.Command, Cmdline: p.Cmdline, MatchedBy: g.Fit.String()})
	}
	return out
}

// ---- witr all (app.resolveAllTargets, pipeline.AnalyzeAll) ------------------

// allCase is a `witr all` fixture: args is the command line the playground
// runs, and the rest is what witr makes of it.
type allCase struct {
	name, world, args string
	view              output.AllView
	json, verbose     bool
	names             []string
	exact             bool
	pids, ports       []int
	files             []string
	containers        []string
	filter            snapshot.Filter
	since             time.Duration // filter.Since, back from the pinned clock
}

func allCases() []allCase {
	return []allCase{
		{name: "all_summary", world: "webbox", args: "--summary", view: output.AllSummary},
		{name: "all_summary_tree", world: "webbox", args: "--summary --tree", view: output.AllSummaryTree},
		{name: "all_short", world: "webbox", args: "--short", view: output.AllShort},
		{name: "all_nginx", world: "webbox", args: "nginx", view: output.AllStandard, names: []string{"nginx"}},
		{name: "all_ssh", world: "webbox", args: "ssh --short", view: output.AllShort, names: []string{"ssh"}},
		{name: "all_ssh_summary", world: "webbox", args: "ssh node --summary", view: output.AllSummary, names: []string{"ssh", "node"}},
		{name: "all_warnings", world: "webbox", args: "--warnings", view: output.AllWarnings, filter: snapshot.Filter{Warnings: true}},
		{name: "all_tree_deploy", world: "webbox", args: "--tree --user deploy", view: output.AllTree, filter: snapshot.Filter{Users: []string{"deploy"}}},
		{name: "all_user_uid", world: "webbox", args: "--user 1000 --short", view: output.AllShort, filter: snapshot.Filter{Users: []string{"1000"}}},
		{name: "all_env_parent", world: "webbox", args: "--env --parent 5034", view: output.AllEnv, filter: snapshot.Filter{Parents: []int{5034}}},
		{name: "all_listening_tree", world: "webbox", args: "--listening --summary --tree", view: output.AllSummaryTree, filter: snapshot.Filter{Listening: true}},
		{name: "all_listening_summary", world: "webbox", args: "--listening --summary", view: output.AllSummary, filter: snapshot.Filter{Listening: true}},
		{name: "devbox_listening_tree", world: "devbox", args: "--listening --summary --tree", view: output.AllSummaryTree, filter: snapshot.Filter{Listening: true}},
		{name: "all_json_listening", world: "webbox", args: "--listening --summary --json", view: output.AllSummary, json: true, filter: snapshot.Filter{Listening: true}},
		{name: "all_json_listening_tree", world: "webbox", args: "--listening --summary --tree --json", view: output.AllSummaryTree, json: true, filter: snapshot.Filter{Listening: true}},
		{name: "all_none_short", world: "webbox", args: "--source cron --short", view: output.AllShort, filter: snapshot.Filter{Sources: []model.SourceType{model.SourceCron}}},
		{name: "all_since_short", world: "webbox", args: "--since 1h --short", view: output.AllShort, since: time.Hour},
		{name: "all_containers", world: "webbox", args: "--container expense-manager --summary", view: output.AllSummary, containers: []string{"expense-manager"}},
		{name: "all_port_pid", world: "webbox", args: "--port 5432 --pid 8123 --source systemd,ssh", view: output.AllStandard, ports: []int{5432}, pids: []int{8123},
			filter: snapshot.Filter{Sources: []model.SourceType{model.SourceSystemd, model.SourceSSH}}},
		{name: "all_verbose", world: "webbox", args: "node --exact --verbose", view: output.AllStandard, verbose: true, names: []string{"node"}, exact: true},
		{name: "all_nomatch", world: "webbox", args: "nosuchthing --summary", view: output.AllSummary, names: []string{"nosuchthing"}},
		{name: "all_port_container", world: "webbox", args: "--port 8081 --port 6379 --short", view: output.AllShort, ports: []int{8081, 6379}},
		{name: "all_files", world: "webbox", args: "--file ../../var/lib/dpkg/lock --file nothing-here --short", view: output.AllShort, files: []string{"../../var/lib/dpkg/lock", "nothing-here"}},
		{name: "all_env", world: "webbox", args: "--env", view: output.AllEnv},
		{name: "all_container_id", world: "webbox", args: "--container 3f9a --container expense-manager-api-1 --exact --short", view: output.AllShort,
			containers: []string{"3f9a", "expense-manager-api-1"}, exact: true},
		{name: "all_json", world: "webbox", args: "--json --since 1h", view: output.AllStandard, json: true, since: time.Hour},
		{name: "all_json_verbose", world: "webbox", args: "node --exact --verbose --json", view: output.AllStandard, json: true, verbose: true, names: []string{"node"}, exact: true},
		{name: "all_json_tree", world: "webbox", args: "--pid 33871 --tree --json", view: output.AllTree, json: true, pids: []int{33871}},
		{name: "all_json_env", world: "webbox", args: "--env --json", view: output.AllEnv, json: true},
		{name: "all_json_summary", world: "webbox", args: "--summary --json", view: output.AllSummary, json: true},
		{name: "all_mistyped_json", world: "webbox", args: "ngnix --port 40141 --summary --json", view: output.AllSummary, json: true, names: []string{"ngnix"}, ports: []int{40141}},
		{name: "devbox_summary", world: "devbox", args: "--summary", view: output.AllSummary},
		{name: "devbox_code_short", world: "devbox", args: "code --short", view: output.AllShort, names: []string{"code"}},
		{name: "devbox_json_short", world: "devbox", args: "--container shop --short --json", view: output.AllShort, json: true, containers: []string{"shop"}},
		{name: "devbox_warnings_json", world: "devbox", args: "--warnings --summary --tree --json", view: output.AllSummaryTree, json: true, filter: snapshot.Filter{Warnings: true}},
	}
}

// buildSnapshot is what `witr all` finds on the world for c, and its exit
// code: the targets resolved as resolveAllTargets does, then every result
// checked against the filter, as pipeline.AnalyzeAll does.
func (m *machine) buildSnapshot(c allCase) (model.Snapshot, int) {
	snap := model.Snapshot{CapturedAt: m.now, Hostname: m.w.Hostname, Version: playgroundVersion(repoRoot()), Total: len(m.w.Processes)}
	if init, ok := m.byPID[1]; ok && init.StartedAgo != 0 {
		// The machine started when its PID 1 did (proc.BootTime).
		snap.BootedAt = m.now.Add(-time.Duration(init.StartedAgo) * time.Second)
	}
	if c.since > 0 {
		c.filter.Since = m.now.Add(-c.since)
	}
	f := c.filter
	// As parseAllSpec, each form of a user matches: the name for a uid and the
	// uid for a name, from the world's accounts. The record keeps them as given.
	f.Users = slices.Clone(c.filter.Users)
	for _, u := range c.filter.Users {
		if _, err := strconv.Atoi(u); err == nil {
			for name, uid := range m.w.UIDs {
				if id, err := strconv.ParseUint(u, 10, 32); err == nil && uint32(id) == uid {
					f.Users = append(f.Users, name)
				}
			}
		} else if uid, ok := m.w.UIDs[u]; ok {
			f.Users = append(f.Users, strconv.FormatUint(uint64(uid), 10))
		}
	}
	targeted := len(c.names)+len(c.pids)+len(c.ports)+len(c.files)+len(c.containers) > 0
	if targeted || len(f.Users)+len(f.Sources)+len(f.Parents) > 0 || !f.Since.IsZero() || f.Listening || f.Warnings {
		rec := &model.SnapshotFilters{Names: c.names, PIDs: c.pids, Ports: c.ports, Files: c.files, Containers: c.containers,
			Users: c.filter.Users, Since: f.Since, Listening: f.Listening, Parents: f.Parents, Warnings: f.Warnings}
		rec.Exact = c.exact && len(c.names)+len(c.containers) > 0
		for _, s := range f.Sources {
			rec.Sources = append(rec.Sources, string(s))
		}
		snap.Filters = rec
	}

	rank := map[int]target.Fit{} // how closely a name fits each process
	var allowed map[int]bool
	type containerTarget struct {
		match *model.ContainerMatch
		t     model.Target
	}
	var containers []containerTarget
	fail := func(typ model.TargetType, value, msg string) {
		snap.Errors = append(snap.Errors, model.SnapshotError{Target: &model.Target{Type: typ, Value: value}, Error: msg})
	}
	// missing is fail for a target that nothing answers.
	missing := func(typ model.TargetType, value, msg string) {
		fail(typ, value, msg)
		snap.Errors[len(snap.Errors)-1].Suggestions = hint.Failed(m.line, model.Target{Type: typ, Value: value}, m.hintSystem())
	}
	if targeted {
		allowed = map[int]bool{}
		for _, name := range c.names {
			pids, err := m.resolveName(name, c.exact)
			if err != nil {
				missing(model.TargetName, name, err.Error())
			}
			if !c.exact {
				for _, f := range m.findName(name) {
					if fit, ok := rank[f.PID]; !ok || f.Fit < fit {
						rank[f.PID] = f.Fit
					}
				}
			}
			for _, pid := range pids {
				allowed[pid] = true
			}
		}
		for _, pid := range c.pids {
			if _, ok := m.byPID[pid]; !ok {
				missing(model.TargetPID, strconv.Itoa(pid), fmt.Sprintf("process %d does not exist", pid))
				continue
			}
			allowed[pid] = true
		}
		for _, port := range c.ports {
			pids, err := m.resolvePort(port)
			if err != nil {
				// As with witr --port, a port only a container publishes
				// stands for that container.
				if cm := m.containerByPort(port); cm != nil {
					containers = append(containers, containerTarget{cm, model.Target{Type: model.TargetPort, Value: strconv.Itoa(port)}})
				} else {
					missing(model.TargetPort, strconv.Itoa(port), err.Error())
				}
			}
			for _, pid := range pids {
				allowed[pid] = true
			}
		}
		for _, fl := range c.files {
			pids, err := m.resolveFile(fl)
			if err != nil {
				missing(model.TargetFile, fl, err.Error())
			}
			for _, pid := range pids {
				allowed[pid] = true
			}
		}
		for _, q := range c.containers {
			found := m.resolveContainer(q, c.exact)
			if len(found) == 0 {
				missing(model.TargetContainer, q, fmt.Sprintf("no container found matching %q", q))
			}
			for _, cm := range found {
				containers = append(containers, containerTarget{cm, model.Target{Type: model.TargetContainer, Value: q}})
			}
		}
	}
	// AnalyzeAll: a container none of whose processes is visible.
	for _, ct := range containers {
		n := 0
		for _, p := range m.w.Processes {
			if p.ContainerID != "" && p.ContainerID == ct.match.ID {
				allowed[p.PID] = true
				n++
			}
		}
		if n > 0 {
			continue
		}
		name := ct.match.Name
		if ct.t.Type == model.TargetPort {
			fail(model.TargetPort, ct.t.Value, fmt.Sprintf("port %s is published by container %s, whose processes aren't visible from here; witr --port %s shows the container", ct.t.Value, name, ct.t.Value))
		} else {
			fail(model.TargetContainer, name, fmt.Sprintf("container %s has no process visible from here; witr --container %s shows the container", name, name))
		}
	}

	pids := make([]int, 0, len(m.w.Processes))
	for _, p := range m.w.Processes {
		pids = append(pids, p.PID)
	}
	sort.Ints(pids)
	if c.view != output.AllSummary && c.view != output.AllSummaryTree {
		slices.SortStableFunc(pids, func(a, b int) int { return cmp.Compare(rank[a], rank[b]) })
	}
	shown := 0
	for _, pid := range pids {
		if allowed != nil && !allowed[pid] {
			continue
		}
		shown++
		r := m.analyze(pid, c.verbose && c.view == output.AllStandard, c.view == output.AllTree, model.Target{Type: model.TargetPID, Value: strconv.Itoa(pid)}, nil)
		if !f.Match(r) {
			continue
		}
		// --env: an environment witr can't read is a process not read.
		if c.view == output.AllEnv && r.Process.EnvUnreadable {
			snap.Errors = append(snap.Errors, model.SnapshotError{PID: pid, Command: r.Process.Command, Error: "can't read its environment (insufficient permissions)"})
			continue
		}
		snap.Results = append(snap.Results, r)
	}
	exit := app.ExitOK
	if targeted && shown == 0 {
		exit = app.ExitNotFound
	}
	return snap, exit
}

// ---- helpers ---------------------------------------------------------------

func repoRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found")
		}
		dir = parent
	}
}

func readJSON(path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		panic(err)
	}
}
