package tui

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/reflow/wrap"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/pipeline"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

func (m MainModel) refreshProcesses() tea.Cmd {
	return func() tea.Msg {
		procs, err := proc.ListProcesses()
		if err != nil {
			return err
		}

		selfPID := os.Getpid()
		filteredProcs := make([]model.Process, 0, len(procs))
		for _, p := range procs {
			if p.PID == selfPID {
				continue
			}
			if p.PPID == selfPID && (p.Command == "ps" || strings.HasPrefix(p.Command, "ps ")) {
				continue
			}
			filteredProcs = append(filteredProcs, p)
		}
		return filteredProcs
	}
}

// scanState tracks the scans of one tab's list. Each scan is numbered, so a
// list that comes back after a newer one is shown is dropped rather than shown
// over it, and the refresh tick starts no scan of the tab while one is
// running: a scan of every open file, or of a container runtime that hangs,
// can take longer than the tick.
type scanState struct {
	started int       // number of the latest scan started
	shown   int       // number of the scan whose list is shown
	since   time.Time // when the latest scan started; zero once it's back
}

// showTab switches to tab t, as its number key and its click in the tab bar
// do: its main list takes the focus (on Ports, the port table rather than
// its side table), and a scan of its list starts.
func (m *MainModel) showTab(t tab) tea.Cmd {
	m.activeTab = t
	m.listFocus = focusMain
	if t == tabPorts {
		m.portTable.Focus()
		m.portDetailTable.Blur()
	}
	if t == tabProcesses {
		return nil // the refresh tick keeps it current
	}
	return m.startScan(t)
}

// startScan starts a scan of tab t's list.
func (m *MainModel) startScan(t tab) tea.Cmd {
	s := &m.scans[t]
	s.started++
	s.since = time.Now()
	switch t {
	case tabPorts:
		return refreshPorts(s.started)
	case tabContainers:
		return refreshContainers(s.started)
	case tabLocks:
		return refreshLocks(s.started, m.showAllFiles, m.fileTarget())
	}
	return nil
}

// scanRunning reports whether a scan of tab t's list is running. One started
// more than maxRefreshInterval ago is taken as lost, so it can't stop the tab
// refreshing for good.
func (m MainModel) scanRunning(t tab) bool {
	s := m.scans[t]
	return !s.since.IsZero() && time.Since(s.since) < maxRefreshInterval
}

// scanDone records that scan n of tab t's list is back and reports whether to
// show its list: not when the list of a newer scan is shown already. A scan
// that failed (listed false) has no list to show, so the tab still counts as
// loading until one succeeds.
func (m *MainModel) scanDone(t tab, n int, listed bool) bool {
	s := &m.scans[t]
	if n == s.started {
		s.since = time.Time{}
	}
	if n < s.shown {
		return false
	}
	if listed {
		s.shown = n
	}
	return true
}

// portListMsg is the Ports tab's list as scan n read it, or the error the
// scan ended with.
type portListMsg struct {
	scan  int
	ports []model.OpenPort
	err   error
}

func refreshPorts(n int) tea.Cmd {
	return func() tea.Msg {
		ports, err := proc.ListOpenPorts()
		return portListMsg{scan: n, ports: ports, err: err}
	}
}

// containerListMsg is the Containers tab's list as scan n read it.
type containerListMsg struct {
	scan       int
	containers []*model.ContainerMatch
	missing    error // the runtimes whose containers aren't listed, and why
}

func refreshContainers(n int) tea.Cmd {
	return func() tea.Msg {
		containers, missing := proc.ListAllContainers()
		return containerListMsg{scan: n, containers: containers, missing: missing}
	}
}

// lockListMsg is the Locks tab's list as scan n read it: all says whether it
// includes every open file, so a scan that finishes after the mode changed is
// dropped.
type lockListMsg struct {
	scan    int
	all     bool
	locks   []*model.LockedFile
	holders []*model.LockedFile // the rows of the file witr -i -f was given
	note    string
}

func refreshLocks(n int, all bool, file fileTarget) tea.Cmd {
	return func() tea.Msg {
		locks := proc.ListLockedFiles()
		note := proc.LockNote()
		if all {
			locks = mergeLocksAndOpenFiles(locks, proc.ListAllOpenFiles())
		}
		msg := lockListMsg{scan: n, all: all, locks: locks, note: note}
		if file.arg != "" {
			var err error
			if msg.holders, err = fileHolders(file, locks, all); err != nil {
				msg.note = err.Error()
			}
		}
		return msg
	}
}

// fileTarget is the file witr -i -f was given: arg as given, path the one the
// systems list it under (resolvedPath). The zero value is no file.
type fileTarget struct{ arg, path string }

// fileTarget is the file the Locks tab shows the holders of, if any.
func (m MainModel) fileTarget() fileTarget {
	if !m.exactFile {
		return fileTarget{}
	}
	return m.file
}

// resolveFile finds a file's holders and processSnapshot lists the processes;
// variables for tests.
var (
	resolveFile     = target.ResolveFile
	processSnapshot = proc.SharedProcessSnapshot
)

// fileHolders lists the processes holding file as --file finds them: by the
// file itself, so a container's file at the same path isn't one of theirs,
// and one held by another name, a Unix socket or a named pipe, which the list
// of open files doesn't have, is. A holder's own rows for the file, among
// locks, say how it holds it; one with none there gets a plain row, unless
// the tab shows only locks (all false).
func fileHolders(file fileTarget, locks []*model.LockedFile, all bool) ([]*model.LockedFile, error) {
	pids, err := resolveFile(file.arg)
	if err != nil {
		return nil, err
	}
	names := map[int]string{}
	rows := map[int][]*model.LockedFile{}
	for _, l := range locks {
		names[l.PID] = l.Process
		if samePath(l.Path, file.path) {
			rows[l.PID] = append(rows[l.PID], l)
		}
	}
	var out []*model.LockedFile
	for _, pid := range pids {
		if len(rows[pid]) > 0 {
			out = append(out, rows[pid]...)
			continue
		}
		if !all {
			continue
		}
		if names[pid] == "" {
			if list, err := processSnapshot(); err == nil {
				for _, p := range list {
					names[p.PID] = p.Command
				}
			}
		}
		out = append(out, &model.LockedFile{PID: pid, Process: names[pid], Path: file.path, Type: "OPEN"})
	}
	return out, nil
}

// mergeLocksAndOpenFiles returns the union of locks and open files. When the
// same (pid, path) appears in both, the lock entry wins so the Type column
// surfaces the lock kind (POSIX/FLOCK) and Mode reflects lock access rather
// than the raw fd access mode.
func mergeLocksAndOpenFiles(locks, opens []*model.LockedFile) []*model.LockedFile {
	seen := make(map[string]struct{}, len(locks)+len(opens))
	key := func(l *model.LockedFile) string {
		return fmt.Sprintf("%d\x00%s", l.PID, l.Path)
	}

	merged := make([]*model.LockedFile, 0, len(locks)+len(opens))
	for _, l := range locks {
		merged = append(merged, l)
		seen[key(l)] = struct{}{}
	}
	for _, o := range opens {
		if _, dup := seen[key(o)]; dup {
			continue
		}
		merged = append(merged, o)
	}
	return merged
}

