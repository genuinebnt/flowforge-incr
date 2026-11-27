package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/jobs"
	"flowforge/internal/pgtest"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

func enqueue(t *testing.T, s *postgres.Store, execution, task string, attempt int) string {
	t.Helper()
	id, err := s.Enqueue(t.Context(), engine.Job{ExecutionID: execution, Attempt: attempt, Task: workflow.Task{ID: task}})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func lease(t *testing.T, s *postgres.Store, worker string, ttl time.Duration) jobs.Lease {
	t.Helper()
	l, err := s.Lease(t.Context(), worker, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// The classic fencing scenario: worker A stalls, B takes over, A wakes up.
func TestAStaleWorkerIsFencedOff(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	ex := newExecution(t, s)
	id := enqueue(t, s, ex, "a", 1)

	a := lease(t, s, "A", 100*time.Millisecond)
	if _, err := s.Lease(t.Context(), "B", time.Second); !errors.Is(err, jobs.ErrNoWork) {
		t.Fatalf("a live lease was given away: %v", err)
	}
	time.Sleep(200 * time.Millisecond) // A stalls
	b := lease(t, s, "B", time.Minute)
	if b.JobID != a.JobID || b.Token <= a.Token {
		t.Fatalf("a %+v b %+v", a, b)
	}
	if err := s.Heartbeat(t.Context(), id, a.Token, time.Minute); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("stale heartbeat: %v", err)
	}
	if err := s.Complete(t.Context(), id, a.Token, "A's result"); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("stale completion: %v", err)
	}
	for range 2 { // a repeated report of the same result is accepted
		if err := s.Complete(t.Context(), id, b.Token, ""); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := s.Result(t.Context(), id); err != nil || !r.Done || r.Failure != "" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestANewAttemptRevokesTheOldOne(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	ex := newExecution(t, s)
	enqueue(t, s, ex, "a", 1)
	old := lease(t, s, "A", time.Minute)
	enqueue(t, s, ex, "a", 2)
	if err := s.Complete(t.Context(), old.JobID, old.Token, ""); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("%v", err)
	}
}

func TestEachJobGoesToOneWorker(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	ex := newExecution(t, s)
	for i := range 40 {
		enqueue(t, s, ex, string(rune('A'+i)), 1)
	}
	var mu sync.Mutex
	taken := map[string]int{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for {
				l, err := s.Lease(context.Background(), "w", time.Minute)
				if errors.Is(err, jobs.ErrNoWork) {
					return
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				taken[l.JobID]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if len(taken) != 40 {
		t.Fatalf("%d jobs leased", len(taken))
	}
	for id, n := range taken {
		if n != 1 {
			t.Fatalf("%s leased %d times", id, n)
		}
	}
}

func TestAJobThatKeepsKillingWorkersIsFailed(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := enqueue(t, s, newExecution(t, s), "a", 1)
	for range jobs.MaxDeliveries {
		lease(t, s, "doomed", time.Millisecond)
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := s.Lease(t.Context(), "w", time.Second); !errors.Is(err, jobs.ErrNoWork) {
		t.Fatalf("%v", err)
	}
	if r, _ := s.Result(t.Context(), id); !r.Done || r.Failure != "the worker was lost 5 times" {
		t.Fatalf("%+v", r)
	}
}

// An execution runs through the queue with two workers, one of which dies while
// holding a job.
func TestExecutionSurvivesALostWorker(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	worker := func(ctx context.Context, name string, runner engine.Runner, wg *sync.WaitGroup) {
		wg.Go(func() {
			(&jobs.Worker{Name: name, Source: s, Runner: runner, TTL: 300 * time.Millisecond,
				Idle: 20 * time.Millisecond, Log: slog.New(slog.DiscardHandler)}).Run(ctx)
		})
	}
	var wg sync.WaitGroup
	doomedCtx, kill := context.WithCancel(t.Context())
	// It takes the first job, hangs, and dies without reporting.
	worker(doomedCtx, "doomed", engine.RunnerFunc(func(ctx context.Context, _ engine.Job) error {
		kill()
		<-ctx.Done()
		return ctx.Err()
	}), &wg)
	healthyCtx, stop := context.WithCancel(t.Context())
	go func() {
		<-doomedCtx.Done()
		worker(healthyCtx, "healthy", engine.Sleeper, &wg)
	}()

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	status, err := (&engine.Executor{Store: s, Runner: &jobs.Runner{Queue: s, Poll: 20 * time.Millisecond}}).Execute(ctx, id)
	stop()
	wg.Wait()
	if err != nil || status != engine.Succeeded {
		t.Fatalf("%q %v", status, err)
	}
	// The engine never noticed: it is still the first attempt at the task.
	if got := get(t, s, id).Tasks[0].Attempts; got != 1 {
		t.Fatalf("attempts %d", got)
	}
}

func TestParkedExecutionsAreHiddenUntilDue(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	c := claim(t, s, id)
	listed := func() int {
		t.Helper()
		pending, err := s.Unfinished(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return len(pending)
	}
	if err := c.StartTask(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	if err := c.RetryTask(t.Context(), "a", "boom", time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.Park(t.Context(), 300*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.Release()
	if listed() != 0 {
		t.Fatal("a parked execution was offered")
	}
	time.Sleep(400 * time.Millisecond)
	if listed() != 1 {
		t.Fatal("it did not come back")
	}

	// A cancellation must not wait for the wake time.
	c = claim(t, s, id)
	if err := c.Park(t.Context(), time.Hour); err != nil {
		t.Fatal(err)
	}
	c.Release()
	if err := s.RequestCancel(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if listed() != 1 {
		t.Fatal("cancellation of a parked execution would wait an hour")
	}
}
