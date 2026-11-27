package engine_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

// fakeStore keeps one execution in memory and logs every write. It does not
// police transitions; the PostgreSQL tests cover that.
type fakeStore struct {
	exec    engine.Execution
	log     []string
	claimed bool
}

func newFake(t *testing.T, tasks ...workflow.Task) *fakeStore {
	t.Helper()
	w, err := workflow.Compile(workflow.Definition{Name: "w", Tasks: tasks})
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeStore{exec: engine.Execution{ID: "ex", Status: engine.Pending}}
	for _, task := range w.Order() {
		s.exec.Tasks = append(s.exec.Tasks, engine.TaskState{Task: task, Status: engine.Pending})
	}
	return s
}

func (s *fakeStore) Claim(context.Context, string) (engine.Claim, error) {
	if s.claimed {
		return nil, engine.ErrBusy
	}
	s.claimed = true
	return s, nil
}

func (s *fakeStore) Execution() engine.Execution {
	e := s.exec
	e.Tasks = slices.Clone(e.Tasks)
	return e
}

func (s *fakeStore) set(ctx context.Context, id string, status engine.Status) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for i := range s.exec.Tasks {
		if s.exec.Tasks[i].Task.ID == id {
			s.exec.Tasks[i].Status = status
			if status == engine.Running {
				s.exec.Tasks[i].Attempts++
				s.exec.Tasks[i].RetryIn = 0
			}
			s.log = append(s.log, id+" "+string(status))
		}
	}
	return nil
}

func (s *fakeStore) StartTask(ctx context.Context, id string) error {
	s.exec.Status = engine.Running
	return s.set(ctx, id, engine.Running)
}

func (s *fakeStore) SucceedTask(ctx context.Context, id string) error {
	return s.set(ctx, id, engine.Succeeded)
}

func (s *fakeStore) RetryTask(ctx context.Context, id, _ string, delay time.Duration) error {
	for i := range s.exec.Tasks {
		if s.exec.Tasks[i].Task.ID == id {
			s.exec.Tasks[i].RetryIn = delay
		}
	}
	s.log = append(s.log, id+" retry in "+delay.String())
	return ctx.Err()
}

func (s *fakeStore) FailTask(ctx context.Context, id, _ string) error {
	s.exec.Status = engine.Failed
	return s.set(ctx, id, engine.Failed)
}

func (s *fakeStore) Cancel(ctx context.Context) error {
	s.exec.Status = engine.Cancelled
	s.log = append(s.log, "cancel")
	return ctx.Err()
}

func (s *fakeStore) Park(ctx context.Context, delay time.Duration) error {
	s.log = append(s.log, "park "+delay.String())
	for i := range s.exec.Tasks {
		if s.exec.Tasks[i].RetryIn > 0 {
			s.exec.Tasks[i].RetryIn = delay
		}
	}
	return ctx.Err()
}

func (s *fakeStore) Succeed(ctx context.Context) error {
	s.exec.Status = engine.Succeeded
	return ctx.Err()
}

func (s *fakeStore) Release() { s.claimed = false }

func task(id string, ms uint64, deps ...string) workflow.Task {
	return workflow.Task{ID: id, DurationMS: ms, DependsOn: deps}
}

func TestRunsSequentiallyInDependencyOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("c", 3000, "a", "b"), task("b", 2000, "a"), task("a", 1000))
		start := time.Now()
		status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, MaxParallel: 1}).Execute(t.Context(), "ex")
		if err != nil || status != engine.Succeeded {
			t.Fatalf("status %q err %v", status, err)
		}
		want := []string{"a running", "a succeeded", "b running", "b succeeded", "c running", "c succeeded"}
		if !slices.Equal(store.log, want) {
			t.Fatalf("writes = %v", store.log)
		}
		// Fake time: sequential execution takes exactly the sum of the durations.
		if got := time.Since(start); got != 6*time.Second {
			t.Fatalf("took %v", got)
		}
	})
}

