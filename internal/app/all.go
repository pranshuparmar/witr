//go:build linux || darwin || freebsd || windows

package app

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/pipeline"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var allCmd = &cobra.Command{
	Use:   "all [process name...]",
	Short: "Explain every running process, or every one that matches",
	Long: "witr all explains every running process at one moment, with the same answer witr gives for one process: " +
		"what started it and what manages it. Names and the filter flags narrow it to the processes that match. " +
		"Every output mode of witr works here too, and --summary shows the whole set at a glance.",
	Args:    cobra.ArbitraryArgs,
	Example: allExamples,
	RunE:    runAll,
}

const allExamples = `
  # Explain every running process
  witr all

  # The whole machine at a glance, grouped by what started each process
  witr all --summary

  # One tree of every process, labelled with what started each one
  witr all --summary --tree

  # Every nginx process, where witr nginx explains the one that started the rest
  witr all nginx

  # Every process with warnings
  witr all --warnings

  # What nothing explains, one line each
  witr all --source unknown --short

  # Everything listening on this machine, and why it runs
  witr all --listening

  # A user's processes that started in the last hour
  witr all --user postgres --since 1h

  # Everything a process started, directly or through others
  witr all --parent 1234

  # A snapshot to keep, for review later with your own tools
  witr all --json > snapshot.json
`

// addAllFlags adds witr all's flags to cmd.
func addAllFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringSliceP("pid", "p", nil, "only these pids (repeatable)")
	f.StringSliceP("port", "o", nil, "only processes on these ports, as witr --port finds them (repeatable)")
	addPathsFlag(f, "file", "f", "only processes holding these files open (repeatable)")
	f.StringSliceP("container", "c", nil, "only processes in these containers (repeatable)")
	f.BoolP("exact", "x", false, "match whole names, command-line arguments and container names (no substring search)")
	f.StringSliceP("user", "u", nil, "only processes owned by these users, by name or uid (repeatable)")
	f.StringSlice("source", nil, "only processes started by these sources: "+strings.Join(sourceTypes(), ", ")+" (repeatable)")
	f.String("since", "", "only processes started at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)")
	f.Bool("listening", false, "only processes with a listening socket")
	f.StringSlice("parent", nil, "only processes started by these pids, directly or through others (repeatable)")
	f.Bool("summary", false, "show the processes as a whole: grouped by source, or one tree with --tree")
	addOutputFlags(cmd)
	f.Bool("warnings", false, "show only processes with warnings")
	f.Bool("env", false, "show environment variables for each process")
	for _, name := range []string{"pid", "port", "container", "user", "source", "parent"} {
		fl := f.Lookup(name)
		fl.Value = &emptyAware{Value: fl.Value}
		// Help shows no default for an empty list, as it did for the plain
		// slice flag.
		fl.DefValue = ""
	}
	_ = cmd.RegisterFlagCompletionFunc("source", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return sourceTypes(), cobra.ShellCompDirectiveNoFileComp
	})
	registerTargetCompletions(cmd, "pid", "parent")
}

// sourceTypes lists the values --source takes.
func sourceTypes() []string {
	return []string{
		string(model.SourceContainer), string(model.SourceSSH), string(model.SourceShell),
		string(model.SourceSystemd), string(model.SourceLaunchd), string(model.SourceBsdRc),
		string(model.SourceSupervisor), string(model.SourceCron), string(model.SourceWindowsService),
		string(model.SourceInit), string(model.SourceUnknown),
	}
}

// allSpec is what witr all was asked for: the target filters, resolved to
// processes before the run, and the filters checked on each analysis.
type allSpec struct {
	names      []string
	pids       []int
	ports      []int
	files      []string
	containers []string
	filter     snapshot.Filter
	record     *model.SnapshotFilters
}

func (s allSpec) hasTargets() bool {
	return len(s.names)+len(s.pids)+len(s.ports)+len(s.files)+len(s.containers) > 0
}

// onlyListening reports whether everything that listens was asked for, with no
// other filter.
func (s allSpec) onlyListening() bool {
	f := s.filter
	return f.Listening && !s.hasTargets() && !f.Warnings && f.Since.IsZero() && len(f.Users)+len(f.Sources)+len(f.Parents) == 0
}

func runAll(cmd *cobra.Command, args []string) error {
	return runAllSeen(cmd, args, func(model.Result) {})
}

// analyzeAll is pipeline.AnalyzeAll; a variable for tests.
var analyzeAll = pipeline.AnalyzeAll

