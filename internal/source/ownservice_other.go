//go:build !linux && !darwin && !freebsd

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService is false: Windows services are found apart from shells.
func ownService(model.Process, model.Process) bool { return false }

// adoptedService is false, as ownService is.
func adoptedService(model.Process) bool { return false }