// fetchContainerDetail mirrors `witr -c <name> --verbose`: enrich the match,
// try the host-visible PID path through the normal pipeline, fall back to
// returning the bare ContainerMatch for the runtime-info render.
func (m MainModel) fetchContainerDetail(listed *model.ContainerMatch) tea.Cmd {
	// The command enriches a copy, which the reply carries: the list's own
	// container is drawn, sorted and searched on the UI goroutine meanwhile.
	c := *listed
	match := &c
	return func() tea.Msg {
		enrichContainer(match)
		pid := proc.ResolveContainerHostPID(match.Runtime, match.ID)
		if pid > 0 && proc.PIDBelongsToContainer(pid, match.ID) {
			res, err := pipeline.AnalyzePID(pipeline.AnalyzeConfig{
				PID:     pid,
				Verbose: true,
				Tree:    true,
			})
			if err == nil {
				res.Process.Container = output.FormatContainerLine(match)
				if len(res.Ancestry) > 0 {
					res.Ancestry[len(res.Ancestry)-1].Container = res.Process.Container
				}
				return res
			}
		}
		return match
	}
}

// enrichContainer fills in a container's details. A variable for tests.
var enrichContainer = proc.EnrichContainer

func (m MainModel) fetchTree(p model.Process) tea.Cmd {
	return func() tea.Msg {
		res, err := pipeline.AnalyzePID(pipeline.AnalyzeConfig{
			PID:                  p.PID,
			Verbose:              false,
			Tree:                 true,
			SkipContainerDetails: true,
		})
		if err != nil {
			return treeMsg(model.Result{
				Process: p,
			})
		}
		return treeMsg(res)
	}
}

// fetchPortOwnerDetail opens what explains a port's owner: the container
// whose port it publishes (docker-proxy, Docker Desktop), as --port does, or
// else the process itself, analysed for the port as --port does (launchd's
// socket-activated jobs).
func (m MainModel) fetchPortOwnerDetail(pid, port int) tea.Cmd {
	return func() tea.Msg {
		if match, _, _ := proc.PublishedContainer(port, []int{pid}); match != nil {
			return m.fetchContainerDetail(match)()
		}
		return analyzeDetail(pid, model.Target{Type: model.TargetPort, Value: strconv.Itoa(port)})
	}
}

// resolvePublishingContainer finds the container publishing a host port.
var resolvePublishingContainer = proc.ResolveContainerByPort

// fetchPublishingContainer opens the container publishing a port whose owning
// process isn't visible (Docker Desktop holds published ports out of sight),
// as --port does.
func (m MainModel) fetchPublishingContainer(port int, proto string) tea.Cmd {
	return func() tea.Msg {
		match, err := resolvePublishingContainer(port, proto)
		if match != nil {
			return m.fetchContainerDetail(match)()
		}
		var denied *proc.RuntimeDeniedError
		if err != nil && !errors.As(err, &denied) {
			return fmt.Errorf("port %d: can't tell which container publishes it: %w", port, err)
		}
		if ownersHidden() {
			return fmt.Errorf("port %d: the process holding it isn't visible; %s may show it", port, moreAccess())
		}
		return fmt.Errorf("port %d: no process on this system holds it", port)
	}
}

// openPort opens the selected port, as Enter and a double click do: its owner
// when it has one, else the owners' pane, to pick one from.
func (m MainModel) openPort() (MainModel, tea.Cmd) {
	if len(m.portDetailTable.Rows()) == 1 {
		if opened, cmd, ok := m.openPortOwner(); ok {
			return opened, cmd
		}
	}
	m.listFocus = focusSide
	m.portTable.Blur()
	m.portDetailTable.Focus()
	return m, nil
}

// openPortOwner opens the selected owner row of the selected port. The row of
// an owner that isn't visible ("-") opens the container publishing the port,
// if any. ok is false when the row has nothing to open.
func (m MainModel) openPortOwner() (MainModel, tea.Cmd, bool) {
	row := m.portDetailTable.SelectedRow()
	if len(row) == 0 {
		return m, nil, false
	}
	var fetch tea.Cmd
	pid := 0
	fmt.Sscanf(row[0], "%d", &pid)
	port := m.selectedPortNumber()
	switch {
	case pid > 0:
		fetch = m.fetchPortOwnerDetail(pid, port)
	case strings.TrimSpace(row[0]) == "-" && port > 0:
		fetch = m.fetchPublishingContainer(port, m.selectedPortProtocol())
	default:
		return m, nil, false
	}
	cmd := m.openDetail(fetch)
	return m, cmd, true
}

// detailReply is what a detail request read: the process's report
// (model.Result), the container (*model.ContainerMatch), or the error the read
// ended with. req is the number of the request.
type detailReply struct {
	req int
	msg tea.Msg
}

// requestDetail numbers a read for the detail view. Only the reply to the
// latest request is shown, and only while the detail view is open: a reply
// for a process the user has since left, or one a reload after an action has
// overtaken, is dropped.
func (m *MainModel) requestDetail(fetch tea.Cmd) tea.Cmd {
	m.detailReq++
	req := m.detailReq
	return func() tea.Msg { return detailReply{req: req, msg: fetch()} }
}

// openDetail opens the detail view on what fetch reads. Until the reply comes
// the view says it's loading; it never shows the process opened before.
func (m *MainModel) openDetail(fetch tea.Cmd) tea.Cmd {
	m.state = stateDetail
	m.selectedDetail = nil
	m.selectedContainer = nil
	m.detailFocus = focusDetail
	m.viewport.GotoTop()
	m.envViewport.GotoTop()
	return m.requestDetail(fetch)
}

// closeDetail leaves the detail view for the list it was opened from.
func (m *MainModel) closeDetail() {
	m.state = stateList
	m.selectedDetail = nil
	m.selectedContainer = nil
	m.detailFocus = focusDetail
}

// envFocused reports whether the keys scroll a process detail's environment
// pane. A container's detail has only the one pane.
func (m MainModel) envFocused() bool {
	return m.detailFocus == focusEnv && m.selectedContainer == nil
}

// selectedPortProtocol returns the protocol family of the selected Ports-tab
// row ("tcp" or "udp"), or "".
func (m MainModel) selectedPortProtocol() string {
	if row := m.portTable.SelectedRow(); len(row) > 1 {
		return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(row[1])), "6")
	}
	return ""
}

// selectedPortNumber returns the port of the selected Ports-tab row, or 0.
func (m MainModel) selectedPortNumber() int {
	port := 0
	if row := m.portTable.SelectedRow(); len(row) > 0 {
		fmt.Sscanf(row[0], "%d", &port)
	}
	return port
}

