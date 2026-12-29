package proc

import (
	"path"
	"slices"
	"strings"
)

// valueOptions are the options of interpreters that take the next word as
// their value, by how the interpreter's name begins.
var valueOptions = map[string][]string{
	"python": {"-W", "-X", "--check-hash-based-pycs"},
	"node":   {"-r", "--require", "--import", "--loader", "--experimental-loader", "-C", "--conditions", "--env-file", "--env-file-if-exists", "--title"},
	"ruby":   {"-r", "-I", "-E", "-C"},
	"perl":   {"-I"},
}

// ScriptArg finds what an interpreter (python3, node, sh; its file name in
// lower case) runs in args, its command line's words after the first: the
// index of the script, or of the module after Python's -m. An option's value
// isn't it (python3 -W ignore app.py). ok is false when args names neither.
func ScriptArg(interpreter string, args []string) (i int, module, ok bool) {
	var takesValue []string
	for name, options := range valueOptions {
		if strings.HasPrefix(interpreter, name) {
			takesValue = options
		}
	}
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "-m" && strings.HasPrefix(interpreter, "python"):
			return i + 1, true, i+1 < len(args)
		case !strings.HasPrefix(arg, "-"):
			return i, false, true
		}
		for _, option := range takesValue {
			if args[i] == option {
				i++
				break
			}
		}
	}
	return 0, false, false
}

// TakesValue reports whether an interpreter's option has its value in the
// next word.
func TakesValue(interpreter, option string) bool {
	return slices.Contains(valueOptions[interpreter], option)
}

// RunsAnything reports whether program (a path, or a process's name) runs
// whatever it's told to, so that its name alone doesn't say what it is: a
// shell or a language's runtime, with or without its version.
func RunsAnything(program string) bool {
	name := strings.ToLower(program[strings.LastIndexAny(program, `/\`)+1:])
	switch strings.TrimRight(strings.TrimSuffix(name, ".exe"), "0123456789.-") {
	case "sh", "bash", "csh", "tcsh", "ksh", "zsh", "fish", "dash", "ash", "cmd", "powershell", "pwsh",
		"python", "pythonw", "py", "node", "nodejs", "perl", "ruby", "php", "php-cgi", "java", "javaw", "lua", "luajit", "tclsh",
		"bun", "deno", "mono", "dotnet", "erl", "beam.smp", "rscript", "guile":
		return true
	}
	return false
}

// CommandProgram is the program a command line runs: its first word's file
// name, or for an interpreter the script it's given (python3
// /usr/bin/supervisord) or the module (python3 -m supervisor.supervisord).
func CommandProgram(cmdline string) string {
	words := strings.Fields(cmdline)
	if len(words) == 0 {
		return ""
	}
	name := path.Base(words[0])
	// macOS's framework Python runs as Python.app's "Python".
	interp := strings.ToLower(name)
	if !strings.HasPrefix(interp, "python") && !strings.HasPrefix(interp, "ruby") && !strings.HasPrefix(interp, "perl") {
		return name
	}
	i, module, ok := ScriptArg(interp, words[1:])
	switch {
	case !ok:
		return name
	case module: // python3 -m supervisor.supervisord
		return words[1+i][strings.LastIndex(words[1+i], ".")+1:]
	}
	return path.Base(words[1+i])
}
