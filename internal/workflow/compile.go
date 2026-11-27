package workflow

import (
	"slices"
	"strings"

	"flowforge/internal/dag"
)

// Workflow is a validated definition: values are usable, ids are unique, every
// dependency exists and there is no cycle.
//
// Its fields are private and only Compile creates one. So any code holding a
// *Workflow knows these rules hold and never checks them again. This is the
// "parse, don't validate" idea: turn a check into a type.
//
// Port note: Rust can enforce the same guarantee with module privacy.
type Workflow struct {
	def   Definition
	order []Task
}

// Definition returns what the workflow was compiled from. The caller must not
// modify it.
func (w *Workflow) Definition() Definition { return w.def }

// Name is the workflow's name.
func (w *Workflow) Name() string { return w.def.Name }

// Order returns the tasks in an order that is safe to execute. Among tasks that
// are ready, the smallest id comes first. The caller must not modify it.
func (w *Workflow) Order() []Task { return w.order }

// Compile validates a definition and computes its order. Which semantic error it reports does not
// depend on the order in which tasks are declared.
func Compile(def Definition) (*Workflow, error) {
	if err := checkFields(def); err != nil {
		return nil, err
	}

	// Number the tasks by id, not by file position. Then a file with several
	// problems always reports the same one. It also means "smallest node first"
	// in the graph is exactly "smallest id first" here.
	byID := slices.Clone(def.Tasks)
	slices.SortFunc(byID, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })

	// Each id maps to its position in byID. Names are resolved to integers once,
	// here, and later steps work with the integers.
	index := make(map[string]int, len(byID))
	for i, t := range byID {
		if _, ok := index[t.ID]; ok {
			return nil, &DuplicateTaskError{ID: t.ID}
		}
		index[t.ID] = i
	}

	// Translate dependency names to node numbers for the graph package.
	deps := make([][]int, len(byID))
	for v, t := range byID {
		for _, name := range t.DependsOn {
			u, ok := index[name]
			if !ok {
				return nil, &UnknownDependencyError{Task: t.ID, Dependency: name}
			}
			deps[v] = append(deps[v], u)
		}
	}

	order, cycle := dag.New(deps).Sort()
	if cycle != nil {
		path := make([]string, len(cycle))
		for i, v := range cycle {
			path[i] = byID[v].ID // and back to names for the message
		}
		return nil, &CycleError{Path: path}
	}
	w := &Workflow{def: def, order: make([]Task, len(order))}
	for i, v := range order {
		w.order[i] = byID[v]
	}
	return w, nil
}
