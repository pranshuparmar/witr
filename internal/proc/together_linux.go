package proc

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// readers is how many goroutines read /proc at once. The kernel works out what
// a file there says while it's read, so more than there are CPUs don't help.
func readers() int { return min(8, runtime.GOMAXPROCS(0)) }

// Together calls f with each number below n, several at once, and returns when
// all have been done.
func Together(n int, f func(i int)) {
	var next atomic.Int64
	var all sync.WaitGroup
	for range min(readers(), n) {
		all.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				f(i)
			}
		})
	}
	all.Wait()
}
