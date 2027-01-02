package proc

import (
	"path"
	"slices"
	"strings"
)

// valueOptions are the options of interpreters that take the next word as
// their value, by how the interpreter's name begins.
var valueOptions = map[string][]string{
	"python": {"-W", "-X", "-Q", "--check-hash-based-pycs"},
	"node":   {"-r", "--require", "--import", "--loader", "--experimental-loader", "-C", "--conditions", "--env-file", "--env-file-if-exists", "--title"},
	"ruby":   {"-r", "-I", "-E", "-C"},
	"perl":   {"-I"},
}

// shortFlags describes one-letter options of an interpreter when bundled in a
// short flag word: code runs inline code instead of a script file; value
// consumes the rest of the word (so later letters in its value aren't read as
// flags); nextWord is the subset of value that takes the following word when
// nothing follows it.
var shortFlags = map[string]struct{ code, value, nextWord string }{
	"python": {"c", "mWXQ", "WXQ"},
	"node":   {"ep", "rC", "rC"},
	"ruby":   {"e", "rICEFKTWxiX", "rICE"},
	"perl":   {"eE", "ImMFiCDxV", "I"},
}

// ScriptArg finds what an interpreter (python3, node, sh; its file name in
// lower case) runs in args, its command line's words after the first: the
// script, or the module that Python's -m names, in the same word or the next.
// An option's value isn't it (python3 -W ignore app.py), nor is an argument of
// a program that comes from standard input (python3 - app.py) or inline code
// (python3 -c, node -e, ruby -e, perl -e/-E). ok is false when args names
// neither.
func ScriptArg(interpreter string, args []string) (script string, module, ok bool) {
	var kind string
	var takesValue []string
	for name, options := range valueOptions {
		if strings.HasPrefix(interpreter, name) {
			kind, takesValue = name, options
			break
		}
	}
	flags, hasShort := shortFlags[kind]
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case !strings.HasPrefix(arg, "-"):
			return arg, false, true
		case arg == "--":
			if i+1 < len(args) && (len(takesValue) == 0 || args[i+1] != "-") {
				return args[i+1], false, true
			}
			return "", false, false
		case arg == "-" && len(takesValue) > 0: // a shell's only ends its options
			return "", false, false
		case strings.HasPrefix(arg, "--"):
			option, _, attached := strings.Cut(arg, "=")
			if kind == "node" && (option == "--eval" || option == "--print") {
				return "", false, false
			}
			if !attached && slices.Contains(takesValue, option) {
				i++
			}
		case hasShort:
			for j := 1; j < len(arg); j++ {
				l, rest := arg[j], arg[j+1:]
				if strings.IndexByte(flags.code, l) >= 0 {
					return "", false, false
				}
				if kind == "python" && l == 'm' {
					if rest != "" {
						return rest, true, true
					}
					if i+1 < len(args) {
						return args[i+1], true, true
					}
					return "", false, false
				}
				if strings.IndexByte(flags.value, l) >= 0 {
					if rest == "" && strings.IndexByte(flags.nextWord, l) >= 0 {
						i++
					}
					break
				}
			}
		}
	}
	return "", false, false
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
	_, ok := RunnerName(program)
	return ok
}

// RunnerName is the plain name of a program that RunsAnything: in lower case,
// without its folder, its version and Windows' ".exe".
func RunnerName(program string) (name string, ok bool) {
	name = strings.ToLower(program)
	if strings.HasPrefix(name, "xonsh ") {
		return "xonsh", true // its options are in its process's name on Linux: "xonsh --no-rc"
	}
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	name = strings.TrimRight(strings.TrimSuffix(name, ".exe"), "0123456789.-")
	switch name {
	case "sh", "bash", "csh", "tcsh", "ksh", "mksh", "zsh", "fish", "dash", "ash", "nu", "elvish", "xonsh", "cmd", "powershell", "pwsh",
		"python", "pythonw", "py", "node", "nodejs", "perl", "ruby", "php", "php-cgi", "java", "javaw", "lua", "luajit", "tclsh",
		"bun", "deno", "mono", "dotnet", "erl", "beam.smp", "rscript", "guile":
		return name, true
	}
	return "", false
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
	script, module, ok := ScriptArg(interp, words[1:])
	switch {
	case !ok:
		return name
	case module: // python3 -m supervisor.supervisord
		return script[strings.LastIndex(script, ".")+1:]
	}
	return path.Base(script)
}
