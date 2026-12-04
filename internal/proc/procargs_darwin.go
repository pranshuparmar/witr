//go:build darwin

package proc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"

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
// environment up to an empty string. After it come NULs and the "apple"
// strings for the dynamic loader, the kernel blanking those that hold
// secrets. For Apple's own programs the kernel stops after the arguments.
//
// A process that sets its title the way libuv does (node's process.title,
// npm, PM2) writes it over its arguments and fills the rest of their space
// with NULs, leaving more empty strings than it had arguments. So the empty
// strings after the arguments are skipped, and what follows is the
// environment unless it's an apple string: with no environment, the
// arguments run straight into those. One that wrote its title over argv[0]
// alone (strncpy into it) leaves its other arguments after those empty
// strings, ahead of the environment.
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
	s, ok := next()
	retitled := false
	for ok && s == "" {
		retitled = true
		s, ok = next()
	}
	// A title written over argv[0] alone fills only its space: the empty
	// strings counted as the arguments, and the real ones follow. They're not
	// variables.
	for retitled && ok && s != "" && !envEntry(s) {
		s, ok = next()
	}
	for ok && s != "" && !appleString(s) {
		env = append(env, s)
		s, ok = next()
	}
	return args, env, nil
}

// envEntry reports whether s reads as an environment variable: a name, "="
// and its value.
func envEntry(s string) bool {
	name, _, ok := strings.Cut(s, "=")
	if !ok || name == "" {
		return false
	}
	for i, c := range name {
		if c != '_' && !('a' <= c && c <= 'z') && !('A' <= c && c <= 'Z') && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// appleString reports whether s is one of the strings the kernel passes the
// dynamic loader after the environment.
func appleString(s string) bool {
	key, _, ok := strings.Cut(s, "=")
	return ok && appleStringKeys[key]
}

// appleStringKeys are the keys of the apple strings (xnu's
// exec_add_apple_strings). MallocNanoZone, which can be one too, is left
// out: programs set it as an environment variable.
var appleStringKeys = map[string]bool{
	"arm64e_abi":          true,
	"dyld_file":           true,
	"dyld_flags":          true,
	"executable_boothash": true,
	"executable_cdhash":   true,
	"executable_file":     true,
	"executable_path":     true,
	"has_sec_transition":  true,
	"main_stack":          true,
	"malloc_entropy":      true,
	"pfz":                 true,
	"ptr_munge":           true,
	"security_config":     true,
	"stack_guard":         true,
	"subsystem_root_path": true,
	"th_port":             true,
	"vm_force_4k_pages":   true,
}