// runAllSeen is runAll, giving seen each process that matches as well.
func runAllSeen(cmd *cobra.Command, args []string, seen func(model.Result)) error {
	flags := appFlags{
		short:      boolFlag(cmd, "short"),
		tree:       boolFlag(cmd, "tree"),
		json:       boolFlag(cmd, "json"),
		warn:       boolFlag(cmd, "warnings"),
		noColor:    boolFlag(cmd, "no-color"),
		forceColor: boolFlag(cmd, "force-color"),
		verbose:    boolFlag(cmd, "verbose"),
		exact:      boolFlag(cmd, "exact"),
		env:        boolFlag(cmd, "env"),
	}
	view := allView(flags, boolFlag(cmd, "summary"))
	if err := setUpColor(cmd); err != nil {
		return allFailed(cmd, flags, view, ExitInvalidInput, err)
	}
	spec, err := parseAllSpec(cmd, args, flags, time.Now())
	if err != nil {
		return allFailed(cmd, flags, view, ExitInvalidInput, hintFilter(cmd, err))
	}

	outw := cmd.OutOrStdout()
	opts := output.AllOptions{View: view, Verbose: flags.verbose, Color: useColor(flags, outw), Access: hiddenAccess()}

	// The targets are looked up in the run's batch, so the run reuses what
	// finding them listed, such as each container runtime's containers.
	end := batch.Begin()
	defer end()
	defer procpkg.Question()()
	found, err := resolveAllTargets(cmd, spec, flags.exact)
	if err != nil {
		return allFailed(cmd, flags, view, ExitInvalidInput, err)
	}

	cfg := pipeline.AllConfig{
		Verbose:    flags.verbose && view == output.AllStandard,
		Tree:       view == output.AllTree,
		Env:        view == output.AllEnv,
		Logins:     view == output.AllStandard,
		Only:       found.only,
		JobPorts:   found.jobPorts,
		Containers: found.containers,
		Filter:     spec.filter,
		OnResult:   seen,
	}
	if view != output.AllSummary && view != output.AllSummaryTree {
		cfg.Rank = found.rank // the summaries order what they group themselves
	}
	// Per-process views print each process as it is explained and keep none:
	// each in one write, as a renderer alone would make one per label and value.
	// A write that fails is outw's to remember.
	buf := bufio.NewWriterSize(outw, 64<<10)
	flush := func() { _ = buf.Flush() }
	streaming := view.PerProcess()
	var jw *output.AllJSONWriter
	shown := 0
	if streaming {
		cfg.Discard = true
		cfg.OnStart = func(s model.Snapshot) {
			s.Version, s.Filters = version, spec.record
			switch {
			case flags.json:
				jw = output.NewAllJSONWriter(buf, s, view)
			case view != output.AllShort:
				output.RenderAllHeader(buf, s, opts.Color)
			}
			flush()
		}
		cfg.OnResult = func(r model.Result) {
			seen(r)
			if jw != nil {
				jw.Add(r)
			} else {
				output.RenderAllEntry(buf, r, shown, opts)
			}
			flush()
			shown++
		}
	}

	snap, targeted, err := analyzeAll(cfg)
	if err != nil {
		code := classifyError(err)
		if code != ExitPermission {
			code = ExitInternalError
		}
		if !flags.json {
			cmd.PrintErrln(err.Error())
			cmd.SilenceErrors = true
		}
		return allFailed(cmd, flags, view, code, err)
	}
	snap.Version = version
	snap.Filters = spec.record
	for _, f := range found.found {
		if !pipeline.AnyOf(f.pids, targeted) {
			msg, c := unseen(f.pids)
			found.fail(f.target, msg, c)
		}
	}
	snap.Errors = append(found.errs, snap.Errors...)
	if spec.filter.Listening {
		if ports := hiddenPorts(); len(ports) > 0 {
			// Another filter may leave their processes out: only a process that
			// is seen can be checked against it. Text says it all in one place.
			if spec.onlyListening() {
				snap.HiddenPorts = ports
			}
			if flags.json || !spec.onlyListening() {
				snap.Notes = append(snap.Notes, hiddenPortsNote(ports))
			}
		}
		if ownersHidden() && socketTableHidden() {
			snap.Notes = append(snap.Notes, socketTableHiddenNote())
		}
		if setting := othersHidden(); runtime.GOOS == "freebsd" && setting != "" {
			snap.Notes = append(snap.Notes, socketsHiddenNote(setting))
		} else if vnetSocketsHidden() {
			snap.Notes = append(snap.Notes, vnetHiddenNote)
		}
	}

	switch {
	case jw != nil:
		err := jw.Close(snap)
		flush()
		if err != nil {
			if w, ok := outw.(*stdoutWriter); ok && w.err != nil {
				return nil // Execute reports output that can't be written, as for text
			}
			return withExitCode(ExitInternalError, fmt.Errorf("failed to generate json output: %w", err))
		}
	case flags.json:
		jsonStr, err := output.AllToJSON(snap, view)
		if err != nil {
			return withExitCode(ExitInternalError, fmt.Errorf("failed to generate json output: %w", err))
		}
		_, _ = fmt.Fprintln(buf, jsonStr)
	case view == output.AllShort:
		opts.Color = useColor(flags, cmd.ErrOrStderr())
		if shown == 0 { // no lines at all would read as if witr hadn't run
			output.RenderAllFooter(cmd.ErrOrStderr(), snap, 0, opts)
		} else {
			output.RenderAllErrors(cmd.ErrOrStderr(), snap, opts)
		}
	case streaming:
		output.RenderAllFooter(buf, snap, shown, opts)
	default:
		output.RenderAll(buf, snap, opts)
	}
	flush()

	if spec.hasTargets() && len(targeted) == 0 {
		cmd.SilenceErrors = true
		return withExitCode(found.code, errors.New("no process matched"))
	}
	return nil
}

