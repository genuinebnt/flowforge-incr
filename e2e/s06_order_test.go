package e2e

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

func orderOf(t *testing.T, s spec) []string {
	t.Helper()
	r := run(t, "order", s.file(t))
	if r.code != 0 {
		t.Fatalf("order: exit %d, stderr %q", r.code, r.stderr)
	}
	return strings.Fields(r.stdout)
}

// assertValidOrder: every task exactly once, after all of its dependencies.
func assertValidOrder(t *testing.T, s spec, order []string) {
	t.Helper()
	if len(order) != len(s.Tasks) {
		t.Fatalf("order has %d entries for %d tasks", len(order), len(s.Tasks))
	}
	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}
	if len(position) != len(order) {
		t.Fatalf("order repeats a task: %v", order)
	}
	for _, task := range s.Tasks {
		at, ok := position[task.ID]
		if !ok {
			t.Fatalf("task %s is missing", task.ID)
		}
		for _, d := range task.DependsOn {
			if position[d] >= at {
				t.Fatalf("%s must come before %s: %v", d, task.ID, order)
			}
		}
	}
}

func TestOrderOfAChainDeclaredBackwards(t *testing.T) {
	s := chain(6)
	slices.Reverse(s.Tasks)
	if got, want := orderOf(t, s), []string{"c0", "c1", "c2", "c3", "c4", "c5"}; !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestOrderBreaksTiesByID(t *testing.T) {
	s := newSpec(newTask("publish", "metadata", "transcode", "thumbnail"),
		newTask("thumbnail", "validate"), newTask("transcode", "validate"),
		newTask("metadata", "validate"), newTask("validate", "upload"), newTask("upload"))
	want := []string{"upload", "validate", "metadata", "thumbnail", "transcode", "publish"}
	if got := orderOf(t, s); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderIgnoresDeclarationOrder(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 7))
	s := randomDAG(r, 25, 25)
	baseline := orderOf(t, s)
	assertValidOrder(t, s, baseline)
	for range 10 {
		shuffle(r, s.Tasks)
		if got := orderOf(t, s); !slices.Equal(got, baseline) {
			t.Fatalf("order changed: %v, was %v", got, baseline)
		}
	}
}

func TestOrderRandomDAGs(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 2))
	for range 100 {
		s := randomDAG(r, r.IntN(30), []int{5, 20, 50, 90}[r.IntN(4)])
		assertValidOrder(t, s, orderOf(t, s))
	}
}

func TestOrderRejectsInvalidWorkflows(t *testing.T) {
	assertFails(t, run(t, "order", newSpec(newTask("a", "b"), newTask("b", "a")).file(t)), "cycle")
	assertFails(t, run(t, "order", newSpec(newTask("a", "nope")).file(t)), "unknown dependency")
}

func TestScale(t *testing.T) {
	timed := func(t *testing.T, limit time.Duration, f func()) {
		start := time.Now()
		f()
		if d := time.Since(start); d > limit {
			t.Fatalf("took %v, limit %v", d, limit)
		}
	}
	t.Run("deep chain", func(t *testing.T) {
		s := chain(20_000)
		slices.Reverse(s.Tasks)
		timed(t, 5*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
	t.Run("wide", func(t *testing.T) {
		s := newSpec()
		for i := range 20_000 {
			s.Tasks = append(s.Tasks, newTask(fmt.Sprintf("w%d", i)))
		}
		timed(t, 5*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
	t.Run("dense", func(t *testing.T) {
		s := randomDAG(rand.New(rand.NewPCG(3, 3)), 1500, 3)
		timed(t, 10*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
}
