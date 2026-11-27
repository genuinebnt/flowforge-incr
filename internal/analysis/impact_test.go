package analysis

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Two properties on random graphs: downstream is the transitive closure, and
// the predicted delay matches a full re-analysis with the task made longer.
func TestDownstream(t *testing.T) {
	r := rand.New(rand.NewPCG(27, 27))
	for round := range 3000 {
		tasks := randomOrder(r, 1+r.IntN(12), r.IntN(50))
		at := r.IntN(len(tasks))
		delay := uint64(r.IntN(60))
		got, ok := Downstream(tasks, tasks[at].ID, delay)
		if !ok {
			t.Fatal("not found")
		}

		reaches := map[string]bool{tasks[at].ID: true}
		var want, direct []string
		for _, task := range tasks[at+1:] {
			if slices.ContainsFunc(task.DependsOn, func(d string) bool { return reaches[d] }) {
				reaches[task.ID] = true
				want = append(want, task.ID)
			}
			if slices.Contains(task.DependsOn, tasks[at].ID) {
				direct = append(direct, task.ID)
			}
		}
		if !slices.Equal(got.Downstream, want) || !slices.Equal(got.Direct, direct) {
			t.Fatalf("round %d: %+v, want %v / %v", round, got, direct, want)
		}

		slower := slices.Clone(tasks)
		slower[at].DurationMS += delay
		if increase := Analyze(slower).Makespan - Analyze(tasks).Makespan; got.MakespanIncreaseMS != increase {
			t.Fatalf("round %d: predicted +%d, actual +%d", round, got.MakespanIncreaseMS, increase)
		}
	}
}

func TestDownstreamUnknownTask(t *testing.T) {
	if _, ok := Downstream(nil, "x", 0); ok {
		t.Fatal("found")
	}
}
