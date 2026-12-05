package app

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
)

// useColor reports whether CLI output should be colorized for the given writer.
// Color is enabled only when the user hasn't disabled it (--no-color or the
// NO_COLOR convention) AND the destination is an interactive terminal — so
// piping or redirecting to a file yields clean text with no escape codes. When
// color is enabled it also ensures the terminal will interpret the sequences (a
// no-op outside Windows), and leaves color off for a console that won't. The
// terminal setup is idempotent, so calling this on each render path is
// harmless.
func useColor(flags appFlags, w io.Writer) bool {
	if flags.noColor || os.Getenv("NO_COLOR") != "" || !isTerminal(w) {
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
type stdoutWriter struct {
	w   io.Writer
	err error
}

func (s *stdoutWriter) Write(p []byte) (int, error) {
	n, err := s.w.Write(p)
	if err != nil && s.err == nil {
		s.err = err
	}
	return n, err
}
