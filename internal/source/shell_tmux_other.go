//go:build !unix

package source

import (
	"context"
	"os/exec"
)

// tmuxClient is nil: there's no tmux to ask here.
func tmuxClient(context.Context, string, ...string) *exec.Cmd { return nil }
