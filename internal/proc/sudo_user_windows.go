//go:build windows

package proc

import (
	"context"
	"os/exec"
)

// commandAsOriginalUser is a no-op on Windows.
func commandAsOriginalUser(ctx context.Context, bin string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, bin, args...)
}

// rootWithoutSudo is false on Windows, which has no rootless runtimes.
func rootWithoutSudo() bool { return false }

// commandAsUID is never needed on Windows.
func commandAsUID(context.Context, int, string, ...string) *exec.Cmd { return nil }
