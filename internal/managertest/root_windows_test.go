package managertest

import (
	"os/exec"

	"golang.org/x/sys/windows"
)

func isRoot() bool { return windows.GetCurrentProcessToken().IsElevated() }

func canRoot() bool { return isRoot() }

func rootCommand(args ...string) *exec.Cmd { return exec.Command(args[0], args[1:]...) }