func (m MainModel) fetchProcessDetail(pid int) tea.Cmd {
	return func() tea.Msg { return analyzeDetail(pid, model.Target{}) }
}

// analyzeDetail is the detail view's analysis of pid, for target when the
// process was opened as the answer to one.
func analyzeDetail(pid int, target model.Target) tea.Msg {
	res, err := pipeline.AnalyzePID(pipeline.AnalyzeConfig{
		PID:     pid,
		Verbose: true,
		Tree:    true,
		Target:  target,
	})
	if err != nil {
		return err
	}
	return res
}

type processSorter struct {
	procs []model.Process
	keys  []string // pre-computed lowercase keys (nil for non-string sorts)
	col   string
	desc  bool
}

func (s processSorter) Len() int { return len(s.procs) }

func (s processSorter) Swap(i, j int) {
	s.procs[i], s.procs[j] = s.procs[j], s.procs[i]
	if s.keys != nil {
		s.keys[i], s.keys[j] = s.keys[j], s.keys[i]
	}
}

func (s processSorter) Less(i, j int) bool {
	var n int
	switch s.col {
	case "pid":
		n = cmp.Compare(s.procs[i].PID, s.procs[j].PID)
	case "name", "user":
		n = cmp.Compare(s.keys[i], s.keys[j])
	case "cpu":
		n = cmp.Compare(s.procs[i].CPUPercent, s.procs[j].CPUPercent)
	case "time":
		n = cmp.Compare(s.procs[i].StartedAt.UnixNano(), s.procs[j].StartedAt.UnixNano())
	default: // "mem"
		n = cmp.Compare(s.procs[i].MemoryRSS, s.procs[j].MemoryRSS)
	}
	if n == 0 {
		n = cmp.Compare(s.procs[i].PID, s.procs[j].PID)
	}
	if s.desc {
		return n > 0
	}
	return n < 0
}

func (m *MainModel) sortProcesses() {
	s := processSorter{
		procs: m.processes,
		col:   m.sortCol,
		desc:  m.sortDesc,
	}

	if m.sortCol == "name" || m.sortCol == "user" {
		s.keys = make([]string, len(m.processes))
		for i := range m.processes {
			if m.sortCol == "name" {
				s.keys[i] = strings.ToLower(m.processes[i].Command)
			} else {
				s.keys[i] = strings.ToLower(m.processes[i].User)
			}
		}
	}

	sort.Stable(s)
}

// selectedPID returns the PID of the selected process. PID 0 is a valid
// selection (FreeBSD's kernel), so ok says whether there is one.
func (m MainModel) selectedPID() (pid int, ok bool) {
	if i := m.table.Cursor(); i >= 0 && i < len(m.filtered) && i < len(m.table.Rows()) {
		return m.filtered[i].PID, true
	}
	return 0, false
}

// treeStale says the tree pane doesn't show the selected process: the
// selection moved and its tree hasn't arrived yet.
func (m MainModel) treeStale() bool {
	pid, ok := m.selectedPID()
	return ok && (!m.treeLoaded || pid != m.treeTargetPID)
}

// selectPID moves the cursor to pid's row, if it is listed.
func (m *MainModel) selectPID(pid int) bool {
	i := slices.IndexFunc(m.filtered, func(p model.Process) bool { return p.PID == pid })
	if i < 0 {
		return false
	}
	m.table.SetCursor(i)
	return true
}

// resortProcesses re-sorts the list after the sort column or direction
// changed. The selected process stays selected: the cursor follows it to its
// new row rather than staying on the row number.
func (m *MainModel) resortProcesses() {
	pid, ok := m.selectedPID()
	cols := m.table.Columns()
	newCols := m.getColumns()
	for i := range cols {
		if i < len(newCols) {
			newCols[i].Width = cols[i].Width
		}
	}
	m.table.SetColumns(newCols)
	m.sortProcesses()
	m.filterProcesses()
	if ok {
		m.selectPID(pid)
	}
}

// sortPorts orders the ports by the sort column. Rows that tie on it (one
// listener's IPv4 and IPv6 sockets share a port) are ordered by the rest of
// the row, so they keep their places from one refresh to the next.
func (m *MainModel) sortPorts() {
	slices.SortStableFunc(m.ports, func(a, b model.OpenPort) int {
		n := comparePorts(a, b, m.sortPortCol)
		if m.sortPortDesc {
			return -n
		}
		return n
	})
}

