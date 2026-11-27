package analysis

import (
	"fmt"
	"slices"
	"strings"

	"flowforge/internal/workflow"
)

// Progress is how far one task has got. Status uses the engine's words. This
// package does not import the engine, which imports this package.
type Progress struct {
	Task     workflow.Task
	Status   string
	Attempts int
	// RetryInMS is set while a pending task waits to be retried.
	RetryInMS int64
}

// Explanation says why a task is in its state.
type Explanation struct {
	ID     string
	Status string
	// State refines pending into "blocked" or "ready". Otherwise it repeats
	// Status.
	State  string
	Reason string
	// BlockedBy lists the dependencies that have not succeeded yet.
	BlockedBy []string
	// Rank is the task's place among ready tasks, from 1. Zero if not ready.
	Rank     int
	Priority int64
}

// The states that refine "pending".
const (
	Blocked  = "blocked"
	Ready    = "ready"
	Retrying = "retrying"
)

// Explain describes every task, given the policy and the per-execution limit
// the scheduler uses. tasks must be in execution order.
//
// It derives its answer from stored state with the same rules the scheduler
// follows. It cannot see other limits, such as how busy a server's shared
// worker pool is, and its wording does not claim to.
func Explain(tasks []Progress, policy Policy, limit int) []Explanation {
	order := make([]workflow.Task, len(tasks))
	status := make(map[string]string, len(tasks))
	running := 0
	var failed []string
	for i, p := range tasks {
		order[i], status[p.Task.ID] = p.Task, p.Status
		switch p.Status {
		case "running":
			running++
		case "failed":
			failed = append(failed, p.Task.ID)
		}
	}
	scores := policy.Score(order)

	out := make([]Explanation, len(tasks))
	var ready []int
	for i, p := range tasks {
		e := &out[i]
		*e = Explanation{ID: p.Task.ID, Status: p.Status, State: p.Status, Priority: scores[i]}
		switch p.Status {
		case "pending":
			for _, dep := range p.Task.DependsOn {
				if status[dep] != "succeeded" && !slices.Contains(e.BlockedBy, dep) {
					e.BlockedBy = append(e.BlockedBy, dep)
				}
			}
			if len(e.BlockedBy) > 0 {
				slices.Sort(e.BlockedBy)
				e.State = Blocked
				e.Reason = "waiting for " + strings.Join(e.BlockedBy, ", ")
			} else if p.RetryInMS > 0 {
				e.State = Retrying
				e.Reason = fmt.Sprintf("attempt %d failed; retrying in %d ms", p.Attempts, p.RetryInMS)
			} else {
				e.State = Ready
				ready = append(ready, i)
			}
		case "running":
			e.Reason = fmt.Sprintf("running, attempt %d", p.Attempts)
		case "succeeded":
			e.Reason = fmt.Sprintf("finished after %d attempt(s)", p.Attempts)
		case "skipped":
			e.Reason = "never started: the execution ended first"
			if len(failed) > 0 {
				e.Reason = "never started: " + strings.Join(failed, ", ") + " failed"
			}
		case "failed":
			e.Reason = "the task itself failed"
		case "cancelled":
			e.Reason = "stopped while running"
		}
	}

	// The same choice the scheduler makes: best score first, then order.
	slices.SortStableFunc(ready, func(a, b int) int {
		switch {
		case scores[a] > scores[b]:
			return -1
		case scores[a] < scores[b]:
			return 1
		}
		return 0
	})
	for rank, i := range ready {
		out[i].Rank = rank + 1
		why := fmt.Sprintf("ready, %d of %d in line (%s policy: %s)", rank+1, len(ready), policy.Name, policy.Why(scores[i]))
		if running >= limit {
			why += fmt.Sprintf("; all %d slots of this execution are in use", limit)
		} else {
			why += "; waiting for the scheduler or a free worker"
		}
		out[i].Reason = why
	}
	return out
}