// allFailed ends a run that couldn't explain anything. With --json, stdout
// still gets the snapshot document, with the reason in Errors (and the target
// it concerns, for a bad target value), as the main command answers a failed
// lookup with {Target, Error}.
func allFailed(cmd *cobra.Command, flags appFlags, view output.AllView, code int, err error) error {
	if flags.json {
		printFailedSnapshot(cmd, view, err)
		cmd.SilenceErrors = true
	}
	return withExitCode(code, err)
}

// printFailedSnapshot prints the snapshot document of a run that couldn't
// start, with err in Errors.
func printFailedSnapshot(cmd *cobra.Command, view output.AllView, err error) {
	e := model.SnapshotError{Error: err.Error()}
	var hinted *hintedError
	if errors.As(err, &hinted) {
		e.Error, e.Suggestions = hinted.err.Error(), hinted.hints
	}
	var bad *filterError
	if errors.As(err, &bad) {
		e.Target = bad.target
	}
	failed := model.Snapshot{CapturedAt: time.Now(), Version: version, Errors: []model.SnapshotError{e}}
	failed.Hostname, _ = os.Hostname()
	if jsonStr, jerr := output.AllToJSON(failed, view); jerr == nil {
		fmt.Fprintln(cmd.OutOrStdout(), jsonStr)
	}
}

// allFlagError answers a command line witr all can't parse (an unknown flag,
// a flag missing its value), which cobra rejects before runAll runs. With
// --json among the arguments stdout still gets the snapshot document, with
// the error in Errors; the message stays on stderr, as for any usage error.
func allFlagError(cmd *cobra.Command, err error) error {
	if errors.Is(err, pflag.ErrHelp) {
		return err
	}
	err = hintFlag(cmd, err)
	if typed := typedBools(cmd, os.Args[1:]); typed["json"] {
		flags := appFlags{json: true, short: typed["short"], tree: typed["tree"], warn: typed["warnings"], env: typed["env"]}
		printFailedSnapshot(cmd, allView(flags, typed["summary"]), err)
	}
	return withExitCode(ExitInvalidInput, err)
}

// typedBools reads the boolean flags of cmd that args set, for a command line
// pflag stopped parsing at a bad flag: the ones given bare or with a boolean
// value, up to "--". The values of the other flags are skipped, so a value
// isn't read as a flag.
func typedBools(cmd *cobra.Command, args []string) map[string]bool {
	set := map[string]bool{}
	args = expandShortFlags(args, shortFlagArity(cmd))
	takesValue := flagTakesValue(cmd)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		var f *pflag.Flag
		name, value, attached := strings.Cut(arg, "=")
		if long, ok := strings.CutPrefix(name, "--"); ok {
			f = cmd.Flags().Lookup(long)
		} else if short, ok := strings.CutPrefix(name, "-"); ok && len(short) == 1 {
			f = cmd.Flags().ShorthandLookup(short)
		}
		switch {
		case f == nil:
		case f.Value.Type() == "bool":
			on := true
			if attached {
				on, _ = strconv.ParseBool(value)
			}
			set[f.Name] = on
		case !attached && takesValue(arg):
			i++ // the flag's value
		}
	}
	return set
}

// filterError is a filter value witr all can't use; target is set when the
// filter is a target filter.
type filterError struct {
	target *model.Target
	msg    string
}

func (e *filterError) Error() string { return e.msg }

func badFilter(t model.TargetType, value, msg string) error {
	e := &filterError{msg: msg}
	if t != "" {
		e.target = &model.Target{Type: t, Value: value}
	}
	return e
}

// listOpenPorts is procpkg.ListOpenPorts; a variable for tests.
var listOpenPorts = procpkg.ListOpenPorts

