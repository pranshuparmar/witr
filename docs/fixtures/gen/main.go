//go:build fixtures

// Command gen renders golden fixtures for the playground using witr's *real*
// output package. The browser engine (docs/js/engine.js) must reproduce
// these byte-for-byte; scripts/check-fixtures.mjs enforces it.
//
// Run from the repo root:
//
//	go run -tags fixtures ./docs/fixtures/gen
//
// It reads docs/worlds/webbox.json, builds model.Result values, renders
// each fixture command, and writes docs/fixtures/*.txt plus _meta.json
// (which pins the clock so the browser check is deterministic).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/pranshuparmar/witr/internal/app"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/snapshot"
	witrsource "github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

// ---- world schema (subset the fixtures need) --------------------------------

type socket struct {
	Address, Protocol, State string
	Port                     int
	RemoteAddress            string
	RemotePort               int
}
type source struct {
	Type, Name, Description, UnitFile, Logs string
	Details                                 map[string]string
}
type proc struct {
	PID, PPID                      int
	ParentExited                   bool
	Command, Cmdline, User         string
	Container, ContainerID         string
	StartedAgo                     int64
	WorkingDir, GitRepo, GitBranch string
	Forked, Health                 string
	Sockets                        []socket
	Env                            []string
	LockedFiles                    []string
	LockNote                       string
	ThreadCount, FDCount, FDLimit  int
	FDLimitUnknown                 bool
	RestartCount                   int
	Memory                         *struct{ VMS, RSS, Shared, Text, Data, Dirty uint64 }
	IO                             *struct{ ReadBytes, WriteBytes, ReadOps, WriteOps uint64 }
	Source                         *source
	Warnings                       []string
}
type world struct {
	Hostname   string                `json:"hostname"`
	Processes  []proc                `json:"processes"`
	Containers []container           `json:"containers"`
	Locks      []lock                `json:"locks"`
	Overrides  map[string]socketInfo `json:"socketOverrides"`
}
type container struct {
	Runtime, ID, Name, Image, Command, State, Status, Health string
	Networks, Mounts, Ports                                  string
	ComposeProject, ComposeService                           string
	ComposeConfigFile, ComposeWorkingDir                     string
	CreatedAgo, StartedAgo                                   int64
	RestartCount                                             int
	RestartPolicy                                            string
	PID                                                      int // main process, when visible
}
type lock struct {
	PID  int
	Path string
}
type socketInfo struct {
	State, Explanation, Workaround string
}

