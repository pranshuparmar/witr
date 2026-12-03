//go:build !linux

package source

import "github.com/pranshuparmar/witr/pkg/model"

// inSnapService is Linux's: only there do snaps run as systemd services. A
// variable for tests.
var inSnapService = func([]model.Process) bool { return false }
