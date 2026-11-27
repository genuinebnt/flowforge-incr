// Package dag works with directed graphs whose nodes are the integers 0..n-1.
//
// It knows nothing about workflows or task names. Callers translate names to
// integers, which makes the algorithms short, fast (slices instead of map
// lookups) and testable on their own.
//
// Port note: plain integer indexes into vectors also sidestep the ownership
// problems a graph of references would cause in Rust.
package dag

import "container/heap"

// Graph is a dependency graph.
type Graph struct {
	deps       [][]int // deps[v] lists the nodes v depends on
	dependents [][]int // dependents[u] lists the nodes that depend on u
}

// New builds a graph from deps, where deps[v] lists the nodes v depends on.
// Every entry must be in [0, len(deps)). A repeated entry counts as two edges,
// which does not change the result of Sort.
//
// Both directions are stored because the algorithms need both: "what does v
// wait for" and "who is waiting for u".
func New(deps [][]int) *Graph {
	g := &Graph{deps: deps, dependents: make([][]int, len(deps))}
	for v, ds := range deps {
		for _, u := range ds {
			g.dependents[u] = append(g.dependents[u], v)
		}
	}
	return g
}

// Sort returns the nodes so that each one follows all of its dependencies. It
// uses Kahn's algorithm: repeatedly take a node with nothing left to wait for,
// then tell its dependents. It uses no recursion, so a very long chain cannot
// overflow the stack.
//
// Many orders are usually valid. Among the nodes that are ready, the smallest
// is always taken first, so the result depends only on the graph. That costs a
// priority queue, and the run time becomes O((V+E) log V).
//
// If the graph has a cycle, order is nil and cycle holds the nodes of one
// cycle: each depends on the next, and the last depends on the first.
func (g *Graph) Sort() (order, cycle []int) {
	n := len(g.deps)
	waiting := make([]int, n) // unfinished dependencies per node
	ready := &minHeap{}
	for v := range n {
		waiting[v] = len(g.deps[v])
		if waiting[v] == 0 {
			*ready = append(*ready, v) // ascending, so already a valid heap
		}
	}

	order = make([]int, 0, n)
	for ready.Len() > 0 {
		u := heap.Pop(ready).(int)
		order = append(order, u)
		for _, v := range g.dependents[u] {
			waiting[v]--
			if waiting[v] == 0 {
				heap.Push(ready, v)
			}
		}
	}
	// Nodes on a cycle, or behind one, never reach zero.
	if len(order) < n {
		return nil, g.findCycle(waiting)
	}
	return order, nil
}

// findCycle extracts one cycle from the nodes Sort could not order.
//
// Each such node still waits on another such node. Following those links
// from any of them can never stop, and there are finitely many nodes, so the
// walk must revisit one. The path from that first visit is a cycle. Picking the
// smallest node at every choice makes the answer repeatable.
func (g *Graph) findCycle(waiting []int) []int {
	start := 0
	for waiting[start] == 0 {
		start++
	}
	seenAt := make(map[int]int)
	var path []int
	for v := start; ; {
		if i, ok := seenAt[v]; ok {
			return path[i:] // drop the tail that led into the cycle
		}
		seenAt[v] = len(path)
		path = append(path, v)
		next := -1
		for _, u := range g.deps[v] {
			if waiting[u] > 0 && (next < 0 || u < next) {
				next = u
			}
		}
		v = next
	}
}

// minHeap implements heap.Interface over ints.
//
// Port note: Rust's standard binary heap is a max-heap. Look at how to reverse
// its ordering.
type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(int)) }

func (h *minHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}
