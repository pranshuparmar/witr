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

	"github.com/pranshuparmar/witr/internal/batch"
)

// ErrUntrusted is why witr, running as root, doesn't run a program: someone
// other than root could have changed it.
var ErrUntrusted = errors.New("not run as root: a user other than root can change it")

// Command is exec.Command for the system tool name. Like every wait, it ends
// when the question it is for is cancelled (batch.Context).
func Command(name string, args ...string) *exec.Cmd {
	p, err := resolve(name)
	if err != nil {
		return failed(name, args, err)
	}
	return exec.CommandContext(batch.Context(), p, args...)
}

// CommandContext is exec.CommandContext for the system tool name.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	p, err := resolve(name)
	if err != nil {
		return failed(name, args, err)
	}
	return exec.CommandContext(ctx, p, args...)
}

// failed is a command that fails to start with err.
func failed(name string, args []string, err error) *exec.Cmd {
	return &exec.Cmd{Path: name, Args: append([]string{name}, args...), Err: err}
}

// refused is a command that fails to start with ErrUntrusted.
func refused(name string, args []string) *exec.Cmd {
	return failed(name, args, untrusted(name))
}

func untrusted(name string) error { return fmt.Errorf("%s: %w", name, ErrUntrusted) }

// notFound is the error exec gives for a program PATH doesn't have. As root,
// witr reports it itself rather than handing exec the bare name, whose own
// search of PATH would check nothing: a file that turned executable since
// Find looked would run as root.
func notFound(name string) error { return &exec.Error{Name: name, Err: exec.ErrNotFound} }
