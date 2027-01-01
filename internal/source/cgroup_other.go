//go:build !linux

package source

import "errors"

// readCgroup fails: only Linux has control groups. A file at /proc/<pid>/cgroup
// is anyone's elsewhere: on Windows any user can make the folder \proc.
var readCgroup = func(int) (string, error) { return "", errors.ErrUnsupported }
