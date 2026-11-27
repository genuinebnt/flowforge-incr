package e2e

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCycles(t *testing.T) {
	cases := map[string]spec{
		"self": newSpec(newTask("a", "a")),
		"pair": newSpec(newTask("a", "b"), newTask("b", "a")),
		"beside valid tasks": newSpec(newTask("ok1"), newTask("ok2", "ok1"),
			newTask("x", "y"), newTask("y", "z"), newTask("z", "x", "ok2")),
	}
	for _, n := range []int{3, 10, 200, 20_000} {
		ring := chain(n)
		ring.Tasks[0].DependsOn = []string{fmt.Sprintf("c%d", n-1)}
		cases[fmt.Sprintf("ring of %d", n)] = ring
	}
	for label, s := range cases {
		t.Run(label, func(t *testing.T) {
			assertFails(t, run(t, "validate", s.file(t)), "cycle")
		})
	}
}

// A diamond reaches the same task by two routes. That is not a cycle.
func TestDiamondIsNotACycle(t *testing.T) {
	s := newSpec(newTask("top"), newTask("l", "top"), newTask("r", "top"), newTask("bottom", "l", "r"))
	if r := run(t, "validate", s.file(t)); r.code != 0 || r.stdout != "ok: 4 tasks\n" {
		t.Fatalf("%+v", r)
	}
}

// Property: random DAGs are accepted, and adding the reverse of any edge breaks
// them.
func TestAnyReversedEdgeMakesACycle(t *testing.T) {
	r := rand.New(rand.NewPCG(20, 24))
	broken := 0
	for range 60 {
		s := randomDAG(r, 2+r.IntN(15), 40)
		if got := run(t, "validate", s.file(t)); got.code != 0 {
			t.Fatalf("valid DAG rejected: %+v", got)
		}
		i := slices.IndexFunc(s.Tasks, func(t task) bool { return len(t.DependsOn) > 0 })
		if i < 0 {
			continue
		}
		dependent, dependency := s.Tasks[i].ID, s.Tasks[i].DependsOn[0]
		j := slices.IndexFunc(s.Tasks, func(t task) bool { return t.ID == dependency })
		s.Tasks[j].DependsOn = append(s.Tasks[j].DependsOn, dependent)
		assertFails(t, run(t, "validate", s.file(t)), "cycle")
		broken++
	}
	if broken < 20 {
		t.Fatalf("only %d graphs were broken", broken)
	}
}
