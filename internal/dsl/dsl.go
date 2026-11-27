package dsl

import "flowforge/internal/workflow"

// Compile runs a program and validates the workflow it describes. Problems in
// the program are *Error; problems in the resulting graph, such as a cycle, are
// the workflow package's errors, the same ones JSON files get.
func Compile(source string) (*workflow.Workflow, error) {
	def, err := Evaluate(source)
	if err != nil {
		return nil, err
	}
	return workflow.Compile(def)
}

// Evaluate runs a program and returns what it declares, not yet validated.
func Evaluate(source string) (workflow.Definition, error) {
	chunk, err := CompileBytecode(source)
	if err != nil {
		return workflow.Definition{}, err
	}
	return run(chunk)
}

// CompileBytecode parses, type checks and compiles a program without running
// it. Every public way of running a program goes through here, so none can skip
// the checker.
func CompileBytecode(source string) (*Chunk, error) {
	program, err := Parse(source)
	if err != nil {
		return nil, err
	}
	if err := Check(program); err != nil {
		return nil, err
	}
	return compile(program)
}
