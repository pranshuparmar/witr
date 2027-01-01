//go:build linux || darwin || freebsd || windows

package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/pipeline"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/internal/tui"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

var (
	version   = "v0.0.0-dev"
	commit    = "unknown"
	buildDate = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "witr [process name...]",
	Short: "Why is this running?",
	Long:  "witr explains why a process is running, found by name, PID, port, container or open file, by tracing what started it and what manages it. When it isn't running, witr explains how it ended and what ended it.",
	Args:  cobra.ArbitraryArgs,
	CompletionOptions: cobra.CompletionOptions{
		HiddenDefaultCmd:  false,
		DisableDefaultCmd: false,
		DisableNoDescFlag: false,
	},
	Example: _genExamples(),
	RunE:    runApp,
}

func _genExamples() string {

	return `
  # Inspect a running process by name
  witr redis-server

  # Look up a process by PID
  witr --pid 1234

  # Find the process listening on a specific port
  witr --port 5432

  # Find the process holding a file open
  witr --file /var/lib/dpkg/lock

  # Inspect a container by name
  witr --container redis

  # Inspect a process by name with exact matching (no fuzzy search)
  witr bun --exact

  # Show the full process ancestry (who started whom)
  witr mysqld --tree

  # Show only warnings (deleted binary, restarts, stopped, ...) and notes
  witr dockerd --warnings

  # Display only environment variables of the process
  witr --pid 1234 --env

  # Short, single-line output (useful for scripts)
  witr --port 22 --short

  # Disable colorized output (CI or piping)
  witr --port 5432 --no-color

  # Keep the colors in a pipe (a pager, or fzf's preview)
  witr --port 5432 --force-color | less -R

  # Output machine-readable JSON
  witr --port 3000 --json

  # Show extended process information (memory, I/O, file descriptors)
  witr mysqld --verbose

  # Combine flags: inspect port, show environment variables, output JSON
  witr --port 8080 --env --json

  # Multiple inputs
  witr mysqld redis-server
  witr --port 8080 --port 3000
  witr --pid 1234 --pid 5678

  # Mixed inputs
  witr redis-server --pid 1234 --port 8080

  # Every running process, or every one that matches (see witr all --help)
  witr all --summary
  witr all nginx

  # What failed, crashed or was killed, and why (see witr down --help)
  witr down
  witr down certbot
`
}

// Exit codes
const (
	ExitOK           = 0
	ExitWarnings     = 1
	ExitNotFound     = 2
	ExitPermission   = 3
	ExitInvalidInput = 4
	// ExitInternalError is distinct from ExitWarnings so scripts can tell an
	// unexpected witr failure apart from "process found, has warnings".
	ExitInternalError = 5
	// ExitCauseUnknown: the process was found, but what started it can't be
	// traced. Its warnings say why.
	ExitCauseUnknown = 6
)

// exitSeverity ranks exit codes across several targets, where the most
// severe wins. Cause unknown is a finding, like warnings, so it ranks below
// every failure despite its number.
var exitSeverity = map[int]int{
	ExitOK:            0,
	ExitWarnings:      1,
	ExitCauseUnknown:  2,
	ExitNotFound:      3,
	ExitPermission:    4,
	ExitInvalidInput:  5,
	ExitInternalError: 6,
}

// exitCodeError wraps an error with a specific exit code.
type exitCodeError struct {
	code int
	err  error
}

func (e *exitCodeError) Error() string { return e.err.Error() }
func (e *exitCodeError) Unwrap() error { return e.err }

func withExitCode(code int, err error) error {
	return &exitCodeError{code: code, err: err}
}

func Execute() {
	applyPOSIXTZ()
	procpkg.UseFullAccess()
	out := &stdoutWriter{w: os.Stdout}
	rootCmd.SetOut(out)
	err := rootCmd.Execute()
	var ece *exitCodeError
	failed := errors.As(err, &ece) && ece.code == ExitInternalError
	if out.err != nil && !failed {
		fmt.Fprintf(os.Stderr, "witr: can't write the output: %v\n", out.err)
		os.Exit(ExitInternalError)
	}
	if err == nil {
		return
	}

	if ece != nil {
		os.Exit(ece.code)
	}
	// Errors without a code come from cobra's own parsing: an unknown flag, a
	// flag missing its value, a bad argument.
	os.Exit(ExitInvalidInput)
}

func init() {
	addAllFlags(allCmd)
	allCmd.SetFlagErrorFunc(allFlagError)
	addDownFlags(downCmd)
	downCmd.SetFlagErrorFunc(downFlagError)
	rootCmd.AddCommand(allCmd, downCmd, skillCmd, mcpCmd)
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error { return hintFlag(cmd, err) })
	rootCmd.InitDefaultCompletionCmd()
	// Cobra's help command shows the root help and succeeds for a topic it
	// doesn't know.
	rootCmd.InitDefaultHelpCmd()
	if h, _, err := rootCmd.Find([]string{"help"}); err == nil && h.Name() == "help" && h.Run != nil {
		show := h.Run
		h.Run = nil
		h.RunE = func(c *cobra.Command, args []string) error {
			if cmd, rest, err := c.Root().Find(args); cmd == nil || err != nil || len(rest) > 0 {
				return withExitCode(ExitInvalidInput, fmt.Errorf("unknown help topic %q; run witr --help for usage", strings.Join(args, " ")))
			}
			show(c, args)
			return nil
		}
	}
	// Cobra's completion command prints its help and succeeds without a shell,
	// or with one it doesn't know (tcsh), so `witr completion tcsh > file`
	// would quietly write the help text.
	if c, _, err := rootCmd.Find([]string{"completion"}); err == nil && c.Name() == "completion" {
		c.RunE = func(cmd *cobra.Command, _ []string) error {
			return withExitCode(ExitInvalidInput, fmt.Errorf("specify a shell: witr completion bash, zsh, fish or powershell"))
		}
	}
	keepListCompletion(rootCmd)
	rootCmd.Version = version
	rootCmd.SetErr(output.NewSafeTerminalWriter(os.Stderr))

	rootCmd.Flags().StringSliceP("pid", "p", nil, "pid(s) to look up (repeatable)")
	rootCmd.Flags().StringSliceP("port", "o", nil, "port(s) to look up (repeatable)")
	addPathsFlag(rootCmd.Flags(), "file", "f", "file(s) held open by a process (repeatable)")
	rootCmd.Flags().StringSliceP("container", "c", nil, "container(s) to look up (repeatable)")
	addOutputFlags(rootCmd)
	rootCmd.Flags().Bool("warnings", false, "show only warnings and notes")
	rootCmd.Flags().Bool("env", false, "show environment variables for the process")
	rootCmd.Flags().BoolP("exact", "x", false, "match the whole name, or a whole command-line argument (no substring search)")
	rootCmd.Flags().BoolP("interactive", "i", false, "interactive mode (TUI)")
	for _, name := range []string{"pid", "port", "container"} {
		fl := rootCmd.Flags().Lookup(name)
		fl.Value = &emptyAware{Value: fl.Value}
		fl.DefValue = ""
	}
	registerTargetCompletions(rootCmd, "pid")
}

// addOutputFlags adds the output flags witr and witr all share.
func addOutputFlags(cmd *cobra.Command) {
	cmd.Flags().BoolP("short", "s", false, "show only ancestry")
	cmd.Flags().BoolP("tree", "t", false, "show only ancestry as a tree")
	cmd.Flags().Bool("json", false, "show result as JSON")
	cmd.Flags().Bool("no-color", false, "disable colorized output")
	cmd.Flags().Bool("force-color", false, "colorize output even in a pipe or a file")
	cmd.Flags().Bool("verbose", false, "show extended process information")
}

// appFlags holds all parsed CLI flags for convenience.
type appFlags struct {
	short      bool
	tree       bool
	json       bool
	warn       bool
	noColor    bool
	forceColor bool
	verbose    bool
	exact      bool
	env        bool

	// given has what this run printed for one target and needn't for the
	// next (first).
	given map[string]bool
}

// showsLogin reports whether the output names the SSH login a process comes
// from.
func (f appFlags) showsLogin() bool { return !f.short && !f.tree && !f.warn && !f.env }

