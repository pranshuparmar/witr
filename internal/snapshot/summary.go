package snapshot

import (
	"cmp"
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Group is the processes that one source started: a systemd unit, a
// container, a shell, and so on.
type Group struct {
	Type model.SourceType // what kind of source it is
	Name string           // the unit, job, service, container or program
	// Count is how many processes it started. A long summary from witr mcp
	// leaves it out for a single one.
	Count int   `schema:"optional"`
	PIDs  []int // their PIDs
	// WarningPIDs are the PIDs of those with warnings. A long summary from
	// witr mcp leaves it out when there are none.
	WarningPIDs []int `schema:"optional"`
	// Commands are their distinct names, in PID order. A long summary from
	// witr mcp leaves them out for a single process.
	Commands []string `schema:"optional"`
	// Ports are, with --listening, the ports they listen on.
	Ports []model.ListeningPort `json:",omitempty"`
}

// Summarize groups results by source type and name. Types and the groups
// within them come largest first; processes nothing explains come last, as
// they are the ones to look at. With ports, each has the ports it listens on.
func Summarize(results []model.Result, ports bool) []Group {
	index := map[[2]string]int{}
	var groups []Group
	members := map[int][]model.Process{} // by the index of their group
	for _, r := range sortedByPID(results) {
		key := [2]string{string(r.Source.Type), GroupName(r)}
		i, ok := index[key]
		if !ok {
			i = len(groups)
			index[key] = i
			groups = append(groups, Group{Type: r.Source.Type, Name: key[1], PIDs: []int{}, WarningPIDs: []int{}, Commands: []string{}})
		}
		g := &groups[i]
		g.Count++
		g.PIDs = append(g.PIDs, r.Process.PID)
		if len(r.Warnings) > 0 {
			g.WarningPIDs = append(g.WarningPIDs, r.Process.PID)
		}
		if cmd := r.Process.Command; cmd != "" && !slices.Contains(g.Commands, cmd) {
			g.Commands = append(g.Commands, cmd)
		}
		members[i] = append(members[i], r.Process)
	}
	if ports {
		for i := range groups {
			groups[i].Ports = Ports(members[i]...)
		}
	}

	typeCount := map[model.SourceType]int{}
	for _, g := range groups {
		typeCount[g.Type] += g.Count
	}
	slices.SortStableFunc(groups, func(a, b Group) int {
		if a.Type != b.Type {
			if au, bu := a.Type == model.SourceUnknown, b.Type == model.SourceUnknown; au != bu {
				if au {
					return 1
				}
				return -1
			}
			if c := cmp.Compare(typeCount[b.Type], typeCount[a.Type]); c != 0 {
				return c
			}
			return cmp.Compare(a.Type, b.Type)
		}
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return groups
}

// GroupName names the source within its type. Containers are told apart by
// the container, not by their shared runtime.
func GroupName(r model.Result) string {
	if r.Source.Type == model.SourceContainer {
		switch {
		case r.Container != nil && r.Container.Name != "" && r.Container.Runtime != "":
			return r.Container.Name + " (" + r.Container.Runtime + ")"
		case r.Container != nil && r.Container.Name != "":
			return r.Container.Name
		case r.Process.Container != "":
			return containerLabel(r.Process.Container)
		}
	}
	return r.Source.Name
}

// containerLabel turns a process's "runtime: name" container line into the
// "name (runtime)" form groups use.
func containerLabel(line string) string {
	if runtime, name, ok := strings.Cut(line, ": "); ok && runtime != "" && !strings.ContainsAny(runtime, " ()") {
		return name + " (" + runtime + ")"
	}
	return line
}

func sortedByPID(results []model.Result) []model.Result {
	out := slices.Clone(results)
	slices.SortStableFunc(out, func(a, b model.Result) int { return cmp.Compare(a.Process.PID, b.Process.PID) })
	return out
}
