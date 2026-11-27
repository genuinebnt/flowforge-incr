package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"flowforge/internal/engine"
	"flowforge/internal/event"
	"flowforge/internal/pgtest"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

func history(t *testing.T, s *postgres.Store, id string) []string {
	t.Helper()
	events, err := s.Events(t.Context(), id, 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i, e := range events {
		if e.Seq != int64(i+1) || e.ExecutionID != id || e.Version != event.SchemaVersion {
			t.Fatalf("event %d is %+v: sequence numbers must have no gaps", i, e)
		}
		out = append(out, strings.TrimSpace(string(e.Type)+" "+e.TaskID))
	}
	return out
}

func TestEventsRecordEveryTransition(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	if _, err := (&engine.Executor{Store: s, Runner: engine.RunnerFunc(func(_ context.Context, job engine.Job) error {
		if job.Task.ID == "b" {
			return errors.New("boom")
		}
		return nil
	})}).Execute(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	want := []string{"execution.created", "execution.started", "task.started a", "task.succeeded a",
		"task.started b", "task.failed b", "task.skipped c", "execution.failed"}
	if got := history(t, s, id); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

// A refused change must leave no event: they share a transaction.
func TestRejectedChangesEmitNothing(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	c := claim(t, s, id)
	_ = c.SucceedTask(t.Context(), "a") // illegal
	_ = c.Succeed(t.Context())          // illegal
	if got := history(t, s, id); !slices.Equal(got, []string{"execution.created"}) {
		t.Fatalf("got %v", got)
	}
}

// Many writers on one execution: concurrent cancel requests and task writes
// still produce an unbroken sequence.
func TestSequenceHasNoGapsUnderConcurrency(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	var tasks []workflow.Task
	for _, id := range strings.Split("a b c d e f g h", " ") {
		tasks = append(tasks, workflow.Task{ID: id})
	}
	if _, err := s.CreateWorkflow(t.Context(), compile(t, tasks...)); err != nil {
		t.Fatal(err)
	}
	id := start(t, s)
	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := (&engine.Executor{Store: s, Runner: engine.Sleeper, MaxParallel: 8}).Execute(context.Background(), id); err != nil {
			t.Error(err)
		}
	})
	for range 6 {
		wg.Go(func() { _ = s.RequestCancel(context.Background(), id) })
	}
	wg.Wait()
	got := history(t, s, id) // checks the numbering
	requests := 0
	for _, e := range got {
		if e == "execution.cancel_requested" {
			requests++
		}
	}
	if requests > 1 {
		t.Fatalf("one cancellation, recorded %d times: %v", requests, got)
	}
}

func TestEventsOfAnUnknownExecution(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	if _, err := s.Events(t.Context(), "ex-nope", 0, 10); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("%v", err)
	}
}
