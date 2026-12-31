package ending

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// holder is what has a port now.
type holder struct {
	name    string
	pid     int
	started time.Time
	what    string // instead of "holds": a container "publishes" it
}

// portHolder finds what holds port. A variable for tests.
var portHolder = func(port int) (holder, bool) {
	t := model.Target{Type: model.TargetPort, Value: strconv.Itoa(port)}
	pids, err := target.Resolve(t, false)
	if err != nil || len(pids) == 0 {
		return holder{}, false
	}
	if c, _, _ := procpkg.PublishedContainer(port, pids); c != nil {
		procpkg.EnrichContainer(c)
		return holder{name: "container " + c.Name, started: c.StartedAt, what: "publishes"}, true
	}
	if target.NeedsGroup(t, pids) {
		if groups := target.Group(t, pids); len(groups) > 0 {
			pids = []int{groups[0].Process.PID}
		}
	}
	p, err := procpkg.ReadProcess(pids[0])
	if err != nil {
		return holder{}, false
	}
	return holder{name: p.Command, pid: p.PID, started: p.StartedAt, what: "holds"}, true
}

// addObstacle looks for what stood in the way of an ending that says its
// port was taken, and is still there: whatever holds the port now goes first
// in the chain, unless it started only after the end.
func addObstacle(e *model.Ending) {
	if !e.State.Bad() || e.State == model.EndKilled {
		return
	}
	said := e.LastOutput
	switch {
	case e.OutputMixed && len(said) > 0:
		said = said[len(said)-1:] // only the last line is this run's for sure
	case e.OutputGap && !isTrace(said[1:]):
		said = said[1:] // it went on for long after the earlier line
	}
	for _, s := range e.Chain { // a container runtime's own words
		said = append(said[:len(said):len(said)], s.What)
	}
	port, taken := takenPort(said)
	if !taken {
		return
	}
	named := ""
	if port == 0 {
		// It doesn't say which port; its command may.
		if port, named = heldArgument(e.Cmdline), ", which its command names"; port == 0 {
			return
		}
	}
	h, ok := portHolder(port)
	switch {
	case !ok:
		e.Notes = append(e.Notes, fmt.Sprintf("No process that witr can see holds port %d now", port))
	case !h.started.IsZero() && !e.EndedAt.IsZero() && h.started.After(e.EndedAt):
		who := h.name
		if h.pid > 0 {
			who = fmt.Sprintf("%s (pid %d)", h.name, h.pid)
		}
		e.Notes = append(e.Notes, fmt.Sprintf("%s %s port %d now, and started after this ended", who, h.what, port))
	default:
		e.Chain = append([]model.EndStep{step(h.name, h.pid, fmt.Sprintf("%s port %d%s", h.what, port, named))}, e.Chain...)
	}
}

// heldArgument is the port that an argument of the command gives, alone or
// after "port=" or an address, and that something holds now; 0 for none.
func heldArgument(cmdline string) int {
	tries := 0
	for i, arg := range strings.Fields(cmdline) {
		n := arg[strings.LastIndexAny(arg, ":=")+1:]
		port, err := strconv.Atoi(n)
		if i == 0 || err != nil || port <= 0 || port > 65535 || len(n) != len(strconv.Itoa(port)) {
			continue
		}
		if tries++; tries > 4 {
			break
		}
		if _, ok := portHolder(port); ok {
			return port
		}
	}
	return 0
}
