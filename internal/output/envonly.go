package output

import (
	"io"

	"github.com/pranshuparmar/witr/pkg/model"
)

// RenderEnvOnly prints only the command and environment variables for a process
func RenderEnvOnly(w io.Writer, r model.Result, colorEnabled bool) {
	p := NewPrinter(w)

	blue, bold, reset := ansiString(""), ansiString(""), ansiString("")
	if colorEnabled {
		blue, bold, reset = ColorBlue, ColorBold, ColorReset
	}

	procName := r.Process.Command
	if len(r.Ancestry) > 0 {
		procName = r.Ancestry[len(r.Ancestry)-1].Command
	}

	p.Printf("%sProcess%s     : %s%s%s (pid %d)\n", blue, reset, bold, procName, reset, r.Process.PID)
	printAlsoMatched(p, r, colorEnabled)
	p.Printf("%sCommand%s     : %s\n", blue, reset, CommandLine(r.Process.Cmdline))
	if len(r.Process.Env) > 0 {
		p.Printf("%sEnvironment%s :\n", blue, reset)
		for _, env := range r.Process.Env {
			p.Printf("  %s\n", env)
		}
	} else {
		p.Printf("%sEnvironment%s : No environment variables found.\n", blue, reset)
	}
}