// A fixture command.
type fixture struct {
	name  string // output filename stem
	mode  string // standard|verbose|short|tree|warnings|env
	kind  string // name|pid|port|file|container
	value string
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
	var w world
	readJSON(filepath.Join(root, "docs/worlds/webbox.json"), &w)

	now := time.Now().UTC()
	byPID := map[int]proc{}
	for _, p := range w.Processes {
		byPID[p.PID] = p
	}

	fixtures := []fixture{
		{"node_standard", "standard", "name", "node"},
		{"node_verbose", "verbose", "name", "node"},
		{"port5000_short", "short", "port", "5000"},
		{"pid40141_tree", "tree", "pid", "40141"},
		{"dpkg_file", "standard", "file", "/var/lib/dpkg/lock"},
		{"python_warnings", "warnings", "pid", "8123"},
		{"node_env", "env", "pid", "14233"},
		{"pm2_standard", "standard", "pid", "5034"},
		{"postgres_port_verbose", "verbose", "port", "5432"},
		{"rsync_standard", "standard", "pid", "27310"},
		{"rsync_short", "short", "pid", "27310"},
		{"rsync_tree", "tree", "pid", "27310"},
		{"api_container", "standard", "container", "expense-manager-api-1"},
		{"redis_container", "standard", "container", "expense-manager-cache-1"},
	}

	outDir := filepath.Join(root, "docs/fixtures")
	meta := map[string]any{
		"generatedAtMs": now.UnixMilli(),
		"world":         "webbox",
		"cases":         []map[string]string{},
	}
	var cases []map[string]string

	for _, f := range fixtures {
		var r model.Result
		var fallback *model.ContainerMatch // a container with no visible process
		pid := resolve(w, byPID, f.kind, f.value)
		if f.kind == "container" {
			// Mirrors explainContainer: the main process gets the full
			// analysis when it is visible, else the runtime's view renders.
			c := findContainer(w, f.value)
			if c == nil {
				fmt.Fprintf(os.Stderr, "fixture %s: no container %s\n", f.name, f.value)
				os.Exit(1)
			}
			match := c.toMatch(now)
			if _, ok := byPID[c.PID]; ok {
				pid = c.PID
				r = buildResult(w, byPID, pid, now, f)
				r.Container = match
				r.Process.Container = output.FormatContainerLine(match)
				r.Ancestry[len(r.Ancestry)-1].Container = r.Process.Container
			} else {
				fallback = match
			}
		} else {
			if pid == 0 {
				fmt.Fprintf(os.Stderr, "fixture %s: could not resolve %s %s\n", f.name, f.kind, f.value)
				os.Exit(1)
			}
			r = buildResult(w, byPID, pid, now, f)
		}

		for _, color := range []bool{false, true} {
			var buf bytes.Buffer
			if fallback != nil {
				output.RenderContainerFallback(&buf, "container "+fallback.Name, fallback, witrsource.ContainerWarnings(fallback), color, f.mode == "verbose")
			} else {
				render(&buf, r, f.mode, color)
			}
			ext := ".txt"
			if color {
				ext = ".ansi"
			}
			path := filepath.Join(outDir, f.name+ext)
			if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
				panic(err)
			}
		}
		cases = append(cases, map[string]string{
			"name": f.name, "mode": f.mode, "kind": f.kind, "value": f.value,
			"pid": strconv.Itoa(pid),
		})
	}

	for _, c := range allCases() {
		snap := buildSnapshot(w, byPID, now, c)
		for _, color := range []bool{false, true} {
			var buf bytes.Buffer
			output.RenderAll(&buf, snap, output.AllOptions{View: c.view, Verbose: c.verbose, Color: color})
			if c.view == output.AllShort {
				// What the terminal shows: --short's errors go to stderr.
				output.RenderAllErrors(&buf, snap, color)
			}
			ext := ".txt"
			if color {
				ext = ".ansi"
			}
			if err := os.WriteFile(filepath.Join(outDir, c.name+ext), buf.Bytes(), 0o644); err != nil {
				panic(err)
			}
		}
		cases = append(cases, map[string]string{"name": c.name, "kind": "all", "args": c.args})
	}

	// The playground's copies of witr's help must match cobra's own.
	witr := app.Root()
	witr.InitDefaultHelpCmd()
	witr.InitDefaultVersionFlag()
	allCmd, _, _ := witr.Find([]string{"all"})
	for name, cmd := range map[string]*cobra.Command{"help_witr": witr, "help_witr_all": allCmd} {
		cmd.InitDefaultHelpFlag()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		if err := cmd.Help(); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(outDir, name+".txt"), buf.Bytes(), 0o644); err != nil {
			panic(err)
		}
	}

	for _, c := range usageCases() {
		out, code := runWitr(c.args)
		if err := os.WriteFile(filepath.Join(outDir, c.name+".txt"), out, 0o644); err != nil {
			panic(err)
		}
		cases = append(cases, map[string]string{"name": c.name, "kind": "usage", "args": shellLine(c.args), "exit": strconv.Itoa(code)})
	}

	meta["cases"] = cases
	b, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "_meta.json"), b, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %d fixtures to %s\n", len(cases), outDir)
}

// runWitrEnv makes this program run witr itself (app.Main) instead.
const runWitrEnv = "WITR_FIXTURE_RUN_WITR"

// usageCase is a command line witr rejects before looking at the machine:
// what it prints (stdout and stderr, as a terminal shows them) and its exit
// code are the same everywhere, so the playground must match them exactly.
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
		{"usage_port_word", []string{"--port", "http"}},
		{"usage_empty_pid", []string{"--pid", ""}},
		{"usage_blank_pid", []string{"--pid", " "}},
		{"usage_empty_file", []string{"--file", ""}},
		{"usage_blank_file", []string{"--file", "  "}},
		{"usage_empty_container", []string{"--container", ""}},
		{"usage_empty_name", []string{""}},
		{"usage_empty_pid_json", []string{"--pid", "", "--json"}},
		{"usage_empty_env", []string{"--pid", "", "--env"}},
		{"usage_several", []string{"--pid", "abc", "--port", "0", "--no-color"}},
		{"usage_several_json", []string{"--pid", "abc", "--port", "0", "--json"}},
		{"usage_help_topic", []string{"help", "nosuch"}},
		{"usage_completion", []string{"completion"}},
		{"usage_completion_shell", []string{"completion", "tcsh"}},
	}
}

