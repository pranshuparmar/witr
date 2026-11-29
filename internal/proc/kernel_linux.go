//go:build linux

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// pfKthread marks a kernel thread in /proc/<pid>/stat's flags.
const pfKthread = 0x00200000

// kernelProcess reports whether p is a kernel thread. The flag is used rather
// than the parent PID, since inside a PID namespace PID 2 can be anything.
func kernelProcess(p model.Process) bool {
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", p.PID))
	if err != nil {
		return false
	}
	return kernelThreadStat(string(stat))
}

// kernelThreadStat reads the kernel-thread flag from a stat line.
func kernelThreadStat(stat string) bool {
	end := strings.LastIndex(stat, ")")
	if end == -1 || end+2 >= len(stat) {
		return false
	}
	fields := strings.Fields(stat[end+2:])
	if len(fields) < 7 {
		return false
	}
	flags, err := strconv.ParseUint(fields[6], 10, 64)
	return err == nil && flags&pfKthread != 0
}
