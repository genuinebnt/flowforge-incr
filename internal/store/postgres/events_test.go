package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/event"
	"flowforge/internal/outbox"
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

func TestOutboxMatchesTheEventLog(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	if _, err := (&engine.Executor{Store: s, Runner: engine.Sleeper}).Execute(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	logged, err := s.Events(t.Context(), id, 0, 100)
	if err != nil {
		t.Fatal(err)
	}

	// A failure part way leaves the rest pending.
	var sent []event.Event
	n, err := s.WithPending(t.Context(), 100, func(m []outbox.Message) (int, error) {
		sent = append(sent, m[0].Event, m[1].Event)
		return 2, errors.New("down")
	})
	if n != 2 || err == nil {
		t.Fatalf("%d %v", n, err)
	}
	for {
		n, err := s.WithPending(t.Context(), 3, func(m []outbox.Message) (int, error) {
			for _, msg := range m {
				sent = append(sent, msg.Event)
			}
			return len(m), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
	if len(sent) != len(logged) {
		t.Fatalf("published %d, logged %d", len(sent), len(logged))
	}
	for i := range sent {
		got, want := sent[i], logged[i]
		if !got.At.Equal(want.At) {
			t.Fatalf("time %v, want %v", got.At, want.At)
		}
		got.At, want.At = time.Time{}, time.Time{}
		if got != want {
			t.Fatalf("message %d: %+v, want %+v", i, got, want)
		}
	}
	if count, _, err := s.OutboxBacklog(t.Context()); err != nil || count != 0 {
		t.Fatalf("%d %v", count, err)
	}
}

// While one relay holds the batch, another gets nothing.
func TestOnlyOneRelayAtATime(t *testing.T) {
	url := pgtest.Schema(t)
	a, b := open(t, url), open(t, url)
	newExecution(t, a)
	called := false
	_, err := a.WithPending(t.Context(), 10, func(m []outbox.Message) (int, error) {
		n, err := b.WithPending(t.Context(), 10, func([]outbox.Message) (int, error) {
			called = true
			return 0, nil
		})
		if n != 0 || err != nil {
			t.Errorf("second relay: %d %v", n, err)
		}
		return len(m), nil
	})
	if err != nil || called {
		t.Fatalf("%v, second relay ran: %v", err, called)
	}
}
