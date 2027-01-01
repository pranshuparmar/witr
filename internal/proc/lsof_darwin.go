package proc

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// lsofWait is how long lsof has to answer, which takes it a tenth of a second.
// Whatever it's asked, it looks at every mounted disk first, and a network disk
// that is gone holds it up: for lsofDiskWait seconds and two or three more, then
// it answers without that disk. Two such disks fit in. A variable for tests.
var lsofWait = 15 * time.Second

// lsofDiskWait is lsof's -S: how many seconds it waits for a disk, 15 if not
// told.
const lsofDiskWait = "3"

// ErrLsofSilent is the error of an lsof that gave no answer in time: what it
// would have listed isn't known, which is not that there is nothing.
var ErrLsofSilent = errors.New("lsof didn't answer within " + lsofWait.String())

// Lsof runs lsof with args, in witr's locale, for its output. One that didn't
// answer isn't asked again in the same run, nor for as long as it was waited
// for: what holds it up is the same whatever it's asked.
func Lsof(args ...string) ([]byte, error) {
	if lsofIsStuck() {
		return nil, ErrLsofSilent
	}
	ctx, cancel := context.WithTimeoutCause(batch.Context(), lsofWait, ErrLsofSilent)
	defer cancel()
	cmd := sysbin.CommandContext(ctx, "lsof", append([]string{"-S", lsofDiskWait}, args...)...)
	cmd.Env = buildEnvForPS()
	cmd.WaitDelay = time.Second // for a child of lsof's that keeps the output open

	type answer struct {
		out []byte
		err error
	}
	answered := make(chan answer, 1)
	go func() {
		out, err := cmd.Output()
		if errors.Is(err, exec.ErrWaitDelay) { // only after exit status 0
			err = nil
		}
		answered <- answer{out, err}
	}()
	select {
	case a := <-answered:
		if ctx.Err() == nil || a.err == nil {
			return a.out, a.err
		}
	case <-ctx.Done():
		// It was killed, and is gone by now, unless the kernel holds it in a call
		// to the dead disk: then it ends whenever that does, and isn't waited for.
		select {
		case <-answered:
		case <-time.After(cmd.WaitDelay + 100*time.Millisecond):
		}
	}
	if why := context.Cause(ctx); why != ErrLsofSilent {
		return nil, why // it was told to stop, and may well have answered
	}
	lsofStuck.Lock()
	lsofStuck.since = time.Now()
	lsofStuck.Unlock()
	return nil, ErrLsofSilent
}

var lsofStuck struct {
	sync.Mutex
	since time.Time // when lsof last didn't answer in time; zero for never
}

func lsofIsStuck() bool {
	lsofStuck.Lock()
	defer lsofStuck.Unlock()
	return !lsofStuck.since.IsZero() && batch.Fresh(lsofStuck.since, lsofWait)
}
