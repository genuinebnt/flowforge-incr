package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/engine"
)

// world fakes the database: a set of unfinished ids that Execute removes.
type world struct {
	mu         sync.Mutex
	unfinished map[string]bool
	active     int
	peak       int
	attempts   map[string]int
	fail       map[string]int // how many attempts should fail
	cancelled  map[string]bool
	causes     []error
}

func (w *world) list(context.Context) ([]Work, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []Work
	for _, id := range slices.Sorted(maps.Keys(w.unfinished)) {
		out = append(out, Work{ID: id, CancelRequested: w.cancelled[id]})
	}
	return out, nil
}

func (w *world) execute(ctx context.Context, id string) (engine.Status, error) {
	w.mu.Lock()
	w.active++
	w.peak = max(w.peak, w.active)
	w.attempts[id]++
	broken := w.attempts[id] <= w.fail[id]
	w.mu.Unlock()
	defer func() { w.mu.Lock(); w.active--; w.mu.Unlock() }()

	select {
	case <-time.After(time.Second):
	case <-ctx.Done():
		w.mu.Lock()
		defer w.mu.Unlock()
		w.causes = append(w.causes, context.Cause(ctx))
		if errors.Is(context.Cause(ctx), engine.ErrCancelRequested) {
			delete(w.unfinished, id)
			return engine.Cancelled, nil
		}
		return "", engine.ErrInterrupted
	}
	if broken {
		return "", errors.New("database went away")
	}
	w.mu.Lock()
	delete(w.unfinished, id)
	w.mu.Unlock()
	return engine.Succeeded, nil
}

func start(t *testing.T, w *world, limit int) (*Dispatcher, context.CancelFunc, <-chan struct{}) {
	d := &Dispatcher{
		Unfinished: w.list, Execute: w.execute, MaxConcurrent: limit,
		PollInterval: time.Second, RetryDelay: 10 * time.Second, Log: slog.New(slog.DiscardHandler),
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { d.Run(ctx); close(done) }()
	return d, cancel, done
}

func newWorld(ids ...string) *world {
	w := &world{
		unfinished: map[string]bool{}, attempts: map[string]int{},
		fail: map[string]int{}, cancelled: map[string]bool{},
	}
	for _, id := range ids {
		w.unfinished[id] = true
	}
	return w
}

func TestRunsEverythingWithinTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld("a", "b", "c", "d", "e", "f", "g")
		_, cancel, done := start(t, w, 3)
		time.Sleep(time.Minute)
		cancel()
		<-done
		if len(w.unfinished) != 0 || w.peak != 3 {
			t.Fatalf("left %v, peak %d", w.unfinished, w.peak)
		}
		for id, n := range w.attempts {
			if n != 1 {
				t.Fatalf("%s ran %d times", id, n)
			}
		}
	})
}

func TestFailuresAreRetriedAfterADelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld("a")
		w.fail["a"] = 2
		_, cancel, done := start(t, w, 1)
		time.Sleep(5 * time.Second)
		w.mu.Lock()
		early := w.attempts["a"]
		w.mu.Unlock()
		time.Sleep(time.Minute)
		cancel()
		<-done
		if early != 1 || w.attempts["a"] != 3 || len(w.unfinished) != 0 {
			t.Fatalf("early %d, total %d", early, w.attempts["a"])
		}
	})
}

func TestStoppingWaitsForExecutions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld("a", "b")
		_, cancel, done := start(t, w, 2)
		time.Sleep(500 * time.Millisecond)
		cancel()
		<-done
		if w.active != 0 || len(w.unfinished) != 2 {
			t.Fatalf("active %d, unfinished %v", w.active, w.unfinished)
		}
	})
}

func TestCancelRequestReachesTheRunningExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld("a", "b")
		d, cancel, done := start(t, w, 1) // the limit is full while we ask
		time.Sleep(100 * time.Millisecond)
		w.mu.Lock()
		w.cancelled["a"] = true
		w.mu.Unlock()
		d.Wake()
		time.Sleep(100 * time.Millisecond)
		w.mu.Lock()
		got := slices.Clone(w.causes)
		w.mu.Unlock()
		cancel()
		<-done
		if len(got) != 1 || !errors.Is(got[0], engine.ErrCancelRequested) {
			t.Fatalf("causes %v", got)
		}
	})
}

func TestDrainStartsNothingNewAndReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld("a", "b")
		drain := make(chan struct{})
		d := &Dispatcher{
			Unfinished: w.list, Execute: w.execute, MaxConcurrent: 1, Drain: drain,
			PollInterval: 100 * time.Millisecond, RetryDelay: time.Second, Log: slog.New(slog.DiscardHandler),
		}
		done := make(chan struct{})
		go func() { d.Run(t.Context()); close(done) }()
		time.Sleep(300 * time.Millisecond) // a is in progress
		close(drain)
		<-done
		if w.attempts["a"] != 1 || w.attempts["b"] != 0 || w.unfinished["a"] {
			t.Fatalf("attempts %v, unfinished %v", w.attempts, w.unfinished)
		}
	})
}
