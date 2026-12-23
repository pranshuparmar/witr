//go:build linux

package target

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ownNetworkPorts is procpkg.ListOwnNetworkPorts; a variable for tests.
var ownNetworkPorts = procpkg.ListOwnNetworkPorts

// maxNamedListeners is how many listeners inOwnNetworks names.
const maxNamedListeners = 3

// inOwnNetworks adds to err, a lookup that found nothing on port, the
// processes that listen on it in a network of their own (a container's, a
// PrivateNetwork=yes service's). The port itself is free here, so it stays a
// lookup that found nothing.
func inOwnNetworks(port int, err error) error {
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	var pids []int
	var users []string
	for _, p := range ownNetworkPorts() {
		switch {
		case p.Port != port || !p.Listening():
		case p.PID > 0:
			pids = append(pids, p.PID)
		case !slices.Contains(users, p.User):
			users = append(users, p.User)
		}
	}
	pids = socketOwners(map[string][]int{"": pids}, procpkg.ParentPID)
	if len(pids)+len(users) == 0 {
		return err
	}

	var names []string
	for _, pid := range pids[:min(len(pids), maxNamedListeners)] {
		names = append(names, processLabel(pid))
	}
	if n := len(pids) - len(names); n > 0 {
		names = append(names, fmt.Sprintf("%d more", n))
	}
	slices.Sort(users)
	for _, u := range users {
		names = append(names, "a process of "+u)
	}
	listen := "listens on it in a network of its own"
	if len(names) > 1 {
		last := len(names) - 1
		names = []string{strings.Join(names[:last], ", ") + " and " + names[last]}
		listen = "listen on it, each in a network of its own"
	}

	var hints []string
	switch len(pids) {
	case 0:
	case 1:
		hints = append(hints, fmt.Sprintf("witr --pid %d", pids[0]))
	default:
		hints = append(hints, "witr --pid <pid>")
	}
	if len(users) > 0 && os.Geteuid() != 0 {
		hints = append(hints, "sudo may show "+strings.Join(users, "'s and ")+"'s")
	}
	hint := ""
	if len(hints) > 0 {
		hint = " (" + strings.Join(hints, "; ") + ")"
	}
	return NotFound("%s; %s %s, such as a container's%s", err, names[0], listen, hint)
}

// processLabel names pid as the ancestry does, "nginx (pid 100)", on one line
// whatever the process calls itself.
var processLabel = func(pid int) string {
	comm, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	cmdline, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	name := strings.Join(strings.Fields(procpkg.FullComm(strings.TrimSpace(string(comm)), cmdline)), " ")
	if name == "" {
		return fmt.Sprintf("pid %d", pid)
	}
	return fmt.Sprintf("%s (pid %d)", name, pid)
}
