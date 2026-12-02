//go:build windows

package sysbin

import (
	"context"
	"os/exec"
)

// Find returns name, for exec to find through PATH: Windows has no root
// whose search path another user could set.
func Find(name string) (path string, trusted bool) { return name, true }

func systemPath(name string) string { return name }

// Tool is exec.CommandContext on Windows.
func Tool(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

// Available reports whether name is found through PATH.
func Available(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
