package engine_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

// watcher is a Runner that checks the engine's promises from the inside.
type watcher struct {
	mu     sync.Mutex
	done   map[string]bool
	active int
	peak   int
	broken []string
}

func (w *watcher) Run(ctx context.Context, _ string, task workflow.Task) error {
	w.mu.Lock()
	for _, dep := range task.DependsOn {
		if !w.done[dep] {
			w.broken = append(w.broken, task.ID+" started before "+dep)
		}
	}
	w.active++
	w.peak = max(w.peak, w.active)
	w.mu.Unlock()

	err := engine.Sleeper.Run(ctx, "", task)

	w.mu.Lock()
	defer w.mu.Unlock()
	w.active--
	if err == nil {
		if w.done[task.ID] {
			w.broken = append(w.broken, task.ID+" ran twice")
		}
		w.done[task.ID] = true
	}
	return err
}

func randomTasks(r *rand.Rand, n, percent int) []workflow.Task {
	tasks := make([]workflow.Task, n)
	for i := range tasks {
		tasks[i] = task(fmt.Sprintf("t%02d", i), uint64(1+r.IntN(100)))
		for j := range i {
			if r.IntN(100) < percent {
				tasks[i].DependsOn = append(tasks[i].DependsOn, tasks[j].ID)
			}
		}
	}
	return tasks
}

// longestPath is the shortest time any schedule could take.
func longestPath(tasks []workflow.Task) time.Duration {
	finish := map[string]time.Duration{}
	var longest time.Duration
	for _, t := range tasks { // randomTasks lists dependencies first
		var start time.Duration
		for _, d := range t.DependsOn {
			start = max(start, finish[d])
		}
		finish[t.ID] = start + t.Duration()
		longest = max(longest, finish[t.ID])
	}
	return longest
}

// For random graphs and limits: dependencies first, every task once, never over
// the limit. With limit 1 the run takes the sum of the durations. With no
// effective limit it takes exactly the longest path, which proves that
// independent tasks really do run together.
func TestConcurrencyInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(20, 20))
	for round := range 300 {
		tasks := randomTasks(r, 1+r.IntN(20), r.IntN(40))
		limit := []int{1, 2, 3, 100}[round%4]
		synctest.Test(t, func(t *testing.T) {
			store := newFake(t, tasks...)
			w := &watcher{done: map[string]bool{}}
			start := time.Now()
			status, err := (&engine.Executor{Store: store, Runner: w, MaxParallel: limit}).Execute(t.Context(), "ex")
			took := time.Since(start)

			if err != nil || status != engine.Succeeded {
				t.Fatalf("round %d: %q %v", round, status, err)
			}
			if len(w.broken) > 0 || len(w.done) != len(tasks) || w.peak > limit {
				t.Fatalf("round %d limit %d: peak %d done %d %v", round, limit, w.peak, len(w.done), w.broken)
			}
			var sum time.Duration
			for _, task := range tasks {
				sum += task.Duration()
			}
			switch {
			case limit == 1 && took != sum:
				t.Fatalf("round %d: took %v, want %v", round, took, sum)
			case limit == 100 && took != longestPath(tasks):
				t.Fatalf("round %d: took %v, longest path %v", round, took, longestPath(tasks))
			case took < longestPath(tasks) || took > sum:
				t.Fatalf("round %d: took %v outside [%v, %v]", round, took, longestPath(tasks), sum)
			}
		})
	}
}

func TestFailureCancelsRunningTasks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("bad", 1000), task("slow", 60_000), task("after", 1, "bad", "slow"))
		var mu sync.Mutex
		var stopped []string
		runner := engine.RunnerFunc(func(ctx context.Context, id string, task workflow.Task) error {
			if err := engine.Sleeper.Run(ctx, id, task); err != nil {
				mu.Lock()
				stopped = append(stopped, task.ID)
				mu.Unlock()
				return err
			}
			return errors.New("boom")
		})
		start := time.Now()
		status, err := (&engine.Executor{Store: store, Runner: runner}).Execute(t.Context(), "ex")
		if err != nil || status != engine.Failed || time.Since(start) != time.Second {
			t.Fatalf("%q %v after %v", status, err, time.Since(start))
		}
		// No waiting needed here: Execute must have collected the worker itself.
		if !slices.Equal(stopped, []string{"slow"}) {
			t.Fatalf("stopped %v", stopped)
		}
	})
}

