//go:build !windows

package main

import (
	"os"
	"os/exec"
	"slices"
	"syscall"
	"time"
)

// detach starts the same program again in a session of its own and exits once
// it has written its PID file, as a daemon that forks does.
func detach() {
	exe, err := os.Executable()
	check(err)
	args := slices.DeleteFunc(slices.Clone(os.Args[1:]), func(a string) bool { return a == "-daemonize" })
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Dir = "/"
	_ = os.Remove(*pidFile)
	check(cmd.Start())
	for range 100 {
		if _, err := os.Stat(*pidFile); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	os.Exit(1)
}

func runService(string) { os.Exit(2) }