// hiddenPorts are the listening ports whose process witr can't see without
// root. A variable for tests.
var hiddenPorts = func() []model.ListeningPort {
	// FreeBSD leaves the sockets it hides out of its list, and never has one
	// without a process: socketsHiddenNote tells of them.
	if runtime.GOOS == "freebsd" || !ownersHidden() {
		return nil
	}
	sockets, _ := listOpenPorts() // next to an error, those that could be read
	// --listening explains listeners in networks of their own too.
	return portsWithoutProcess(append(slices.Clone(sockets), procpkg.ListOwnNetworkPorts()...))
}

// portsWithoutProcess are the ports of the listening sockets that have no
// process. In a network of its own, such as a container's, a socket's owner is
// left out: the name would be this machine's for a number that may be another
// user there.
func portsWithoutProcess(sockets []model.OpenPort) []model.ListeningPort {
	var ports []model.ListeningPort
	for _, s := range sockets {
		if s.PID != 0 || !s.Listening() {
			continue
		}
		p := model.ListeningPort{Port: s.Port, Protocol: s.Protocol, Addresses: []string{s.Address}, OwnNetwork: s.OwnNetwork}
		if !s.OwnNetwork {
			p.User = s.User
		}
		ports = snapshot.AddPort(ports, p)
	}
	snapshot.SortPorts(ports)
	return ports
}

// socketTableHidden reports whether the kernel hides every socket but this
// user's own from witr (macOS 27, for a re-signed copy or one started under
// ad-hoc-signed code). A variable for tests.
var socketTableHidden = procpkg.SocketTableHidden

// runsUnderRosetta reports whether witr is an Intel build translated by
// Rosetta. A variable for tests.
var runsUnderRosetta = procpkg.RunsUnderRosetta

// socketTableHiddenNote says why --listening shows only this user's
// listeners when the kernel hides the rest, and can't count them.
func socketTableHiddenNote() string {
	return "macOS hides other users' sockets from this copy of witr (" + socketsHiddenCause(runsUnderRosetta()) + "), so only your own processes' listeners are included; run witr with sudo to include everyone's"
}

// othersHidden names the setting that hides other users' processes. A variable
// for tests.
var othersHidden = procpkg.OthersHiddenSetting

// vnetSocketsHidden is procpkg.VnetSocketsHidden; a variable for tests.
var vnetSocketsHidden = procpkg.VnetSocketsHidden

// socketsHiddenNote says what --listening misses where FreeBSD's setting hides
// sockets whole, so that no port of theirs can be listed or counted.
func socketsHiddenNote(setting string) string {
	whose := "other users' sockets"
	if setting == "security.bsd.see_jail_proc" {
		whose = "sockets in jails"
	}
	return setting + "=0 hides " + whose + ", so what listens on them is missing here; run witr with sudo to include it"
}

// vnetHiddenNote is for FreeBSD's jails with a network stack of their own
// (VNET), whose sockets only root can list.
const vnetHiddenNote = "Jails with their own network (VNET) are running, and what listens in them is missing here; run witr with sudo to include it"

// socketsHiddenCause names why macOS hides the socket tables from witr. The
// Intel build under Rosetta is restricted however it's signed; otherwise it's
// the signature, of witr or of the program that started it.
func socketsHiddenCause(rosetta bool) string {
	if rosetta {
		return "it's the Intel build, running under Rosetta; the Apple silicon build sees them"
	}
	return "re-signed, or started by a program that is only ad-hoc signed"
}

// hiddenAccess is what may show the processes witr can't see.
func hiddenAccess() string {
	if rootLacksPtrace() {
		return "CAP_SYS_PTRACE"
	}
	return "sudo"
}

func hiddenPortsNote(ports []model.ListeningPort) string {
	users, owners := map[string]bool{}, ""
	for _, p := range ports {
		if p.User != "" {
			users[p.User] = true
		}
	}
	if len(users) > 0 {
		owners = " (owned by " + strings.Join(slices.Sorted(maps.Keys(users)), ", ") + ")"
	}
	what := fmt.Sprintf("%d listening ports belong to processes", len(ports))
	if len(ports) == 1 {
		what = "1 listening port belongs to a process"
	}
	// May, not will: a socket held from outside this system (another WSL
	// distro, a VM, the kernel) has no owner here even for root.
	return what + " witr can't see" + owners + "; running witr with " + hiddenAccess() + " may include them"
}

// allView picks the view with the main command's precedence: --env first,
// then --summary (as one tree with --tree), then with --json --short, --tree,
// --warnings, and in text --warnings, --tree, --short.
func allView(f appFlags, summary bool) output.AllView {
	switch {
	case f.env:
		return output.AllEnv
	case summary && f.tree:
		return output.AllSummaryTree
	case summary:
		return output.AllSummary
	case f.json && f.short:
		return output.AllShort
	case f.json && f.tree:
		return output.AllTree
	case f.warn:
		return output.AllWarnings
	case f.tree:
		return output.AllTree
	case f.short:
		return output.AllShort
	}
	return output.AllStandard
}