// When interrupted, a task that finishes anyway must be recorded, and Execute
// must not return while workers are alive. synctest fails the test if any
// goroutine is left behind.
func TestInterruptionRecordsLateSuccesses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("stubborn", 3000), task("obedient", 60_000))
		runner := engine.RunnerFunc(func(ctx context.Context, id string, task workflow.Task) error {
			if task.ID == "stubborn" {
				time.Sleep(task.Duration()) // ignores cancellation
				return nil
			}
			return engine.Sleeper.Run(ctx, id, task)
		})
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		_, err := (&engine.Executor{Store: store, Runner: runner}).Execute(ctx, "ex")
		if !errors.Is(err, engine.ErrInterrupted) {
			t.Fatal(err)
		}
		if log := strings.Join(store.log, ","); !strings.HasSuffix(log, "stubborn succeeded") {
			t.Fatalf("writes %v", store.log)
		}
	})
}

// Many executions share one pool. The pool's size bounds the tasks running
// across all of them, every execution still finishes, and no slot leaks even
// when some are cancelled part way.
func TestSharedPoolBoundsAllExecutions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const poolSize = 3
		pool := make(chan struct{}, poolSize)
		var mu sync.Mutex
		active, peak := 0, 0
		runner := engine.RunnerFunc(func(ctx context.Context, id string, task workflow.Task) error {
			mu.Lock()
			active++
			peak = max(peak, active)
			mu.Unlock()
			defer func() { mu.Lock(); active--; mu.Unlock() }()
			return engine.Sleeper.Run(ctx, id, task)
		})

		r := rand.New(rand.NewPCG(21, 21))
		var wg sync.WaitGroup
		for i := range 20 {
			store := newFake(t, randomTasks(r, 1+r.IntN(10), 20)...)
			ctx, cancel := context.WithCancel(t.Context())
			if i%4 == 0 {
				time.AfterFunc(time.Duration(r.IntN(200))*time.Millisecond, cancel)
			}
			wg.Go(func() {
				defer cancel()
				_, err := (&engine.Executor{Store: store, Runner: runner, MaxParallel: 8, Workers: pool}).Execute(ctx, "ex")
				if err != nil && !errors.Is(err, engine.ErrInterrupted) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if peak != poolSize || len(pool) != 0 {
			t.Fatalf("peak %d, slots still held %d", peak, len(pool))
		}
	})
}

func TestTaskTimeout(t *testing.T) {
	for _, c := range []struct {
		name            string
		duration, limit uint64
		want            engine.Status
	}{
		{"within the limit", 100, 200, engine.Succeeded},
		{"over the limit", 5000, 200, engine.Failed},
		{"no limit", 5000, 0, engine.Succeeded},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				slow := task("a", c.duration)
				slow.TimeoutMS = c.limit
				store := newFake(t, slow)
				var reason string
				status, err := (&engine.Executor{
					Store: store, Runner: engine.Sleeper,
					Observe: func(e engine.Event) { reason += e.Error },
				}).Execute(t.Context(), "ex")
				if err != nil || status != c.want {
					t.Fatalf("%q %v", status, err)
				}
				if c.want == engine.Failed && reason != "timed out after 200ms" {
					t.Fatalf("reason %q", reason)
				}
			})
		})
	}
}

func TestDrainFinishesRunningTasksAndStartsNoMore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("a", 2000), task("b", 3000), task("c", 1, "a"))
		drain := make(chan struct{})
		time.AfterFunc(time.Second, func() { close(drain) })
		start := time.Now()
		_, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, Drain: drain}).Execute(t.Context(), "ex")
		if !errors.Is(err, engine.ErrInterrupted) || time.Since(start) != 3*time.Second {
			t.Fatalf("%v after %v", err, time.Since(start))
		}
		want := "a running,b running,a succeeded,b succeeded"
		if got := strings.Join(store.log, ","); got != want {
			t.Fatalf("writes %q, want %q", got, want)
		}
	})
}

func TestDrainAfterTheLastTaskStillSucceeds(t *testing.T) {
	drain := make(chan struct{})
	close(drain)
	store := newFake(t)
	status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, Drain: drain}).Execute(t.Context(), "ex")
	if err != nil || status != engine.Succeeded {
		t.Fatalf("%q %v", status, err)
	}
}