func runApp(cmd *cobra.Command, args []string) error {
	if err := setUpColor(cmd); err != nil {
		return err
	}
	interactiveFlag, _ := cmd.Flags().GetBool("interactive")
	if interactiveFlag {
		// The TUI is a view of its own: an output mode would be ignored.
		for _, mode := range []string{"json", "short", "tree", "warnings", "env", "verbose"} {
			if boolFlag(cmd, mode) {
				return withExitCode(ExitInvalidInput, fmt.Errorf("--%s can't be used with --interactive", mode))
			}
		}
		// The TUI opens on all its targets at once, so what is suggested for
		// one keeps the others.
		targets := orderedTargets(cmd, os.Args[1:], args)
		for _, t := range targets {
			if err := target.Validate(t); err != nil {
				cmd.PrintErrln(withSuggestions(err.Error(), ExitInvalidInput, suggestions(cmd, t, ExitInvalidInput, false)))
				cmd.SilenceErrors = true
				return withExitCode(ExitInvalidInput, err)
			}
		}
		return runInteractive(targets, boolFlag(cmd, "exact"))
	}

	envFlag, _ := cmd.Flags().GetBool("env")
	// Collect all targets preserving command-line order
	targets := orderedTargets(cmd, os.Args[1:], args)

	// With no target the TUI opens, unless an output mode was asked for: that
	// needs something to explain, and gets the "must specify" error below.
	outputMode := envFlag || boolFlag(cmd, "short") || boolFlag(cmd, "tree") || boolFlag(cmd, "json") || boolFlag(cmd, "warnings") || boolFlag(cmd, "verbose")
	if !outputMode && len(targets) == 0 {
		return runInteractive(nil, false)
	}

	flags := appFlags{
		env:        envFlag,
		exact:      boolFlag(cmd, "exact"),
		short:      boolFlag(cmd, "short"),
		tree:       boolFlag(cmd, "tree"),
		json:       boolFlag(cmd, "json"),
		warn:       boolFlag(cmd, "warnings"),
		noColor:    boolFlag(cmd, "no-color"),
		forceColor: boolFlag(cmd, "force-color"),
		verbose:    boolFlag(cmd, "verbose"),
		given:      map[string]bool{},
	}

	if len(targets) == 0 {
		return withExitCode(ExitInvalidInput, fmt.Errorf("must specify --pid, --port, --file, --container, or a process name"))
	}

	outw := cmd.OutOrStdout()
	outp := output.NewPrinter(outw)
	multiMode := len(targets) > 1
	colorEnabled := useColor(flags, outw)

	// For JSON multi-output, collect all JSON strings and wrap in array
	var jsonResults []string
	highestExit := ExitOK

	defer procpkg.Question()()
	for i, t := range targets {
		if multiMode && !flags.json {
			printDivider(outw, t, colorEnabled, i > 0)
		}

		exitCode := processTarget(cmd, outw, outp, t, flags, multiMode, &jsonResults)
		if exitSeverity[exitCode] > exitSeverity[highestExit] {
			highestExit = exitCode
		}
	}

	// Emit JSON array for multi-target
	if flags.json && multiMode {
		indented := make([]string, len(jsonResults))
		for i, r := range jsonResults {
			lines := strings.Split(r, "\n")
			for j := range lines {
				if j > 0 {
					lines[j] = "  " + lines[j]
				}
			}
			indented[i] = "  " + strings.Join(lines, "\n")
		}
		fmt.Fprintf(outw, "[\n%s\n]\n", strings.Join(indented, ",\n"))
	}

	if highestExit > ExitOK {
		cmd.SilenceErrors = true
		return withExitCode(highestExit, fmt.Errorf("completed with exit code %d", highestExit))
	}
	return nil
}

func boolFlag(cmd *cobra.Command, name string) bool {
	v, _ := cmd.Flags().GetBool(name)
	return v
}

// flagTakesValue reports whether a raw argv token names a non-boolean flag
// whose value is the following token (e.g. "--config foo"). It lets the
// order-preserving parser take flag-arity from cobra's flag set instead of
// assuming every non-target flag is boolean — so a future string-valued flag
// won't have its value mistaken for a target.
func flagTakesValue(cmd *cobra.Command) func(string) bool {
	return func(arg string) bool {
		if strings.Contains(arg, "=") {
			return false // value is attached: --flag=value
		}
		if name, ok := strings.CutPrefix(arg, "--"); ok {
			if f := cmd.Flags().Lookup(name); f != nil {
				return f.NoOptDefVal == ""
			}
		} else if sh, ok := strings.CutPrefix(arg, "-"); ok && len(sh) == 1 {
			if f := cmd.Flags().ShorthandLookup(sh); f != nil {
				return f.NoOptDefVal == ""
			}
		}
		return false
	}
}

// collectTargetsInOrder walks the raw command-line arguments to build a target
// list that preserves the order the user typed them in. takesValue reports
// whether a non-target flag consumes the following token as its value.
func collectTargetsInOrder(rawArgs []string, positionalArgs []string, takesValue func(string) bool) []model.Target {
	var targets []model.Target
	positionalIdx := 0

	// Map flag names to target types
	flagType := map[string]model.TargetType{
		"-p": model.TargetPID, "--pid": model.TargetPID,
		"-o": model.TargetPort, "--port": model.TargetPort,
		"-f": model.TargetFile, "--file": model.TargetFile,
		"-c": model.TargetContainer, "--container": model.TargetContainer,
	}

	// Track which positional args we've placed so we can insert them in order
	// between flag-based targets
	i := 0
	for i < len(rawArgs) {
		arg := rawArgs[i]

		// "--" ends option parsing (POSIX): everything after it is positional,
		// matching how cobra fills positionalArgs.
		if arg == "--" {
			break
		}

		// Check for --flag=value form
		if strings.HasPrefix(arg, "--") {
			if eqIdx := strings.Index(arg, "="); eqIdx >= 0 {
				flagName := arg[:eqIdx]
				flagVal := arg[eqIdx+1:]
				if tt, ok := flagType[flagName]; ok {
					targets = appendTargetValues(targets, tt, flagVal)
				}
				i++
				continue
			}
		}

		// Check for -f value or --flag value form
		if tt, ok := flagType[arg]; ok {
			if i+1 < len(rawArgs) {
				i++
				targets = appendTargetValues(targets, tt, rawArgs[i])
			}
			i++
			continue
		}

		// Non-target flag. If it's a value-taking flag in space form
		// (--flag value, not --flag=value), skip its value too so the value
		// isn't mistaken for a positional target.
		if strings.HasPrefix(arg, "-") {
			if takesValue(arg) && i+1 < len(rawArgs) {
				i++ // consume the flag's value
			}
			i++
			continue
		}

		// Positional argument — use it as a name target
		if positionalIdx < len(positionalArgs) {
			targets = append(targets, model.Target{Type: model.TargetName, Value: positionalArgs[positionalIdx]})
			positionalIdx++
		}
		i++
	}

	// Append any remaining positional args that weren't matched
	for positionalIdx < len(positionalArgs) {
		targets = append(targets, model.Target{Type: model.TargetName, Value: positionalArgs[positionalIdx]})
		positionalIdx++
	}

	return targets
}

// appendTargetValues adds the targets one flag value names: a comma list's
// items, or for --file the one path, as given. An empty value is a target
// too, for Validate to reject: a script passing an unset variable
// (--pid "$PID") must not lose the target and open the TUI or explain only
// the others.
func appendTargetValues(targets []model.Target, tt model.TargetType, raw string) []model.Target {
	values := strings.Split(raw, ",")
	if tt == model.TargetFile {
		values = []string{raw}
	}
	for _, v := range values {
		if tt != model.TargetFile {
			v = strings.TrimSpace(v)
		}
		targets = append(targets, model.Target{Type: tt, Value: v})
	}
	return targets
}

// orderedTargets returns the targets in the order they were typed. The walk
// over the raw arguments only exists to recover that order, so whenever it
// disagrees with what cobra parsed, cobra's values win and no target is lost.
func orderedTargets(cmd *cobra.Command, rawArgs, args []string) []model.Target {
	ordered := collectTargetsInOrder(expandShortFlags(rawArgs, shortFlagArity(cmd)), args, flagTakesValue(cmd))
	if parsed := parsedTargets(cmd, args); !sameTargets(ordered, parsed) {
		return parsed
	}
	return ordered
}

// shortFlagArity reports whether a one-letter flag exists and takes a value.
func shortFlagArity(cmd *cobra.Command) func(string) (known, takesValue bool) {
	return func(short string) (bool, bool) {
		f := cmd.Flags().ShorthandLookup(short)
		if f == nil {
			return false, false
		}
		return true, f.NoOptDefVal == ""
	}
}

// expandShortFlags rewrites combined and attached short flags into separate
// tokens, the way pflag reads them: -sp 1 becomes -s -p 1, and -p1 or -p=1
// becomes -p 1. Everything after "--" is left alone.
func expandShortFlags(args []string, arity func(string) (known, takesValue bool)) []string {
	out := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "--" {
			return append(out, args[i:]...)
		}
		if len(arg) < 3 || arg[0] != '-' || arg[1] == '-' {
			out = append(out, arg)
			continue
		}
		rest := arg[1:]
		for rest != "" {
			known, takesValue := arity(rest[:1])
			if !known {
				out = append(out, "-"+rest) // left for cobra to reject
				break
			}
			out = append(out, "-"+rest[:1])
			rest = rest[1:]
			if takesValue {
				if v := strings.TrimPrefix(rest, "="); v != "" {
					out = append(out, v)
				}
				break
			}
		}
	}
	return out
}

// parsedTargets lists the targets cobra parsed, grouped by type.
func parsedTargets(cmd *cobra.Command, args []string) []model.Target {
	var targets []model.Target
	for _, name := range args {
		targets = append(targets, model.Target{Type: model.TargetName, Value: name})
	}
	for _, f := range []struct {
		name string
		typ  model.TargetType
	}{
		{"pid", model.TargetPID},
		{"port", model.TargetPort},
		{"file", model.TargetFile},
		{"container", model.TargetContainer},
	} {
		for _, v := range stringsFlag(cmd, f.name) {
			targets = append(targets, model.Target{Type: f.typ, Value: v})
		}
	}
	return targets
}

