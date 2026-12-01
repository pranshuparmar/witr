//go:build darwin

package proc

import (
	"bytes"
	"encoding/binary"
	"errors"

	"golang.org/x/sys/unix"
)

// procArgs reads a process's arguments and environment from the kernel
// (sysctl KERN_PROCARGS2). Unlike ps -E, which prints both on one line, the
// kernel keeps every string separate, so a value with spaces stays whole and
// an argument is never mistaken for a variable. Only root can read another
// user's process.
func procArgs(pid int) (args, env []string, err error) {
	buf, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return nil, nil, err
	}
	return parseProcArgs2(buf)
}

// parseProcArgs2 reads a KERN_PROCARGS2 buffer: the argument count, the path
// the process was executed from, padding, the arguments, then the
// environment up to an empty string (what follows, the "apple" strings, is
// for the dynamic loader).
func parseProcArgs2(buf []byte) (args, env []string, err error) {
	if len(buf) < 4 {
		return nil, nil, errors.New("procargs2: buffer too short")
	}
	argc := int(binary.NativeEndian.Uint32(buf))
	rest := buf[4:]
	i := bytes.IndexByte(rest, 0)
	if i < 0 {
		return nil, nil, errors.New("procargs2: no executable path")
	}
	rest = bytes.TrimLeft(rest[i:], "\x00")

	next := func() (string, bool) {
		j := bytes.IndexByte(rest, 0)
		if j < 0 {
			if len(rest) == 0 {
				return "", false
			}
			s := string(rest)
			rest = nil
			return s, true
		}
		s := string(rest[:j])
		rest = rest[j+1:]
		return s, true
	}
	for range argc {
		s, ok := next()
		if !ok {
			return args, nil, nil
		}
		args = append(args, s)
	}
	for {
		s, ok := next()
		if !ok || s == "" {
			return args, env, nil
		}
		env = append(env, s)
	}
}