// runWitr runs witr with args, without a terminal, and returns what it
// printed and its exit code.
func runWitr(args []string) ([]byte, int) {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), runWitrEnv+"=1")
	out, err := cmd.CombinedOutput()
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
		if a == "" || strings.ContainsAny(a, " '\"") {
			a = "'" + a + "'"
		}
		words = append(words, a)
	}
	return strings.Join(words, " ")
}

// allCase is a `witr all` fixture: args is the command line the playground
// runs, and the rest is what witr makes of it.
type allCase struct {
	name, args  string
	view        output.AllView
	verbose     bool
	names       []string
	exact       bool
	pids, ports []int
	containers  []string
	filter      snapshot.Filter
	since       time.Duration // filter.Since, back from the pinned clock
}

func allCases() []allCase {
	return []allCase{
		{name: "all_summary", args: "--summary", view: output.AllSummary},
		{name: "all_summary_tree", args: "--summary --tree", view: output.AllSummaryTree},
		{name: "all_short", args: "--short", view: output.AllShort},
		{name: "all_nginx", args: "nginx", view: output.AllStandard, names: []string{"nginx"}},
		{name: "all_warnings", args: "--warnings", view: output.AllWarnings, filter: snapshot.Filter{Warnings: true}},
		{name: "all_tree_deploy", args: "--tree --user deploy", view: output.AllTree, filter: snapshot.Filter{Users: []string{"deploy"}}},
		{name: "all_env_parent", args: "--env --parent 5034", view: output.AllEnv, filter: snapshot.Filter{Parents: []int{5034}}},
		{name: "all_listening_tree", args: "--listening --summary --tree", view: output.AllSummaryTree, filter: snapshot.Filter{Listening: true}},
		{name: "all_since_short", args: "--since 1h --short", view: output.AllShort, since: time.Hour},
		{name: "all_containers", args: "--container expense-manager --summary", view: output.AllSummary, containers: []string{"expense-manager"}},
		{name: "all_port_pid", args: "--port 5432 --pid 8123 --source systemd,shell", view: output.AllStandard, ports: []int{5432}, pids: []int{8123},
			filter: snapshot.Filter{Sources: []model.SourceType{model.SourceSystemd, model.SourceShell}}},
		{name: "all_verbose", args: "node --exact --verbose", view: output.AllStandard, verbose: true, names: []string{"node"}, exact: true},
		{name: "all_nomatch", args: "nosuchthing --summary", view: output.AllSummary, names: []string{"nosuchthing"}},
		{name: "all_port_container", args: "--port 8081 --port 6379 --short", view: output.AllShort, ports: []int{8081, 6379}},
	}
}

