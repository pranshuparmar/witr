package app

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/spf13/cobra"
)

// setUpColor applies --force-color to the palette, and refuses it together
// with --no-color.
func setUpColor(cmd *cobra.Command) error {
	if !boolFlag(cmd, "force-color") {
		return nil
	}
	if boolFlag(cmd, "no-color") {
		return withExitCode(ExitInvalidInput, errors.New("--force-color can't be used with --no-color"))
	}
	output.IgnoreNoColor()
	return nil
}

// useColor reports whether CLI output should be colorized for the given writer.
// Color is enabled only when the user hasn't disabled it (--no-color or the
// NO_COLOR convention) AND the destination is an interactive terminal — so
// piping or redirecting to a file yields clean text with no escape codes — AND
// that terminal has colors, which TERM=dumb or no TERM at all denies. When
// color is enabled it also ensures the terminal will interpret the sequences (a
// no-op outside Windows), and leaves color off for a console that won't. The
// terminal setup is idempotent, so calling this on each render path is
// harmless. --force-color asks for color whatever the destination is, such as
// a pager or fzf's preview, and wins over NO_COLOR.
func useColor(flags appFlags, w io.Writer) bool {
	if flags.forceColor {
		enableVirtualTerminal(w)
		return true
	}
	if flags.noColor || os.Getenv("NO_COLOR") != "" || !isTerminal(w) || !output.TerminalHasColors() {
		return false
	}
	return enableVirtualTerminal(w)
}

// isTerminal reports whether w is an interactive terminal/console rather than a
// pipe or regular file.
func isTerminal(w io.Writer) bool {
	f, ok := fileOf(w)
	if !ok {
		return false
	}
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// fileOf returns the file w writes to, looking through stdout's wrapper.
func fileOf(w io.Writer) (*os.File, bool) {
	if s, ok := w.(*stdoutWriter); ok {
		w = s.w
	}
	f, ok := w.(*os.File)
	return f, ok
}

// stdoutWriter remembers the first write to stdout that failed, so a run whose
// output went nowhere (stdout closed, or a full disk) doesn't report success.
// It also puts witr's version line in the place of cobra's.
type stdoutWriter struct {
	w   io.Writer
	err error
}

func (s *stdoutWriter) Write(p []byte) (int, error) {
	out := p
	if string(p) == cobraVersionLine() {
		out = []byte(versionLine())
	}
	n, err := s.w.Write(out)
	if err != nil && s.err == nil {
		s.err = err
	}
	return min(n, len(p)), err
}

// versionLine is what --version prints.
func versionLine() string {
	return fmt.Sprintf("witr %s (commit %s, built %s)\n", version, commit, buildDate)
}

// cobraVersionLine is what cobra prints for it. Its SetVersionTemplate would
// take witr's line, but it brings in text/template, which calls methods by
// name: the linker then keeps every method in the binary, called or not.
func cobraVersionLine() string { return "witr version " + version + "\n" }
