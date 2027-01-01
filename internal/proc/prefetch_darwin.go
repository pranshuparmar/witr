//go:build darwin

package proc

import (
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// psProcessFormat is the ps columns ReadProcess reads for a process.
const psProcessFormat = "pid=,ppid=,uid=,lstart=,state=,pcpu=,rss=,time=,args="

// prefetchMin is the smallest run worth reading in one go: below it, a few
// per-process calls cost less than listing every process.
const prefetchMin = 8

// darwinTables holds, for a batch run, what ReadProcess and the file context
// would otherwise ask ps and launchctl for one process at a time, with
// the same commands and output, so a process reads the same either way. A
// process that isn't in a table falls back to its own calls.
type darwinTables struct {
	ps   map[int]string // psProcessFormat row
	comm map[int]string // ps comm (the executable path)
}

var (
	tablesMu sync.Mutex
	tables   *darwinTables
)

// Prefetch reads, for a batch run about to explain pids, what each process's
// analysis needs with a few commands for all of them, rather than a few for
// each. --verbose needs nothing more: its open-file counts and locks come from
// proc_info.
func Prefetch(pids []int, _ bool) {
	if !batch.Active() || len(pids) < prefetchMin {
		return
	}
	t := readDarwinTables(pids)
	tablesMu.Lock()
	tables = t
	tablesMu.Unlock()
	batch.OnEnd(func() {
		tablesMu.Lock()
		tables = nil
		tablesMu.Unlock()
	})
}

// prefetched returns the current run's tables, or nil.
func prefetched() *darwinTables {
	if !batch.Active() {
		return nil
	}
	tablesMu.Lock()
	defer tablesMu.Unlock()
	return tables
}

func readDarwinTables(pids []int) *darwinTables {
	t := &darwinTables{}

	// Most executables come from the kernel. Of the processes whose executable
	// proc_pidpath no longer names (deleted ones), ps tells what they're called.
	var unnamed []int
	buf := make([]byte, procPIDPathInfoMaxSize)
	for _, pid := range pids {
		if executablePath(pid, buf) == "" {
			unnamed = append(unnamed, pid)
		}
	}

	var wg sync.WaitGroup
	run := func(f func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f()
		}()
	}
	run(func() {
		if out, err := psRowsCommand("-ax").Output(); err == nil {
			t.ps = psRows(string(out), true)
		}
	})
	run(func() { t.comm = psComms(unnamed) })
	run(func() { launchd.Prefetch(pids) })
	wg.Wait()
	return t
}

// psRows maps each pid in a ps listing whose first column is the pid to its
// row (whole, as a per-process call prints it) or to the text after the pid.
func psRows(out string, whole bool) map[int]string {
	rows := map[int]string{}
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		pidText, rest, _ := strings.Cut(line, " ")
		pid, err := strconv.Atoi(pidText)
		if err != nil {
			continue
		}
		if whole {
			rows[pid] = line
		} else {
			rows[pid] = strings.TrimSpace(rest)
		}
	}
	return rows
}

func init() { chainReader = chainAhead }

// chainAhead reads ps's rows of pid and every process above it with one call,
// which takes a few milliseconds for one process or for a hundred. In a run,
// its own prefetch already has them.
func chainAhead(pid int) func(int) (model.Process, error) {
	if batch.Active() {
		return readProcessShared
	}
	var chain []int
	for cur, seen := pid, map[int]bool{}; cur > 0 && !seen[cur]; cur = ParentPID(cur) {
		seen[cur] = true
		chain = append(chain, cur)
	}
	if len(chain) < 2 {
		return readProcessShared
	}
	// ps leaves out one that has exited since; it's then asked for alone.
	out, _ := psRowsCommand("-p", pidList(chain)).Output()
	rows := psRows(string(out), true)
	return func(pid int) (model.Process, error) {
		if row, ok := rows[pid]; ok {
			return readProcessRow(pid, row)
		}
		return readProcessShared(pid)
	}
}

// psRowsCommand is ps with the columns ReadProcess reads, for the processes
// that which selects.
func psRowsCommand(which ...string) *exec.Cmd {
	cmd := sysbin.Command("ps", append(which, "-o", psProcessFormat)...)
	cmd.Env = buildEnvForPS()
	return cmd
}
