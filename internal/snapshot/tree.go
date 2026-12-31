package snapshot

import (
	"cmp"
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Node is one process in the tree a snapshot forms (--summary --tree).
type Node struct {
	PID     int
	Command string // its name
	// PPID, ParentExited and SessionLeader are there where the process that
	// started this one has exited, as in --short and --tree JSON.
	PPID          int         `json:",omitempty"`
	ParentExited  bool        `json:",omitempty"` // the process that started this one has exited
	SessionLeader int         `json:",omitempty"` // the PID of its session's leader, when that is the process above it
	Source        *NodeSource `json:",omitempty"` // what started it; left out for a Context process
	Warnings      []string    `json:",omitempty"` // what stands out about it
	// Ports are, with --listening, the ports it listens on.
	Ports []model.ListeningPort `json:",omitempty"`
	// Context marks an ancestor shown only to connect the matching processes
	// below it; it didn't match the filters itself.
	Context  bool    `json:",omitempty"`
	Children []*Node `json:",omitempty"` // the processes below it, in PID order

	traced bool // what started it is known, though its parent may have exited
}

// Traced reports whether it's known what started n: the exit of its parent then
// changes nothing. An ancestor shown only for context is there for the
// processes below it, so theirs count.
func (n *Node) Traced() bool {
	if !n.Context {
		return n.traced
	}
	return !slices.ContainsFunc(n.Children, func(c *Node) bool { return !c.Traced() })
}

// NodeSource is what started a process in the tree, named as in the summary.
type NodeSource struct {
	Type model.SourceType // what kind of source it is
	Name string           // the unit, job, service, container or program
}

// Tree merges each result's ancestry into one tree, each process once:
// without filters, the whole machine; with them, the matching processes and
// the ancestors that connect them. A process hangs under the parent its own
// analysis found, so a parent PID that was reused never misplaces it.
// Roots and children are ordered by PID. With ports, each has the ports it
// listens on. macOS's launchd, which has a result for each job whose port it
// holds, is one node with the names of them all.
func Tree(results []model.Result, ports bool) []*Node {
	nodes := map[int]*Node{}
	parent := map[int]int{} // 0 for a root
	fromOwn := map[int]bool{}
	of := map[int][]model.Process{} // by PID, as each of its results has it
	names := map[int][]string{}     // and what each says started it

	place := func(chain []model.Process, i int, own bool) {
		p := chain[i]
		n := nodes[p.PID]
		if n == nil {
			n = &Node{PID: p.PID, Command: p.Command, Context: true}
			nodes[p.PID] = n
		}
		if _, placed := parent[p.PID]; fromOwn[p.PID] || (placed && !own) {
			return
		}
		parent[p.PID] = 0
		if i > 0 {
			parent[p.PID] = chain[i-1].PID
		}
		n.ParentExited, n.PPID, n.SessionLeader = p.ParentExited, 0, p.SessionLeader
		if p.ParentExited {
			n.PPID = p.PPID
		}
		fromOwn[p.PID] = own
	}

	for _, r := range sortedByPID(results) {
		chain := r.Ancestry
		if len(chain) == 0 {
			chain = []model.Process{r.Process}
		}
		for i := range chain {
			place(chain, i, i == len(chain)-1 && chain[i].PID == r.Process.PID)
		}
		pid := r.Process.PID
		n := nodes[pid]
		n.Context = false
		n.Command = r.Process.Command
		if name := GroupName(r); !slices.Contains(names[pid], name) {
			names[pid] = append(names[pid], name)
		}
		of[pid] = append(of[pid], r.Process)
		n.Source = &NodeSource{Type: r.Source.Type, Name: strings.Join(names[pid], ", ")}
		n.Warnings = r.Warnings
		n.traced = r.Source.Type != model.SourceUnknown && r.Process.LeftWorkers == 0
		if ports {
			n.Ports = Ports(of[pid]...)
		}
	}

	var roots []*Node
	for pid, n := range nodes {
		up := parent[pid]
		if p := nodes[up]; up != 0 && p != nil && !reaches(parent, up, pid) {
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	sortNodes(roots)
	return roots
}

// reaches reports whether walking up from pid arrives at target, which would
// make a cycle of placing target under pid.
func reaches(parent map[int]int, pid, target int) bool {
	seen := map[int]bool{}
	for pid != 0 && !seen[pid] {
		if pid == target {
			return true
		}
		seen[pid] = true
		pid = parent[pid]
	}
	return false
}

func sortNodes(nodes []*Node) {
	slices.SortFunc(nodes, func(a, b *Node) int { return cmp.Compare(a.PID, b.PID) })
	for _, n := range nodes {
		sortNodes(n.Children)
	}
}
