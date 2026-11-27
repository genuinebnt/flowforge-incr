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

// isAcyclic is a slow, obviously correct oracle: keep removing any node whose
// dependencies are all gone, and see whether everything goes.
func isAcyclic(deps [][]int) bool {
	done := make([]bool, len(deps))
	count := 0
	for progressed := true; progressed; {
		progressed = false
		for v := range deps {
			if !done[v] && !slices.ContainsFunc(deps[v], func(u int) bool { return !done[u] }) {
				done[v], progressed = true, true
				count++
			}
		}
	}
	return count == len(deps)
}

func assertValidOrder(t *testing.T, deps [][]int, order []int) {
	t.Helper()
	position := map[int]int{}
	for i, v := range order {
		position[v] = i
	}
	if len(order) != len(deps) || len(position) != len(deps) {
		t.Fatalf("order %v is not a permutation of %d nodes", order, len(deps))
	}
	for v := range deps {
		for _, u := range deps[v] {
			if position[u] >= position[v] {
				t.Fatalf("deps %v: order %v puts %d before its dependency %d", deps, order, v, u)
			}
		}
	}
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
	if len(slices.Compact(slices.Sorted(slices.Values(cycle)))) != len(cycle) {
		t.Fatalf("cycle %v repeats a node", cycle)
	}
}

// naiveOrder is a slow, obviously correct version of Sort's promise: repeatedly
// take the smallest node whose dependencies are all done.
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

func TestSortRandomDAGs(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		deps := randomDAG(r, r.IntN(25), r.IntN(100))
		order, cycle := New(deps).Sort()
		if cycle != nil {
			t.Fatalf("deps %v: false cycle %v", deps, cycle)
		}
		assertValidOrder(t, deps, order)
		if want := naiveOrder(deps); !slices.Equal(order, want) {
			t.Fatalf("deps %v: order %v, want %v", deps, order, want)
		}
	}
}

// Random graphs with edges in any direction, including self loops. Whatever
// Sort answers, it must come with evidence that can be checked.
func TestSortArbitraryGraphs(t *testing.T) {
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
		if isAcyclic(deps) {
			acyclic++
			assertValidOrder(t, deps, order)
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

// Run with: go test ./internal/dag/ -run '^$' -bench . -benchmem
func BenchmarkSort(b *testing.B) {
	deps := randomDAG(rand.New(rand.NewPCG(5, 6)), 2000, 3)
	b.ReportAllocs()
	for b.Loop() {
		New(deps).Sort()
	}
}
