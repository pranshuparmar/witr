//go:build linux || darwin || freebsd || windows

package app

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Explain what isn't running: what failed, crashed or was killed",
	Long: "witr down lists what ended since the system started without anyone asking for it, and isn't running now: " +
		"services that failed, programs that crashed or were killed, containers that exited with an error. " +
		"For each it says why, from what the system has on record. witr <name> explains one of them in full.",
	Args:    downArgs,
	Example: downExamples,
	RunE:    runDown,
}

const downExamples = `
  # What failed, crashed or was killed since the system started
  witr down

  # Only the last hour
  witr down --since 1h

  # One line each
  witr down --short

  # Why one of them isn't running, in full
  witr nginx
`

func addDownFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("since", "", "only what ended at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)")
	f.BoolP("short", "s", false, "show one line each")
	f.Bool("json", false, "show result as JSON")
	f.Bool("no-color", false, "disable colorized output")
	f.Bool("force-color", false, "colorize output even in a pipe or a file")
	f.Bool("verbose", false, "show more of each program's last output")
}

// downArgs takes no names: the main command explains one thing that isn't
// running.
func downArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return withExitCode(ExitInvalidInput, fmt.Errorf("witr down takes no names; run witr %s for why it isn't running", strings.Join(args, " ")))
}

// findDown is ending.Down; a variable for tests.
var findDown = ending.Down

func runDown(cmd *cobra.Command, _ []string) error {
	flags := appFlags{
		short:      boolFlag(cmd, "short"),
		json:       boolFlag(cmd, "json"),
		noColor:    boolFlag(cmd, "no-color"),
		forceColor: boolFlag(cmd, "force-color"),
		verbose:    boolFlag(cmd, "verbose"),
	}
	if err := setUpColor(cmd); err != nil {
		return err
	}
	report := model.DownReport{CapturedAt: time.Now(), Version: version, BootedAt: procpkg.BootTime()}
	report.Hostname, _ = os.Hostname()
	report.Since = report.BootedAt
	if s, _ := cmd.Flags().GetString("since"); cmd.Flags().Changed("since") {
		since, err := parseSince(strings.TrimSpace(s), report.CapturedAt)
		if err != nil {
			return withExitCode(ExitInvalidInput, err)
		}
		report.Since = since
	}

	end := batch.Begin()
	defer end()
	found := findDown(report.Since)
	report.Down, report.Notes = found.Endings, found.Notes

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
		output.RenderDownNotes(cmd.ErrOrStderr(), report.Notes, useColor(flags, cmd.ErrOrStderr()))
	default:
		output.RenderDown(outw, report, useColor(flags, outw), flags.verbose)
	}
	if len(report.Down) > 0 {
		cmd.SilenceErrors = true
		return withExitCode(ExitWarnings, errors.New("not everything is up"))
	}
	return nil
}
