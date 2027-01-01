// Package batch lets one run over many processes share lookups that a
// single-target run makes once: the same ancestor, systemd unit, container or
// machine-wide listing is read once per run instead of once per process.
//
// Outside a run every lookup behaves as before. Inside one, Memo values are
// kept until the run ends and short-lived caches stop expiring, so the whole
// run sees one consistent view of the system.
//
// A witr that stays up to answer many questions (witr mcp) calls Expire before
// each, so no answer is built from what an earlier one read.
package batch

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

var (
	current atomic.Uint64 // the active run's generation, 0 when none
	next    atomic.Uint64

	cleanupMu sync.Mutex
	cleanups  []func()
)

// Begin starts a run and returns the function that ends it. Inside a run it
// joins that run, so what a caller looks up before handing over to code that
// begins its own run is shared with it; the outer run's end ends both.
func Begin() (end func()) {
	gen := next.Add(1)
	if !current.CompareAndSwap(0, gen) {
		return func() {}
	}
	return func() {
		if !current.CompareAndSwap(gen, 0) {
			return
		}
		cleanupMu.Lock()
		fns := cleanups
		cleanups = nil
		cleanupMu.Unlock()
		for _, f := range fns {
			f()
		}
	}
}

// OnEnd registers f to run when the current run ends, such as closing a
// connection the run shares.
func OnEnd(f func()) {
	cleanupMu.Lock()
	cleanups = append(cleanups, f)
	cleanupMu.Unlock()
}

// Active reports whether a run is in progress.
func Active() bool { return current.Load() != 0 }

// Memo keeps one value per key for the length of a run, and lets go of them
// when it ends: a witr that stays up (witr mcp) would otherwise hold its last
// answer's whole list until the next question. Concurrent callers
// asking for the same key wait for the first one's result.
type Memo[K comparable, V any] struct {
	mu      sync.Mutex
	gen     uint64
	entries map[K]*entry[V]
}

type entry[V any] struct {
	once sync.Once
	done atomic.Bool // v is set
	v    V
}

// Get returns the run's value for k, computing it with f the first time.
// Outside a run it just calls f.
func (m *Memo[K, V]) Get(k K, f func() V) V {
	gen := current.Load()
	if gen == 0 {
		return f()
	}
	m.mu.Lock()
	if m.gen != gen {
		m.gen, m.entries = gen, map[K]*entry[V]{}
		OnEnd(func() { m.forget(gen) })
	}
	e := m.entries[k]
	if e == nil {
		e = &entry[V]{}
		m.entries[k] = e
	}
	m.mu.Unlock()
	e.once.Do(func() {
		e.v = f()
		e.done.Store(true)
	})
	return e.v
}

func (m *Memo[K, V]) forget(gen uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gen == gen {
		m.gen, m.entries = 0, nil
	}
}

// Kept returns the run's value for k if there is one already; ok is false when
// there isn't, when it is still being computed, and outside a run.
func (m *Memo[K, V]) Kept(k K) (v V, ok bool) {
	gen := current.Load()
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.entries[k]; gen != 0 && m.gen == gen && e != nil && e.done.Load() {
		return e.v, true
	}
	return v, false
}

// question is the context of the question being answered, nil when there is none.
var question atomic.Pointer[context.Context]

// Answering says that what follows answers a question which ctx ends, as an app
// does that cancels one it asked witr mcp. done says that the answer is made.
func Answering(ctx context.Context) (done func()) {
	question.Store(&ctx)
	return func() { question.CompareAndSwap(&ctx, nil) }
}

// Context is what every wait for another program or service is bound to, beside
// its own time limit: once the question being answered is cancelled, each of
// them ends at once, and nobody reads the answer.
func Context() context.Context {
	if ctx := question.Load(); ctx != nil {
		return *ctx
	}
	return context.Background()
}

// expired is when Expire was last called, nil when it never was.
var expired atomic.Pointer[time.Time]

// Expire makes every value the short-lived caches hold too old to use. It
// returns once the clock has moved on, which on Windows can take 15 ms: what is
// read next then counts as read later.
func Expire() {
	now := time.Now()
	expired.Store(&now)
	for !time.Now().After(now) {
		time.Sleep(time.Millisecond)
	}
}

// Fresh reports whether a value a short-lived cache read at a time may still be
// used: within its own lifetime, or at any age during a run, unless Expire was
// called since.
func Fresh(read time.Time, ttl time.Duration) bool {
	if at := expired.Load(); at != nil && !read.After(*at) {
		return false
	}
	return Active() || time.Since(read) < ttl
}

// Cached keeps one value that is read rarely and seldom changes, such as a
// system file's contents, for as long as Fresh says. The zero value is empty.
type Cached[V any] struct {
	mu   sync.Mutex
	v    V
	at   time.Time
	held bool
}

// Get returns the value kept, or reads it with f when there is none or it is
// older than ttl.
func (c *Cached[V]) Get(ttl time.Duration, f func() V) V {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.held || !Fresh(c.at, ttl) {
		c.v, c.held = f(), true
		c.at = time.Now()
	}
	return c.v
}
