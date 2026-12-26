package batch

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoOnlyKeepsValuesDuringARun(t *testing.T) {
	var m Memo[string, int]
	calls := 0
	get := func() int {
		return m.Get("k", func() int { calls++; return calls })
	}

	if get() != 1 || get() != 2 {
		t.Fatal("outside a run every call should compute afresh")
	}

	end := Begin()
	if a, b := get(), get(); a != 3 || b != 3 {
		t.Errorf("during a run the first value should be kept, got %d then %d", a, b)
	}
	end()

	if get() != 4 {
		t.Error("after the run values should no longer be kept")
	}

	end = Begin()
	defer end()
	if get() != 5 {
		t.Error("a new run should not see the previous run's values")
	}
}

func TestMemoComputesOnceForConcurrentCallers(t *testing.T) {
	end := Begin()
	defer end()

	var m Memo[int, int]
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Get(1, func() int {
				calls.Add(1)
				time.Sleep(10 * time.Millisecond)
				return 1
			})
		}()
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("computed %d times, want 1", n)
	}
}

func TestBeginInsideARunJoinsIt(t *testing.T) {
	var m Memo[string, int]
	calls := 0
	get := func() int { return m.Get("k", func() int { calls++; return calls }) }

	end := Begin()
	get()
	inner := Begin()
	if get() != 1 {
		t.Error("a nested run should see the outer run's values")
	}
	inner()
	if !Active() || get() != 1 {
		t.Error("ending a nested run should leave the outer one going")
	}
	end()
	if Active() {
		t.Error("the outer run's end should end the run")
	}
}

func TestOnEndRunsWhenTheRunEnds(t *testing.T) {
	end := Begin()
	ran := 0
	OnEnd(func() { ran++ })
	if ran != 0 {
		t.Fatal("cleanup ran before the run ended")
	}
	end()
	end()
	if ran != 1 {
		t.Errorf("cleanup ran %d times, want once", ran)
	}
	if Active() {
		t.Error("the run should have ended")
	}
}

func TestFresh(t *testing.T) {
	if !Fresh(time.Second, 2*time.Second) || Fresh(3*time.Second, 2*time.Second) {
		t.Error("outside a run a cached value is fresh only within its lifetime")
	}
	end := Begin()
	defer end()
	if !Fresh(time.Hour, time.Second) {
		t.Error("during a run a cached value stays fresh")
	}
}

func TestCachedReadsAgainWhenTooOld(t *testing.T) {
	var c Cached[int]
	reads := 0
	get := func(ttl time.Duration) int { return c.Get(ttl, func() int { reads++; return reads }) }

	if a, b := get(time.Hour), get(time.Hour); a != 1 || b != 1 {
		t.Errorf("the value should be read once, got %d then %d", a, b)
	}
	time.Sleep(2 * time.Millisecond)
	if get(time.Millisecond) != 2 {
		t.Error("a value past its lifetime should be read again")
	}
	defer Begin()()
	time.Sleep(2 * time.Millisecond)
	if get(time.Millisecond) != 2 {
		t.Error("during a run the value should stay")
	}
}
