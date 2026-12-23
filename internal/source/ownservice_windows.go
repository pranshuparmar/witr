//go:build windows

package source

import (
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ownService reports whether ancestry[i] is a service's own process, as the
// Service Control Manager lists it. The DcomLaunch host isn't one here: the
// COM servers it starts, remote shells' among them, are asked for by others.
func ownService(ancestry []model.Process, i int) bool {
	service := ancestry[i].Service
	return service != "" && !slices.Contains(strings.Split(service, ", "), "DcomLaunch")
}

// sameService is true: what a service's process started belongs to it.
func sameService(_, _ model.Process) bool { return true }

// adoptedService is false: Windows gives an orphan no new parent.
func adoptedService(model.Process) bool { return false }
