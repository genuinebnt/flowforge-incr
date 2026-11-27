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

func compile(t *testing.T, tasks ...workflow.Task) *workflow.Workflow {
	t.Helper()
	w, err := workflow.Compile(workflow.Definition{Name: "w", Tasks: tasks})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func task(id string, ms uint64, deps ...string) workflow.Task {
	return workflow.Task{ID: id, DurationMS: ms, DependsOn: deps}
}

func record(log *[]string) func(engine.Event) {
	return func(e engine.Event) { *log = append(*log, e.TaskID+" "+string(e.Status)) }
}

// synctest runs the function with a fake clock: sleeps finish instantly, yet
// elapsed time is measured exactly.
func TestRunsSequentiallyInDependencyOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := compile(t, task("c", 3000, "a", "b"), task("b", 2000, "a"), task("a", 1000))
		var log []string
		start := time.Now()
		report, err := (&engine.Executor{Runner: engine.Sleeper, Observe: record(&log)}).Execute(t.Context(), w)
		if err != nil || report.Status != engine.Succeeded {
			t.Fatalf("%+v %v", report, err)
		}
		want := []string{"a running", "a succeeded", "b running", "b succeeded", "c running", "c succeeded"}
		if !slices.Equal(log, want) {
			t.Fatalf("events = %v", log)
		}
		if got := time.Since(start); got != 6*time.Second { // the sum: nothing overlapped
			t.Fatalf("took %v", got)
		}
	})
}

func TestFailureSkipsTheRest(t *testing.T) {
	w := compile(t, task("a", 0), task("b", 0, "a"), task("c", 0, "b"))
	var log []string
	runner := engine.RunnerFunc(func(_ context.Context, task workflow.Task) error {
		if task.ID == "b" {
			return errors.New("boom")
		}
		return nil
	})
	report, err := (&engine.Executor{Runner: runner, Observe: record(&log)}).Execute(t.Context(), w)
	if err != nil || report.Status != engine.Failed || report.Tasks[1].Error != "boom" {
		t.Fatalf("%+v %v", report, err)
	}
	want := []string{"a running", "a succeeded", "b running", "b failed", "c skipped"}
	if !slices.Equal(log, want) {
		t.Fatalf("events = %v", log)
	}
}

func TestCancellationInterrupts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := compile(t, task("a", 1000), task("b", 5000, "a"))
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second) // during b
		defer cancel()
		report, err := (&engine.Executor{Runner: engine.Sleeper}).Execute(ctx, w)
		if !errors.Is(err, engine.ErrInterrupted) || report.Tasks[1].Status != engine.Running {
			t.Fatalf("%+v %v", report, err)
		}
	})
}
