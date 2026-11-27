package e2e

import (
	"fmt"
	"math/rand/v2"
)

// randomDAG returns a valid workflow whose declaration order is not already
// topological. The same seed always gives the same graph.
func randomDAG(r *rand.Rand, n, percent int) spec {
	tasks := make([]task, n)
	for i := range tasks {
		tasks[i] = task{ID: fmt.Sprintf("t%d", i), DurationMS: 1}
	}
	hidden := r.Perm(n)
	for pos, v := range hidden {
		for _, u := range hidden[:pos] {
			if r.IntN(100) < percent {
				tasks[v].DependsOn = append(tasks[v].DependsOn, fmt.Sprintf("t%d", u))
			}
		}
	}
	shuffle(r, tasks)
	return spec{Name: "dag", Tasks: tasks}
}

func shuffle(r *rand.Rand, tasks []task) {
	r.Shuffle(len(tasks), func(i, j int) { tasks[i], tasks[j] = tasks[j], tasks[i] })
}
