//go:build windows

package proc

import (
	"context"
	"os/exec"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// commandAsOriginalUser is sysbin.Tool on Windows, which has no sudo user.
func commandAsOriginalUser(ctx context.Context, bin string, args ...string) *exec.Cmd {
	return sysbin.Tool(ctx, bin, args...)
}

// rootWithoutSudo is false on Windows, which has no rootless runtimes.
func rootWithoutSudo() bool { return false }

// commandAsUID is never needed on Windows.
func commandAsUID(context.Context, int, string, ...string) *exec.Cmd { return nil }