// sameTargets reports whether a and b hold the same targets in any order.
func sameTargets(a, b []model.Target) bool {
	if len(a) != len(b) {
		return false
	}
	count := map[model.Target]int{}
	for _, t := range a {
		count[t]++
	}
	for _, t := range b {
		if count[t]--; count[t] < 0 {
			return false
		}
	}
	return true
}

// targetLabel returns a human-readable label for the divider.
func targetLabel(t model.Target) string {
	switch t.Type {
	case model.TargetPID:
		return fmt.Sprintf("pid: %s", t.Value)
	case model.TargetPort:
		return fmt.Sprintf("port: %s", t.Value)
	case model.TargetFile:
		return fmt.Sprintf("file: %s", t.Value)
	case model.TargetContainer:
		return fmt.Sprintf("container: %s", t.Value)
	default:
		return fmt.Sprintf("name: %s", t.Value)
	}
}

func printDivider(w io.Writer, t model.Target, colorEnabled bool, needsNewline bool) {
	output.PrintDivider(w, targetLabel(t), colorEnabled, needsNewline)
}

// jsonErrorEntry returns a JSON string representing a failed target lookup.
func jsonErrorEntry(t model.Target, errMsg string) string {
	return jsonMatchEntry(t, errMsg, nil, model.Result{})
}

// jsonMatchEntry is a failed lookup. For an ambiguous target matches lists the
// candidates, so a script can re-run against the one it wants; how has the
// programs a name fits less closely than those, or not closely enough, what
// of that name failed, and what wasn't looked at. hints are the command lines
// t may have been meant as.
func jsonMatchEntry(t model.Target, errMsg string, matches any, how model.Result, hints ...model.Suggestion) string {
	data, _ := output.ToFailureJSON(output.Failure{
		Target: t, Error: errMsg, Matches: matches,
		NotRunning: how.NotRunning, NearMatches: how.NearMatches, Suggestions: hints, Notes: how.Notes,
	})
	return data
}

// emitJSON adds an entry to the multi-target JSON array, or prints it as the
// whole output for a single target.
func emitJSON(outw io.Writer, entry string, multiMode bool, jsonResults *[]string) {
	if multiMode {
		*jsonResults = append(*jsonResults, entry)
		return
	}
	fmt.Fprintln(outw, entry)
}

// emitJSONResult emits a rendered JSON entry, or an error entry for t when
// rendering failed, so --json output never mixes in plain text.
func emitJSONResult(outw io.Writer, t model.Target, jsonStr string, err error, multiMode bool, jsonResults *[]string) int {
	if err != nil {
		emitJSON(outw, jsonErrorEntry(t, "failed to generate json output: "+err.Error()), multiMode, jsonResults)
		return ExitInternalError
	}
	emitJSON(outw, jsonStr, multiMode, jsonResults)
	return ExitOK
}

// The lookups processTarget makes, as variables so tests needn't read the
// system or run the container runtimes.
var (
	resolveTarget      = target.Resolve
	groupMatches       = target.Group
	findName           = target.FindName
	groupNamed         = target.GroupNamed
	publishedContainer = procpkg.PublishedContainer
)

// processTarget handles resolving and rendering a single target.
// Returns the exit code for this target.
func processTarget(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, flags appFlags, multiMode bool, jsonResults *[]string) int {
	if err := target.Validate(t); err != nil {
		reportHinted(cmd, outp, t, err.Error(), ExitInvalidInput, flags, multiMode, jsonResults)
		return ExitInvalidInput
	}

	if t.Type == model.TargetContainer {
		return processContainerTarget(cmd, outw, outp, t, flags, multiMode, jsonResults)
	}

	if t.Type == model.TargetName && !flags.exact {
		return processName(cmd, outw, outp, t, flags, multiMode, jsonResults)
	}

	pids, err := resolveTarget(t, flags.exact)
	if err == nil && len(pids) == 0 {
		err = target.NotFound("no matching process found")
	}
	if err != nil {
		return handleResolveError(cmd, outw, outp, t, err, flags, multiMode, jsonResults)
	}

	// A port published for a container, through docker-proxy (often one each
	// for IPv4 and IPv6) or Docker Desktop's forwarders, is explained by the
	// container behind it: its main process when that is visible here,
	// otherwise the runtime's view of it. --env shows the main process's
	// environment, not the forwarder's.
	if t.Type == model.TargetPort {
		if port, convErr := strconv.Atoi(t.Value); convErr == nil {
			match, names, perr := publishedContainer(port, pids)
			if match != nil {
				return explainContainer(cmd, outw, outp, t, "port "+t.Value, match, flags, multiMode, jsonResults, output.PublishedNote(names, pids))
			}
			if perr != nil {
				return handleResolveError(cmd, outw, outp, t, fmt.Errorf("port %d is published by %s, but witr can't tell for which container: %w", port, strings.Join(names, ", "), perr), flags, multiMode, jsonResults)
			}
		}
	}

	// Matches of one program (a server and its workers, a browser and its
	// helpers) are explained by the process that started the rest, or for
	// workers left on a port by a master that exited, by the first of them;
	// only separate programs are the user's to pick from. A container found
	// by its name is explained by its program, not by its conmon.
	var how model.Result
	if t.Type == model.TargetName {
		name := strings.TrimSpace(t.Value)
		failed, late := failedByName(cmd, t, flags, func() target.Fit { return exactFit(name) })
		if pids = slices.DeleteFunc(pids, hasExited); len(pids) == 0 {
			return handleResolveError(cmd, outw, outp, t, target.NameNotFound(name), flags, multiMode, jsonResults)
		}
		how.NotRunning, how.Notes = failed, flags.lateNote(late)
	}
	if target.NeedsGroup(t, pids) {
		groups := groupMatches(t, pids)
		if len(groups) > 1 {
			return reportChoices(cmd, outw, outp, t, groups, how, flags, multiMode, jsonResults)
		}
		return explainMatch(cmd, outw, outp, t, groups[0], how, flags, multiMode, jsonResults)
	}
	return explainProcess(cmd, outw, outp, t, pids[0], how, flags, multiMode, jsonResults)
}

// processName explains the process a name fits closest. Programs it fits less
// closely are named beside it; ones that only mention the name, on their
// command line or inside a longer word, answer nothing: the lookup fails and
// names them.
func processName(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, flags appFlags, multiMode bool, jsonResults *[]string) int {
	name := strings.TrimSpace(t.Value)
	found, err := findName(name)
	if err != nil {
		return handleResolveError(cmd, outw, outp, t, err, flags, multiMode, jsonResults)
	}
	answers := target.Answers(found)
	if len(answers) == 0 {
		return reportMentions(cmd, outw, outp, t, target.Matching(found), flags, multiMode, jsonResults)
	}
	best, others := target.Closest(groupNamed(name, answers))
	failed, late := failedByName(cmd, t, flags, func() target.Fit { return best[0].Fit })
	if left := stillThere(found); len(left) < len(found) {
		if answers = target.Answers(left); len(answers) == 0 {
			return reportMentions(cmd, outw, outp, t, target.Matching(left), flags, multiMode, jsonResults)
		}
		best, others = target.Closest(groupNamed(name, answers))
	}
	how := model.Result{NearMatches: nearMatches(others, flags.json), NotRunning: failed, Notes: flags.lateNote(late)}
	if len(best) > 1 {
		return reportChoices(cmd, outw, outp, t, best, how, flags, multiMode, jsonResults)
	}
	return explainMatch(cmd, outw, outp, t, best[0], how, flags, multiMode, jsonResults)
}

// explainMatch explains the only program that answers t, with the matches that
// belong to it.
func explainMatch(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, m target.Match, how model.Result, flags appFlags, multiMode bool, jsonResults *[]string) int {
	how.AlsoMatched = underMatches(m, flags.json)
	if t.Type == model.TargetName && !flags.exact {
		how.MatchedBy = m.Fit.String()
		if m.Fit == target.Argument {
			how.MatchedArgument = target.MatchedArgument(strings.TrimSpace(t.Value), procpkg.GetCmdline(m.Process.PID))
			// Nothing is called that, so "port 22" or a bare number most likely
			// meant something else than who has the word on their command line.
			if !flags.env && !flags.short && !flags.tree && !flags.warn {
				how.Suggestions = flags.once(notAName(cmd, t, multiMode))
			}
		}
	}
	return explainProcess(cmd, outw, outp, t, m.Process.PID, how, flags, multiMode, jsonResults)
}

// exited is procpkg.Gone; a variable for tests.
var exited = procpkg.Gone

// hasExited reports whether a process that a lookup found has exited since:
// it can wait seconds for a container runtime before it answers.
func hasExited(pid int) bool { return pid > 0 && exited(pid) }

// stillThere are those of found that haven't exited since.
func stillThere(found []target.Found) []target.Found {
	return slices.DeleteFunc(slices.Clone(found), func(f target.Found) bool { return hasExited(f.PID) })
}

