package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"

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
	if _, _, err := s.SaveWorkflow(t.Context(), compile(t, chain...)); err != nil {
		t.Fatal(err)
	}
	id, err := s.CreateExecution(t.Context(), "w")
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
	save := func(w *workflow.Workflow, version int, created bool) {
		t.Helper()
		v, c, err := s.SaveWorkflow(t.Context(), w)
		if err != nil || v.Version != version || c != created {
			t.Fatalf("got version %d created %v err %v, want %d %v", v.Version, c, err, version, created)
		}
	}
	save(compile(t, chain...), 1, true)
	save(compile(t, chain...), 1, false)
	pinned := newExecution(t, s)
	save(compile(t, workflow.Task{ID: "only"}), 2, true)

	list, err := s.Workflows(t.Context())
	if err != nil || len(list) != 1 || list[0].Version != 2 || list[0].Tasks != 1 {
		t.Fatalf("list %+v err %v", list, err)
	}
	// An existing execution keeps the version it was created from.
	if e := get(t, s, pinned); e.Version != 1 || len(e.Tasks) != 3 {
		t.Fatalf("pinned execution %+v", e)
	}
}

func TestConcurrentSavesGetDistinctVersions(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	var wg sync.WaitGroup
	for i := range 10 {
		w := compile(t, workflow.Task{ID: "a", DurationMS: uint64(i)})
		wg.Go(func() {
			if _, _, err := s.SaveWorkflow(context.Background(), w); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	list, err := s.Workflows(t.Context())
	if err != nil || len(list) != 1 || list[0].Version != 10 {
		t.Fatalf("list %+v err %v", list, err)
	}
}

func TestNotFound(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	_, createErr := s.CreateExecution(t.Context(), "nope")
	_, getErr := s.Execution(t.Context(), "ex-nope")
	for _, err := range []error{createErr, getErr} {
		if !errors.Is(err, engine.ErrNotFound) {
			t.Fatalf("err = %v", err)
		}
	}
}

func TestIllegalTransitionsAreRejected(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	id := newExecution(t, s)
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

	conflict("succeed a pending task", s.SucceedTask(ctx, id, "a"))
	conflict("succeed with unfinished tasks", s.Succeed(ctx, id))
	conflict("start an unknown task", s.StartTask(ctx, id, "zzz"))
	if got := statuses(get(t, s, id)); got != "pending: a=pending b=pending c=pending" {
		t.Fatalf("a rejected change must leave no trace: %q", got)
	}

	ok(s.StartTask(ctx, id, "a"))
	conflict("start a running task", s.StartTask(ctx, id, "a"))
	ok(s.SucceedTask(ctx, id, "a"))
	conflict("restart a succeeded task", s.StartTask(ctx, id, "a"))
	ok(s.StartTask(ctx, id, "b"))
	ok(s.FailTask(ctx, id, "b", "boom"))

	e := get(t, s, id)
	if got, want := statuses(e), "failed: a=succeeded b=failed c=skipped"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if e.Tasks[1].Error != "boom" {
		t.Fatalf("error = %q", e.Tasks[1].Error)
	}
	conflict("start after failure", s.StartTask(ctx, id, "c"))
	conflict("succeed after failure", s.Succeed(ctx, id))
}

func TestStateSurvivesReopen(t *testing.T) {
	url := pgtest.Schema(t)
	first, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	id := newExecution(t, first)
	status, err := (&engine.Executor{Store: first, Runner: engine.Sleeper}).Execute(t.Context(), id)
	if err != nil || status != engine.Succeeded {
		t.Fatalf("status %q err %v", status, err)
	}
	first.Close()

	e := get(t, open(t, url), id)
	if got, want := statuses(e), "succeeded: a=succeeded b=succeeded c=succeeded"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if c := e.Tasks[2].Task; c.DurationMS != 3 || len(c.DependsOn) != 1 || c.DependsOn[0] != "b" {
		t.Fatalf("task c = %+v", c)
	}
	if e.FinishedAt == nil || e.StartedAt == nil {
		t.Fatal("timestamps missing")
	}
}

func TestEmptyWorkflowSucceeds(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	if _, _, err := s.SaveWorkflow(t.Context(), compile(t)); err != nil {
		t.Fatal(err)
	}
	id, err := s.CreateExecution(t.Context(), "w")
	if err != nil {
		t.Fatal(err)
	}
	status, err := (&engine.Executor{Store: s, Runner: engine.Sleeper}).Execute(t.Context(), id)
	if err != nil || status != engine.Succeeded || get(t, s, id).Status != engine.Succeeded {
		t.Fatalf("status %q err %v", status, err)
	}
}
