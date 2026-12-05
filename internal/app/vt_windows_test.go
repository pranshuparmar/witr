//go:build windows

package app

import (
	"errors"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// A console that refuses escape-sequence processing gets no color, rather
// than raw escape codes; one that takes it, or has it already, gets color.
func TestEnableVirtualTerminal(t *testing.T) {
	oldGet, oldSet := getConsoleMode, setConsoleMode
	t.Cleanup(func() { getConsoleMode, setConsoleMode = oldGet, oldSet })
	for _, tt := range []struct {
		name   string
		mode   uint32
		getErr error
		setErr error
		want   bool
	}{
		{"takes the mode", 0, nil, nil, true},
		{"refuses the mode", 0, nil, errors.New("The parameter is incorrect."), false},
		{"already on", windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING, nil, errors.New("not called"), true},
		{"not a console", 0, errors.New("The handle is invalid."), errors.New("not called"), true},
	} {
		getConsoleMode = func(_ windows.Handle, mode *uint32) error {
			*mode = tt.mode
			return tt.getErr
		}
		setConsoleMode = func(windows.Handle, uint32) error { return tt.setErr }
		if got := enableVirtualTerminal(os.Stdout); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
