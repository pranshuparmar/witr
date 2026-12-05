//go:build freebsd

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// kernelProcess reports whether p is one of the kernel's own processes, which
// the kernel starts directly: their parent is PID 0. init (PID 1) is the one
// user process started that way.
func kernelProcess(p model.Process) bool {
	return p.PPID == 0 && p.PID != 1
}
