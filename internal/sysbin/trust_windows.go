//go:build windows

package sysbin

import (
	"context"
	"os/exec"
)

// Find returns name, for exec to find through PATH, elevated or not, as any
// command run as administrator is found. UAC isn't a security boundary, and
// passing over the user's own copies would hide tools installed for that user
// only (Rancher Desktop, Podman Desktop), so an administrator saw less.
func Find(name string) (path string, trusted bool) { return name, true }

func systemLookup(name string) (string, error) { return name, nil }

// UnderSudo is false: Windows has no sudo whose user witr acts for.
func UnderSudo() bool { return false }

// Tool is exec.CommandContext for name found through PATH. The command line
// still starts with name, as exec.CommandContext's would.
func Tool(ctx context.Context, name string, args ...string) *exec.Cmd {
	p, err := lookPath(name)
	if err != nil {
		return &exec.Cmd{Path: name, Args: append([]string{name}, args...), Err: err}
	}
	cmd := exec.CommandContext(ctx, p, args...)
	cmd.Args[0] = name
	return cmd
}

// Available reports whether name is found through PATH.
func Available(name string) bool {
	_, err := lookPath(name)
	return err == nil
}
