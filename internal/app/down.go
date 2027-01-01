//go:build linux || darwin || freebsd || windows

package app

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var downCmd = &cobra.Command{
	Use:   "down [name...]",
	Short: "Explain what isn't running: what failed, crashed or was killed",
	Long: "witr down lists what ended since the system started without anyone asking for it, and isn't running now: " +
		"services that failed, programs that crashed or were killed, containers that exited with an error. " +
		"For each it says why, from what the system has on record.\n\n" +
		"With a name it explains in full everything of that name that isn't running, also when something else of that name runs, " +
		"and also what was stopped on purpose or never started.",
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: cobra.NoFileCompletions,
	Example:           downExamples,
	RunE:              runDown,
}

const downExamples = `
  # What failed, crashed or was killed since the system started
  witr down

  # Only the last hour
  witr down --since 1h

  # One line each
  witr down --short

  # Everything called certbot that isn't running, in full
  witr down certbot
`

func addDownFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.BoolP("exact", "x", false, "match whole names only")
	f.String("since", "", "only what ended at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)")
	f.BoolP("short", "s", false, "show one line each")
	f.Bool("json", false, "show result as JSON")
	f.Bool("no-color", false, "disable colorized output")
	f.Bool("force-color", false, "colorize output even in a pipe or a file")
	f.Bool("verbose", false, "show more of each program's last output, and with a name every match in full")
}

// downFailed ends a run whose command line witr can't use. With --json,
// stdout still gets the report, with the reason in Error, as witr all does.
func downFailed(cmd *cobra.Command, err error) error {
	if boolFlag(cmd, "json") {
		printFailedDown(cmd, err)
		cmd.SilenceErrors = true
	}
	return withExitCode(ExitInvalidInput, err)
}

func printFailedDown(cmd *cobra.Command, err error) {
	failed := model.DownReport{CapturedAt: time.Now(), Version: version, Error: err.Error()}
	var hinted *hintedError
	if errors.As(err, &hinted) {
		failed.Error, failed.Suggestions = hinted.err.Error(), hinted.hints
	}
	failed.Hostname, _ = os.Hostname()
	if text, jerr := output.DownToJSON(failed); jerr == nil {
		fmt.Fprintln(cmd.OutOrStdout(), text)
	}
}

// downFlagError answers a command line witr down can't parse, as allFlagError
// does for witr all: the message stays on stderr.
func downFlagError(cmd *cobra.Command, err error) error {
	if errors.Is(err, pflag.ErrHelp) {
		return err
	}
	err = hintFlag(cmd, err)
	if typedBools(cmd, os.Args[1:])["json"] {
		printFailedDown(cmd, err)
	}
	return withExitCode(ExitInvalidInput, err)
}

// findDown is ending.Down, and findDownNamed ending.DownNamed; variables for
// tests.
var (
	findDown      = ending.Down
	findDownNamed = ending.DownNamed
)

func runDown(cmd *cobra.Command, names []string) error {
	flags := appFlags{
		exact:      boolFlag(cmd, "exact"),
		short:      boolFlag(cmd, "short"),
		json:       boolFlag(cmd, "json"),
		noColor:    boolFlag(cmd, "no-color"),
		forceColor: boolFlag(cmd, "force-color"),
		verbose:    boolFlag(cmd, "verbose"),
	}
	if err := setUpColor(cmd); err != nil {
		return downFailed(cmd, err)
	}
	for _, name := range names {
		if err := target.Validate(model.Target{Type: model.TargetName, Value: name}); err != nil {
			return downFailed(cmd, err)
		}
	}
	report := model.DownReport{CapturedAt: time.Now(), Version: version, BootedAt: ending.BootTime()}
	report.Hostname, _ = os.Hostname()
	report.Since = report.BootedAt
	if s, _ := cmd.Flags().GetString("since"); cmd.Flags().Changed("since") {
		since, err := parseSince(strings.TrimSpace(s), report.CapturedAt)
		if err != nil {
			return downFailed(cmd, err)
		}
		report.Since = since
	} else if len(names) > 0 {
		report.Since = time.Time{} // whenever it ended
	}

	end := batch.Begin()
	defer end()
	defer procpkg.Question()()
	if len(names) > 0 {
		return explainDown(cmd, report, names, flags)
	}
	found := findDown(report.Since)
	report.Down, report.Notes = found.Endings, found.Notes
	if report.BootedAt.Year() < 2001 { // a board without a clock starts in 1970
		booted := procpkg.BootTime()
		if report.Since.Equal(report.BootedAt) {
			report.Since = booted
		}
		report.BootedAt = booted
	}

	return renderDown(cmd, report, flags)
}

