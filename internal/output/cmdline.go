package output

import "fmt"

// maxCommandLine is how much of a command line the text views print: one can
// run to hundreds of kilobytes (a long classpath, thousands of arguments), and
// --json has it all.
const maxCommandLine = 1000

// CommandLine is cmdline as the text views print it: cut after
// maxCommandLine characters, saying how many more there are.
func CommandLine(cmdline string) string {
	n := 0
	for i := range cmdline {
		if n == maxCommandLine {
			rest := len([]rune(cmdline[i:]))
			return fmt.Sprintf("%s … (%d more characters)", cmdline[:i], rest)
		}
		n++
	}
	return cmdline
}
