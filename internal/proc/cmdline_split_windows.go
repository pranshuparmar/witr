//go:build windows

package proc

import "golang.org/x/sys/windows"

func splitCommandLine(cmdline string) []string {
	if args, err := windows.DecomposeCommandLine(cmdline); err == nil {
		return args
	}
	return splitQuoted(cmdline)
}
