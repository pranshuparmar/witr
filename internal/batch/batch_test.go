package batch

import (
	"context"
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
	if v, ok := m.Kept("k"); ok {
		t.Errorf("Kept = %d before the run looked it up", v)
	}
	if a, b := get(), get(); a != 3 || b != 3 {
		t.Errorf("during a run the first value should be kept, got %d then %d", a, b)
	}
	if v, ok := m.Kept("k"); !ok || v != 3 {
		t.Errorf("Kept = %d, %v during the run, want 3", v, ok)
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
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	if !Fresh(ago(time.Second), 2*time.Second) || Fresh(ago(3*time.Second), 2*time.Second) {
		t.Error("outside a run a cached value is fresh only within its lifetime")
	}
	end := Begin()
	defer end()
	if !Fresh(ago(time.Hour), time.Second) {
		t.Error("during a run a cached value stays fresh")
	}
}

// A witr that answers many questions must not answer one from what an earlier
// one read, not even in a run, where a cached value otherwise stays fresh at
// any age.
func TestExpireEndsWhatWasReadBefore(t *testing.T) {
	t.Cleanup(func() { expired.Store(nil) })
	read := time.Now()
	Expire() // at once: a clock may not have moved since the read
	if Fresh(read, time.Hour) {
		t.Error("a value read before Expire should be too old")
	}
	end := Begin()
	defer end()
	if Fresh(read, time.Hour) {
		t.Error("a value read before Expire should be too old during a run too")
	}
	if !Fresh(time.Now(), time.Hour) {
		t.Error("a value read after Expire should be fresh")
	}
}

func TestCachedReadsAgainWhenTooOld(t *testing.T) {
	t.Cleanup(func() { expired.Store(nil) })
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
	Expire()
	if get(time.Hour) != 3 {
		t.Error("an expired value should be read again")
	}
	defer Begin()()
	time.Sleep(2 * time.Millisecond)
	if get(time.Millisecond) != 3 {
		t.Error("during a run the value should stay")
	}
}

// What waits goes by the question being answered, and by none once that is.
func TestContextIsTheQuestions(t *testing.T) {
	if Context().Done() != nil {
		t.Error("outside a question nothing ends a wait but its time limit")
	}
	first, cancelFirst := context.WithCancel(t.Context())
	doneFirst := Answering(first)
	waiting, stop := context.WithTimeout(Context(), time.Hour)
	defer stop()
	cancelFirst()
	if waiting.Err() == nil {
		t.Error("a wait should end with the question")
	}
	doneNext := Answering(t.Context())
	doneFirst() // late: the next one goes on
	if Context().Err() != nil || Context().Done() == nil {
		t.Error("the next question should have its own context")
	}
	if doneNext(); Context().Done() != nil {
		t.Error("an answered question should be over")
	}
}

// A witr that stays up doesn't hold what its last answer looked up.
func TestMemoLetsGoWhenTheRunEnds(t *testing.T) {
	var m Memo[int, []int]
	end := Begin()
	m.Get(1, func() []int { return make([]int, 1000) })
	end()
	if m.entries != nil {
		t.Errorf("%d values are still held", len(m.entries))
	}
	// A lookup that began in the run may end after it.
	end = Begin()
	gen := current.Load()
	m.Get(2, func() []int { return nil })
	m.forget(gen)
	m.Get(3, func() []int { return nil })
	if _, ok := m.Kept(3); !ok {
		t.Error("a value looked up after the others were let go isn't kept")
	}
	end()
}
