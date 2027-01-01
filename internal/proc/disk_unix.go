//go:build linux || darwin || freebsd

package proc

import (
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// look is a program that looks at a file whose disk hasn't answered yet.
type look struct {
	done   chan struct{}
	killed atomic.Bool
}

// silence is that a disk didn't answer in the time it had.
type silence struct {
	since  time.Time
	waited time.Duration
}

// silentFor is how long a disk that didn't answer isn't asked again.
const silentFor = 10 * time.Second

var looks = struct {
	sync.Mutex
	at     map[string]*look
	silent map[string]silence
}{at: map[string]*look{}, silent: map[string]silence{}}

// DiskAnswers reports whether the disk that path is on answers within wait, be it
// that there is no such file. Where it doesn't, any look at path may hang for
// good, and witr with it, as the kernel may not even end a process that waits for
// such a disk. So another program looks first. It is left behind when it can't be
// ended; whoever asks about the same file then waits for that one, so that they
// don't add up.
func DiskAnswers(path string, wait time.Duration) bool { return askDisk(path, path, wait) }

// askDisk is DiskAnswers for path on disk, which isn't waited for again when
// another path on it got no answer just before.
func askDisk(disk, path string, wait time.Duration) bool {
	start := time.Now()
	looks.Lock()
	if s, ok := looks.silent[disk]; ok && s.waited >= wait && batch.Fresh(s.since, silentFor) {
		looks.Unlock()
		return false
	}
	l, kill := looks.at[path], func() {}
	if l == nil {
		cmd := sysbin.Command("test", "-e", path)
		if cmd.Start() != nil {
			looks.Unlock()
			return true // nothing says that it doesn't
		}
		l = &look{done: make(chan struct{})}
		kill = func() { l.killed.Store(true); _ = cmd.Process.Kill() }
		looks.at[path] = l
		go func() {
			_ = cmd.Wait()
			looks.Lock()
			delete(looks.at, path)
			looks.Unlock()
			close(l.done)
		}()
	}
	looks.Unlock()
	select {
	case <-l.done:
		if !l.killed.Load() {
			return true
		}
		// Whoever started it gave up on it, which says nothing for this wait.
		left := wait - time.Since(start)
		return left > 0 && askDisk(disk, path, left)
	case <-time.After(wait):
		looks.Lock()
		maps.DeleteFunc(looks.silent, func(_ string, s silence) bool { return !batch.Fresh(s.since, silentFor) })
		looks.silent[disk] = silence{time.Now(), wait}
		looks.Unlock()
	case <-batch.Context().Done():
	}
	kill()
	return false
}
