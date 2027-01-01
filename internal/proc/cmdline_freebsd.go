//go:build freebsd

package proc

import (
	"cmp"
	"strconv"
	"strings"
)

// GetCmdline returns the command line for a given PID
func GetCmdline(pid int) string {
	if args, err := kernelArgs(pid); err == nil {
		if line, ok := psArgs(args, kernelName(pid)); ok {
			return cmp.Or(strings.TrimSpace(line), "(unknown)")
		}
	}
	return psCmdline(pid)
}

// psArgs is how ps prints args of a process called name. ok is false when ps
// would encode some of it, as it does a newline, or has none to print.
func psArgs(args []string, name string) (line string, ok bool) {
	if name == "" {
		return "", false
	}
	var given []string
	for _, arg := range args {
		if strings.ContainsFunc(arg, func(r rune) bool { return r < ' ' || r > '~' || r == '\\' }) {
			return "", false
		}
		if arg != "" {
			given = append(given, arg)
		}
	}
	line = strings.Join(given, " ")
	// A process that is called something else, or wrote its title itself.
	if program := args[0][strings.LastIndex(args[0], "/")+1:]; program != name {
		line += " (" + name + ")"
	}
	return line, true
}

// psCmdline is GetCmdline by way of ps.
func psCmdline(pid int) string {
	// FreeBSD syntax: ps -p <pid> -o args
	out, err := toolCommand("ps", "-p", strconv.Itoa(pid), "-o", "args").Output()
	if err != nil {
		return "(unknown)"
	}

	// Skip header line
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return "(unknown)"
	}

	cmdline := strings.TrimSpace(lines[1])
	if cmdline == "" {
		return "(unknown)"
	}
	return cmdline
}
