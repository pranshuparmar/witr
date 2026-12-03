//go:build linux || darwin || freebsd

package proc

import (
	"fmt"
	"os"
	"strconv"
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

var psTables batch.Memo[string, map[int][]string]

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

// psRow returns pid's columns from one `ps` listing of every process in the
// given format (such as "%cpu=,rss="). Only for batch runs, which would
// otherwise run ps once per process.
func psRow(pid int, format string) ([]string, error) {
	table := psTables.Get(format, func() map[int][]string {
		cmd := sysbin.Command("ps", append([]string{"-A"}, psColumns("pid=,"+format)...)...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		out, err := cmd.Output()
		if err != nil {
			return nil
		}
		rows := map[int][]string{}
		for line := range strings.Lines(string(out)) {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			if p, err := strconv.Atoi(fields[0]); err == nil {
				rows[p] = fields[1:]
			}
		}
		return rows
	})
	row, ok := table[pid]
	if !ok {
		return nil, fmt.Errorf("ps does not list pid %d", pid)
	}
	return row, nil
}
