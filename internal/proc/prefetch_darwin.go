//go:build darwin

package proc

import (
	"strconv"
	"strings"
	"sync"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/internal/sysbin"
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
	var wg sync.WaitGroup
	run := func(f func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f()
		}()
	}
	run(func() {
		cmd := sysbin.Command("ps", "-axo", psProcessFormat)
		cmd.Env = buildEnvForPS()
		if out, err := cmd.Output(); err == nil {
			t.ps = psRows(string(out), true)
		}
	})
	run(func() {
		if out, err := toolCommand("ps", "-axo", "pid=,comm=").Output(); err == nil {
			t.comm = psRows(string(out), false)
		}
	})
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

func init() { prefetchChain = prefetchAncestors }

// prefetchAncestors reads pid and every process above it with the batch run's
// few commands, for an ancestry walk that turned out deep: one witr --pid
// otherwise spends tens of milliseconds per ancestor (123 took 6.7 s). Inside
// a run, the run's own prefetch already covers them.
func prefetchAncestors(pid int) func() {
	if batch.Active() {
		return func() {}
	}
	procs, err := ListProcessSnapshot()
	if err != nil {
		return func() {}
	}
	parents := make(map[int]int, len(procs))
	for _, p := range procs {
		parents[p.PID] = p.PPID
	}
	var chain []int
	for cur, seen := pid, map[int]bool{}; cur > 0 && !seen[cur]; cur = parents[cur] {
		seen[cur] = true
		chain = append(chain, cur)
	}
	end := batch.Begin()
	Prefetch(chain, false)
	return end
}
