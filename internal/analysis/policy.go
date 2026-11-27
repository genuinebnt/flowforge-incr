package analysis

import (
	"fmt"
	"math"

	"flowforge/internal/workflow"
)

// Policy decides which ready task to start first when there are fewer free
// workers than ready tasks. It never affects what is allowed to run: the
// dependency rules do that.
//
// Choosing the best schedule with limited workers is NP-hard, so these are
// heuristics. Each gives every task a score, and higher goes first. Ties go to
// the task earlier in execution order, which keeps runs repeatable.
type Policy struct {
	Name string
	// Why explains a score to a person.
	Why   func(score int64) string
	Score func(order []workflow.Task) []int64
}

// The policies.
var (
	// InOrder starts ready tasks in execution order.
	InOrder = Policy{
		Name:  "in-order",
		Why:   func(int64) string { return "earlier in the execution order" },
		Score: func(order []workflow.Task) []int64 { return make([]int64, len(order)) },
	}
	// CriticalPathFirst prefers the task with the most work still depending on
	// it, itself included. Delaying that one is the likeliest to delay
	// everything.
	CriticalPathFirst = Policy{
		Name: "critical-path",
		Why: func(score int64) string {
			return fmt.Sprintf("%d ms of chained work remains from here", score)
		},
		Score: func(order []workflow.Task) []int64 {
			report := Analyze(order)
			scores := make([]int64, len(order))
			for i, t := range report.Tasks {
				scores[i] = clamp(t.Remaining)
			}
			return scores
		},
	}
	// ShortestFirst lowers the average wait for a task to finish, and can
	// leave long chains until last.
	ShortestFirst = Policy{
		Name: "shortest-first",
		Why:  func(score int64) string { return fmt.Sprintf("takes %d ms", -score) },
		Score: func(order []workflow.Task) []int64 {
			scores := make([]int64, len(order))
			for i, t := range order {
				scores[i] = -clamp(t.DurationMS)
			}
			return scores
		},
	}
)

// PolicyByName looks a policy up.
func PolicyByName(name string) (Policy, error) {
	for _, p := range []Policy{InOrder, CriticalPathFirst, ShortestFirst} {
		if p.Name == name {
			return p, nil
		}
	}
	return Policy{}, fmt.Errorf("unknown scheduling policy %q", name)
}

func clamp(v uint64) int64 { return int64(min(v, uint64(math.MaxInt64))) }