// parseAllSpec checks and collects the filters; a bad value is a usage error.
func parseAllSpec(cmd *cobra.Command, args []string, flags appFlags, now time.Time) (allSpec, error) {
	var spec allSpec
	rec := model.SnapshotFilters{Exact: flags.exact && (len(args) > 0 || len(stringsFlag(cmd, "container")) > 0)}

	for _, name := range args {
		if strings.TrimSpace(name) == "" {
			return spec, badFilter(model.TargetName, name, "invalid name: must not be empty")
		}
		spec.names = append(spec.names, name)
	}
	rec.Names = spec.names

	var err error
	if spec.pids, err = positiveInts(stringsFlag(cmd, "pid"), "pid", model.TargetPID); err != nil {
		return spec, err
	}
	rec.PIDs = spec.pids
	for _, v := range stringsFlag(cmd, "port") {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return spec, badFilter(model.TargetPort, v, fmt.Sprintf("invalid port %q: must be between 1 and 65535", v))
		}
		spec.ports = append(spec.ports, port)
	}
	rec.Ports = spec.ports
	spec.files = stringsFlag(cmd, "file")
	for _, f := range spec.files {
		if strings.TrimSpace(f) == "" {
			return spec, badFilter(model.TargetFile, f, "invalid file: must not be empty")
		}
	}
	rec.Files = spec.files
	spec.containers = stringsFlag(cmd, "container")
	for _, c := range spec.containers {
		if c == "" {
			return spec, badFilter(model.TargetContainer, c, "invalid container: must not be empty")
		}
	}
	rec.Containers = spec.containers

	for _, u := range stringsFlag(cmd, "user") {
		if u == "" {
			return spec, errors.New("invalid user: must not be empty")
		}
		spec.filter.Users = append(spec.filter.Users, u)
		rec.Users = append(rec.Users, u)
		// A process's owner reads as a name, or as the uid where witr
		// couldn't name it (a user known only to the system's name
		// services), so each form of the user matches.
		if _, err := strconv.ParseInt(u, 10, 64); err == nil {
			if found, err := sysbin.LookupUserID(u); err == nil {
				spec.filter.Users = append(spec.filter.Users, found.Username)
			}
		} else if runtime.GOOS != "windows" {
			if found, err := sysbin.LookupUser(u); err == nil && found.Uid != "" {
				spec.filter.Users = append(spec.filter.Users, found.Uid)
			}
		}
	}
	for _, s := range stringsFlag(cmd, "source") {
		st := model.SourceType(strings.ToLower(s))
		if !slices.Contains(sourceTypes(), string(st)) {
			meant := ""
			if near := hint.Value(s, sourceTypes(), target.Near); near != "" {
				meant = " (did you mean " + near + "?)"
			}
			return spec, fmt.Errorf("invalid source %q%s: use one of %s", s, meant, strings.Join(sourceTypes(), ", "))
		}
		spec.filter.Sources = append(spec.filter.Sources, st)
		rec.Sources = append(rec.Sources, string(st))
	}
	if s, _ := cmd.Flags().GetString("since"); s != "" || cmd.Flags().Changed("since") {
		since, err := parseSince(s, now)
		if err != nil {
			return spec, err
		}
		spec.filter.Since, rec.Since = since, since
	}
	spec.filter.Listening = boolFlag(cmd, "listening")
	rec.Listening = spec.filter.Listening
	if spec.filter.Parents, err = positiveInts(stringsFlag(cmd, "parent"), "parent", ""); err != nil {
		return spec, err
	}
	rec.Parents = spec.filter.Parents
	spec.filter.Warnings = flags.warn
	rec.Warnings = flags.warn

	if spec.hasTargets() || len(rec.Users)+len(rec.Sources)+len(rec.Parents) > 0 || !rec.Since.IsZero() || rec.Listening || rec.Warnings {
		spec.record = &rec
	}
	return spec, nil
}