// comparePorts orders two ports by the given column, ascending, then by port,
// protocol, address, state and PID. Unknown columns sort by port.
func comparePorts(a, b model.OpenPort, col string) int {
	n := 0
	switch col {
	case "proto":
		n = cmp.Compare(strings.ToLower(a.Protocol), strings.ToLower(b.Protocol))
	case "addr":
		n = cmp.Compare(strings.ToLower(a.Address), strings.ToLower(b.Address))
	case "state":
		n = cmp.Compare(strings.ToLower(a.State), strings.ToLower(b.State))
	}
	return cmp.Or(n,
		cmp.Compare(a.Port, b.Port),
		cmp.Compare(strings.ToLower(a.Protocol), strings.ToLower(b.Protocol)),
		cmp.Compare(strings.ToLower(a.Address), strings.ToLower(b.Address)),
		cmp.Compare(strings.ToLower(a.State), strings.ToLower(b.State)),
		cmp.Compare(a.PID, b.PID))
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
		if exp >= 5 { //avoid index out of range
			break
		}
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// searchWords splits what a search box holds into the words a row must have.
func searchWords(search string) []string {
	return strings.Fields(strings.ToLower(search))
}

// hasWords reports whether each of words, as searchWords gives them, is in one
// of fields, in any order: "python 8000" finds "python3 -m http.server 8000".
// No words match everything.
func hasWords(words []string, fields ...string) bool {
	if len(words) == 0 {
		return true
	}
	for i, f := range fields {
		fields[i] = strings.ToLower(f)
	}
	for _, w := range words {
		if !slices.ContainsFunc(fields, func(f string) bool { return strings.Contains(f, w) }) {
			return false
		}
	}
	return true
}

// processMatches reports whether p has every one of words in its command, PID,
// user or full command line.
func processMatches(p model.Process, words []string) bool {
	return hasWords(words, p.Command, strconv.Itoa(p.PID), p.User, p.Cmdline)
}

// namedExactly reports whether command, a process's name, matches name the
// way `witr -x <name>` matches names (internal/target's ResolveName): ignoring
// case; on Linux also cut at the 15 characters ps and top show of a longer
// name; and on Windows also with ".exe" added, as typing "notepad" at a
// prompt runs notepad.exe.
func namedExactly(command, name string) bool {
	cut := commLen[runtime.GOOS]
	return strings.EqualFold(command, name) ||
		cut > 0 && len(command) > cut && strings.EqualFold(command[:cut], name) ||
		runtime.GOOS == "windows" && strings.EqualFold(command, name+".exe")
}

// exactMatch is how witr -x <name> picks among procs: by name, or, when no
// process has that name, by a whole argument of its command line, leaving out
// witr's own ancestors there, whose command lines hold witr's arguments.
func exactMatch(procs []model.Process, name string) func(model.Process) bool {
	if slices.ContainsFunc(procs, func(p model.Process) bool { return namedExactly(p.Command, name) }) {
		return func(p model.Process) bool { return namedExactly(p.Command, name) }
	}
	ancestors := witrAncestors()
	name = strings.ToLower(name)
	return func(p model.Process) bool {
		cmdline := strings.ToLower(p.Cmdline)
		return !ancestors[p.PID] && (target.MatchesExactToken(cmdline, name) ||
			runtime.GOOS == "windows" && target.MatchesExactToken(cmdline, name+".exe"))
	}
}

// commLen is the longest name the system keeps of a process, where ps, top
// and pgrep show it cut: Linux's TASK_COMM_LEN - 1, FreeBSD's MAXCOMLEN.
var commLen = map[string]int{"linux": 15, "freebsd": 19}

// pathIsName is whether a name lookup matches a program's whole path. A
// variable for tests.
var pathIsName = runtime.GOOS == "darwin"

// nameMatch returns the index of the first process named name (ignoring
// case), or else of the first whose name contains it, or -1.
func nameMatch(procs []model.Process, name string) int {
	if i := slices.IndexFunc(procs, func(p model.Process) bool { return strings.EqualFold(p.Command, name) }); i >= 0 {
		return i
	}
	lower := strings.ToLower(name)
	return slices.IndexFunc(procs, func(p model.Process) bool { return nameHolds(p, lower) })
}

// nameHolds reports whether a process's own name contains lower, as the CLI's
// name lookup asks.
func nameHolds(p model.Process, lower string) bool {
	return strings.Contains(target.OwnName(strings.ToLower(p.Command)), lower)
}

// namedProcess is the process `witr -i <name>` opens on, among shown: the one
// `witr <name>` explains, which started the other matches of its program
// (target.GroupMatches). When several programs match it is the first one's,
// as nameMatch picks, by command line only when no process has the name. On
// macOS a program's whole path counts as its name, as the CLI matches what ps
// calls it. all is every process, for what started each.
func namedProcess(shown, all []model.Process, name string) (int, bool) {
	lower := strings.ToLower(name)
	named := func(p model.Process) bool {
		return nameHolds(p, lower) || pathIsName && strings.Contains(strings.ToLower(p.Exe), lower)
	}
	first := nameMatch(shown, name)
	if first < 0 {
		first = slices.IndexFunc(shown, named)
	}
	if first < 0 {
		named = func(p model.Process) bool {
			return p.PID != os.Getpid() && !witrAncestors()[p.PID] && strings.Contains(strings.ToLower(p.Cmdline), lower)
		}
		if first = slices.IndexFunc(shown, named); first < 0 {
			return 0, false
		}
	}
	var pids []int
	for _, p := range shown {
		if named(p) {
			pids = append(pids, p.PID)
		}
	}
	groups := target.GroupMatches(pids, name, all, func(pid int) string {
		if i := slices.IndexFunc(all, func(p model.Process) bool { return p.PID == pid }); i >= 0 {
			return all[i].Cmdline
		}
		return ""
	})
	isFirst := func(p model.Process) bool { return p.PID == shown[first].PID }
	for _, g := range groups {
		if isFirst(g.Process) || slices.ContainsFunc(g.Under, isFirst) {
			return g.Process.PID, true
		}
	}
	return groups[0].Process.PID, true
}

func (m *MainModel) filterProcesses() {
	filter := strings.ToLower(m.input.Value())
	var rows []table.Row

	cols := m.table.Columns()
	colWidth := func(i int) int {
		if i < len(cols) {
			return cols[i].Width
		}
		return 20
	}
	nameWidth := colWidth(2)
	cmdlineWidth := colWidth(6)

	words := searchWords(filter)
	matches := func(p model.Process) bool { return processMatches(p, words) }
	if m.exactName && filter != "" {
		matches = exactMatch(m.processes, filter)
	}
	m.filtered = nil
	for _, p := range m.processes {
		match := matches(p) || m.namedPID != 0 && p.PID == m.namedPID

		if match {
			m.filtered = append(m.filtered, p)
			startedStr := p.StartedAt.Local().Format("Jan 02 15:04:05")
			if p.StartedAt.IsZero() {
				startedStr = ""
			}

			row := table.Row{
				fmt.Sprintf("%8d", p.PID),
				output.SanitizeTerminalLine(p.User),
				truncateMiddle(output.SanitizeTerminalLine(p.Command), nameWidth),
				fmt.Sprintf("%9s", fmt.Sprintf("%.1f%%", p.CPUPercent)),
				fmt.Sprintf("%16s", fmt.Sprintf("%s (%.1f%%)", formatBytes(p.MemoryRSS), p.MemoryPercent)),
				startedStr,
			}
			if m.showCmdCol {
				row = append(row, truncateMiddle(output.SanitizeTerminalLine(p.Cmdline), cmdlineWidth))
			}
			rows = append(rows, row)
		}
	}
	m.table.SetRows(rows)
	if len(m.filtered) == 0 {
		// No process is selected, so the tree pane can't show one: a row of
		// the last tree would open a process that isn't listed.
		m.clearTree()
		m.treeLoaded = false
	}
}

// cellPadding is the room a table cell takes beyond its column's width: the
// header and cell styles pad it by one column on each side.
const cellPadding = 2

// colMin names a column and the narrowest fitColumns may make it.
type colMin struct{ col, min int }

// tableWidth is the width a table's shown columns take, padding included.
// The table skips a column of width 0.
func tableWidth(cols []table.Column) int {
	w := 0
	for _, c := range cols {
		if c.Width > 0 {
			w += c.Width + cellPadding
		}
	}
	return w
}

// fitColumns fits cols into a table width wide, so the header never wraps
// and rows aren't cut. When the columns are too wide, those in shrink narrow
// to their minimums, one after another, and then those in hide are hidden,
// one after another. Room left over goes back to the shrunk columns, in the
// same order, up to their widths before, and then to the flex column (-1 for
// none). A width too narrow for what can't shrink or hide cuts the rows.
func fitColumns(cols []table.Column, width, flex int, shrink []colMin, hide []int) {
	before := make([]int, len(cols))
	for i, c := range cols {
		before[i] = c.Width
	}
	over := tableWidth(cols) - width
	for _, s := range shrink {
		if cut := min(over, cols[s.col].Width-s.min); cut > 0 {
			cols[s.col].Width -= cut
			over -= cut
		}
	}
	for _, i := range hide {
		if over > 0 && cols[i].Width > 0 {
			over -= cols[i].Width + cellPadding
			cols[i].Width = 0
		}
	}
	for _, s := range shrink {
		if give := min(-over, before[s.col]-cols[s.col].Width); cols[s.col].Width > 0 && give > 0 {
			cols[s.col].Width += give
			over += give
		}
	}
	if flex >= 0 && over < 0 && cols[flex].Width > 0 {
		cols[flex].Width -= over
	}
}

func centerHeader(title string, width int) string {
	w := lipgloss.Width(title)
	if w >= width {
		return title
	}
	pad := width - w
	left := pad / 2
	return strings.Repeat(" ", left) + title
}

func (m *MainModel) getColumns() []table.Column {
	cols := []table.Column{
		{Title: "PID", Width: 8},
		{Title: "User", Width: 12},
		{Title: "Name", Width: 20},
		{Title: "Avg CPU", Width: 9},
		{Title: "Mem", Width: 16},
		{Title: "Started", Width: 19},
	}
	if m.showCmdCol {
		cols = append(cols, table.Column{Title: "Command", Width: 50})
	}

	addArrow := func(idx int, key string) {
		if idx < len(cols) && m.sortCol == key {
			if m.sortDesc {
				cols[idx].Title += " ↓"
			} else {
				cols[idx].Title += " ↑"
			}
		}
	}

	addArrow(0, "pid")
	addArrow(1, "user")
	addArrow(2, "name")
	addArrow(3, "cpu")
	addArrow(4, "mem")
	addArrow(5, "time")

	// Center-align numeric column headers
	for _, idx := range []int{0, 3, 4} {
		if idx < len(cols) {
			cols[idx].Title = centerHeader(cols[idx].Title, cols[idx].Width)
		}
	}

	return cols
}

func (m *MainModel) getPortColumns() []table.Column {
	cols := []table.Column{
		{Title: "Port", Width: 6},
		{Title: "Protocol", Width: 10},
		{Title: "Address", Width: 30},
		{Title: "State", Width: 20},
	}

	addArrow := func(idx int, key string) {
		if m.sortPortCol == key {
			if m.sortPortDesc {
				cols[idx].Title += " ↓"
			} else {
				cols[idx].Title += " ↑"
			}
		}
	}

	addArrow(0, "port")
	addArrow(1, "proto")
	addArrow(2, "addr")
	addArrow(3, "state")

	// Center-align the Port column header
	cols[0].Title = centerHeader(cols[0].Title, cols[0].Width)

	return cols
}

// rowKey identifies a table row by its cells, spaces trimmed.
func rowKey(row table.Row) string {
	cells := make([]string, len(row))
	for i, c := range row {
		cells[i] = strings.TrimSpace(c)
	}
	return strings.Join(cells, "\x00")
}

// setRowsKeepingSelection replaces t's rows and keeps the selected row
// selected wherever it moved to, by key: among rows that are alike (one file
// open twice), the same one of them. A row that is gone leaves the cursor
// where it was.
func setRowsKeepingSelection(t *table.Model, rows []table.Row, key func(table.Row) string) {
	selected := t.SelectedRow()
	var want string
	alike := 0 // rows like the selected one above it
	if len(selected) > 0 {
		want = key(selected)
		for _, r := range t.Rows()[:t.Cursor()] {
			if key(r) == want {
				alike++
			}
		}
	}
	t.SetRows(rows)
	if t.Cursor() < 0 {
		t.SetCursor(0)
	}
	if len(selected) == 0 {
		return
	}
	at := -1
	for i, r := range rows {
		if key(r) == want {
			at = i
			if alike--; alike < 0 {
				break
			}
		}
	}
	if at >= 0 {
		t.SetCursor(at)
	}
}

// showsAllSockets reports whether the port list shows every socket rather
// than the listeners only: when toggled with a, or for an exact port (-i
// --port) that has no listener, such as a UDP socket Windows doesn't count
// as one, whose sockets --port finds all the same.
func (m *MainModel) showsAllSockets() bool {
	if m.showAllPorts {
		return true
	}
	if !m.exactPort {
		return false
	}
	filter := strings.TrimSpace(m.portInput.Value())
	for _, p := range m.ports {
		if strconv.Itoa(p.Port) == filter && p.Listening() {
			return false
		}
	}
	return true
}

func (m *MainModel) updatePortTable() {
	m.sortPorts()
	showAll := m.showsAllSockets()

	var rows []table.Row
	filter := m.portInput.Value()
	words := searchWords(filter)
	seen := make(map[string]bool)

	existingCols := m.portTable.Columns()
	newCols := m.getPortColumns()
	for i := range existingCols {
		if i < len(newCols) {
			newCols[i].Width = existingCols[i].Width
		}
	}
	m.portTable.SetColumns(newCols)

	procMap := make(map[int]model.Process)
	for _, p := range m.processes {
		procMap[p.PID] = p
	}

	for _, p := range m.ports {
		match := false
		if filter == "" {
			match = true
		} else if m.exactPort {
			match = strconv.Itoa(p.Port) == filter
		} else {
			match = hasWords(words, strconv.Itoa(p.Port), p.Protocol, p.Address, p.State)
		}

		if match {
			if !showAll && !p.Listening() {
				continue
			}

			key := fmt.Sprintf("%d|%s|%s|%s", p.Port, p.Protocol, p.Address, p.State)

			if !seen[key] {
				seen[key] = true
				rows = append(rows, table.Row{
					fmt.Sprintf("%6d", p.Port),
					p.Protocol,
					p.Address,
					p.State,
				})
			}
		}
	}

	setRowsKeepingSelection(&m.portTable, rows, rowKey)
	m.updatePortDetailsWithMap(procMap)
}

func (m *MainModel) updatePortDetails() {
	procMap := make(map[int]model.Process, len(m.processes))
	for _, p := range m.processes {
		procMap[p.PID] = p
	}
	m.updatePortDetailsWithMap(procMap)
}

func (m *MainModel) updatePortDetailsWithMap(procMap map[int]model.Process) {
	selected := m.portTable.SelectedRow()
	if len(selected) < 4 {
		m.portDetailTable.SetRows(nil)
		return
	}

	portStr := strings.TrimSpace(selected[0])
	protocol := selected[1]
	address := selected[2]
	state := selected[3]

	port, _ := strconv.Atoi(portStr)

	var rows []table.Row
	seen := make(map[int]bool)
	showAll := m.showsAllSockets()

	for _, p := range m.ports {
		if !showAll && !p.Listening() {
			continue
		}
		if p.Port == port && p.Protocol == protocol && p.Address == address && p.State == state {
			if !seen[p.PID] {
				seen[p.PID] = true
				if proc, ok := procMap[p.PID]; ok {
					cmd := output.SanitizeTerminalLine(proc.Cmdline)
					cols := m.portDetailTable.Columns()
					if len(cols) > 3 {
						width := cols[3].Width
						if width > 3 {
							cmd = ansi.Truncate(cmd, width, "...")
						}
					}
					rows = append(rows, table.Row{
						fmt.Sprintf("%8d", proc.PID),
						output.SanitizeTerminalLine(proc.User),
						output.SanitizeTerminalLine(proc.Command),
						cmd,
					})
				} else if p.PID == 0 {
					user, note := "-", "owning process not visible"
					if p.User != "" {
						user = output.SanitizeTerminalLine(p.User)
					}
					if ownersHidden() {
						note = moreAccess() + " may show it"
					}
					rows = append(rows, table.Row{
						fmt.Sprintf("%8s", "-"),
						user,
						"(unknown)",
						note,
					})
				} else {
					rows = append(rows, table.Row{
						fmt.Sprintf("%8d", p.PID),
						"???",
						"???",
						"???",
					})
				}
			}
		}
	}
	// A refresh keeps the selected owner of the same port selected; another
	// port starts at its first owner.
	if key := rowKey(selected); key == m.portDetailKey {
		setRowsKeepingSelection(&m.portDetailTable, rows, func(r table.Row) string { return strings.TrimSpace(r[0]) })
	} else {
		m.portDetailKey = key
		m.portDetailTable.SetRows(rows)
		if len(rows) > 0 {
			m.portDetailTable.SetCursor(0)
		}
	}
}

func (m *MainModel) updateDetailViewport() {
	var b strings.Builder
	switch {
	case m.selectedDetail != nil:
		// Process detail shares space with the env pane on the right.
		if m.width > 6 {
			availableWidth := m.width - 6
			detailViewWidth := int(float64(availableWidth) * detailPaneRatio)
			m.viewport.SetWidth(max(1, detailViewWidth-4))
		}
		output.RenderStandard(&b, *m.selectedDetail, !noColor, true)
	case m.selectedContainer != nil:
		// Container detail occupies the full width — no env pane to share with.
		if w := m.width - 6; w > 0 {
			m.viewport.SetWidth(w)
		}
		label := "container " + m.selectedContainer.Name
		output.RenderContainerFallback(&b, label, m.selectedContainer, source.ContainerWarnings(m.selectedContainer), source.ContainerNotes(m.selectedContainer), !noColor, true)
	default:
		return
	}

	content := b.String()
	if m.viewport.Width() > 0 {
		content = wrap.String(content, m.viewport.Width())
	}
	m.viewport.SetContent(content)
}

func (m *MainModel) updateEnvViewport() {
	if m.selectedDetail == nil {
		return
	}
	res := *m.selectedDetail
	var b strings.Builder

	if len(res.Process.Env) > 0 {
		for _, env := range res.Process.Env {
			fmt.Fprintf(&b, "%s\n", output.SanitizeTerminalLine(env))
		}
	} else {
		// An environment witr can't read is not an empty one.
		msg := "No environment variables found."
		switch {
		case res.Process.EnvUnreadable:
			msg = "Can't read the environment (insufficient permissions)."
		case res.Process.EnvHidden != "":
			msg = "Can't read the environment: " + res.Process.EnvHidden + "."
		}
		dimStyle := lipgloss.NewStyle().Foreground(colorMuted).Faint(basicColors)
		fmt.Fprintf(&b, "%s\n", dimStyle.Render(msg))
	}

	content := b.String()
	if m.envViewport.Width() > 0 {
		content = wrap.String(content, m.envViewport.Width())
	}
	m.envViewport.SetContent(content)
}

// clearTree empties the tree pane: no row of it maps to a process.
func (m *MainModel) clearTree() {
	m.treeViewport.SetContent("")
	m.treePIDs = nil
	m.treeRows = nil
	m.treeTop = 0
	m.treeCursor = 0
	m.treeResult = nil
	m.treeAncestry = nil
	m.treeTargetPID = 0
}

func (m *MainModel) updateTreeViewport(res model.Result) {
	m.treeLoaded = true
	if len(res.Ancestry) == 0 && res.Process.PID == 0 {
		m.clearTree()
		return
	}

	ancestry := res.Ancestry
	if len(ancestry) == 0 {
		if res.Process.PID > 0 {
			ancestry = []model.Process{res.Process}
		}
	}

	isRefresh := m.treeTargetPID == res.Process.PID

	resCopy := res
	m.treeResult = &resCopy
	m.treeAncestry = ancestry
	m.treeTargetPID = res.Process.PID

	// Build the flat PID list: ancestry then children (max 10)
	var newPIDs []int
	for _, p := range ancestry {
		newPIDs = append(newPIDs, p.PID)
	}
	childLimit := 10
	if len(res.Children) < childLimit {
		childLimit = len(res.Children)
	}
	for i := 0; i < childLimit; i++ {
		newPIDs = append(newPIDs, res.Children[i].PID)
	}

	// Preserve cursor position only on periodic refresh of the same process
	restored := false
	if isRefresh {
		oldCursor := m.treeCursor
		oldPID := 0
		if oldCursor >= 0 && oldCursor < len(m.treePIDs) {
			oldPID = m.treePIDs[oldCursor]
		}
		if oldPID > 0 {
			for i, pid := range newPIDs {
				if pid == oldPID {
					m.treeCursor = i
					restored = true
					break
				}
			}
		}
	}
	m.treePIDs = newPIDs

	if !restored {
		if len(ancestry) > 0 {
			m.treeCursor = len(ancestry) - 1
		} else {
			m.treeCursor = 0
		}
	}

	m.renderTreeContent(res, ancestry)
	// A refresh keeps the pane where it was scrolled; another process's tree
	// opens at its top, with the highlighted process in view.
	if !isRefresh {
		m.treeViewport.GotoTop()
		m.showTreeCursor()
	}
}

// stepTree moves through the tree pane steps rows down (up when negative),
// as that many arrow presses would. The highlight moves from process to
// process and stays in view; past the last one the pane scrolls on through
// the command below it, and back up before the highlight moves again.
func (m *MainModel) stepTree(steps int) {
	cursor := m.treeCursor
	for ; steps > 0; steps-- {
		if m.treeCursor < len(m.treePIDs)-1 {
			m.treeCursor++
			m.showTreeCursor()
		} else {
			m.treeViewport.ScrollDown(1)
		}
	}
	for ; steps < 0; steps++ {
		if m.treeViewport.YOffset() > m.treeEnd() {
			m.treeViewport.ScrollUp(1)
		} else if m.treeCursor > 0 {
			m.treeCursor--
			m.showTreeCursor()
		}
	}
	if m.treeCursor != cursor {
		m.rerenderTree()
	}
}

// treeLine is the pane line of the tree's process idx, or -1. The lines of
// m.treeRows start at line m.treeTop, below the Source line and the
// "Ancestry Tree:" label.
func (m MainModel) treeLine(idx int) int {
	if i := slices.Index(m.treeRows, idx); i >= 0 {
		return i + m.treeTop
	}
	return -1
}

// treeEnd is the pane's offset with the tree's last line at its foot: below
// it is only the command.
func (m MainModel) treeEnd() int {
	return max(0, m.treeTop+len(m.treeRows)-m.treeViewport.Height())
}

// showTreeCursor scrolls the tree pane as little as it takes to show the
// highlighted process, and the lines above the tree too for the first one.
func (m *MainModel) showTreeCursor() {
	line := m.treeLine(m.treeCursor)
	if line < 0 {
		return
	}
	top := line
	if m.treeCursor == 0 {
		top = 0
	}
	switch vp := &m.treeViewport; {
	case top < vp.YOffset():
		vp.SetYOffset(top)
	case line >= vp.YOffset()+vp.Height():
		vp.SetYOffset(line - vp.Height() + 1)
	}
}

// rerenderTree re-renders the tree viewport with the current cursor position.
func (m *MainModel) rerenderTree() {
	if m.treeResult == nil {
		return
	}
	m.renderTreeContent(*m.treeResult, m.treeAncestry)
}

func (m *MainModel) renderTreeContent(res model.Result, ancestry []model.Process) {
	var b strings.Builder

	magenta := lipgloss.NewStyle().Foreground(colorTreeConn)
	green := lipgloss.NewStyle().Foreground(colorTreeTarget)
	highlight := lipgloss.NewStyle().
		Background(colorSelectBg).
		Foreground(colorSelectFg).
		Reverse(basicColors)
	dim := lipgloss.NewStyle().Foreground(colorMuted).Faint(basicColors)
	sectionLabel := lipgloss.NewStyle().Foreground(colorSectionLabel).Bold(true)

	// Each line of the tree takes one row of the pane, as m.treeRows maps
	// them for clicks: a line too wide for the pane is cut, not wrapped onto
	// the rows below.
	width := m.treeViewport.Width()
	line := func(s string) {
		if width > 0 {
			s = truncate(s, width)
		}
		b.WriteString(s)
		b.WriteByte('\n')
	}
	// label names p on a line that starts with prefix columns of indent and
	// connector. A name too long for the line is shortened, so the PID stays
	// in view.
	label := func(p model.Process, prefix int) string {
		name := output.SanitizeTerminalLine(output.ChainName(p))
		pid := fmt.Sprintf(" (pid %d)", p.PID)
		if room := width - prefix - ansi.StringWidth(pid); width > 0 && room >= 2 && ansi.StringWidth(name) > room {
			name = truncate(name, room)
		}
		return name + pid
	}

	// What manages the process comes first, where children don't push it out
	// of view, and wraps to be read whole in a narrow pane. A process that
	// couldn't be analysed has no source.
	if res.Source.Type != "" {
		source := sectionLabel.Render("Source:") + " " + output.SanitizeTerminalLine(output.SourceName(res.Source))
		if width > 0 {
			source = ansi.Wrap(source, width, "")
		}
		b.WriteString(source + "\n\n")
	}
	line(sectionLabel.Render("Ancestry Tree:"))
	m.treeTop = strings.Count(b.String(), "\n")

	var rows []int
	if len(ancestry) == 0 {
		line("  " + dim.Render("No ancestry found"))
		rows = append(rows, -1)
	}

	idx := 0
	depth := 0
	branch := func() string {
		prefix := ""
		if depth > 0 {
			prefix = strings.Repeat("  ", depth) + magenta.Render("└─") + " "
		}
		depth++
		return prefix
	}
	for i, proc := range ancestry {
		if gap := output.ParentGap(ancestry, i); gap != "" {
			line(branch() + dim.Render(gap))
			rows = append(rows, -1)
		}
		prefix := branch()

		text := label(proc, ansi.StringWidth(prefix))
		if idx == m.treeCursor {
			text = highlight.Render(text)
		} else if i == len(ancestry)-1 {
			text = green.Render(text)
		}
		line(prefix + text)
		rows = append(rows, idx)
		idx++
	}

	children := res.Children
	limit := 10
	count := len(children)
	if count > 0 {
		baseIndent := strings.Repeat("  ", depth)
		for i, child := range children {
			if i >= limit {
				remaining := count - limit
				line(fmt.Sprintf("%s%s ... and %d more", baseIndent, magenta.Render("└─"), remaining))
				rows = append(rows, -1)
				break
			}
			connector := "├─"
			isLast := (i == count-1) || (i == limit-1 && count <= limit)
			if isLast {
				connector = "└─"
			}

			prefix := baseIndent + magenta.Render(connector) + " "
			text := label(child, ansi.StringWidth(prefix))
			if idx == m.treeCursor {
				text = highlight.Render(text)
			}
			line(prefix + text)
			rows = append(rows, idx)
			idx++
		}
	}

	m.treeRows = rows

	// The command line comes after every tree row, so it can wrap.
	content := b.String()
	if res.Process.Cmdline != "" {
		command := fmt.Sprintf("\n%s\n%s\n", sectionLabel.Render("Command:"), output.SanitizeTerminalLine(res.Process.Cmdline))
		if width > 0 {
			command = wrap.String(command, width)
		}
		content += command
	}
	m.treeViewport.SetContent(content)
}

// sortContainers orders the containers by the sort column, then by name and
// ID, so containers that tie on it keep their places across refreshes.
func (m *MainModel) sortContainers() {
	col := m.sortContainerCol
	desc := m.sortContainerDesc
	slices.SortStableFunc(m.containers, func(a, b *model.ContainerMatch) int {
		n := 0
		switch col {
		case "id":
			n = cmp.Compare(a.ID, b.ID)
		case "runtime":
			n = cmp.Compare(strings.ToLower(a.Runtime), strings.ToLower(b.Runtime))
		case "image":
			n = cmp.Compare(strings.ToLower(a.Image), strings.ToLower(b.Image))
		case "status":
			n = cmp.Compare(strings.ToLower(a.Status), strings.ToLower(b.Status))
		}
		n = cmp.Or(n, cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
		if desc {
			return -n
		}
		return n
	})
}

// sortLocks orders the locks by the sort column, then by PID, path, type and
// mode, so locks that tie on it keep their places across refreshes.
func (m *MainModel) sortLocks() {
	col := m.sortLockCol
	desc := m.sortLockDesc
	order := func(a, b *model.LockedFile) int {
		n := 0
		switch col {
		case "process":
			n = cmp.Compare(strings.ToLower(a.Process), strings.ToLower(b.Process))
		case "type":
			n = cmp.Compare(a.Type, b.Type)
		case "mode":
			n = cmp.Compare(a.Mode, b.Mode)
		case "path":
			n = cmp.Compare(a.Path, b.Path)
		}
		n = cmp.Or(n, cmp.Compare(a.PID, b.PID), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Type, b.Type), cmp.Compare(a.Mode, b.Mode))
		if desc {
			return -n
		}
		return n
	}
	slices.SortStableFunc(m.locks, order)
	slices.SortStableFunc(m.fileLocks, order)
}

// portDetailColumns returns the columns of the Ports tab's owner table.
func portDetailColumns() []table.Column {
	return []table.Column{
		{Title: centerHeader("PID", 8), Width: 8},
		{Title: "User", Width: 12},
		{Title: "Name", Width: 15},
		{Title: "Command", Width: 20},
	}
}

// getContainerColumns returns container columns with sort-arrow suffixes.
func (m *MainModel) getContainerColumns() []table.Column {
	cols := []table.Column{
		{Title: "ID", Width: 14},
		{Title: "Name", Width: 22},
		{Title: "Runtime", Width: 10},
		{Title: "Image", Width: 28},
		{Title: "Status", Width: 22},
		{Title: "Ports", Width: 24},
		{Title: "Command", Width: 28},
	}
	arrow := " ↑"
	if m.sortContainerDesc {
		arrow = " ↓"
	}
	switch m.sortContainerCol {
	case "id":
		cols[0].Title += arrow
	case "name":
		cols[1].Title += arrow
	case "runtime":
		cols[2].Title += arrow
	case "image":
		cols[3].Title += arrow
	case "status":
		cols[4].Title += arrow
	}
	return cols
}

// getLockColumns returns lock columns with sort-arrow suffixes.
func (m *MainModel) getLockColumns() []table.Column {
	cols := []table.Column{
		{Title: centerHeader("PID", 8), Width: 8},
		{Title: "Process", Width: 18},
		{Title: "Type", Width: 8},
		{Title: "Mode", Width: 8},
		{Title: "Path", Width: 50},
	}
	arrow := " ↑"
	if m.sortLockDesc {
		arrow = " ↓"
	}
	switch m.sortLockCol {
	case "pid":
		cols[0].Title = centerHeader("PID"+arrow, 8)
	case "process":
		cols[1].Title += arrow
	case "type":
		cols[2].Title += arrow
	case "mode":
		cols[3].Title += arrow
	case "path":
		cols[4].Title += arrow
	}
	return cols
}

func (m *MainModel) updateContainerTable() {
	m.sortContainers()
	words := searchWords(m.containerInput.Value())

	// Preserve any width changes the WindowSizeMsg handler made (the trailing
	// Command column flexes) before re-applying header arrows.
	existing := m.containerTable.Columns()
	newCols := m.getContainerColumns()
	for i := range existing {
		if i < len(newCols) {
			newCols[i].Width = existing[i].Width
		}
	}
	m.containerTable.SetColumns(newCols)

	cols := m.containerTable.Columns()
	w := func(i int) int {
		if i < len(cols) {
			return cols[i].Width
		}
		return 20
	}

	rows := make([]table.Row, 0, len(m.containers))
	filtered := make([]*model.ContainerMatch, 0, len(m.containers))
	for _, c := range m.containers {
		if !hasWords(words, c.ID, c.Name, c.Runtime, c.Image, c.Status, c.Ports, c.Command) {
			continue
		}
		rows = append(rows, table.Row{
			output.SanitizeTerminalLine(output.ShortContainerID(c.ID)),
			truncate(output.SanitizeTerminalLine(c.Name), w(1)),
			output.SanitizeTerminalLine(c.Runtime),
			truncateMiddle(output.SanitizeTerminalLine(c.Image), w(3)),
			truncate(output.SanitizeTerminalLine(c.Status), w(4)),
			truncate(output.SanitizeTerminalLine(c.Ports), w(5)),
			truncateMiddle(output.SanitizeTerminalLine(c.Command), w(6)),
		})
		filtered = append(filtered, c)
	}
	setRowsKeepingSelection(&m.containerTable, rows, func(r table.Row) string { return r[0] })
	m.filteredContainers = filtered
}

// centerCursor selects row i and scrolls it toward the middle of the table.
// SetCursor alone keeps the scroll offset, which leaves a row more than a
// screen down just out of view; moving past the row and stepping back
// scrolls the table the way the arrow keys do.
func centerCursor(t *table.Model, i int) {
	t.GotoTop()
	t.MoveDown(min(i+t.Height()/2, len(t.Rows())-1))
	for t.Cursor() > i {
		t.MoveUp(1)
	}
}

// truncate cuts s to at most n terminal cells, ending in an ellipsis when it
// doesn't fit. Wide characters count as two cells, and none is split.
func truncate(s string, n int) string {
	if ansi.StringWidth(s) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return ansi.Truncate(s, n, "…")
}

// truncateMiddle preserves the head and tail of s and replaces the middle
// with an ellipsis when the string is wider than n. Better than head-only
// truncation for paths and command lines where the unique part is usually
// at the end (e.g. .../Google Chrome Helper).
func truncateMiddle(s string, n int) string {
	w := ansi.StringWidth(s)
	if w <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	// Below ~8 chars there's no room to show meaningful head+tail; fall
	// back to head truncation rather than emit something like "/…r".
	if n < 8 {
		return ansi.Truncate(s, n, "…")
	}
	keep := n - 1 // reserve one cell for the ellipsis
	head := keep / 2
	tail := keep - head
	// A wide character that would straddle a cut is left out, so the text
	// may be a cell short of n, never over it.
	end := ansi.TruncateLeft(s, w-tail, "")
	for cut := w - tail + 1; ansi.StringWidth(end) > tail; cut++ {
		end = ansi.TruncateLeft(s, cut, "")
	}
	return ansi.Truncate(s, head, "") + "…" + end
}

func (m *MainModel) updateLockTable() {
	m.sortLocks()
	words := searchWords(m.lockInput.Value())

	existing := m.lockTable.Columns()
	newCols := m.getLockColumns()
	for i := range existing {
		if i < len(newCols) {
			newCols[i].Width = existing[i].Width
		}
	}
	m.lockTable.SetColumns(newCols)

	cols := m.lockTable.Columns()
	w := func(i int) int {
		if i < len(cols) {
			return cols[i].Width
		}
		return 20
	}

	// In "all open files" mode with no search, cap rows to keep the UI snappy.
	// Typing into the search box lifts the cap so users can drill into the full set.
	rowLimit := 0
	if m.showAllFiles && len(words) == 0 && !m.exactFile {
		rowLimit = openFilesDisplayCap
	}

	rows := make([]table.Row, 0, len(m.locks))
	filtered := make([]*model.LockedFile, 0, len(m.locks))
	list := m.locks
	if m.exactFile {
		list, words = m.fileLocks, nil
	}
	for _, l := range list {
		if !hasWords(words, strconv.Itoa(l.PID), l.Process, l.Type, l.Mode, l.Path) {
			continue
		}
		if rowLimit > 0 && len(rows) >= rowLimit {
			filtered = append(filtered, l)
			continue
		}
		rows = append(rows, table.Row{
			fmt.Sprintf("%8d", l.PID),
			truncate(output.SanitizeTerminalLine(l.Process), w(1)),
			truncate(output.SanitizeTerminalLine(l.Type), w(2)),
			truncate(output.SanitizeTerminalLine(l.Mode), w(3)),
			truncateMiddle(output.SanitizeTerminalLine(l.Path), w(4)),
		})
		filtered = append(filtered, l)
	}
	setRowsKeepingSelection(&m.lockTable, rows, rowKey)
	m.filteredLocks = filtered
}

const openFilesDisplayCap = 100
