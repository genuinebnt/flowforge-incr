package engine_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/analysis"
	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

func weighted(id string, ms uint64, weight uint32, deps ...string) workflow.Task {
	t := task(id, ms, deps...)
	t.Weight = weight
	return t
}

func TestCapacityIsNeverExceeded(t *testing.T) {
	r := rand.New(rand.NewPCG(28, 28))
	for round := range 200 {
		capacity := 1 + r.IntN(6)
		tasks := randomTasks(r, 1+r.IntN(20), r.IntN(25))
		for i := range tasks {
			tasks[i].Weight = uint32(1 + r.IntN(8)) // some exceed the capacity
		}
		synctest.Test(t, func(t *testing.T) {
			var mu sync.Mutex
			used, count := 0, 0
			var broken []string
			runner := engine.RunnerFunc(func(ctx context.Context, id string, task workflow.Task) error {
				mu.Lock()
				used += min(task.Units(), capacity)
				count++
				if used > capacity {
					broken = append(broken, fmt.Sprintf("%d units with capacity %d", used, capacity))
				}
				mu.Unlock()
				defer func() { mu.Lock(); used -= min(task.Units(), capacity); mu.Unlock() }()
				return engine.Sleeper.Run(ctx, id, task)
			})
			status, err := (&engine.Executor{
				Store: newFake(t, tasks...), Runner: runner, MaxParallel: 100,
				Capacity: capacity, Policy: analysis.CriticalPathFirst,
			}).Execute(t.Context(), "ex")
			if err != nil || status != engine.Succeeded || len(broken) > 0 || count != len(tasks) {
				t.Fatalf("round %d: %q %v %v ran %d of %d", round, status, err, broken, count, len(tasks))
			}
		})
	}
}

// A heavy task competes with a stream of light ones. Without a limit on
// bypassing it would run last.
func TestHeavyTasksAreNotStarved(t *testing.T) {
	tasks := []workflow.Task{weighted("a-first", 1000, 1), weighted("b-heavy", 1000, 2)}
	for i := range 60 {
		tasks = append(tasks, weighted(fmt.Sprintf("c-light-%02d", i), 1000, 1))
	}
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var started []string
		runner := engine.RunnerFunc(func(ctx context.Context, id string, task workflow.Task) error {
			mu.Lock()
			started = append(started, task.ID)
			nth := len(started) // read while locked
			mu.Unlock()
			// Light tasks end at different times, so there is always a one-unit gap.
			if len(task.ID) > 8 {
				time.Sleep(time.Duration(nth%3+1) * 300 * time.Millisecond)
				return nil
			}
			return engine.Sleeper.Run(ctx, id, task)
		})
		if _, err := (&engine.Executor{Store: newFake(t, tasks...), Runner: runner, MaxParallel: 10, Capacity: 2}).
			Execute(t.Context(), "ex"); err != nil {
			t.Fatal(err)
		}
		if at := slices.Index(started, "b-heavy"); at < 0 || at > 12 {
			t.Fatalf("the heavy task started at position %d of %d", at, len(started))
		}
	})
}

// Scheduling overhead on a wide graph, without real waiting.
func BenchmarkExecuteWide(b *testing.B) {
	var tasks []workflow.Task
	for i := range 2000 {
		tasks = append(tasks, task(fmt.Sprintf("t%04d", i), 0))
	}
	instant := engine.RunnerFunc(func(context.Context, string, workflow.Task) error { return nil })
	w, err := workflow.Compile(workflow.Definition{Name: "w", Tasks: tasks})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		store := &fakeStore{exec: engine.Execution{ID: "ex", Status: engine.Pending}}
		for _, task := range w.Order() {
			store.exec.Tasks = append(store.exec.Tasks, engine.TaskState{Task: task, Status: engine.Pending})
		}
		b.StartTimer()
		if _, err := (&engine.Executor{Store: discardLog{store}, Runner: instant, MaxParallel: 64}).Execute(context.Background(), "ex"); err != nil {
			b.Fatal(err)
		}
	}
}

// discardLog avoids the fake's linear bookkeeping in the benchmark.
type discardLog struct{ *fakeStore }

func (d discardLog) Claim(context.Context, string) (engine.Claim, error) {
	return nopClaim{d.fakeStore}, nil
}

type nopClaim struct{ *fakeStore }

func (nopClaim) StartTask(context.Context, string) error   { return nil }
func (nopClaim) SucceedTask(context.Context, string) error { return nil }
