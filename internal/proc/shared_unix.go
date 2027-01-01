//go:build darwin || freebsd

package proc

import (
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

type commandResult struct {
	out []byte
	err error
}

var sharedCommands batch.Memo[string, commandResult]

// sharedOutput runs a command whose output covers the whole machine, such as
// the power assertions. A batch run runs it once.
func sharedOutput(name string, args ...string) ([]byte, error) {
	key := name + "\x00" + strings.Join(args, "\x00")
	r := sharedCommands.Get(key, func() commandResult {
		out, err := sysbin.Command(name, args...).Output()
		return commandResult{out, err}
	})
	return r.out, r.err
}

// psColumns turns "pid=,comm=" into "-o pid= -o comm=". FreeBSD 15's ps
// follows POSIX and reads everything after a column's "=" as its header,
// commas included, so "-o pid=,comm=" prints only pids there.
func psColumns(format string) []string {
	var args []string
	for col := range strings.SplitSeq(format, ",") {
		args = append(args, "-o", col)
	}
	return args
}
