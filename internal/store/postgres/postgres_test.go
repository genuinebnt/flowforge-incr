package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/pgtest"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

func open(t *testing.T, url string) *postgres.Store {
	t.Helper()
	s, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func compile(t *testing.T, tasks ...workflow.Task) *workflow.Workflow {
	t.Helper()
	w, err := workflow.Compile(workflow.Definition{Name: "w", Tasks: tasks})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

var chain = []workflow.Task{
	{ID: "c", DurationMS: 3, DependsOn: []string{"b"}},
	{ID: "b", DurationMS: 2, DependsOn: []string{"a"}},
	{ID: "a", DurationMS: 1},
}

func newExecution(t *testing.T, s *postgres.Store) string {
	t.Helper()
	_, err := s.CreateWorkflow(t.Context(), compile(t, chain...))
	if err != nil && !errors.Is(err, postgres.ErrExists) {
		t.Fatal(err)
	}
	return start(t, s)
}

func start(t *testing.T, s *postgres.Store) string {
	t.Helper()
	id, _, err := s.CreateExecution(t.Context(), "w", nil)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func get(t *testing.T, s *postgres.Store, id string) engine.Execution {
	t.Helper()
	e, err := s.Execution(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func claim(t *testing.T, s *postgres.Store, id string) engine.Claim {
	t.Helper()
	c, err := s.Claim(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	// Runs before the store closes. Close waits for every claim, so a failing
	// test that leaked one would hang.
	t.Cleanup(c.Release)
	return c
}

func assertBusy(t *testing.T, s *postgres.Store, id string) {
	t.Helper()
	c, err := s.Claim(t.Context(), id)
	if c != nil {
		c.Release()
	}
	if !errors.Is(err, engine.ErrBusy) {
		t.Fatalf("claim of an owned execution: %v", err)
	}
}

func statuses(e engine.Execution) string {
	out := string(e.Status) + ":"
	for _, task := range e.Tasks {
		out += " " + task.Task.ID + "=" + string(task.Status)
	}
	return out
}

func TestMigrationsRunOnceUnderConcurrency(t *testing.T) {
	url := pgtest.Schema(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			s, err := postgres.Open(context.Background(), url)
			if err != nil {
				t.Error(err)
				return
			}
			s.Close()
		})
	}
	wg.Wait()
}

func TestWorkflowVersions(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	ctx := t.Context()
	v1 := compile(t, chain...)
	v2 := compile(t, workflow.Task{ID: "only"})

	if _, err := s.UpdateWorkflow(ctx, v1, 1); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("update of a missing workflow: %v", err)
	}
	if v, err := s.CreateWorkflow(ctx, v1); err != nil || v.Version != 1 {
		t.Fatalf("create: %+v %v", v, err)
	}
	if _, err := s.CreateWorkflow(ctx, v1); !errors.Is(err, postgres.ErrExists) {
		t.Fatalf("second create: %v", err)
	}
	pinned := start(t, s)
	if v, err := s.UpdateWorkflow(ctx, v1, 1); err != nil || v.Version != 1 {
		t.Fatalf("identical update: %+v %v", v, err)
	}
	if v, err := s.UpdateWorkflow(ctx, v2, 1); err != nil || v.Version != 2 {
		t.Fatalf("update: %+v %v", v, err)
	}
	if _, err := s.UpdateWorkflow(ctx, v1, 1); !errors.Is(err, postgres.ErrVersionMismatch) {
		t.Fatalf("stale update: %v", err)
	}

	if w, err := s.Workflow(ctx, "w"); err != nil || w.Version != 2 || len(w.Definition.Tasks) != 1 {
		t.Fatalf("latest %+v %v", w, err)
	}
	list, err := s.Workflows(ctx, "", 10)
	if err != nil || len(list) != 1 || list[0].Version != 2 || list[0].Tasks != 1 {
		t.Fatalf("list %+v err %v", list, err)
	}
	// An existing execution keeps the version it was created from.
	if e := get(t, s, pinned); e.Version != 1 || len(e.Tasks) != 3 {
		t.Fatalf("pinned execution %+v", e)
	}
}

// Optimistic concurrency: of several writers holding the same version, exactly
// one wins.
func TestConcurrentUpdatesHaveOneWinner(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	newExecution(t, s)
	var wg sync.WaitGroup
	var wins, conflicts atomic.Int32
	for i := range 10 {
		w := compile(t, workflow.Task{ID: "a", DurationMS: uint64(i)})
		wg.Go(func() {
			switch _, err := s.UpdateWorkflow(context.Background(), w, 1); {
			case err == nil:
				wins.Add(1)
			case errors.Is(err, postgres.ErrVersionMismatch):
				conflicts.Add(1)
			default:
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 || conflicts.Load() != 9 {
		t.Fatalf("wins %d, conflicts %d", wins.Load(), conflicts.Load())
	}
}

func TestIdempotentCreate(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	newExecution(t, s)
	key := &postgres.IdempotencyKey{Principal: "alice", Key: "k1", RequestHash: []byte("w")}

	var wg sync.WaitGroup
	ids := make([]string, 12)
	var fresh atomic.Int32
	for i := range ids {
		wg.Go(func() {
			id, replayed, err := s.CreateExecution(context.Background(), "w", key)
			if err != nil {
				t.Error(err)
				return
			}
			ids[i] = id
			if !replayed {
				fresh.Add(1)
			}
		})
	}
	wg.Wait()
	slices.Sort(ids)
	if fresh.Load() != 1 || ids[0] == "" || len(slices.Compact(slices.Clone(ids))) != 1 {
		t.Fatalf("fresh %d, ids %v", fresh.Load(), ids)
	}
	all, err := s.Executions(t.Context(), postgres.ExecutionFilter{Limit: 100})
	if err != nil || len(all) != 2 {
		t.Fatalf("executions %d, err %v", len(all), err)
	}

	other := *key
	other.RequestHash = []byte("different")
	if _, _, err := s.CreateExecution(t.Context(), "w", &other); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatalf("reuse: %v", err)
	}
	other = *key
	other.Principal = "bob"
	if id, replayed, err := s.CreateExecution(t.Context(), "w", &other); err != nil || replayed || id == ids[0] {
		t.Fatalf("keys are per principal: %q %v %v", id, replayed, err)
	}

	// A failed creation must not use up the key.
	retry := &postgres.IdempotencyKey{Principal: "alice", Key: "k2", RequestHash: []byte("later")}
	if _, _, err := s.CreateExecution(t.Context(), "later", retry); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, replayed, err := s.CreateExecution(t.Context(), "w", retry); err != nil || replayed {
		t.Fatalf("retry: %v %v", replayed, err)
	}
}

func TestPaginationIsCompleteAndStable(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	newExecution(t, s)
	want := map[string]bool{}
	for range 6 {
		want[start(t, s)] = true
	}
	var seen []string
	filter := postgres.ExecutionFilter{Workflow: "w", Status: engine.Pending, Limit: 3}
	for {
		page, err := s.Executions(t.Context(), filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(page) == 0 {
			break
		}
		for _, e := range page {
			seen = append(seen, e.ID)
		}
		filter.Before = page[len(page)-1].ID
		start(t, s) // inserts while paging must not shift later pages
	}
	if len(seen) != 7 || !slices.IsSortedFunc(seen, func(a, b string) int { return strings.Compare(b, a) }) {
		t.Fatalf("seen %v", seen)
	}
	for id := range want {
		if !slices.Contains(seen, id) {
			t.Fatalf("%s missing", id)
		}
	}
}

func TestCancel(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	c := claim(t, s, id)
	ctx := t.Context()
	if err := c.StartTask(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	// The request is accepted while someone else owns the execution.
	for range 2 {
		if err := s.RequestCancel(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if e := get(t, s, id); !e.CancelRequested || e.Status != engine.Running {
		t.Fatalf("%+v", e)
	}
	if err := c.StartTask(ctx, "b"); !errors.Is(err, engine.ErrCancelRequested) {
		t.Fatalf("start after request: %v", err)
	}
	if err := c.Cancel(ctx); err != nil {
		t.Fatal(err)
	}
	if got, want := statuses(get(t, s, id)), "cancelled: a=cancelled b=skipped c=skipped"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if err := c.Cancel(ctx); !errors.Is(err, engine.ErrConflict) {
		t.Fatalf("second cancel: %v", err)
	}
	if err := s.RequestCancel(ctx, id); err != nil {
		t.Fatalf("cancelling a cancelled execution: %v", err)
	}
	if err := s.RequestCancel(ctx, "ex-nope"); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}

	done := start(t, s)
	if _, err := (&engine.Executor{Store: s, Runner: engine.Sleeper}).Execute(ctx, done); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestCancel(ctx, done); !errors.Is(err, engine.ErrConflict) {
		t.Fatalf("cancel after success: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	_, _, createErr := s.CreateExecution(t.Context(), "nope", nil)
	_, workflowErr := s.Workflow(t.Context(), "nope")
	_, getErr := s.Execution(t.Context(), "ex-nope")
	_, claimErr := s.Claim(t.Context(), "ex-nope")
	for _, err := range []error{createErr, workflowErr, getErr, claimErr} {
		if !errors.Is(err, engine.ErrNotFound) {
			t.Fatalf("err = %v", err)
		}
	}
}

func TestStateSurvivesReopen(t *testing.T) {
	url := pgtest.Schema(t)
	first, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	id := newExecution(t, first)
	c := claim(t, first, id)
	for _, step := range []error{
		c.StartTask(t.Context(), "a"), c.SucceedTask(t.Context(), "a"), c.StartTask(t.Context(), "b"),
	} {
		if step != nil {
			t.Fatal(step)
		}
	}
	c.Release()
	first.Close()

	s := open(t, url)
	e := get(t, s, id)
	if got, want := statuses(e), "running: a=succeeded b=running c=pending"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := e.Tasks[2].Task; got.DurationMS != 3 || len(got.DependsOn) != 1 || got.DependsOn[0] != "b" {
		t.Fatalf("task c = %+v", got)
	}

	status, err := (&engine.Executor{Store: s, Runner: engine.Sleeper}).Execute(t.Context(), id)
	if err != nil || status != engine.Succeeded {
		t.Fatalf("status %q err %v", status, err)
	}
	e = get(t, s, id)
	attempts := []int{e.Tasks[0].Attempts, e.Tasks[1].Attempts, e.Tasks[2].Attempts}
	if attempts[0] != 1 || attempts[1] != 2 || attempts[2] != 1 {
		t.Fatalf("attempts %v: only the interrupted task should run twice", attempts)
	}
	if e.FinishedAt == nil || e.StartedAt == nil {
		t.Fatal("timestamps missing")
	}
	if left, err := s.Unfinished(t.Context()); err != nil || len(left) != 0 {
		t.Fatalf("unfinished %v err %v", left, err)
	}
}

func TestClaimIsExclusive(t *testing.T) {
	url := pgtest.Schema(t)
	a, b := open(t, url), open(t, url)
	id := newExecution(t, a)

	held := claim(t, a, id)
	assertBusy(t, b, id)
	assertBusy(t, a, id) // also from the same store
	held.Release()
	claim(t, b, id).Release()
}

// Simulates the database dropping the owner's connection.
func TestLostConnectionFreesTheClaimAndSilencesTheOwner(t *testing.T) {
	url := pgtest.Schema(t)
	a, b := open(t, url), open(t, url)
	id := newExecution(t, a)

	stale := claim(t, a, id)
	if err := stale.StartTask(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	pgtest.KillAdvisoryLockHolder(t, url, id)

	claim(t, b, id).Release()
	if err := stale.SucceedTask(t.Context(), "a"); err == nil {
		t.Fatal("an owner without its lock must not be able to write")
	}
	if got := get(t, b, id).Tasks[0].Status; got != engine.Running {
		t.Fatalf("a = %q", got)
	}
}

func TestIllegalTransitionsAreRejected(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
	c := claim(t, s, id)
	ctx := t.Context()

	conflict := func(label string, err error) {
		t.Helper()
		if !errors.Is(err, engine.ErrConflict) {
			t.Fatalf("%s: err = %v", label, err)
		}
	}
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	conflict("succeed a pending task", c.SucceedTask(ctx, "a"))
	conflict("succeed with unfinished tasks", c.Succeed(ctx))
	conflict("start an unknown task", c.StartTask(ctx, "zzz"))
	if got := statuses(get(t, s, id)); got != "pending: a=pending b=pending c=pending" {
		t.Fatalf("a rejected change must leave no trace: %q", got)
	}

	ok(c.StartTask(ctx, "a"))
	ok(c.SucceedTask(ctx, "a"))
	conflict("restart a succeeded task", c.StartTask(ctx, "a"))
	ok(c.StartTask(ctx, "b"))
	ok(c.FailTask(ctx, "b", "boom"))

	e := get(t, s, id)
	if got, want := statuses(e), "failed: a=succeeded b=failed c=skipped"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if e.Tasks[1].Error != "boom" {
		t.Fatalf("error = %q", e.Tasks[1].Error)
	}
	conflict("start after failure", c.StartTask(ctx, "c"))
	conflict("succeed after failure", c.Succeed(ctx))
}

func TestEmptyWorkflowSucceeds(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	if _, err := s.CreateWorkflow(t.Context(), compile(t)); err != nil {
		t.Fatal(err)
	}
	id := start(t, s)
	status, err := (&engine.Executor{Store: s, Runner: engine.Sleeper}).Execute(t.Context(), id)
	if err != nil || status != engine.Succeeded || get(t, s, id).Status != engine.Succeeded {
		t.Fatalf("status %q err %v", status, err)
	}
}

func TestRetryDelayIsStored(t *testing.T) {
	url := pgtest.Schema(t)
	s := open(t, url)
	id := newExecution(t, s)
	c := claim(t, s, id)
	ctx := t.Context()
	if err := c.StartTask(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if err := c.RetryTask(ctx, "a", "boom", time.Hour); err != nil {
		t.Fatal(err)
	}
	a := get(t, s, id).Tasks[0]
	if a.Status != engine.Pending || a.Error != "boom" || a.RetryIn < 59*time.Minute || a.RetryIn > time.Hour {
		t.Fatalf("%+v", a)
	}
	if b := get(t, s, id).Tasks[1]; b.RetryIn != 0 {
		t.Fatalf("a task that never failed must not wait: %+v", b)
	}
	if err := c.StartTask(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if a := get(t, s, id).Tasks[0]; a.Attempts != 2 || a.RetryIn != 0 || a.Error != "" {
		t.Fatalf("%+v", a)
	}
}