func TestFailureStopsTheExecution(t *testing.T) {
	store := newFake(t, task("a", 0), task("b", 0, "a"), task("c", 0, "b"))
	var ran []string
	runner := engine.RunnerFunc(func(_ context.Context, job engine.Job) error {
		task := job.Task
		ran = append(ran, task.ID)
		if task.ID == "b" {
			return errors.New("boom")
		}
		return nil
	})
	var events []engine.Event
	ex := &engine.Executor{Store: store, Runner: runner, MaxParallel: 1, Observe: func(e engine.Event) { events = append(events, e) }}

	status, err := ex.Execute(t.Context(), "ex")
	if err != nil || status != engine.Failed {
		t.Fatalf("status %q err %v", status, err)
	}
	if !slices.Equal(ran, []string{"a", "b"}) {
		t.Fatalf("ran %v", ran)
	}
	if last := events[len(events)-1]; last != (engine.Event{TaskID: "b", Status: engine.Failed, Error: "boom"}) {
		t.Fatalf("last event %+v", last)
	}

	// A terminal execution is never run again.
	ran = nil
	if status, err = ex.Execute(t.Context(), "ex"); err != nil || status != engine.Failed || ran != nil {
		t.Fatalf("second Execute: status %q err %v ran %v", status, err, ran)
	}
}

func TestCancelThenResume(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("a", 1000), task("b", 5000, "a"), task("c", 1000, "b"))
		ex := &engine.Executor{Store: store, Runner: engine.Sleeper, MaxParallel: 1}

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second) // during b
		defer cancel()
		if _, err := ex.Execute(ctx, "ex"); !errors.Is(err, engine.ErrInterrupted) {
			t.Fatalf("err = %v", err)
		}
		if got := store.exec.Tasks[1].Status; got != engine.Running || store.claimed {
			t.Fatalf("b is %q, claimed %v", got, store.claimed)
		}

		store.log = nil
		if status, err := ex.Execute(t.Context(), "ex"); err != nil || status != engine.Succeeded {
			t.Fatalf("status %q err %v", status, err)
		}
		want := []string{"b running", "b succeeded", "c running", "c succeeded"}
		if !slices.Equal(store.log, want) {
			t.Fatalf("resume writes = %v", store.log)
		}
	})
}

func TestCancellationCauseCancelsTheExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, task("a", 5000), task("b", 1000, "a"))
		ctx, cancel := context.WithCancelCause(t.Context())
		time.AfterFunc(time.Second, func() { cancel(engine.ErrCancelRequested) })

		status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, MaxParallel: 1}).Execute(ctx, "ex")
		if err != nil || status != engine.Cancelled {
			t.Fatalf("status %q err %v", status, err)
		}
		if want := []string{"a running", "cancel"}; !slices.Equal(store.log, want) {
			t.Fatalf("writes = %v", store.log)
		}
	})
}

func TestEarlierCancelRequestRunsNothing(t *testing.T) {
	store := newFake(t, task("a", 0))
	store.exec.CancelRequested = true
	status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, MaxParallel: 1}).Execute(t.Context(), "ex")
	if err != nil || status != engine.Cancelled || !slices.Equal(store.log, []string{"cancel"}) {
		t.Fatalf("status %q err %v writes %v", status, err, store.log)
	}
}

// A task that finishes while the caller is cancelling must still be recorded.
func TestSuccessIsRecordedDespiteCancellation(t *testing.T) {
	store := newFake(t, task("a", 0), task("b", 0, "a"))
	ctx, cancel := context.WithCancel(t.Context())
	ex := &engine.Executor{Store: store, Runner: engine.RunnerFunc(
		func(context.Context, engine.Job) error { cancel(); return nil })}

	if _, err := ex.Execute(ctx, "ex"); !errors.Is(err, engine.ErrInterrupted) {
		t.Fatalf("err = %v", err)
	}
	if want := []string{"a running", "a succeeded"}; !slices.Equal(store.log, want) {
		t.Fatalf("writes = %v", store.log)
	}
}

func TestRefusesCorruptOrder(t *testing.T) {
	store := newFake(t, task("a", 0), task("b", 0, "a"))
	slices.Reverse(store.exec.Tasks)
	ex := &engine.Executor{Store: store, Runner: engine.Sleeper}
	if _, err := ex.Execute(t.Context(), "ex"); !errors.Is(err, engine.ErrConflict) || len(store.log) != 0 {
		t.Fatalf("err = %v, writes %v", err, store.log)
	}
}