// stillRunning are those of groups that haven't exited since. A program that
// has gives way to the first of what it started that hasn't.
func stillRunning(groups []target.Match) []target.Match {
	var out []target.Match
	for _, g := range groups {
		g.Under = slices.DeleteFunc(slices.Clone(g.Under), func(p model.Process) bool { return hasExited(p.PID) })
		if hasExited(g.Process.PID) {
			if len(g.Under) == 0 {
				continue
			}
			g.Process, g.Under = g.Under[0], g.Under[1:]
		}
		out = append(out, g)
	}
	return out
}

// findFailed is ending.Failed, and procCandidates target.Candidates; variables
// for tests.
var (
	findFailed     = ending.Failed
	procCandidates = target.Candidates
)

// exactFit is how what --exact found for name fits it: --exact takes a whole
// name first, and else a whole argument.
func exactFit(name string) target.Fit {
	candidates, skip := procCandidates()
	if _, ok := target.Called(name, candidates, skip, hintSystem.Services, target.Way{Exact: true}); ok {
		return target.IsName
	}
	return target.Argument
}

// failedByName explains the services that go by t, a name, and failed, for the
// views that show it, beside what the lookup found: what was meant may be down
// though something else of the name runs. Containers are looked for only if the
// name is just an argument of what was found, since the runtimes take longer to
// ask. fit is how the name fits what was found. late is which of them didn't
// answer in time, "" for none (lateNote).
func failedByName(cmd *cobra.Command, t model.Target, flags appFlags, fit func() target.Fit) (failed []model.Ending, late string) {
	if flags.env || flags.short || flags.tree || flags.warn {
		return nil, ""
	}
	// "port 22" is about a port, and so may a number be.
	if typed(cmd) && hint.SaysType(commandLine(cmd), t, hintSystem) {
		return nil, ""
	}
	_, err := strconv.Atoi(strings.TrimSpace(t.Value))
	failed, late = findFailed(t.Value, flags.exact, err != nil && fit() == target.Argument)
	if late != "" {
		runtimesWaited = hintWait // the suggestions needn't wait for it again
	}
	return failed, late
}

// lateNote says whose containers failedByName didn't look at, once for several
// targets; none for "".
func (f appFlags) lateNote(late string) []string {
	if late == "" || !f.first(late) {
		return nil
	}
	return []string{late + ", so failed containers of that name weren't looked for (witr --container waits longer)"}
}

// explainProcess explains pid, which answers t; how says how t matched it, in
// the fields of a result that are about that.
func explainProcess(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, pid int, how model.Result, flags appFlags, multiMode bool, jsonResults *[]string) int {
	if flags.env {
		return renderEnv(cmd, outw, outp, t, pid, how, flags, multiMode, jsonResults)
	}

	var systemdService string
	if t.Type == model.TargetPort && pid == 1 && source.IsSystemdRunning() {
		if portNum, err := strconv.Atoi(t.Value); err == nil {
			if svc, err := procpkg.ResolveSystemdService(portNum); err == nil && svc != "" {
				systemdService = svc
			}
		}
	}

	res, err := pipeline.AnalyzePID(pipeline.AnalyzeConfig{
		PID:     pid,
		Verbose: flags.verbose,
		Tree:    flags.tree,
		Target:  t,

		SkipLogin: !flags.showsLogin(),
		LoginLog:  flags.verbose,
	})

	if err != nil {
		return reportUnread(cmd, outw, outp, t, pid, err, flags, multiMode, jsonResults)
	}

	if systemdService != "" {
		res.ResolvedTarget = strings.TrimSuffix(systemdService, ".service")
	}

	setMatched(&res, how)
	addSocketInfo(&res, t)
	addLastExit(&res, flags)
	if flags.json {
		res.Notes = append(res.Notes, how.Notes...)
	}
	code := renderResult(outw, res, flags, multiMode, jsonResults)
	if !flags.json {
		printLookupNotes(outw, how.Notes)
	}
	return code
}

// printLookupNotes says after an answer what its lookup left out. The Notes
// line has what is about the process.
func printLookupNotes(outw io.Writer, notes []string) {
	for _, n := range notes {
		fmt.Fprintf(outw, "\n%s\n", n)
	}
}

// setMatched copies to res how its target matched the process.
func setMatched(res *model.Result, how model.Result) {
	res.AlsoMatched, res.NearMatches = how.AlsoMatched, how.NearMatches
	res.MatchedBy, res.MatchedArgument = how.MatchedBy, how.MatchedArgument
	res.NotRunning, res.Suggestions = how.NotRunning, how.Suggestions
}

// renderEnv shows the environment of process pid, for --env; how is as in
// explainProcess.
func renderEnv(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, pid int, how model.Result, flags appFlags, multiMode bool, jsonResults *[]string) int {
	procInfo, err := procpkg.ReadBrief(pid)
	if err != nil {
		return reportUnread(cmd, outw, outp, t, pid, err, flags, multiMode, jsonResults)
	}
	// An environment witr isn't allowed to read is not an empty one.
	if procInfo.EnvUnreadable {
		return reportCode(cmd, outp, t, fmt.Sprintf("can't read the environment of process %d (insufficient permissions)", pid), ExitPermission, flags, multiMode, jsonResults)
	}
	if procInfo.EnvHidden != "" {
		return reportCode(cmd, outp, t, fmt.Sprintf("can't read the environment of process %d: %s", pid, procInfo.EnvHidden), ExitPermission, flags, multiMode, jsonResults)
	}

	// Workers sharing a port's socket are "orphaned" when their master exited,
	// which only the ancestry shows.
	if under := how.AlsoMatched; len(under) > 0 && under[0].SharesSocket {
		if chain, err := procpkg.ResolveAncestry(pid); err == nil && len(chain) > 0 {
			procInfo.ParentExited = chain[len(chain)-1].ParentExited
		}
	}
	resEnv := model.Result{
		Target:   t,
		Process:  procInfo,
		Ancestry: []model.Process{procInfo},
	}
	setMatched(&resEnv, how)

	if flags.json {
		jsonStr, err := output.ToEnvJSON(resEnv)
		return emitJSONResult(outw, t, jsonStr, err, multiMode, jsonResults)
	}
	output.RenderEnvOnly(outw, resEnv, useColor(flags, outw))
	return ExitOK
}

// reportUnread reports that pid, which t was found to be, can't be read. A name
// whose process has exited since is one that nothing has.
func reportUnread(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, pid int, err error, flags appFlags, multiMode bool, jsonResults *[]string) int {
	if t.Type == model.TargetName && hasExited(pid) {
		return handleResolveError(cmd, outw, outp, t, target.NameNotFound(strings.TrimSpace(t.Value)), flags, multiMode, jsonResults)
	}
	return reportError(cmd, outp, t, err, flags, multiMode, jsonResults)
}

// reportError reports a target that failed with err and returns its exit
// code.
func reportError(cmd *cobra.Command, outp output.Printer, t model.Target, err error, flags appFlags, multiMode bool, jsonResults *[]string) int {
	code := classifyLookupError(err, t)
	if code == ExitNotFound && t.Type == model.TargetPID {
		if explained, _ := explainEnding(cmd, cmd.OutOrStdout(), t, err.Error(), nil, flags, multiMode, jsonResults); explained {
			return code
		}
	}
	return reportHinted(cmd, outp, t, err.Error(), code, flags, multiMode, jsonResults)
}

// reportHinted is reportCode with what t may have been meant as.
func reportHinted(cmd *cobra.Command, outp output.Printer, t model.Target, msg string, code int, flags appFlags, multiMode bool, jsonResults *[]string) int {
	hints := flags.once(suggestions(cmd, t, code, multiMode))
	reportFailure(cmd, outp, t, msg, withSuggestions(msg, code, hints), hints, flags, multiMode, jsonResults)
	return code
}

// reportCode reports a target that failed with msg and exit code, with the
// next step for that code, and returns the code.
func reportCode(cmd *cobra.Command, outp output.Printer, t model.Target, msg string, code int, flags appFlags, multiMode bool, jsonResults *[]string) int {
	reportFailure(cmd, outp, t, msg, withHint(msg, code), nil, flags, multiMode, jsonResults)
	return code
}

// handleResolveError handles target resolution errors, including the
// container that may publish a port no visible process holds.
func handleResolveError(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, err error, flags appFlags, multiMode bool, jsonResults *[]string) int {
	// A port no visible process holds may still be published for a container:
	// by a runtime in another namespace (Docker Desktop), or through firewall
	// rules (rootful Podman and nerdctl, Docker without its userland proxy).
	if t.Type == model.TargetPort && portUnheld(err, t) {
		code, ok, cerr := portContainer(cmd, outw, outp, t, flags, multiMode, jsonResults)
		if ok {
			return code
		}
		err = maybePublished(err, cerr)
	}
	brief, full, code := resolveFailure(t, err)
	// A port that something out of sight holds is in use, whatever else
	// would use it isn't running.
	inUse := errors.Is(err, target.ErrSocketOwnerUnknown)
	late := ""
	if code == ExitNotFound && !inUse {
		var explained bool
		if explained, late = explainEnding(cmd, outw, t, brief, nil, flags, multiMode, jsonResults); explained {
			return code
		}
		if rest, ok := strings.CutPrefix(full, brief); ok {
			full = brief + late + rest
		}
	}
	var hints []model.Suggestion
	if hintable(err) {
		if hints = flags.once(suggestions(cmd, t, code, multiMode)); len(hints) > 0 {
			full = withSuggestions(brief+late, code, hints)
		}
	}
	reportFailure(cmd, outp, t, brief, full, hints, flags, multiMode, jsonResults)
	return code
}

