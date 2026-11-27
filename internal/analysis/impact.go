package analysis

import (
	"slices"

	"flowforge/internal/workflow"
)

// Impact says what a change to one task touches.
type Impact struct {
	TaskID string
	// Direct lists the tasks that depend on it directly.
	Direct []string
	// Downstream lists every task that depends on it, however indirectly: all
	// of these are blocked if it fails. In execution order.
	Downstream []string
	// DelayMS is the delay asked about, and MakespanIncreaseMS what it adds to
	// the whole workflow.
	DelayMS, MakespanIncreaseMS, SlackMS uint64
}

// Downstream answers reachability with a breadth-first search over the edges
// from dependency to dependent, in O(V+E). ok is false if no task has the id.
//
// The effect of a delay needs no second analysis: the first SlackMS of it is
// absorbed, and every millisecond beyond that moves the end of the workflow.
func Downstream(order []workflow.Task, id string, delayMS uint64) (Impact, bool) {
	g := index(order)
	start, ok := g.index[id]
	if !ok {
		return Impact{}, false
	}
	impact := Impact{TaskID: id, DelayMS: delayMS}

	seen := make([]bool, len(order))
	seen[start] = true
	queue := []int{start}
	for next := 0; next < len(queue); next++ {
		for _, w := range g.dependents[queue[next]] {
			if !seen[w] {
				seen[w] = true // marked when queued, so nothing is queued twice
				queue = append(queue, w)
			}
		}
	}
	for i := range order {
		if seen[i] && i != start {
			impact.Downstream = append(impact.Downstream, order[i].ID)
		}
		if slices.Contains(g.deps[i], start) {
			impact.Direct = append(impact.Direct, order[i].ID)
		}
	}
	impact.SlackMS = Analyze(order).Tasks[start].Slack
	impact.MakespanIncreaseMS = delayMS - min(delayMS, impact.SlackMS)
	return impact, true
}
