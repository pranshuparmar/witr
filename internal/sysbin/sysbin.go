// Package sysbin starts the programs witr runs. The operating system's own
// tools (ps, lsof, netstat, launchctl…) run by their fixed paths where the OS
// fixes them, so witr finds them whatever PATH holds: cron and launchd jobs
// run with a PATH that leaves out /usr/sbin, and a directory earlier in PATH
// mustn't stand in for them. As root, witr runs only programs that only root
// can change (Tool covers programs that aren't the OS's own).
package sysbin

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

// ErrUntrusted is why witr, running as root, doesn't run a program: someone
// other than root could have changed it.
var ErrUntrusted = errors.New("not run as root: a user other than root can change it")

// Command is exec.Command for the system tool name.
func Command(name string, args ...string) *exec.Cmd {
	p := Path(name)
	if p == "" {
		return refused(name, args)
	}
	return exec.Command(p, args...)
}

// CommandContext is exec.CommandContext for the system tool name.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	p := Path(name)
	if p == "" {
		return refused(name, args)
	}
	return exec.CommandContext(ctx, p, args...)
}

// refused is a command that fails to start with ErrUntrusted.
func refused(name string, args []string) *exec.Cmd {
	return &exec.Cmd{Path: name, Args: append([]string{name}, args...), Err: fmt.Errorf("%s: %w", name, ErrUntrusted)}
}
