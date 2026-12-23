package proc

import "strings"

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