// buildSnapshot is what `witr all` finds on the world for c: the target
// filters as the playground resolves them, then every result checked
// against the filter, as pipeline.AnalyzeAll does.
func buildSnapshot(w world, byPID map[int]proc, now time.Time, c allCase) model.Snapshot {
	snap := model.Snapshot{CapturedAt: now, Hostname: w.Hostname, Total: len(w.Processes)}
	if c.since > 0 {
		c.filter.Since = now.Add(-c.since)
	}
	targeted := len(c.names)+len(c.pids)+len(c.ports)+len(c.containers) > 0
	f := c.filter
	if targeted || len(f.Users)+len(f.Sources)+len(f.Parents) > 0 || !f.Since.IsZero() || f.Listening || f.Warnings {
		snap.Filters = &model.SnapshotFilters{}
	}

	var allowed map[int]bool
	var hidden []model.SnapshotError
	type publishedBy struct {
		c    container
		port int
	}
	var published []publishedBy
	fail := func(typ model.TargetType, value, msg string) model.SnapshotError {
		return model.SnapshotError{Target: &model.Target{Type: typ, Value: value}, Error: msg}
	}
	if targeted {
		allowed = map[int]bool{}
		for _, name := range c.names {
			hits := matchNames(w, name, c.exact)
			if len(hits) == 0 {
				snap.Errors = append(snap.Errors, fail(model.TargetName, name, fmt.Sprintf("no running process or service named %q", name)))
			}
			for _, pid := range hits {
				allowed[pid] = true
			}
		}
		for _, pid := range c.pids {
			if _, ok := byPID[pid]; !ok {
				snap.Errors = append(snap.Errors, fail(model.TargetPID, strconv.Itoa(pid), fmt.Sprintf("process %d does not exist", pid)))
			}
			allowed[pid] = true
		}
		for _, port := range c.ports {
			hits := 0
			for _, p := range w.Processes {
				if snapshot.Listening(model.Process{Sockets: toModelProc(p, now).Sockets}) && listensOn(p, port) {
					allowed[p.PID] = true
					hits++
				}
			}
			if hits == 0 {
				// As with witr --port, a port only a container publishes
				// stands for that container.
				if m := publishingContainer(w, port); m != nil {
					published = append(published, publishedBy{*m, port})
				} else {
					snap.Errors = append(snap.Errors, fail(model.TargetPort, strconv.Itoa(port), fmt.Sprintf("no process listening on port %d", port)))
				}
			}
		}
		inside := func(m container) int {
			n := 0
			for _, p := range w.Processes {
				if p.ContainerID != "" && p.ContainerID == m.ID {
					allowed[p.PID] = true
					n++
				}
			}
			return n
		}
		for _, pb := range published {
			if inside(pb.c) == 0 {
				hidden = append(hidden, fail(model.TargetPort, strconv.Itoa(pb.port), fmt.Sprintf("port %d is published by container %s, whose processes aren't visible from here; witr --port %d shows the container", pb.port, pb.c.Name, pb.port)))
			}
		}
		for _, q := range c.containers {
			matches := matchContainers(w, q, c.exact)
			if len(matches) == 0 {
				snap.Errors = append(snap.Errors, fail(model.TargetContainer, q, fmt.Sprintf("no container found matching %q", q)))
			}
			for _, m := range matches {
				if inside(m) == 0 {
					hidden = append(hidden, fail(model.TargetContainer, m.Name, fmt.Sprintf("container %s has no process visible from here; witr --container %s shows the container", m.Name, m.Name)))
				}
			}
		}
	}
	snap.Errors = append(snap.Errors, hidden...)

	pids := make([]int, 0, len(w.Processes))
	for _, p := range w.Processes {
		pids = append(pids, p.PID)
	}
	sort.Ints(pids)
	for _, pid := range pids {
		if allowed != nil && !allowed[pid] {
			continue
		}
		r := buildResult(w, byPID, pid, now, fixture{kind: "pid"})
		r.Target = model.Target{Type: model.TargetPID, Value: strconv.Itoa(pid)}
		if c.filter.Match(r) {
			snap.Results = append(snap.Results, r)
		}
	}
	return snap
}

// matchNames mirrors the playground's name resolution (resolveName) and
// witr's: processes whose name holds the name (with exact, is it), and only
// when there are none, those whose command line holds it (with exact, as a
// token or a token's base name).
func matchNames(w world, name string, exact bool) []int {
	lower := strings.ToLower(name)
	var byName, byCmdline []int
	for _, p := range w.Processes {
		comm, cmd := strings.ToLower(p.Command), strings.ToLower(p.Cmdline)
		named, inCmdline := strings.Contains(comm, lower), strings.Contains(cmd, lower)
		if exact {
			named = comm == lower
			inCmdline = slices.ContainsFunc(strings.Fields(cmd), func(tok string) bool {
				return tok == lower || tok[strings.LastIndex(tok, "/")+1:] == lower
			})
		}
		switch {
		case named:
			byName = append(byName, p.PID)
		case inCmdline:
			byCmdline = append(byCmdline, p.PID)
		}
	}
	// Names first; command lines only when no process has the name.
	hits := byName
	if len(hits) == 0 {
		hits = byCmdline
	}
	slices.Sort(hits)
	return hits
}

// publishingContainer mirrors the playground's resolveContainerByPort: the
// container whose published ports include port.
func publishingContainer(w world, port int) *container {
	re := regexp.MustCompile(`:(\d+)->`)
	for i, c := range w.Containers {
		for _, m := range re.FindAllStringSubmatch(c.Ports, -1) {
			if m[1] == strconv.Itoa(port) {
				return &w.Containers[i]
			}
		}
	}
	return nil
}