// explainDown explains everything called what names asks for that isn't running.
func explainDown(cmd *cobra.Command, report model.DownReport, names []string, flags appFlags) error {
	report.Names = make([]string, len(names))
	for i, name := range names {
		report.Names[i] = strings.TrimSpace(name)
	}
	found, known := findDownNamed(report.Names, flags.exact, flags.verbose, report.Since)
	report.Down, report.Notes = found.Endings, found.Notes
	if flags.short && !flags.json { // its lines have no details
		report.Notes = slices.DeleteFunc(slices.Clone(report.Notes), func(n string) bool { return n == ending.FirstInFull })
	}
	seen := map[int]bool{}
	for i, name := range report.Names {
		running := runningCalled(name, flags.exact)
		if len(running) > 0 {
			report.RunningNames = append(report.RunningNames, name)
		}
		for _, m := range running {
			if !seen[m.PID] {
				seen[m.PID] = true
				report.Running = append(report.Running, m)
			}
		}
		if known[i] || len(running) > 0 {
			continue
		}
		t := model.Target{Type: model.TargetName, Value: names[i]}
		report.Errors = append(report.Errors, model.SnapshotError{Target: &t, Suggestions: suggestions(cmd, t, ExitNotFound, len(names) > 1),
			Error: target.NameNotFound(name).Error() + "; nothing on record of one that isn't running either"})
	}
	if len(names) == 1 && len(report.Errors) > 0 && !flags.json {
		e := report.Errors[0]
		err := errors.New(strings.Join(append([]string{e.Error}, report.Notes...), "\n\n"))
		return withExitCode(ExitNotFound, withHints(err, e.Suggestions))
	}
	return renderDown(cmd, report, flags)
}

// runningCalled are the programs that run and that name fits by what they, or
// their containers, are called, the closest only.
func runningCalled(name string, exact bool) []model.NearMatch {
	found, err := findName(name)
	if err != nil {
		return nil
	}
	found = slices.DeleteFunc(target.Answers(found), func(f target.Found) bool { return f.Fit == target.Argument || exact && f.Fit != target.IsName })
	if len(found) == 0 {
		return nil
	}
	best, _ := target.Closest(groupNamed(name, found))
	for i, g := range best {
		if g.Process.Command == "" { // a single match is found without reading it
			best[i].Process.Command = describeMatch(g.Process.PID).Command
		}
	}
	return nearMatches(stillRunning(best), true)
}

// renderDown prints the report, and ends the run with the exit code for it.
func renderDown(cmd *cobra.Command, report model.DownReport, flags appFlags) error {
	outw := cmd.OutOrStdout()
	switch {
	case flags.json:
		text, err := output.DownToJSON(report)
		if err != nil {
			return withExitCode(ExitInternalError, fmt.Errorf("failed to generate json output: %w", err))
		}
		fmt.Fprintln(outw, text)
	case flags.short:
		for _, e := range report.Down {
			output.RenderEndingShort(outw, e, useColor(flags, outw))
		}
		// Apart from the lines, so that a script gets none when nothing is down.
		errw := cmd.ErrOrStderr()
		if len(report.Down) == 0 {
			output.RenderNothingDown(errw, report, useColor(flags, errw))
		} else {
			output.RenderDownNotes(errw, report.Notes, useColor(flags, errw))
		}
		output.RenderNotKnown(errw, report.Errors, useColor(flags, errw))
	case len(report.Names) > 0:
		output.RenderDownNamed(outw, report, useColor(flags, outw), flags.verbose)
	default:
		output.RenderDown(outw, report, useColor(flags, outw), flags.verbose)
	}
	switch {
	case len(report.Errors) > 0:
		cmd.SilenceErrors = true
		return withExitCode(ExitNotFound, errors.New("nothing goes by one of the names"))
	case slices.ContainsFunc(report.Down, func(e model.Ending) bool { return e.State.Bad() }):
		cmd.SilenceErrors = true
		return withExitCode(ExitWarnings, errors.New("not everything is up"))
	}
	return nil
}