// previousEnding is ending.Previous; a variable for tests.
var previousEnding = ending.Previous

// addLastExit adds how the run before this one ended, for the views that
// show it.
func addLastExit(res *model.Result, flags appFlags) {
	if !flags.short && !flags.tree && !flags.warn {
		var note string
		if res.LastExit, note = previousEnding(*res); note != "" {
			res.Notes = append(res.Notes, note)
		}
	}
}

// findEnding looks for why a target isn't running; a variable for tests.
var findEnding = ending.Find

// explainEnding explains why what t names isn't running, when the system has
// something on that, and reports whether it did. msg is the lookup's message,
// near the processes that only mention the name.
// The output modes that are about a process (--tree, --env, --warnings) have
// nothing to show for one that is gone. Something that ended under exactly that
// name answers the question, so what follows it is only another way to read it:
// a number that is a port's, say. After one that has the name in part, whatever
// else may have been meant follows.
//
// When it didn't, late is what the message has to add, "" for nothing: that
// witr can't tell whether a service of that name runs, and that a container
// runtime took too long, so what it has wasn't looked at. Several targets have
// the latter, and the note that says the same, once.
func explainEnding(cmd *cobra.Command, outw io.Writer, t model.Target, msg string, near []model.NearMatch, flags appFlags, multiMode bool, jsonResults *[]string) (explained bool, late string) {
	if flags.env || flags.tree || flags.warn {
		return false, ""
	}
	r := findEnding(t, flags.exact)
	if r.Late != "" {
		runtimesWaited = hintWait // the suggestions needn't wait for it again
	}
	near = slices.DeleteFunc(slices.Clone(near), nearExited)
	if len(r.Endings) == 0 && (len(r.Notes) == 0 || !flags.json) ||
		// "port 22" is about a port, not about a service with that word in its name.
		!r.Named && typed(cmd) && hint.SaysType(commandLine(cmd), t, hintSystem) {
		for _, n := range r.Unsure {
			late += "\n\n" + n
		}
		if r.Late == "" || !flags.first(r.Late) {
			return false, late
		}
		late += "\n\n" + r.Late + ", so containers that aren't running weren't looked at"
		if t.Type == model.TargetName {
			late += " (witr --container waits longer)"
		}
		return false, late
	}
	var hints []model.Suggestion
	switch {
	case flags.short && len(r.Endings) > 0:
	case r.Named:
		hints = flags.once(unclear(cmd, t, multiMode))
	default:
		hints = flags.once(suggestions(cmd, t, ExitNotFound, multiMode))
	}
	switch {
	case flags.json:
		entry, err := output.ToFailureJSON(output.Failure{Target: t, Error: msg, NotRunning: r.Endings, NearMatches: near, Suggestions: hints, Notes: r.Notes})
		return emitJSONResult(outw, t, entry, err, multiMode, jsonResults) == ExitOK, ""
	case flags.short:
		output.RenderEndingShort(outw, r.Endings[0], useColor(flags, outw))
	default:
		if r.Missing != "" && !flags.first(r.Missing) {
			r.Notes = slices.DeleteFunc(slices.Clone(r.Notes), func(n string) bool { return strings.Contains(n, r.Missing) })
		}
		if n := lookupNote(t, msg); n != "" {
			r.Notes = append([]string{n}, r.Notes...)
		}
		output.RenderEnding(outw, t, r, useColor(flags, outw), flags.verbose)
		if len(hints) > 0 {
			fmt.Fprintf(outw, "\n%s\n", output.DidYouMean(hints, ""))
		}
	}
	return true, ""
}

// lookupNote is msg, the message of a lookup for t that found nothing, as a note
// beside why t isn't running, when it says more than that: what still holds the
// port (a closed connection, a listener in a network of its own), or what hides
// processes from this user. "" when it doesn't. A runtime that refused witr is
// left out, as the notes name it already.
func lookupNote(t model.Target, msg string) string {
	msg, _, _ = strings.Cut(msg, maybePublishes)
	value := strings.TrimSpace(t.Value)
	if t.Type == model.TargetName {
		value = strconv.Quote(value)
	} else {
		value = strings.TrimLeft(value, "0") // port 080 is told as 80
	}
	_, more, ok := strings.Cut(msg, value)
	for _, says := range []string{"; ", " that you can see: ", " does not exist, or "} {
		if ok && strings.HasPrefix(more, says) {
			return strings.ToUpper(msg[:1]) + msg[1:]
		}
	}
	return ""
}

// maybePublishes is how maybePublished goes on after a lookup's own message.
const maybePublishes = "; a container may publish it, but witr has "

// maybePublished adds to err, a port lookup that found no process, that a
// container of a runtime witr has no access to may publish the port: through
// firewall rules, no process holds it. denied is containerByPort's error.
func maybePublished(err, denied error) error {
	var de *procpkg.RuntimeDeniedError
	if !errors.As(denied, &de) || !errors.Is(err, target.ErrNotFound) {
		return err
	}
	check := ""
	if !elevated() {
		check = " (" + moreRights() + " can check)"
	}
	return target.NotFound("%s%s%s%s", err, maybePublishes, de, check)
}

// elevated is procpkg.Elevated; a variable for tests.
var elevated = procpkg.Elevated

// moreRights names what gives witr full access on this system.
func moreRights() string {
	if runtime.GOOS == "windows" {
		return "an administrator terminal"
	}
	return "sudo"
}

// portUnheld reports whether a port lookup failed because no process witr
// can see holds the port, so a container may publish it.
func portUnheld(err error, t model.Target) bool {
	return errors.Is(err, target.ErrSocketOwnerUnknown) || errors.Is(err, target.ErrSocketsHidden) ||
		classifyLookupError(err, t) == ExitNotFound
}

// sudoCommand is the command line args ran, under sudo, quoted so that it can
// be pasted: a path with spaces stays one argument, and $(…) in a name isn't
// run.
func sudoCommand(args []string) string {
	words := make([]string, 0, len(args)+1)
	words = append(words, "sudo")
	for _, a := range args {
		words = append(words, output.ShellQuote(a))
	}
	return strings.Join(words, " ")
}

// resolveFailure explains a failed lookup of t, for witr and witr all alike:
// brief is the message for JSON and witr all's errors, full adds the next step
// for text, and code is the exit code.
func resolveFailure(t model.Target, err error) (brief, full string, code int) {
	msg := err.Error()
	trySudo := func(why string) (string, string, int) {
		if rootLacksPtrace() {
			return msg + " (needs CAP_SYS_PTRACE)", msg + "\n\n" + ptraceHint, ExitPermission
		}
		return msg + " (try sudo)", fmt.Sprintf("%s\n\n%s Try running with sudo:\n  %s", msg, why, sudoCommand(slices.Concat([]string{sudoProgram(os.Args[0])}, os.Args[1:]))), ExitPermission
	}
	switch {
	case errors.Is(err, target.ErrUnsupported):
		// Not a failed lookup but one this OS can't do, so no "try a
		// different name/port/PID".
		return msg, msg, ExitInvalidInput
	case errors.Is(err, target.ErrSocketOwnerUnknown) && !ownersHidden():
		// Nothing is hidden (from root, on Windows, which reports every
		// socket's owner, nor on macOS or FreeBSD unless the kernel hides
		// other users' sockets): a socket no process holds is held from
		// outside this system, and sudo can't help.
		return msg + " (no process on this system holds it)", msg + "\n\n" + heldOutsideHint(), ExitNotFound
	case errors.Is(err, target.ErrSocketOwnerUnknown):
		return trySudo("A socket was found for the port, but the owning process could not be detected.\nThis may be due to insufficient permissions.")
	case errors.Is(err, target.ErrSocketsHidden):
		return trySudo(socketsHiddenExplanation(runsUnderRosetta()))
	case errors.Is(err, target.ErrFileHolderHidden):
		return trySudo("Another user's process may hold it: their open files are hidden without root.")
	case runtimeDenied(err) && !elevated():
		if runtime.GOOS == "windows" {
			brief = msg + " (try " + moreRights() + ")"
			return brief, withHint(brief, ExitPermission), ExitPermission
		}
		return trySudo("Listing those containers needs rights your user doesn't have.")
	}
	code = classifyLookupError(err, t)
	return msg, withHint(msg, code), code
}

// reportFailure prints a target that failed: in JSON as its {Target, Error}
// entry, with brief and hints; in text as full, the message with its next step. With
// several targets the text goes in the target's own section on stdout, so the
// sections keep their order; a single target's goes to stderr.
func reportFailure(cmd *cobra.Command, outp output.Printer, t model.Target, brief, full string, hints []model.Suggestion, flags appFlags, multiMode bool, jsonResults *[]string) {
	switch {
	case flags.json:
		emitJSON(cmd.OutOrStdout(), jsonMatchEntry(t, brief, nil, model.Result{}, hints...), multiMode, jsonResults)
	case multiMode:
		lines := strings.Split(full, "\n")
		outp.Printf("Error: %s\n", lines[0])
		for _, line := range lines[1:] {
			outp.Printf("%s\n", line)
		}
	default:
		cmd.PrintErrln(full)
	}
}