// stringsFlag returns a repeatable flag's values, trimmed. An empty value is
// kept as "" for the flag's own check to reject: a script passing an unset
// variable (--pid "$PID") must not quietly lose the filter and match every
// process.
func stringsFlag(cmd *cobra.Command, name string) []string {
	flag := cmd.Flags().Lookup(name)
	if p, ok := flag.Value.(*pathsValue); ok {
		return slices.Clone(*p) // paths as given, empty ones included
	}
	// The values as parsed: GetStringSlice reads them back through the
	// flag's CSV text, where a value of only empty fields ("" as typed, as jq
	// prints an empty string) comes back as no value at all.
	var values []string
	switch v := flag.Value.(type) {
	case *emptyAware:
		if s, ok := v.Value.(pflag.SliceValue); ok {
			values = s.GetSlice()
		}
	case pflag.SliceValue:
		values = v.GetSlice()
	default:
		values, _ = cmd.Flags().GetStringSlice(name)
	}
	out := make([]string, 0, len(values)+1)
	for _, v := range values {
		out = append(out, strings.TrimSpace(v))
	}
	if v, ok := cmd.Flags().Lookup(name).Value.(*emptyAware); ok && v.empty {
		out = append(out, "")
	}
	return out
}

// pathsValue is a repeatable flag that takes one path per value, as given: a
// file name may hold commas and quotes, which a comma-separated list flag
// would split or reject. Help names its type "strings", as for the lists.
type pathsValue []string

func (v *pathsValue) Set(s string) error { *v = append(*v, s); return nil }
func (v *pathsValue) Type() string       { return "strings" }
func (v *pathsValue) String() string     { return "[" + strings.Join(*v, ",") + "]" }

// addPathsFlag adds a pathsValue flag. Help shows no default for it, as for
// the list flags.
func addPathsFlag(f *pflag.FlagSet, name, short, usage string) {
	f.VarP(new(pathsValue), name, short, usage)
	f.Lookup(name).DefValue = ""
}

// emptyAware wraps a repeatable flag's value to remember being given an empty
// value, which the slice flag itself drops: an empty --user adds no item.
type emptyAware struct {
	pflag.Value
	empty bool
}

func (v *emptyAware) Set(s string) error {
	if s == "" {
		v.empty = true
	}
	return v.Value.Set(s)
}

// positiveInts reads the values of a flag taking PIDs; target is the target
// type when the flag is a target filter.
func positiveInts(values []string, what string, target model.TargetType) ([]int, error) {
	var out []int
	for _, v := range values {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return nil, badFilter(target, v, fmt.Sprintf("invalid %s %q: must be a positive integer", what, v))
		}
		out = append(out, n)
	}
	return out, nil
}

// durationTerm is one number and unit of a duration, as time.ParseDuration
// reads them: 90m, 1.5h, .5d.
var durationTerm = regexp.MustCompile(`(\d+\.?\d*|\.\d+)([^\d.]+)`)

// expandDays rewrites the day terms of a duration (2d, 1.5d) into
// nanoseconds, which time.ParseDuration reads; it has no unit for days.
// Fractions count as they do for its own units. Anything that isn't a whole
// duration comes back unchanged, for ParseDuration to reject.
func expandDays(s string) string {
	sign, rest := "", s
	if strings.HasPrefix(rest, "+") || strings.HasPrefix(rest, "-") {
		sign, rest = rest[:1], rest[1:]
	}
	var b strings.Builder
	at := 0
	for _, m := range durationTerm.FindAllStringSubmatchIndex(rest, -1) {
		if m[0] != at {
			return s
		}
		at = m[1]
		if unit := rest[m[4]:m[5]]; unit != "d" {
			b.WriteString(rest[m[0]:m[1]])
			continue
		}
		perHour, err := time.ParseDuration(rest[m[2]:m[3]] + "h")
		if err != nil || perHour > time.Duration(math.MaxInt64)/24 {
			return s
		}
		b.WriteString(strconv.FormatInt(int64(perHour*24), 10) + "ns")
	}
	if at != len(rest) {
		return s
	}
	return sign + b.String()
}

// sinceLayouts are the times --since takes, in local time; a time of day
// alone means today.
var sinceLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04",
	"2006-01-02",
	"15:04:05",
	"15:04",
}

