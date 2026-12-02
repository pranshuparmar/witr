//go:build !windows

package proc

import "strings"

func splitCommandLine(cmdline string) []string { return strings.Fields(cmdline) }