// renderResult renders a single result in the selected output mode and
// returns the target's exit code.
func renderResult(outw io.Writer, res model.Result, flags appFlags, multiMode bool, jsonResults *[]string) int {
	colorEnabled := useColor(flags, outw)

	switch {
	case flags.json:
		var jsonStr string
		var err error
		switch {
		case flags.short:
			jsonStr, err = output.ToShortJSON(res)
		case flags.tree:
			jsonStr, err = output.ToTreeJSON(res)
		case flags.warn:
			jsonStr, err = output.ToWarningsJSON(res)
		default:
			jsonStr, err = output.ToJSON(res)
		}
		if code := emitJSONResult(outw, res.Target, jsonStr, err, multiMode, jsonResults); code != ExitOK {
			return code
		}
	case flags.warn:
		output.RenderWarnings(outw, res, colorEnabled)
	case flags.tree:
		output.RenderTree(outw, res, colorEnabled)
	case flags.short:
		output.RenderShort(outw, res, colorEnabled)
	default:
		output.RenderStandard(outw, res, colorEnabled, flags.verbose)
		if len(res.Suggestions) > 0 {
			fmt.Fprintf(outw, "\n%s\n", output.DidYouMean(res.Suggestions, ""))
		}
	}

	switch {
	case source.Untraced(res.Source.Type):
		return ExitCauseUnknown
	case len(res.Warnings) > 0:
		return ExitWarnings
	}
	return ExitOK
}

func Root() *cobra.Command { return rootCmd }

func runInteractive(targets []model.Target, exact bool) error {
	// Without a terminal (a script, a pipe, CI) the TUI would wait forever.
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return withExitCode(ExitInvalidInput, errors.New("interactive mode needs a terminal; give a target to explain: a process name, --pid, --port, --file or --container"))
	}
	v := version
	if v == "v0.0.0-dev" {
		v = ""
	}
	if err := tui.Start(v, targets, exact); err != nil {
		return withExitCode(ExitInternalError, err)
	}
	return nil
}

// processMatches lists every match, each candidate followed by the ones that
// belong to it. described has them by PID.
func processMatches(groups []target.Match, described map[int]model.ProcessMatch) []output.Candidate {
	var matches []output.Candidate
	for _, g := range groups {
		matches = append(matches, output.Candidate{ProcessMatch: described[g.Process.PID]})
		for _, p := range g.Under {
			m := described[p.PID]
			m.SharesSocket = g.SharesSocket
			matches = append(matches, output.Candidate{ProcessMatch: m, Under: g.Process.PID})
		}
	}
	return matches
}

func describeMatch(pid int) model.ProcessMatch {
	m := model.ProcessMatch{PID: pid, Command: "unknown"}
	if proc, err := procpkg.ReadBrief(pid); err == nil {
		m.Command, m.Cmdline = proc.Command, proc.Cmdline
	} else {
		m.Cmdline = procpkg.GetCmdline(pid)
	}
	return m
}

// underMatches are the matches that belong to the process explained. Only
// JSON carries their command lines.
func underMatches(g target.Match, cmdlines bool) []model.ProcessMatch {
	var out []model.ProcessMatch
	for _, p := range g.Under {
		m := model.ProcessMatch{PID: p.PID, Command: p.Command, SharesSocket: g.SharesSocket}
		if cmdlines {
			m.Cmdline = procpkg.GetCmdline(p.PID)
		}
		out = append(out, m)
	}
	return out
}

// nearMatches are the programs a name fits less closely than the answer. Only
// JSON carries their command lines.
func nearMatches(groups []target.Match, cmdlines bool) []model.NearMatch {
	var out []model.NearMatch
	for _, g := range groups {
		m := model.NearMatch{PID: g.Process.PID, Command: g.Process.Command, MatchedBy: g.Fit.String()}
		if cmdlines {
			m.Cmdline = procpkg.GetCmdline(m.PID)
		}
		out = append(out, m)
	}
	return out
}

func nearExited(m model.NearMatch) bool { return hasExited(m.PID) }

// chainsOf is what started each of pids, from the top down to itself, for a
// list of them.
func chainsOf(pids []int) [][]model.Process {
	defer batch.Begin()() // most have the same processes above them
	procpkg.Prefetch(pids, false)
	out := make([][]model.Process, len(pids))
	for i, pid := range pids {
		chain, err := procpkg.ResolveAncestry(pid)
		if err != nil || len(chain) == 0 {
			m := describeMatch(pid)
			chain = []model.Process{{PID: pid, Command: m.Command, Cmdline: m.Cmdline}}
		}
		out[i] = chain
	}
	return out
}

// reportChoices lists the programs that answer t equally well, for the user
// to pick from, and names those a name fits less closely and what of that name
// failed (how).
func reportChoices(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, groups []target.Match, how model.Result, flags appFlags, multiMode bool, jsonResults *[]string) int {
	// What exits while it's described would be listed as unknown.
	chains, described := map[int][]model.Process{}, map[int]model.ProcessMatch{}
	if flags.json {
		for _, g := range groups {
			for _, p := range append([]model.Process{g.Process}, g.Under...) {
				described[p.PID] = describeMatch(p.PID)
			}
		}
		groups = stillRunning(groups)
	} else {
		for {
			var pids []int
			for _, g := range groups {
				if chains[g.Process.PID] == nil {
					pids = append(pids, g.Process.PID)
				}
			}
			if len(pids) == 0 {
				break
			}
			for i, chain := range chainsOf(pids) {
				chains[pids[i]] = chain
			}
			groups = stillRunning(groups)
		}
	}
	switch len(groups) {
	case 0:
		err := target.NotFound("no matching process found")
		if t.Type == model.TargetName {
			err = target.NameNotFound(strings.TrimSpace(t.Value))
		}
		return handleResolveError(cmd, outw, outp, t, err, flags, multiMode, jsonResults)
	case 1:
		return explainMatch(cmd, outw, outp, t, groups[0], how, flags, multiMode, jsonResults)
	}
	hints := flags.once(unclear(cmd, t, multiMode))
	if flags.json {
		matches := processMatches(groups, described)
		emitJSON(outw, jsonMatchEntry(t, fmt.Sprintf("multiple processes matched (%d results)", len(matches)), matches, how, hints...), multiMode, jsonResults)
		return ExitInvalidInput
	}
	var list []output.Listed
	for _, g := range groups {
		list = append(list, output.Choice(chains[g.Process.PID], underMatches(g, false)))
	}
	pick := "witr --pid <pid>"
	if flags.env {
		pick += " --env"
	}
	output.PrintChoices(outp, t.Value, list, how.NearMatches, how.NotRunning, pick, allHint(t, flags.exact, flags.env), useColor(flags, outw))
	printLookupNotes(outw, how.Notes)
	if len(hints) > 0 {
		fmt.Fprintf(outw, "\n%s\n", output.DidYouMean(hints, ""))
	}
	return ExitInvalidInput
}

// reportMentions reports a name that nothing running has, with the processes
// that only mention it and how to explain them.
func reportMentions(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, mentions []target.Found, flags appFlags, multiMode bool, jsonResults *[]string) int {
	name := strings.TrimSpace(t.Value)
	msg := target.NameNotFound(name).Error()
	var near []model.NearMatch
	if flags.json {
		for _, f := range mentions {
			m := describeMatch(f.PID)
			near = append(near, model.NearMatch{PID: m.PID, Command: m.Command, Cmdline: m.Cmdline, MatchedBy: f.Fit.String()})
		}
	}
	// What stopped under that name says more than who mentions it.
	explained, late := explainEnding(cmd, outw, t, msg, near, flags, multiMode, jsonResults)
	if explained {
		return ExitNotFound
	}
	hints := flags.once(suggestions(cmd, t, ExitNotFound, multiMode))
	if flags.json {
		near = slices.DeleteFunc(near, nearExited)
		emitJSON(outw, jsonMatchEntry(t, msg, nil, model.Result{NearMatches: near}, hints...), multiMode, jsonResults)
		return ExitNotFound
	}
	mentions = stillThere(mentions)
	pids := make([]int, len(mentions))
	for i, f := range mentions {
		pids[i] = f.PID
	}
	inName := len(mentions) > 0 && mentions[0].Fit.ByName()
	var list []output.Listed
	for i, chain := range chainsOf(pids) {
		if hasExited(pids[i]) {
			continue // while it was read, so that nothing may be known of it
		}
		argument := ""
		if !inName {
			argument = target.MentionIn(name, chain[len(chain)-1].Cmdline)
		}
		list = append(list, output.Mention(chain, name, argument))
	}
	if len(list) == 0 {
		reportFailure(cmd, outp, t, msg, withSuggestions(msg+late, ExitNotFound, hints), hints, flags, multiMode, jsonResults)
		return ExitNotFound
	}
	// As reportFailure: several targets have their failures on stdout, in
	// their own sections.
	if multiMode {
		outp.Printf("Error: ")
	} else {
		outw = stderrOf(cmd)
		outp = output.NewPrinter(outw)
	}
	outp.Printf("%s", msg)
	fmt.Fprintf(outw, "%s\n\n", late) // a paragraph of its own, which outp would put on msg's line
	if len(hints) > 0 {
		fmt.Fprintf(outw, "%s\n\n", output.DidYouMean(hints, ""))
	}
	output.PrintMentions(outp, list, inName, flags.env, allHint(t, false, flags.env), useColor(flags, outw))
	return ExitNotFound
}

