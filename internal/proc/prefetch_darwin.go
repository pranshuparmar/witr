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
// would otherwise ask ps, lsof and launchctl for one process at a time, with
// the same commands and output, so a process reads the same either way. A
// process that isn't in a table falls back to its own calls.
type darwinTables struct {
	asked map[int]bool      // the processes lsof was asked about
	ps    map[int]string    // psProcessFormat row
	comm  map[int]string    // ps comm (the executable path)
	files map[int]cwdBinary // lsof cwd and txt; nil when lsof didn't run
	rows  map[int][]string  // lsof listing rows (--verbose)
	names map[int]string    // lsof -F fn lines (--verbose)
	full  bool              // rows and names were read
}

type cwdBinary struct{ cwd, bin string }

var (
	tablesMu sync.Mutex
	tables   *darwinTables
)

// Prefetch reads, for a batch run about to explain pids, what each process's
// analysis needs with a few commands for all of them: every lsof call costs
// tens of milliseconds, the bulk of a per-process read on macOS. verbose also
// reads the open-file listings --verbose shows.
func Prefetch(pids []int, verbose bool) {
	if !batch.Active() || len(pids) < prefetchMin {
		return
	}
	t := readDarwinTables(pids, verbose)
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

func readDarwinTables(pids []int, verbose bool) *darwinTables {
	t := &darwinTables{asked: make(map[int]bool, len(pids)), full: verbose}
	list := make([]string, len(pids))
	for i, pid := range pids {
		t.asked[pid] = true
		list[i] = strconv.Itoa(pid)
	}
	pidList := strings.Join(list, ",")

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
	run(func() {
		// lsof exits non-zero when it can't read some of the processes; what
		// it printed for the others still stands.
		out, err := toolCommand("lsof", "-a", "-p", pidList, "-d", "cwd,txt", "-F", "fn").Output()
		if err == nil || len(out) > 0 {
			t.files = parseLsofCwdTxt(string(out))
		}
	})
	if verbose {
		run(func() {
			out, _ := toolCommand("lsof", "-p", pidList).Output()
			t.rows = lsofRowsByPID(string(out))
		})
		run(func() {
			out, _ := toolCommand("lsof", "-p", pidList, "-F", "fn").Output()
			t.names = lsofFieldsByPID(string(out))
		})
	}
	run(func() { launchd.PrefetchBlame(pids) })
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

// parseLsofCwdTxt reads `lsof -F fn` output for cwd and txt descriptors:
// each process's working directory and first executable mapping, as
// getCwdAndBinaryPath reads them for one process.
func parseLsofCwdTxt(out string) map[int]cwdBinary {
	files := map[int]cwdBinary{}
	pid, fd := 0, ""
	for line := range strings.Lines(out) {
		if len(line) < 2 {
			continue
		}
		value := strings.TrimSpace(line[1:])
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(value)
			fd = ""
			if _, ok := files[pid]; !ok && pid > 0 {
				files[pid] = cwdBinary{cwd: "unknown"}
			}
		case 'f':
			fd = value
		case 'n':
			f := files[pid]
			switch fd {
			case "cwd":
				f.cwd = value
			case "txt":
				if f.bin == "" {
					f.bin = value
				}
			}
			if pid > 0 {
				files[pid] = f
			}
		}
	}
	return files
}

// lsofRowsByPID splits an `lsof` listing of several processes into each
// process's rows, without the header. The PID is the second column: lsof
// escapes spaces in command names.
func lsofRowsByPID(out string) map[int][]string {
	rows := map[int][]string{}
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if pid, err := strconv.Atoi(fields[1]); err == nil {
			rows[pid] = append(rows[pid], strings.TrimRight(line, "\n"))
		}
	}
	return rows
}

// lsofFieldsByPID splits `lsof -F` output of several processes into each
// process's lines (the p line included), as a per-process call prints them.
func lsofFieldsByPID(out string) map[int]string {
	byPID := map[int]*strings.Builder{}
	var current *strings.Builder
	for line := range strings.Lines(out) {
		if strings.HasPrefix(line, "p") {
			pid, err := strconv.Atoi(strings.TrimSpace(line[1:]))
			if err != nil {
				current = nil
				continue
			}
			if byPID[pid] == nil {
				byPID[pid] = &strings.Builder{}
			}
			current = byPID[pid]
		}
		if current != nil {
			current.WriteString(line)
		}
	}
	names := make(map[int]string, len(byPID))
	for pid, b := range byPID {
		names[pid] = b.String()
	}
	return names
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
