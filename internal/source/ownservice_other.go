//go:build !linux && !darwin && !freebsd

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService is false: Windows services are found apart from shells.
func ownService([]model.Process, int) bool { return false }

// adoptedService is false, as ownService is.
func adoptedService(model.Process) bool { return false }

// sameService is false, as ownService is.
func sameService(_, _ model.Process) bool { return false }