func listensOn(p proc, port int) bool {
	for _, s := range p.Sockets {
		if s.Port == port && (s.State == "LISTEN" || (s.State == "OPEN" && s.RemotePort == 0)) {
			return true
		}
	}
	return false
}

func matchContainers(w world, q string, exact bool) []container {
	lower := strings.ToLower(q)
	var out []container
	for _, c := range w.Containers {
		fields := []string{c.Name, c.Image, c.Command, c.ComposeProject, c.ComposeService}
		match := slices.ContainsFunc(fields, func(f string) bool { return strings.Contains(strings.ToLower(f), lower) })
		if exact {
			match = strings.ToLower(c.Name) == lower
		}
		if match {
			out = append(out, c)
		}
	}
	return out
}

func render(buf *bytes.Buffer, r model.Result, mode string, color bool) {
	switch mode {
	case "short":
		output.RenderShort(buf, r, color)
	case "tree":
		output.PrintTree(buf, r.Ancestry, r.Children, color)
	case "warnings":
		output.RenderWarnings(buf, r, color)
	case "env":
		output.RenderEnvOnly(buf, r, color)
	case "verbose":
		output.RenderStandard(buf, r, color, true)
	default:
		output.RenderStandard(buf, r, color, false)
	}
}

func resolve(w world, byPID map[int]proc, kind, value string) int {
	switch kind {
	case "pid":
		n, _ := strconv.Atoi(value)
		if _, ok := byPID[n]; ok {
			return n
		}
	case "port":
		n, _ := strconv.Atoi(value)
		var fallback int
		for _, p := range w.Processes {
			for _, s := range p.Sockets {
				if s.Port == n {
					if s.State == "LISTEN" {
						return p.PID
					}
					if fallback == 0 {
						fallback = p.PID
					}
				}
			}
		}
		return fallback
	case "file":
		for _, l := range w.Locks {
			if l.Path == value {
				return l.PID
			}
		}
		for _, p := range w.Processes {
			for _, lf := range p.LockedFiles {
				if strings.TrimSpace(strings.Split(lf, "(")[0]) == value {
					return p.PID
				}
			}
		}
	case "name":
		lower := strings.ToLower(value)
		var hits, byCmdline []int
		for _, p := range w.Processes {
			if strings.Contains(strings.ToLower(p.Command), lower) {
				hits = append(hits, p.PID)
			} else if strings.Contains(strings.ToLower(p.Cmdline), lower) {
				byCmdline = append(byCmdline, p.PID)
			}
		}
		if len(hits) == 0 {
			hits = byCmdline
		}
		sort.Ints(hits)
		if len(hits) == 1 {
			return hits[0]
		}
	}
	return 0
}

func findContainer(w world, name string) *container {
	for i, c := range w.Containers {
		if c.Name == name {
			return &w.Containers[i]
		}
	}
	return nil
}

func findContainerByID(w world, id string) *container {
	for i, c := range w.Containers {
		if id != "" && c.ID == id {
			return &w.Containers[i]
		}
	}
	return nil
}

func (c container) toMatch(now time.Time) *model.ContainerMatch {
	m := &model.ContainerMatch{
		Runtime: c.Runtime, ID: c.ID, Name: c.Name, Image: c.Image, Command: c.Command,
		State: c.State, Status: c.Status, Health: c.Health,
		Networks: c.Networks, Mounts: c.Mounts, Ports: c.Ports,
		ComposeProject: c.ComposeProject, ComposeService: c.ComposeService,
		ComposeConfigFile: c.ComposeConfigFile, ComposeWorkingDir: c.ComposeWorkingDir,
		RestartCount: c.RestartCount, RestartPolicy: c.RestartPolicy,
	}
	if c.StartedAgo != 0 {
		m.StartedAt = now.Add(-time.Duration(c.StartedAgo) * time.Second)
	}
	if c.CreatedAgo != 0 {
		m.CreatedAt = now.Add(-time.Duration(c.CreatedAgo) * time.Second)
	}
	return m
}

