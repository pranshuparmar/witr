package output

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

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

// How much of a command line Excerpt keeps around what it's about.
const (
	excerptBefore = 40
	excerptAfter  = 60
)

// Excerpt is the part of cmdline around the first place it holds word,
// ignoring case, on one line: "…/app/node_modules/esbuild/bin/esbuild
// --service". Without word it is the beginning.
func Excerpt(cmdline, word string) string {
	line := []rune(SanitizeTerminalLine(cmdline))
	at := 0
	if i := strings.Index(strings.ToLower(string(line)), strings.ToLower(word)); i > 0 {
		at = min(utf8.RuneCountInString(strings.ToLower(string(line))[:i]), len(line))
	}
	from, to := at-excerptBefore, at+len([]rune(word))+excerptAfter
	before, after := "…", "…"
	if from <= 0 {
		from, before = 0, ""
	}
	if to >= len(line) {
		to, after = len(line), ""
	}
	return before + string(line[from:to]) + after
}
