//go:build darwin || windows

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// kernelProcess reports whether p is the kernel's own; only PID 0 is, and
// ListAll already leaves that out.
func kernelProcess(model.Process) bool { return false }
