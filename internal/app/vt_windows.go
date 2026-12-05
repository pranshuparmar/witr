//go:build windows

package app

import (
	"io"

	"golang.org/x/sys/windows"
)

// Console mode calls. Variables for tests.
var (
	getConsoleMode = windows.GetConsoleMode
	setConsoleMode = windows.SetConsoleMode
)

// enableVirtualTerminal turns on ANSI escape-sequence processing for a Windows
// console so colored output renders instead of printing raw escape codes (e.g.
// "←[0m"). Some console hosts and elevated launches start with it disabled.
// It reports whether the escape codes will be read: false for a console that
// refuses the mode (the legacy console, Windows before 10), where output
// goes without color. A terminal that isn't a console (mintty) reads them
// itself.
func enableVirtualTerminal(w io.Writer) bool {
	f, ok := fileOf(w)
	if !ok {
		return true
	}
	handle := windows.Handle(f.Fd())
	var mode uint32
	if err := getConsoleMode(handle, &mode); err != nil {
		return true
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	return setConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