// stderrOf is stderr for a Printer, which makes safe what it prints but keeps
// witr's own colors.
func stderrOf(cmd *cobra.Command) io.Writer {
	w := cmd.ErrOrStderr()
	if safe, ok := w.(output.SafeTerminalWriter); ok {
		return safe.W
	}
	return w
}

func printContainerMultiMatch(outp output.Printer, matches []*model.ContainerMatch, colorEnabled bool) {
	outp.Printf("Multiple matching containers found:\n\n")
	for i, m := range matches {
		name := output.SanitizeTerminal(m.Name)
		image := output.SanitizeTerminal(m.Image)
		status := output.SanitizeTerminal(m.Status)
		ports := output.SanitizeTerminal(m.Ports)
		runtime := output.SanitizeTerminal(m.Runtime)
		if colorEnabled {
			outp.Printf("[%d] %s%s%s (%s)\n", i+1, output.ColorBold, name, output.ColorReset, runtime)
		} else {
			outp.Printf("[%d] %s (%s)\n", i+1, name, runtime)
		}
		detail := "image: " + image
		if status != "" {
			detail += ", status: " + status
		}
		if ports != "" {
			detail += ", ports: " + ports
		}
		outp.Printf("    %s\n", detail)
	}
	outp.Printf("\nRe-run with the exact container name to disambiguate:\n")
	outp.Println("  witr -c <container-name> --exact")
}

// withHint adds the next step to a failure's message by its exit code.
func withHint(msg string, code int) string {
	if code == ExitNotFound {
		return msg + "\n\nNo matching process or service found. Please check your query or try a different name/port/PID.\nFor usage and options, run: witr --help"
	}
	return msg + "\n\nFor usage and options, run: witr --help"
}

// withSuggestions is withHint with what may have been meant instead of a
// general next step, when there is something.
func withSuggestions(msg string, code int, hints []model.Suggestion) string {
	if len(hints) == 0 {
		return withHint(msg, code)
	}
	return msg + "\n\n" + output.DidYouMean(hints, "") + "\n\nFor usage and options, run: witr --help"
}

// hintable reports whether a lookup that failed with err may have been meant
// as something else: not one that this system can't do, nor a port that is in
// use by a process out of sight.
func hintable(err error) bool {
	return !errors.Is(err, target.ErrUnsupported) && !errors.Is(err, target.ErrSocketOwnerUnknown)
}

// classifyError maps an error to its exit code: by the sentinel or type it
// carries, else by words in its message.
func classifyError(err error) int {
	return classify(err, err.Error())
}

// classifyLookupError is classifyError for a failed lookup of t. The message
// may quote t's value, such as a file named "permission denied", so the words
// are looked for only in the rest of it.
func classifyLookupError(err error, t model.Target) int {
	if errors.Is(err, procpkg.ErrDiskSilent) {
		return ExitInternalError // without AbsPath, which would wait for the disk again
	}
	return classify(err, withoutValue(err.Error(), t))
}

// withoutValue blanks t's value out of msg, in each form a lookup's message
// quotes it: as given, Go-quoted, and for a file as its absolute path. The
// longest go first, so a form that holds another goes whole, and each leaves
// a mark behind so the text around it can't join into a word.
func withoutValue(msg string, t model.Target) string {
	forms := []string{t.Value}
	if t.Type == model.TargetFile {
		if abs, err := procpkg.AbsPath(t.Value); err == nil {
			forms = append(forms, abs)
		}
	}
	for _, f := range slices.Clone(forms) {
		forms = append(forms, strconv.Quote(f))
	}
	slices.SortStableFunc(forms, func(a, b string) int { return len(b) - len(a) })
	for _, f := range forms {
		if f != "" {
			msg = blankApart(msg, f)
		}
	}
	return msg
}

// blankApart blanks each occurrence of f in msg that stands apart from the
// text on at least one side, as a quoted or spaced value does, or one the
// text joins ("no"+"t"+" found"). One with letters on both sides is part of a
// word of the message: "su" in "insufficient" isn't the value.
func blankApart(msg, f string) string {
	var b strings.Builder
	for {
		i := strings.Index(msg, f)
		if i < 0 {
			b.WriteString(msg)
			return b.String()
		}
		end := i + len(f)
		before, _ := utf8.DecodeLastRuneInString(msg[:i])
		first, _ := utf8.DecodeRuneInString(f)
		last, _ := utf8.DecodeLastRuneInString(f)
		after, _ := utf8.DecodeRuneInString(msg[end:])
		if i == 0 || !wordRune(before) || !wordRune(first) || end == len(msg) || !wordRune(last) || !wordRune(after) {
			b.WriteString(msg[:i])
			b.WriteByte(0)
		} else {
			b.WriteString(msg[:end])
		}
		msg = msg[end:]
	}
}

func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// classify maps err to its exit code, reading msg, err's message or what is
// left of it, only when err carries no sentinel or type that tells.
func classify(err error, msg string) int {
	// A runtime that didn't answer is an internal error, whatever words the
	// message quotes from the query (a container named "invalid-db").
	var timeout *procpkg.RuntimeTimeoutError
	switch {
	case errors.As(err, &timeout):
		return ExitInternalError
	case runtimeDenied(err):
		return ExitPermission
	case errors.Is(err, target.ErrFileUncheckable),
		errors.Is(err, target.ErrFileHolderHidden),
		errors.Is(err, target.ErrSocketsHidden):
		return ExitPermission
	case errors.Is(err, target.ErrSocketOwnerUnknown):
		if ownersHidden() {
			return ExitPermission
		}
		return ExitNotFound
	case errors.Is(err, target.ErrUnsupported):
		return ExitInvalidInput
	case errors.Is(err, target.ErrNotFound):
		return ExitNotFound
	case errors.Is(err, fs.ErrPermission):
		return ExitPermission
	}
	msg = strings.ToLower(msg)
	switch {
	case strings.Contains(msg, "permission denied") ||
		strings.Contains(msg, "operation not permitted") ||
		strings.Contains(msg, "insufficient permissions"):
		return ExitPermission
	case strings.Contains(msg, "no matching") ||
		strings.Contains(msg, "no running") ||
		strings.Contains(msg, "not running") ||
		strings.Contains(msg, "not found") ||
		strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "no container found") ||
		strings.Contains(msg, "no process"):
		return ExitNotFound
	case strings.Contains(msg, "invalid") ||
		strings.Contains(msg, "must specify"):
		return ExitInvalidInput
	default:
		return ExitInternalError
	}
}

// processContainerTarget handles `-c/--container` lookups. Resolves against
// every available container runtime, dispatches to the normal pipeline if
// the container's main process is host-visible, otherwise renders the
// runtime-side metadata via the container fallback view.
func processContainerTarget(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, flags appFlags, multiMode bool, jsonResults *[]string) int {
	colorEnabled := useColor(flags, outw)

	matches, rerr := procpkg.ResolveContainer(t.Value, flags.exact)
	if len(matches) == 0 {
		var code int
		procpkg.WithoutAsking(rerr, func() {
			code = handleResolveError(cmd, outw, outp, t, noContainerError(t.Value, flags.exact, rerr), flags, multiMode, jsonResults)
		})
		return code
	}

	if len(matches) > 1 {
		if flags.json {
			emitJSON(outw, jsonMatchEntry(t, fmt.Sprintf("multiple containers matched (%d results)", len(matches)), matches, model.Result{}), multiMode, jsonResults)
		} else {
			printContainerMultiMatch(outp, matches, colorEnabled)
		}
		return ExitInvalidInput
	}

	match := matches[0]
	return explainContainer(cmd, outw, outp, t, "container "+match.Name, match, flags, multiMode, jsonResults, "")
}

// unansweredError explains a container lookup that found nothing while a
// runtime didn't answer in time, or refused: the container may be that
// runtime's.
func unansweredError(query string, err error) error {
	return fmt.Errorf("can't tell whether a container matches %q: %w", query, err)
}

// runtimeDenied reports whether err says a container runtime refused witr.
func runtimeDenied(err error) bool {
	var de *procpkg.RuntimeDeniedError
	return errors.As(err, &de)
}

// stoppedContainers is procpkg.StoppedContainers; a variable for tests.
var stoppedContainers = procpkg.StoppedContainers

