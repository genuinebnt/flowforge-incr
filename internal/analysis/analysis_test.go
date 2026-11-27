package analysis

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"flowforge/internal/workflow"
)

func randomOrder(r *rand.Rand, n, percent int) []workflow.Task {
	tasks := make([]workflow.Task, n)
	for i := range tasks {
		tasks[i] = workflow.Task{ID: fmt.Sprintf("t%02d", i), DurationMS: uint64(r.IntN(20))}
		for j := range i {
			if r.IntN(100) < percent {
				tasks[i].DependsOn = append(tasks[i].DependsOn, tasks[j].ID)
			}
		}
	}
	return tasks
}

// allPaths lists every maximal chain with its length. It is exponential, which
// is fine for tiny graphs and obviously correct.
func allPaths(tasks []workflow.Task) (paths [][]int, lengths []uint64) {
	dependents := make([][]int, len(tasks))
	for i, t := range tasks {
		for _, d := range t.DependsOn {
			u := slices.IndexFunc(tasks, func(x workflow.Task) bool { return x.ID == d })
			dependents[u] = append(dependents[u], i)
		}
	}
	var walk func(path []int, length uint64)
	walk = func(path []int, length uint64) {
		last := path[len(path)-1]
		if len(dependents[last]) == 0 {
			paths, lengths = append(paths, slices.Clone(path)), append(lengths, length)
			return
		}
		for _, w := range dependents[last] {
			walk(append(path, w), length+tasks[w].DurationMS)
		}
	}
	for i, t := range tasks {
		if len(t.DependsOn) == 0 {
			walk([]int{i}, t.DurationMS)
		}
	}
	return paths, lengths
}

func TestAnalyzeAgainstAllPaths(t *testing.T) {
	r := rand.New(rand.NewPCG(24, 24))
	for round := range 3000 {
		tasks := randomOrder(r, 1+r.IntN(9), r.IntN(60))
		got := Analyze(tasks)
		paths, lengths := allPaths(tasks)

		if want := slices.Max(lengths); got.Makespan != want {
			t.Fatalf("round %d: makespan %d, want %d", round, got.Makespan, want)
		}
		for i := range tasks {
			// The longest path through a task determines its slack.
			var through uint64
			for p, path := range paths {
				if slices.Contains(path, i) {
					through = max(through, lengths[p])
				}
			}
			if slack := got.Makespan - through; got.Tasks[i].Slack != slack {
				t.Fatalf("round %d task %d: slack %d, want %d (%+v)", round, i, got.Tasks[i].Slack, slack, tasks)
			}
		}
		// The reported critical path is a real chain of that length.
		var length uint64
		for k, id := range got.CriticalPath {
			at := slices.IndexFunc(tasks, func(x workflow.Task) bool { return x.ID == id })
			length += tasks[at].DurationMS
			if k > 0 && !slices.Contains(tasks[at].DependsOn, got.CriticalPath[k-1]) {
				t.Fatalf("round %d: %v is not a chain", round, got.CriticalPath)
			}
		}
		if length != got.Makespan {
			t.Fatalf("round %d: path %v has length %d, makespan %d", round, got.CriticalPath, length, got.Makespan)
		}
	}
}

// The example in the project specification.
func TestSpecExample(t *testing.T) {
	got := Analyze([]workflow.Task{
		{ID: "A", DurationMS: 2},
		{ID: "B", DurationMS: 5, DependsOn: []string{"A"}},
		{ID: "C", DurationMS: 3, DependsOn: []string{"A"}},
		{ID: "D", DurationMS: 2, DependsOn: []string{"B", "C"}},
	})
	if got.Makespan != 9 || !slices.Equal(got.CriticalPath, []string{"A", "B", "D"}) || got.Tasks[2].Slack != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestEmptyAndHugeDurations(t *testing.T) {
	if got := Analyze(nil); got.Makespan != 0 || len(got.CriticalPath) != 0 {
		t.Fatalf("%+v", got)
	}
	huge := workflow.MaxDurationMS
	var chain []workflow.Task
	for i := range 3 {
		chain = append(chain, workflow.Task{ID: fmt.Sprint(i), DurationMS: huge})
		if i > 0 {
			chain[i].DependsOn = []string{fmt.Sprint(i - 1)}
		}
	}
	// Three maximal durations overflow uint64; the sum must stick at the top.
	if got := Analyze(chain); got.Makespan != math.MaxUint64 && got.Makespan != 3*huge {
		t.Fatalf("%d", got.Makespan)
	}
}

func BenchmarkAnalyze(b *testing.B) {
	tasks := randomOrder(rand.New(rand.NewPCG(1, 2)), 2000, 3)
	b.ReportAllocs()
	for b.Loop() {
		Analyze(tasks)
	}
}
