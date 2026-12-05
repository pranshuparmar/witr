//go:build linux || freebsd

package sysbin

import "syscall"

// dieWithParent has the kernel kill the program when witr ends, as a Ctrl-C
// would have: a runtime command that hangs (a stale storage lock) otherwise
// runs on after witr is gone. The kernel sets this after the program takes
// the user's identity, so it holds.
func dieWithParent(attr *syscall.SysProcAttr) { attr.Pdeathsig = syscall.SIGKILL }
