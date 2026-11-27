// Package dag orders directed acyclic graphs whose nodes are dense integers.
package dag

import "container/heap"

// Graph is a dependency graph over the nodes 0..n-1.
type Graph struct {
	deps       [][]int // deps[v] lists the nodes v depends on
	dependents [][]int // dependents[u] lists the nodes that depend on u
}

// New builds a graph from deps, where deps[v] lists the nodes v depends on.
// Every entry must be in [0, len(deps)). A repeated entry counts as two edges,
// which does not change the result of Sort.
func New(deps [][]int) *Graph {
	g := &Graph{deps: deps, dependents: make([][]int, len(deps))}
	for v, ds := range deps {
		for _, u := range ds {
			g.dependents[u] = append(g.dependents[u], v)
		}
	}
	return g
}

// Sort returns the nodes so that each one follows all of its dependencies.
// Among the nodes that are ready, the smallest comes first, so the result
// depends only on the graph. It runs in O((V+E) log V) without recursion.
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
	if len(order) < n {
		return nil, g.findCycle(waiting)
	}
	return order, nil
}

// findCycle extracts one cycle from the nodes Sort could not order. Each of
// them still waits on another such node, so following those links must
// eventually revisit a node.
func (g *Graph) findCycle(waiting []int) []int {
	start := 0
	for waiting[start] == 0 {
		start++
	}
	seenAt := make(map[int]int)
	var path []int
	for v := start; ; {
		if i, ok := seenAt[v]; ok {
			return path[i:]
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
