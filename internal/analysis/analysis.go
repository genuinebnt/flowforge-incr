// Package analysis answers questions about a workflow's shape and timing before
// or while it runs.
//
// Every function takes tasks in execution order, which is topological: each
// task appears after all of its dependencies. That order is what makes the
// dynamic programming below a simple loop.
package analysis

import (
	"slices"

	"flowforge/internal/workflow"
)

// TaskTiming is when a task can run, assuming unlimited workers and that every
// task takes exactly its estimated duration. All times are milliseconds from
// the start of the workflow.
type TaskTiming struct {
	ID string
	// EarliestStart is the soonest the task can begin.
	EarliestStart, EarliestFinish uint64
	// LatestStart is the latest it can begin without delaying the whole
	// workflow.
	LatestStart, LatestFinish uint64
	// Slack is LatestStart - EarliestStart: how long it can slip for free.
	Slack uint64
	// Remaining is the longest chain of work from the start of this task to the
	// end of the workflow, this task included.
	Remaining uint64
}

// Critical reports whether any delay to the task delays the whole workflow.
func (t TaskTiming) Critical() bool { return t.Slack == 0 }

// Report is the timing of a whole workflow.
type Report struct {
	// Makespan is the shortest possible running time. No amount of parallelism
	// can beat it.
	Makespan uint64
	// TotalWork is the sum of all durations: the running time with one worker.
	TotalWork uint64
	// CriticalPath is one longest chain, from first task to last. When several
	// are equally long, the one with the smallest ids is chosen.
	CriticalPath []string
	// Tasks is in the order given.
	Tasks []TaskTiming
}

// graph is the index form of the tasks.
type graph struct {
	index      map[string]int
	deps       [][]int
	dependents [][]int
}

func index(order []workflow.Task) graph {
	g := graph{
		index: make(map[string]int, len(order)),
		deps:  make([][]int, len(order)), dependents: make([][]int, len(order)),
	}
	for i, t := range order {
		g.index[t.ID] = i
	}
	for i, t := range order {
		for _, name := range t.DependsOn {
			u := g.index[name]
			g.deps[i] = append(g.deps[i], u)
			g.dependents[u] = append(g.dependents[u], i)
		}
	}
	return g
}

// Analyze computes timings with two passes of dynamic programming over the
// topological order, in O(V+E).
//
// Forwards, each task's earliest start is the latest finish among its
// dependencies. Because dependencies come first, their answers are already
// known when needed:
//
//	earliestFinish[v] = duration[v] + max(earliestFinish[u]) over dependencies u
//
// Backwards, the same idea gives the longest chain below each task:
//
//	remaining[v] = duration[v] + max(remaining[w]) over dependents w
//
// Everything else follows from those two. This is the longest path in a DAG,
// which is easy. In a graph with cycles the same question is intractable.
//
// Durations are added with saturation. Each is bounded, but their sum is not,
// and silently wrapping around would produce a confident wrong answer.
func Analyze(order []workflow.Task) Report {
	g := index(order)
	n := len(order)
	r := Report{Tasks: make([]TaskTiming, n)}

	for i, t := range order {
		timing := &r.Tasks[i]
		timing.ID = t.ID
		for _, u := range g.deps[i] {
			timing.EarliestStart = max(timing.EarliestStart, r.Tasks[u].EarliestFinish)
		}
		timing.EarliestFinish = add(timing.EarliestStart, t.DurationMS)
		r.Makespan = max(r.Makespan, timing.EarliestFinish)
		r.TotalWork = add(r.TotalWork, t.DurationMS)
	}

	for i, t := range slices.Backward(order) {
		var below uint64
		for _, w := range g.dependents[i] {
			below = max(below, r.Tasks[w].Remaining)
		}
		timing := &r.Tasks[i]
		timing.Remaining = add(t.DurationMS, below)
		timing.LatestStart = r.Makespan - min(r.Makespan, timing.Remaining)
		timing.LatestFinish = add(timing.LatestStart, t.DurationMS)
		timing.Slack = timing.LatestStart - min(timing.LatestStart, timing.EarliestStart)
	}

	r.CriticalPath = criticalPath(g, r)
	return r
}

// criticalPath walks forward from a first task, always to a dependent that
// continues a longest chain.
func criticalPath(g graph, r Report) []string {
	next := -1
	better := func(i int) bool {
		return next < 0 || r.Tasks[i].ID < r.Tasks[next].ID
	}
	for i := range r.Tasks {
		if len(g.deps[i]) == 0 && r.Tasks[i].Remaining == r.Makespan && better(i) {
			next = i
		}
	}
	var path []string
	for next >= 0 {
		at := next
		path = append(path, r.Tasks[at].ID)
		next = -1
		var longest uint64
		for _, w := range g.dependents[at] {
			longest = max(longest, r.Tasks[w].Remaining)
		}
		for _, w := range g.dependents[at] {
			if r.Tasks[w].Remaining == longest && better(w) {
				next = w
			}
		}
	}
	return path
}

func add(a, b uint64) uint64 {
	if sum := a + b; sum >= a {
		return sum
	}
	return ^uint64(0)
}
