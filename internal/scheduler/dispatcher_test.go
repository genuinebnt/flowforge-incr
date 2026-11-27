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
}

func (w *world) list(context.Context) ([]string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Sorted(maps.Keys(w.unfinished)), nil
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
	w := &world{unfinished: map[string]bool{}, attempts: map[string]int{}, fail: map[string]int{}}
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
