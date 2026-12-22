package source

import (
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// kernelDescription describes the kernel's own processes, which it starts
// itself.
var kernelDescription = map[string]string{
	"linux":   "Linux kernel (kernel thread)",
	"freebsd": "FreeBSD kernel (kernel process)",
}

// detectInit checks if the process is a direct descendant of the system's root
// process: PID 1 (init/systemd/OpenRC/... on Unix), PID 4 "System" (the kernel
// on Windows), or one of the kernel's own processes (Linux's kthreadd and its
// kernel threads, FreeBSD's kernel processes). It acts as a catch-all so
// kernel/system processes resolve to an init source rather than appearing
// unsupervised.
func detectInit(ancestry []model.Process) *model.Source {
	if len(ancestry) == 0 {
		return nil
	}

	root := ancestry[0]
	if root.Kernel {
		return &model.Source{
			Type:        model.SourceInit,
			Name:        root.Command,
			Description: kernelDescription[runtime.GOOS],
			Details:     map[string]string{"pid": strconv.Itoa(root.PID), "comm": root.Command},
		}
	}
	isWindowsKernel := root.PID == 4 && strings.EqualFold(root.Command, "System")
	session := runtime.GOOS == "windows" && procpkg.WindowsSessionProcess(root)
	if root.PID != 1 && !isWindowsKernel && !session {
		return nil
	}

	// Check if there's any shell in the chain between root and target.
	// If there is a shell, it's likely a manual command run by a user or script, not a pure service.

	hasShell := false
	for i := 1; i < len(ancestry)-1; i++ {
		name := strings.ToLower(filepath.Base(ancestry[i].Command))
		if isShell(name) {
			hasShell = true
			break
		}
	}

	if !hasShell {
		// Use the actual PID 1 command name (e.g., "openrc-init", "runit-init",
		// "init", "systemd") instead of always reporting "init".
		initName := root.Command
		if initName == "" {
			initName = "init"
		}
		src := &model.Source{
			Type: model.SourceInit,
			Name: initName,
			Details: map[string]string{
				"pid":  strconv.Itoa(root.PID),
				"comm": root.Command,
			},
		}
		switch {
		case isWindowsKernel:
			src.Description = "Windows kernel (System process)"
		case session:
			src.Description = windowsSessionDescription(root.Command)
		}
		return src
	}

	return nil
}

// windowsSessionDescription says how Windows starts a session process whose
// launcher, by design, is gone.
func windowsSessionDescription(name string) string {
	if strings.EqualFold(name, "explorer.exe") {
		return "Windows sign-in shell; userinit.exe normally starts it at sign-in, then exits"
	}
	return "Windows session process; the Session Manager's session instance (smss.exe), which starts it, exits"
}
