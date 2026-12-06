package proc

import "strings"

// SplitCommandLine splits a process's command line into its arguments. On
// Windows that's how programs split their own command lines
// (CommandLineToArgvW): double quotes group an argument that holds spaces,
// and an apostrophe is data. Elsewhere the command line is argv joined with
// spaces, so it splits on spaces.
func SplitCommandLine(cmdline string) []string {
	if strings.TrimSpace(cmdline) == "" {
		return nil
	}
	return splitCommandLine(cmdline)
}

// splitQuoted splits a Windows command line on spaces outside double quotes,
// the quotes removed. It's the fallback when Windows can't decompose a
// command line; backslashes stay as they are.
func splitQuoted(cmdline string) []string {
	var tokens []string
	var current strings.Builder
	inQuotes, started := false, false
	for _, r := range cmdline {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			started = true
		case (r == ' ' || r == '\t') && !inQuotes:
			if started {
				tokens = append(tokens, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}
	if started {
		tokens = append(tokens, current.String())
	}
	return tokens
}
