// Package sysbin runs the operating system's own tools (ps, lsof, netstat,
// launchctl…) by their fixed paths where the OS fixes them, so witr finds
// them whatever PATH holds: cron and launchd jobs run with a PATH that leaves
// out /usr/sbin, and a directory earlier in PATH mustn't stand in for them.
package sysbin

import (
	"context"
	"os/exec"
)

// Command is exec.Command for the system tool name.
func Command(name string, args ...string) *exec.Cmd {
	return exec.Command(Path(name), args...)
}

// CommandContext is exec.CommandContext for the system tool name.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, Path(name), args...)
}