// noContainerError explains a container lookup that found nothing running: the
// stopped containers that match, or that none exists. missing is the
// lookup's error for the runtimes whose containers weren't listed, whose
// container it may be when no other has a stopped one to name. Call it in
// procpkg.WithoutAsking, so one that didn't answer isn't waited for again.
func noContainerError(query string, exact bool, missing error) error {
	stopped := stoppedContainers(query, exact)
	if len(stopped) == 0 && missing != nil {
		return unansweredError(query, missing)
	}
	state := func(c *model.ContainerMatch) string {
		if c.Status != "" {
			return c.Status
		}
		return c.State
	}
	slow := ""
	if missing != nil && !runtimeDenied(missing) {
		slow = "; " + missing.Error()
	}
	switch len(stopped) {
	case 0:
		return target.NotFound("no container found matching %q", query)
	case 1:
		c := stopped[0]
		return target.NotFound("container %s (%s) is not running: %s%s", c.Name, c.Runtime, state(c), slow)
	}
	parts := make([]string, len(stopped))
	for i, c := range stopped {
		parts[i] = fmt.Sprintf("%s (%s, %s)", c.Name, c.Runtime, state(c))
	}
	return target.NotFound("no running container matches %q; stopped: %s%s", query, strings.Join(parts, ", "), slow)
}

// containerMainPID is the PID of match's main process when it is visible
// here, else 0. A variable so tests needn't run the container runtimes.
var containerMainPID = func(match *model.ContainerMatch) int {
	pid := procpkg.ResolveContainerHostPID(match.Runtime, match.ID)
	if pid <= 0 || !procpkg.PIDBelongsToContainer(pid, match.ID) {
		return 0
	}
	return pid
}

// explainContainer explains a container by its main process when that is
// visible here, otherwise by the runtime's view of it, under label; note
// names the processes publishing it, when the target was a port they listen
// on. --env shows the main process's environment, and without it fails: the
// runtime's view has none.
func explainContainer(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, label string, match *model.ContainerMatch, flags appFlags, multiMode bool, jsonResults *[]string, note string) int {
	pid := containerMainPID(match)
	if flags.env {
		if pid == 0 {
			return reportCode(cmd, outp, t, fmt.Sprintf("container %s has no process visible from here", match.Name), ExitNotFound, flags, multiMode, jsonResults)
		}
		return renderEnv(cmd, outw, outp, t, pid, model.Result{}, flags, multiMode, jsonResults)
	}
	procpkg.EnrichContainer(match)
	if pid == 0 {
		return renderContainerMatch(outw, outp, t, label, match, flags, multiMode, jsonResults, note)
	}
	res, err := pipeline.AnalyzePID(pipeline.AnalyzeConfig{
		PID:       pid,
		Verbose:   flags.verbose,
		Tree:      flags.tree,
		Target:    t,
		Container: match,
		SkipLogin: !flags.showsLogin(),
		LoginLog:  flags.verbose,
	})
	if err != nil {
		return reportError(cmd, outp, t, err, flags, multiMode, jsonResults)
	}
	addLastExit(&res, flags)
	res.Process.Container = output.FormatContainerLine(match)
	if len(res.Ancestry) > 0 {
		res.Ancestry[len(res.Ancestry)-1].Container = res.Process.Container
	}
	if res.Container == nil {
		res.Container = match
	}
	addSocketInfo(&res, t)
	return renderResult(outw, res, flags, multiMode, jsonResults)
}

// ownersHidden reports whether other users' sockets hide their owners from
// witr: Windows reports every socket's owner, and so does macOS's socket
// table, unless the kernel hides it from witr; FreeBSD shows every owner
// unless see_other_uids or see_other_gids is 0, or see_jail_proc is 0 while a
// jail runs; elsewhere only root sees them all, and on Linux only with
// CAP_SYS_PTRACE. A variable for tests.
var ownersHidden = func() bool {
	switch {
	case runtime.GOOS == "windows":
		return false
	case os.Geteuid() == 0:
		return rootLacksPtrace()
	case runtime.GOOS == "darwin":
		return procpkg.SocketTableHidden()
	case runtime.GOOS == "freebsd":
		return procpkg.OthersHiddenSetting() != ""
	}
	return true
}

// rootLacksPtrace reports whether witr runs as root without CAP_SYS_PTRACE,
// as in a container by default. A variable for tests.
var rootLacksPtrace = procpkg.RootLacksPtrace

// ptraceHint is the next step for a file or port another user's process may
// hold, when witr runs as root without CAP_SYS_PTRACE: sudo can't help.
const ptraceHint = "Another user's process may hold it: witr runs as root without CAP_SYS_PTRACE,\n" +
	"as root in a container does by default, so other users' open files and sockets\n" +
	"are hidden from it. Run witr with that capability (for a container,\n" +
	"--cap-add SYS_PTRACE) to include them."

// onWSL reports whether witr runs in a WSL distro. A variable for tests.
var onWSL = func() bool {
	release, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return err == nil && strings.Contains(strings.ToLower(string(release)), "microsoft")
}

// heldOutsideHint explains a socket that no process on this system holds.
func heldOutsideHint() string {
	if runtime.GOOS == "freebsd" {
		// FreeBSD has no PID namespaces, and root sees jailed processes.
		return "No process on this system holds the socket, so the kernel holds it: kernel\n" +
			"modules such as WireGuard (if_wg) and the NFS client open sockets of their own."
	}
	if onWSL() {
		return "No process in this WSL distro holds the socket. WSL distros share one network,\n" +
			"so it is most likely held by a process in another distro (Docker Desktop runs\n" +
			"in its own), or by the kernel."
	}
	return "No process on this system holds the socket, so it is held from outside it: by a\n" +
		"process in another PID namespace sharing this network (such as a container\n" +
		"runtime's VM), or by the kernel."
}

// containerByPort finds the container publishing a host port; a variable so
// tests needn't run the container runtimes.
var containerByPort = procpkg.ResolveContainerByPort

// portContainer explains a port target by the container that publishes it,
// if any: its main process when that is visible here, otherwise the
// runtime's view of the container. When none is found because a runtime
// refused witr, err says so.
func portContainer(cmd *cobra.Command, outw io.Writer, outp output.Printer, t model.Target, flags appFlags, multiMode bool, jsonResults *[]string) (code int, ok bool, err error) {
	port, err := strconv.Atoi(t.Value)
	if err != nil {
		return 0, false, nil
	}
	match, err := containerByPort(port, "")
	if match == nil {
		if err == nil || runtimeDenied(err) {
			return 0, false, err
		}
		// A runtime that didn't answer may publish the port, so neither "no
		// process" nor "try sudo" would be right.
		return handleResolveError(cmd, outw, outp, t, fmt.Errorf("can't tell which container publishes port %d: %w", port, err), flags, multiMode, jsonResults), true, nil
	}
	return explainContainer(cmd, outw, outp, t, "port "+t.Value, match, flags, multiMode, jsonResults, ""), true, nil
}

// addSocketInfo explains the socket state of a port target.
func addSocketInfo(res *model.Result, t model.Target) {
	if t.Type != model.TargetPort {
		return
	}
	port := 0
	fmt.Sscanf(t.Value, "%d", &port)
	if port > 0 {
		res.SocketInfo = procpkg.GetSocketStateForPort(port)
	}
}

// renderContainerMatch renders a container in the selected output mode, with
// a process's precedence: --warnings over --tree over --short. note names the
// processes publishing it, when the target was a port they listen on.
func renderContainerMatch(outw io.Writer, outp output.Printer, t model.Target, label string, match *model.ContainerMatch, flags appFlags, multiMode bool, jsonResults *[]string, note string) int {
	colorEnabled := useColor(flags, outw)
	warnings, notes := source.ContainerWarnings(match), source.ContainerNotes(match)
	code := ExitOK
	if len(warnings) > 0 {
		code = ExitWarnings
	}
	switch {
	case flags.json:
		jsonStr, err := output.ContainerFallbackToJSON(label, match, warnings, notes, note)
		if c := emitJSONResult(outw, t, jsonStr, err, multiMode, jsonResults); c != ExitOK {
			return c
		}
	case flags.warn:
		output.RenderContainerFallbackWarnings(outw, match, warnings, notes, colorEnabled)
	case flags.tree:
		output.RenderContainerFallbackTree(outw, match, colorEnabled)
	case flags.short:
		output.RenderContainerFallbackShort(outw, label, match, colorEnabled)
	case note != "":
		output.RenderProxiedContainer(outw, label, match, warnings, notes, colorEnabled, flags.verbose, note)
	default:
		output.RenderContainerFallback(outw, label, match, warnings, notes, colorEnabled, flags.verbose)
	}
	return code
}

func SetVersion(v string, c string, bd string) {
	version = v
	commit = c
	buildDate = bd

	rootCmd.Version = version
	rootCmd.SilenceUsage = true
}

// socketsHiddenExplanation says, for a lookup the hidden socket tables
// defeated, why macOS hides them from this copy of witr.
func socketsHiddenExplanation(rosetta bool) string {
	if rosetta {
		return "macOS hides other users' sockets from the Intel build of witr when it runs under Rosetta;\nthe Apple silicon (arm64) build sees them."
	}
	return "macOS hides other users' sockets from this copy of witr, as it does when witr was re-signed\n(ad-hoc or with a self-signed certificate) or was started by a program that is only ad-hoc\nsigned, such as a Homebrew tool or a Go program."
}
