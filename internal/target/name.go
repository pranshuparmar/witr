package target

import "slices"

// ResolveName lists the processes a name matches: with exact, those whose
// whole name it is, or else those with it as a whole argument; otherwise
// those whose name has it, or else those whose command line does (Matching),
// the closest first.
func ResolveName(name string, exact bool) ([]int, error) {
	if exact {
		return resolveExact(name)
	}
	found, err := FindName(name)
	if err != nil {
		return nil, err
	}
	return pidsOf(Matching(found)), nil
}

// mergeExact is what an exact lookup found: the service's main process first,
// and the processes with that name, or else those with it on their command
// line.
func mergeExact(name string, servicePID int, byName, byCmdline []int) ([]int, error) {
	pids := byName
	if len(pids) == 0 {
		pids = byCmdline
	}
	slices.Sort(pids)
	if servicePID > 0 {
		pids = append([]int{servicePID}, slices.DeleteFunc(pids, func(pid int) bool { return pid == servicePID })...)
	}
	if len(pids) == 0 {
		return nil, NameNotFound(name)
	}
	return pids, nil
}
