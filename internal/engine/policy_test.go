package engine_test

import (
	"math/rand/v2"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/analysis"
	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

func makespan(t *testing.T, policy analysis.Policy, limit int, tasks []workflow.Task) (took time.Duration) {
	synctest.Test(t, func(t *testing.T) {
		w := &watcher{done: map[string]bool{}}
		start := time.Now()
		status, err := (&engine.Executor{
			Store: newFake(t, tasks...), Runner: w, MaxParallel: limit, Policy: policy,
		}).Execute(t.Context(), "ex")
		took = time.Since(start)
		if err != nil || status != engine.Succeeded || len(w.broken) > 0 || w.peak > limit {
			t.Fatalf("%s: %q %v broken %v peak %d", policy.Name, status, err, w.broken, w.peak)
		}
	})
	return took
}

// Two workers, two short tasks that sort first, and one long chain that sorts
// last. Starting the chain late wastes time.
func TestCriticalPathFirstBeatsInOrderHere(t *testing.T) {
	tasks := []workflow.Task{
		task("a1", 1000), task("a2", 1000),
		task("z1", 1000), task("z2", 1000, "z1"),
	}
	inOrder := makespan(t, analysis.InOrder, 2, tasks)
	critical := makespan(t, analysis.CriticalPathFirst, 2, tasks)
	if inOrder != 3*time.Second || critical != 2*time.Second {
		t.Fatalf("in-order %v, critical-path %v", inOrder, critical)
	}
}

// A policy changes only the choice among ready tasks, never the rules.
func TestEveryPolicyKeepsTheInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(25, 25))
	var inOrderTotal, criticalTotal time.Duration
	for range 150 {
		tasks := randomTasks(r, 2+r.IntN(20), r.IntN(30))
		limit := 1 + r.IntN(4)
		for _, p := range []analysis.Policy{analysis.InOrder, analysis.CriticalPathFirst, analysis.ShortestFirst} {
			took := makespan(t, p, limit, tasks)
			// A greedy schedule that never idles while work is ready is within
			// twice the best possible (Graham, 1966).
			analysisReport := analysis.Analyze(tasks)
			bound := time.Duration(analysisReport.Makespan+analysisReport.TotalWork/uint64(limit)) * time.Millisecond
			if took > bound {
				t.Fatalf("%s took %v, over the bound %v", p.Name, took, bound)
			}
			switch p.Name {
			case analysis.InOrder.Name:
				inOrderTotal += took
			case analysis.CriticalPathFirst.Name:
				criticalTotal += took
			}
		}
	}
	// A heuristic can lose on one graph; over many it should not.
	if criticalTotal > inOrderTotal {
		t.Fatalf("critical-path total %v, in-order %v", criticalTotal, inOrderTotal)
	}
	t.Logf("total time: in-order %v, critical-path %v", inOrderTotal, criticalTotal)
}
