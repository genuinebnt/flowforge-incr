# Stage 5: Cycles

**Goal:** reject workflows where tasks (transitively) depend on themselves. This is the heart of a DAG engine.

## Where this fits
Only acyclic workflows can run. This is the engine's core invariant, checked at submit time, and the same graph
you build here is what the scheduler and executor will walk later.

## Why it matters
If A needs B and B needs A, nothing can ever start. A scheduler without cycle detection hangs or loops
forever. Detecting it up front and naming the problem is a basic requirement of any workflow engine.

## Concepts you will meet
- **Directed graph:** vertices (tasks) and edges (dependencies). **DAG** = directed acyclic graph.
- **Indegree:** number of unfinished dependencies of a task. A task with indegree 0 is runnable.
- **Kahn's algorithm:** repeatedly take runnable tasks, "finish" them, and lower the indegree of their dependents. If
  you cannot take all tasks, the leftover ones sit on or behind a cycle.
- **DFS colouring:** an alternative: mark nodes unvisited / on the current path / done; reaching an on-path node is a cycle.
- **Diamonds are not cycles:** reaching the same node by two routes is fine.
- **Complexity:** both approaches are O(V + E): each task and each dependency edge is touched a constant number of times.

## Background
If A needs B and B needs A, neither can ever run. A valid workflow is a *directed acyclic graph*.
Careful: a *diamond* (two paths reaching the same task) is fine, only a path back to an ancestor is a cycle.

## Your task
Fail with exit 1 and stderr containing `cycle` for: self-dependency, 2-cycles, rings of any size,
and cycles sitting beside valid tasks. Valid DAGs (including diamonds) must still pass.

## How to approach it
1. Turn string ids into dense numbers once (cookbook index_graph shows the shape). 2. Build an adjacency list: for each
task, who depends on it? 3. Compute each task's indegree. 4. Run the loop above, counting how many tasks you
processed. 5. Compare that count with the total.

## Tests (`./ff test 5`)
Six tests, including a randomized one: 100 random DAGs must pass, and flipping any one edge must fail.

## Hints
### Hint 1
Picture running the workflow. Which task could start first? What happens if none can?
### Hint 2
Two classic answers: **Kahn's algorithm** (repeatedly remove tasks with no remaining dependencies;
leftovers mean a cycle) or **DFS with three colours** (unvisited / on the current path / done).
Implement one, then try the other later.
### Hint 3 (Kahn)
```
indegree[t] = number of dependencies of t
dependents[d] = tasks that list d
queue = all t with indegree 0;  removed = 0
while queue not empty:
    t = pop; removed++
    for u in dependents[t]: indegree[u]--; if 0, push u
if removed < n -> Cycle
```
Your design question: do you keep ids as `String`, or map them to `usize` once and use `Vec<Vec<usize>>`?

## Reading
- https://en.wikipedia.org/wiki/Topological_sorting
- https://cp-algorithms.com/graph/topological-sort.html
- Ask me for the "index graph" pattern if you want to see how Rust people avoid `Rc<RefCell<>>` graphs.

## Rust craft
**Index graphs and newtype ids.** Rust graphs rarely use pointers; they use integer indices into a `Vec`.
Read how petgraph does it (`NodeIndex` is a typed wrapper around an integer, and `toposort` /
`is_cyclic_directed` live in its `algo` module): https://github.com/petgraph/petgraph and the docs at
https://docs.rs/petgraph/latest/petgraph/algo/index.html. Why does a typed index beat a bare `usize`?
**Unit tests next to the code:** put algorithm tests in `#[cfg(test)] mod tests` in the same file, as the
standard library does (e.g. https://github.com/rust-lang/rust/tree/master/library/alloc/src/collections),
and keep black-box tests in `tests/`. Know which kind belongs where.

## Cookbook
Runnable examples in `cookbook/` for this stage: newtype_ids (typed ids), index_graph (index graph, iterative BFS), tarjan_scc (Tarjan SCC: which nodes form the cycle), union_find (union-find), borrowck_patterns (borrow checker patterns). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
