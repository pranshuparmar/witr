package target

import "slices"

// outputReaders is pipelineMates; a variable for tests.
var outputReaders = pipelineMates

// outsidePipeline is byCmdline, processes that a lookup found by an argument,
// without those that only read witr's output (witr -x nginx | grep nginx).
// callers are witr and what launched it, and all is every process.
func outsidePipeline(byCmdline []int, callers map[int]bool, all []int) []int {
	if len(byCmdline) == 0 {
		return nil
	}
	readers := outputReaders(callers, all)
	return slices.DeleteFunc(byCmdline, func(pid int) bool { return readers[pid] })
}
