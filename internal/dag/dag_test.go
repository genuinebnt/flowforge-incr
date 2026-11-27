package dag

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// randomDAG hides a random topological order and only adds edges that follow it.
func randomDAG(r *rand.Rand, n, percent int) [][]int {
	hidden := r.Perm(n)
	deps := make([][]int, n)
	for i, v := range hidden {
		for _, u := range hidden[:i] {
			if r.IntN(100) < percent {
				deps[v] = append(deps[v], u)
			}
		}
	}
	return deps
}

// naiveOrder is a slow, obviously correct oracle: repeatedly take the smallest
// node whose dependencies are all done.
func naiveOrder(deps [][]int) []int {
	done := make([]bool, len(deps))
	var order []int
	for progressed := true; progressed; {
		progressed = false
		for v := range deps {
			if !done[v] && !slices.ContainsFunc(deps[v], func(u int) bool { return !done[u] }) {
				done[v], progressed = true, true
				order = append(order, v)
				break
			}
		}
	}
	return order
}

func assertCycle(t *testing.T, deps [][]int, cycle []int) {
	t.Helper()
	if len(cycle) == 0 {
		t.Fatalf("no cycle reported for %v", deps)
	}
	for i, v := range cycle {
		next := cycle[(i+1)%len(cycle)]
		if !slices.Contains(deps[v], next) {
			t.Fatalf("reported cycle %v: %d does not depend on %d in %v", cycle, v, next, deps)
		}
	}
	sorted := slices.Sorted(slices.Values(cycle))
	if len(slices.Compact(sorted)) != len(cycle) {
		t.Fatalf("cycle %v repeats a node", cycle)
	}
}

func TestSortMatchesOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		deps := randomDAG(r, r.IntN(25), r.IntN(100))
		order, cycle := New(deps).Sort()
		if cycle != nil || !slices.Equal(order, naiveOrder(deps)) {
			t.Fatalf("deps %v: order %v cycle %v, want %v", deps, order, cycle, naiveOrder(deps))
		}
	}
}

// Random graphs with edges in any direction, including self loops.
func TestSortOnArbitraryGraphs(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var cyclic, acyclic int
	for range 5000 {
		n := 1 + r.IntN(12)
		deps := make([][]int, n)
		for range r.IntN(2 * n) {
			v := r.IntN(n)
			deps[v] = append(deps[v], r.IntN(n)) // may repeat an edge
		}
		order, cycle := New(deps).Sort()
		if want := naiveOrder(deps); len(want) == n {
			acyclic++
			if !slices.Equal(order, want) {
				t.Fatalf("deps %v: order %v, want %v", deps, order, want)
			}
		} else {
			cyclic++
			if order != nil {
				t.Fatalf("deps %v: partial order %v for a cyclic graph", deps, order)
			}
			assertCycle(t, deps, cycle)
		}
	}
	if cyclic < 500 || acyclic < 500 {
		t.Fatalf("generator is lopsided: %d cyclic, %d acyclic", cyclic, acyclic)
	}
}

func BenchmarkSort(b *testing.B) {
	deps := randomDAG(rand.New(rand.NewPCG(5, 6)), 2000, 3)
	b.ReportAllocs()
	for b.Loop() {
		New(deps).Sort()
	}
}