// parseSince reads --since: a duration back from now (90m, 1h, 2d, 1.5d,
// 1d12h) or a time.
func parseSince(s string, now time.Time) (time.Time, error) {
	if d, err := time.ParseDuration(expandDays(s)); err == nil && d >= 0 {
		return now.Add(-d), nil
	}
	for _, layout := range sinceLayouts {
		t, err := time.ParseInLocation(layout, s, time.Local)
		if err != nil {
			continue
		}
		if !strings.Contains(layout, "2006") {
			y, m, d := now.Date()
			t = time.Date(y, m, d, t.Hour(), t.Minute(), t.Second(), 0, time.Local)
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid --since %q: use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)", s)
}

// allTargets are the processes witr all's target filters found, and what they
// didn't find.
type allTargets struct {
	only       map[int]bool
	found      []foundPIDs // the same, by target
	rank       map[int]int // how closely a name fits each, the closest lowest
	jobPorts   []int
	containers []pipeline.ContainerTarget
	errs       []model.SnapshotError
	code       int // when nothing was found
}

// foundPIDs are the processes one target filter found.
type foundPIDs struct {
	target model.Target
	pids   []int
}

// fail records that t found nothing, and why.
func (a *allTargets) fail(t model.Target, msg string, code int, hints ...model.Suggestion) {
	a.errs = append(a.errs, model.SnapshotError{Target: &t, Error: msg, Suggestions: hints})
	if exitSeverity[code] > exitSeverity[a.code] {
		a.code = code
	}
}

func (a *allTargets) add(t model.Target, pids ...int) {
	if len(pids) > 0 {
		a.found = append(a.found, foundPIDs{t, pids})
	}
	for _, pid := range pids {
		a.only[pid] = true
	}
}

// resolveAllTargets finds the processes the name, PID, port and file filters
// match, the ports launchd holds for jobs, and the containers the container
// filter names. A filter that finds nothing becomes an error entry; code is
// the exit code for when none of them finds anything. err is a usage error,
// such as a filter this OS can't do.
func resolveAllTargets(cmd *cobra.Command, spec allSpec, exact bool) (found allTargets, err error) {
	found.code = ExitNotFound
	if !spec.hasTargets() {
		return found, nil
	}
	found.only, found.rank = map[int]bool{}, map[int]int{}
	fail := found.fail
	record := func(t model.Target, pids []int, err error) error {
		switch {
		case errors.Is(err, target.ErrUnsupported):
			return badFilter(t.Type, t.Value, err.Error())
		case err != nil:
			brief, _, code := resolveFailure(t, err)
			var hints []model.Suggestion
			if hintable(err) {
				hints = suggestions(cmd, t, code, false)
			}
			fail(t, brief, code, hints...)
		case len(pids) == 0:
			fail(t, "no matching process found", ExitNotFound)
		}
		found.add(t, pids...)
		return nil
	}
	resolve := func(t model.Target) error {
		pids, err := target.Resolve(t, exact)
		return record(t, pids, err)
	}

	for _, name := range spec.names {
		t := model.Target{Type: model.TargetName, Value: name}
		if exact {
			if err := resolve(t); err != nil {
				return found, err
			}
			continue
		}
		var pids []int
		matches, err := target.FindName(strings.TrimSpace(name))
		for _, m := range target.Matching(matches) {
			if pids = append(pids, m.PID); !found.only[m.PID] || int(m.Fit) < found.rank[m.PID] {
				found.rank[m.PID] = int(m.Fit)
			}
		}
		if err := record(t, pids, err); err != nil {
			return found, err
		}
	}
	var listed map[int]bool
	for _, pid := range spec.pids {
		t := model.Target{Type: model.TargetPID, Value: strconv.Itoa(pid)}
		if gonePID(pid) {
			fail(t, procpkg.NoSuchProcess(pid), ExitNotFound, suggestions(cmd, t, ExitNotFound, false)...)
			continue
		}
		// A process the run leaves out (a kernel thread), or can't list, would
		// otherwise vanish without a word.
		if listed == nil {
			listed = listedPIDs()
		}
		if len(listed) > 0 && !listed[pid] {
			msg, c := unlistedPID(pid)
			fail(t, msg, c)
			continue
		}
		found.add(t, pid)
	}
	for _, port := range spec.ports {
		t := model.Target{Type: model.TargetPort, Value: strconv.Itoa(port)}
		// As with witr --port, a port published for a container stands for
		// the container: its forwarders (docker-proxy, Docker Desktop,
		// rootlessport) and a port no visible process holds are explained by it.
		pids, rerr := portHolders(t, exact)
		if rerr == nil && len(pids) > 0 {
			match, names, perr := procpkg.PublishedContainer(port, pids)
			if match != nil {
				found.containers = append(found.containers, pipeline.ContainerTarget{Match: match, Target: t})
				continue
			}
			if perr != nil {
				fail(t, fmt.Sprintf("port %d is published by %s, but witr can't tell for which container: %v", port, strings.Join(names, ", "), perr), ExitInternalError)
				continue
			}
		}
		if rerr != nil && portUnheld(rerr, t) {
			match, cerr := containerByPort(port, "")
			if match != nil {
				found.containers = append(found.containers, pipeline.ContainerTarget{Match: match, Target: t})
				continue
			}
			if cerr != nil && !runtimeDenied(cerr) {
				fail(t, fmt.Sprintf("can't tell which container publishes port %d: %v", port, cerr), ExitInternalError)
				continue
			}
			rerr = maybePublished(rerr, cerr)
		}
		if slices.Contains(pids, 1) && heldForJob(port) {
			found.jobPorts = append(found.jobPorts, port)
			if pids = slices.DeleteFunc(pids, func(pid int) bool { return pid == 1 }); len(pids) == 0 {
				continue
			}
		}
		if err := record(t, pids, rerr); err != nil {
			return found, err
		}
	}
	for _, file := range spec.files {
		if err := resolve(model.Target{Type: model.TargetFile, Value: file}); err != nil {
			return found, err
		}
	}
	for _, name := range spec.containers {
		matches, rerr := procpkg.ResolveContainer(name, exact)
		if len(matches) == 0 {
			t := model.Target{Type: model.TargetContainer, Value: name}
			procpkg.WithoutAsking(rerr, func() {
				brief, _, code := resolveFailure(t, noContainerError(name, exact, rerr))
				fail(t, brief, code, suggestions(cmd, t, code, false)...)
			})
		}
		for _, m := range matches {
			found.containers = append(found.containers, pipeline.ContainerTarget{Match: m, Target: model.Target{Type: model.TargetContainer, Value: name}})
		}
	}
	return found, nil
}

// unlistedPID explains a --pid that exists but isn't among the processes the
// run lists: one of the kernel's own, which it leaves out; a Linux thread,
// which it explains as part of its process (witr --pid explains a thread as
// a process of its own); or a process this user can't see, such as another
// user's under Linux's hidepid or FreeBSD's see_other_uids=0, which is a
// permission problem, as for witr --pid.
func unlistedPID(pid int) (string, int) {
	if kernelPID(pid) {
		return fmt.Sprintf("process %d belongs to the kernel, which witr all leaves out", pid), ExitNotFound
	}
	if tgid := threadGroup(pid); tgid > 0 {
		return fmt.Sprintf("%d is a thread of process %d, which witr all explains as a whole: witr all --pid %d", pid, tgid, tgid), ExitNotFound
	}
	if gonePID(pid) { // exited since
		return procpkg.NoSuchProcess(pid), ExitNotFound
	}
	return fmt.Sprintf("process %d exists but can't be read (insufficient permissions)", pid), ExitPermission
}

// unseen explains a target none of whose processes the run explained: they are
// the kernel's own or witr's, which it leaves out, or have ended since they
// were found.
func unseen(pids []int) (string, int) {
	kernels := slices.DeleteFunc(slices.Clone(pids), func(pid int) bool { return !kernelPID(pid) })
	switch {
	case len(kernels) == 1:
		return unlistedPID(kernels[0])
	case slices.Contains(pids, os.Getpid()):
		return fmt.Sprintf("process %d is witr itself, which witr all leaves out", os.Getpid()), ExitNotFound
	case len(kernels) == 0 && slices.ContainsFunc(pids, gonePID):
		return pipeline.Ended(len(pids)), ExitNotFound
	case len(kernels) == 0:
		return unlistedPID(pids[0])
	}
	return fmt.Sprintf("the %d processes that matched belong to the kernel, which witr all leaves out", len(kernels)), ExitNotFound
}

// gonePID, listedPIDs, kernelPID, threadGroup, portHolders and heldForJob
// (whether launchd holds a port for a job) read the system for
// resolveAllTargets; variables so tests needn't.
var (
	portHolders = target.Resolve
	heldForJob  = func(port int) bool {
		job, _ := source.SocketJobSource(port)
		return job != nil
	}
	kernelPID   = procpkg.KernelPID
	threadGroup = procpkg.ThreadGroup
	gonePID     = procpkg.Gone
	listedPIDs  = func() map[int]bool {
		list, err := procpkg.ListAll()
		if err != nil {
			return map[int]bool{}
		}
		pids := make(map[int]bool, len(list))
		for _, p := range list {
			pids[p.PID] = true
		}
		return pids
	}
)

// allHint is the witr all command that explains every match of an ambiguous
// target, or "" for targets it doesn't take. A name that starts with "-" goes
// last, after "--", so it isn't read as a flag.
func allHint(t model.Target, exact, env bool) string {
	var cmd string
	switch t.Type {
	case model.TargetName:
		if strings.HasPrefix(t.Value, "-") {
			cmd = "witr all"
			if exact {
				cmd += " --exact"
			}
			if env {
				cmd += " --env"
			}
			return cmd + " -- " + output.ShellQuote(t.Value)
		}
		cmd = "witr all " + output.ShellQuote(t.Value)
	case model.TargetPort:
		cmd = "witr all --port " + output.ShellQuote(t.Value)
	case model.TargetFile:
		cmd = "witr all --file " + output.ShellQuote(t.Value)
	default:
		return ""
	}
	if exact && t.Type == model.TargetName {
		cmd += " --exact"
	}
	if env {
		cmd += " --env"
	}
	return cmd
}
