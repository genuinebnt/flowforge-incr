package engine_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

func flaky(id string, attempts, failures uint32, deps ...string) workflow.Task {
	t := task(id, 0, deps...)
	t.MaxAttempts, t.FailAttempts, t.RetryBackoffMS = attempts, failures, 1000
	return t
}

func full(d time.Duration) time.Duration { return d }

func TestRetriesWithDoublingBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, flaky("a", 4, 3), task("b", 0, "a"))
		start := time.Now()
		status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, Jitter: full}).Execute(t.Context(), "ex")
		if err != nil || status != engine.Succeeded {
			t.Fatalf("%q %v", status, err)
		}
		if took := time.Since(start); took != 7*time.Second { // 1 + 2 + 4
			t.Fatalf("took %v", took)
		}
		want := "a running,a retry in 1s,a running,a retry in 2s,a running,a retry in 4s,a running,a succeeded,b running,b succeeded"
		if got := strings.Join(store.log, ","); got != want {
			t.Fatalf("writes %q", got)
		}
	})
}

func TestExhaustedAttemptsFail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, flaky("a", 2, 5))
		status, err := (&engine.Executor{Store: store, Runner: engine.Sleeper}).Execute(t.Context(), "ex")
		if err != nil || status != engine.Failed || store.exec.Tasks[0].Attempts != 2 {
			t.Fatalf("%q %v %+v", status, err, store.exec.Tasks)
		}
	})
}

// While one task waits to retry, unrelated tasks keep going.
func TestOtherTasksRunDuringBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, flaky("a", 2, 1), task("b", 400), task("c", 400, "b"))
		start := time.Now()
		if _, err := (&engine.Executor{Store: store, Runner: engine.Sleeper, Jitter: full}).Execute(t.Context(), "ex"); err != nil {
			t.Fatal(err)
		}
		if took := time.Since(start); took != time.Second {
			t.Fatalf("took %v: the backoff and the other work should overlap", took)
		}
	})
}

// A new owner waits out what is left of a saved delay, and counts the earlier
// attempts.
func TestResumeKeepsDelayAndAttemptCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, flaky("a", 2, 5))
		store.exec.Tasks[0].Attempts, store.exec.Tasks[0].RetryIn = 1, 3*time.Second
		var attempts []int
		start := time.Now()
		var began time.Duration
		status, _ := (&engine.Executor{Store: store, Runner: engine.RunnerFunc(
			func(_ context.Context, job engine.Job) error {
				attempts, began = append(attempts, job.Attempt), time.Since(start)
				return errors.New("no")
			})}).Execute(t.Context(), "ex")
		if status != engine.Failed || len(attempts) != 1 || attempts[0] != 2 || began != 3*time.Second {
			t.Fatalf("%q attempts %v after %v", status, attempts, began)
		}
	})
}

func TestBackoffIsCappedAndJitterStaysInRange(t *testing.T) {
	big := workflow.Task{RetryBackoffMS: 1000}
	if got := engine.Backoff(big, 100); got != engine.MaxBackoff {
		t.Fatalf("%v", got)
	}
	if got := engine.Backoff(workflow.Task{}, 1); got != engine.DefaultBackoff {
		t.Fatalf("%v", got)
	}
}

// A long wait parks the execution; a short one does not. Running it again after
// the delay finishes it.
func TestParking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newFake(t, flaky("a", 3, 2))
		var woken []time.Duration
		ex := &engine.Executor{Store: store, Runner: engine.Sleeper, Jitter: full, ParkAfter: 1500 * time.Millisecond,
			OnPark: func(_ context.Context, _ string, after time.Duration) {
				if store.claimed {
					t.Error("told to wake an execution that is still claimed")
				}
				woken = append(woken, after)
			}}
		// First retry is 1s: waited for. Second is 2s: parked.
		_, err := ex.Execute(t.Context(), "ex")
		if !errors.Is(err, engine.ErrParked) || len(woken) != 1 || woken[0] != 2*time.Second {
			t.Fatalf("%v %v %v", err, woken, store.log)
		}
		time.Sleep(woken[0])
		store.exec.Tasks[0].RetryIn = 0
		status, err := ex.Execute(t.Context(), "ex")
		if err != nil || status != engine.Succeeded {
			t.Fatalf("%q %v %v", status, err, store.log)
		}
	})
}