func toModelProc(p proc, now time.Time) model.Process {
	mp := model.Process{
		PID: p.PID, PPID: p.PPID, ParentExited: p.ParentExited, Command: p.Command, Cmdline: p.Cmdline,
		Container: p.Container, ContainerID: p.ContainerID,
		User: p.User, WorkingDir: p.WorkingDir, GitRepo: p.GitRepo, GitBranch: p.GitBranch,
		Forked: p.Forked, Health: p.Health, Env: p.Env,
		ThreadCount: p.ThreadCount, FDCount: p.FDCount, FDLimit: uint64(p.FDLimit),
		FDLimitUnknown: p.FDLimitUnknown,
	}
	if p.StartedAgo != 0 {
		mp.StartedAt = now.Add(-time.Duration(p.StartedAgo) * time.Second)
	}
	for _, s := range p.Sockets {
		mp.Sockets = append(mp.Sockets, model.Socket{Address: s.Address, Port: s.Port, Protocol: s.Protocol, State: s.State, RemoteAddress: s.RemoteAddress, RemotePort: s.RemotePort})
	}
	if p.Memory != nil {
		mp.Memory = model.MemoryInfo{VMS: p.Memory.VMS, RSS: p.Memory.RSS, Shared: p.Memory.Shared, Text: p.Memory.Text, Data: p.Memory.Data, Dirty: p.Memory.Dirty}
	}
	if p.IO != nil {
		mp.IO = model.IOStats{ReadBytes: p.IO.ReadBytes, WriteBytes: p.IO.WriteBytes, ReadOps: p.IO.ReadOps, WriteOps: p.IO.WriteOps}
	}
	return mp
}

func buildResult(w world, byPID map[int]proc, pid int, now time.Time, f fixture) model.Result {
	target := byPID[pid]

	// Ancestry: pid1 ... target.
	var chain []model.Process
	seen := map[int]bool{}
	cur := target
	for {
		chain = append(chain, toModelProc(cur, now))
		seen[cur.PID] = true
		parent, ok := byPID[cur.PPID]
		if !ok || cur.PPID == 0 || seen[parent.PID] {
			break
		}
		cur = parent
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}

	// Children.
	var kids []model.Process
	for _, p := range w.Processes {
		if p.PPID == pid && p.PID != pid {
			kids = append(kids, toModelProc(p, now))
		}
	}
	sort.Slice(kids, func(i, j int) bool { return kids[i].PID < kids[j].PID })

	src := resolveSource(byPID, target)
	// RestartCount comes only from a systemd unit's NRestarts, mirroring
	// pipeline.AnalyzePID.
	restart := 0
	if src.Type == model.SourceSystemd {
		if v, ok := src.Details["NRestarts"]; ok {
			restart, _ = strconv.Atoi(v)
		}
	}
	r := model.Result{
		Process:      toModelProc(target, now),
		Ancestry:     chain,
		Children:     kids,
		Source:       src,
		RestartCount: restart,
		Warnings:     target.Warnings,
	}
	if c := findContainerByID(w, target.ContainerID); c != nil {
		r.Container = c.toMatch(now)
		// Mirrors pipeline.AnalyzePID: a container's restarts and logs come from its runtime.
		if src.Type == model.SourceContainer {
			r.RestartCount = c.RestartCount
			r.Source.Logs = model.ContainerLogsCommand(r.Container.Runtime, r.Container.Name, r.Container.ID)
		}
	}
	if len(target.LockedFiles) > 0 || target.LockNote != "" {
		r.FileContext = &model.FileContext{LockedFiles: target.LockedFiles, LockNote: target.LockNote}
	}
	if f.kind == "port" && f.mode == "verbose" {
		if o, ok := w.Overrides[f.value]; ok {
			r.SocketInfo = &model.SocketInfo{State: displayState(o.State), Explanation: o.Explanation, Workaround: o.Workaround}
		} else {
			for _, s := range target.Sockets {
				if strconv.Itoa(s.Port) == f.value {
					r.SocketInfo = &model.SocketInfo{State: displayState(s.State)}
				}
			}
		}
	}
	return r
}

func resolveSource(byPID map[int]proc, target proc) model.Source {
	p := target
	for {
		if p.Source != nil {
			s := p.Source
			return model.Source{Type: model.SourceType(s.Type), Name: s.Name, Description: s.Description, UnitFile: s.UnitFile, Logs: s.Logs, Details: s.Details}
		}
		parent, ok := byPID[p.PPID]
		if !ok || p.PPID == 0 {
			break
		}
		p = parent
	}
	return model.Source{Type: model.SourceUnknown}
}

func displayState(s string) string {
	if s == "LISTEN" {
		return "LISTENING"
	}
	if s == "" {
		return "?"
	}
	return s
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
